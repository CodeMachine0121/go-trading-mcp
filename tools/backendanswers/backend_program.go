package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
	"time"
)

const (
	programStartLimit = time.Minute
	programStopLimit  = 30 * time.Second
	// healthAnswerLimit bounds one health question; Start asks again until programStartLimit.
	healthAnswerLimit = time.Second
	lastOutputLimit   = 4000

	withBackgroundJobs    = "BACKGROUND_JOBS_ENABLED=true"
	withoutBackgroundJobs = "BACKGROUND_JOBS_ENABLED=false"

	// closedAddress is a local port nothing listens on. Every outside service is pointed at it.
	closedAddress = "127.0.0.1:1"
)

// outsideHTTPAddresses and outsideStreamAddresses are the settings that say where the trading service finds a market,
// Telegram, an exchange or a language model.
var (
	outsideHTTPAddresses = []string{
		"ASSISTANT_BASE_URL", "AUTO_ORDER_CONTRACT_API_BASE_URL", "BINANCE_TRADING_API_BASE_URL",
		"CONTRACT_MARKET_DATA_BASE_URL", "CONTRACT_MARKET_DATA_FUNDING_INFO_URL", "CONTRACT_MARKET_DATA_FUNDING_RATE_URL",
		"CONTRACT_MARKET_DATA_INDEX_PRICE_URL", "CONTRACT_MARKET_DATA_MAINTENANCE_MARGIN_TIER_URL",
		"CONTRACT_MARKET_DATA_MARK_PRICE_URL", "CONTRACT_MARKET_DATA_POSITION_STATISTIC_ARCHIVE_BASE_URL",
		"CONTRACT_MARKET_DATA_PREMIUM_INDEX_URL", "CONTRACT_MARKET_DATA_STATISTICS_BASE_URL",
		"CONTRACT_MARKET_DATA_SYMBOL_CATALOG_URL", "CONTRACT_ORDER_FLOW_ARCHIVE_BASE_URL", "CONTRACT_ORDER_FLOW_TRADES_URL",
		"MARKET_DATA_BASE_URL", "MARKET_DATA_SYMBOL_CATALOG_URL", "TAIWAN_STOCK_HISTORICAL_CANDLES_URL",
		"TAIWAN_STOCK_INTRADAY_CANDLES_URL", "TAIWAN_STOCK_TICKER_URL", "TELEGRAM_API_BASE_URL",
		// For an address a later commit adds: nothing reaches the network past a proxy that is not there.
		"HTTP_PROXY", "HTTPS_PROXY",
	}
	outsideStreamAddresses = []string{"CONTRACT_MARKET_DATA_STREAM_URL", "MARKET_DATA_STREAM_URL"}
)

// backendProgram is the trading service, built from one commit and running on this machine.
type backendProgram struct {
	URL string

	folder      string
	environment []string
	output      bytes.Buffer
	running     *exec.Cmd
	// ended is closed once the running program has ended; endError is only read after that.
	ended    chan struct{}
	endError error
}

func newBackendProgram(workFolder string) *backendProgram {
	return &backendProgram{folder: workFolder}
}

// Build takes the sources out of the commit, so that neither the checkout nor its .env file plays a part.
func (p *backendProgram) Build(ctx context.Context, checkout, commit string) error {
	archive := filepath.Join(p.folder, "source.tar")
	source := filepath.Join(p.folder, "source")
	if err := os.Mkdir(source, 0o755); err != nil {
		return err
	}
	steps := []*exec.Cmd{
		exec.CommandContext(ctx, "git", "-C", checkout, "archive", "--output", archive, commit),
		exec.CommandContext(ctx, "tar", "-xf", archive, "-C", source),
		exec.CommandContext(ctx, "go", "-C", source, "build", "-o", p.folder+string(filepath.Separator), "./cmd/server", "./cmd/migrate"),
	}
	for _, step := range steps {
		if output, err := step.CombinedOutput(); err != nil {
			return fmt.Errorf("%s: %w: %s", step, err, output)
		}
	}

	return nil
}

// Migrate prepares the database and keeps its address for every later start.
func (p *backendProgram) Migrate(ctx context.Context, database *throwawayDatabase) error {
	p.environment = append(database.Environment(),
		"PATH="+os.Getenv("PATH"), "HOME="+p.folder, "TMPDIR="+p.folder, "GIN_MODE=release", "REPLICA_NAME=recorder",
		// Keys of this run only.
		"AUTH_ACCESS_TOKEN_SIGNING_KEY="+rand.Text()+rand.Text(),
		"RATE_LIMIT_REQUESTS_PER_MINUTE=100000", "RATE_LIMIT_BURST=100000",
		"RATE_LIMIT_CREDENTIAL_REQUESTS_PER_MINUTE=1000", "RATE_LIMIT_CREDENTIAL_BURST=1000",
		"BACKTEST_RUN_POLL_INTERVAL_SECONDS=1",
	)
	for _, name := range outsideHTTPAddresses {
		p.environment = append(p.environment, name+"=http://"+closedAddress)
	}
	for _, name := range outsideStreamAddresses {
		p.environment = append(p.environment, name+"=ws://"+closedAddress)
	}

	migration := exec.CommandContext(ctx, filepath.Join(p.folder, "migrate"))
	migration.Dir, migration.Env = p.folder, p.environment
	if output, err := migration.CombinedOutput(); err != nil {
		return fmt.Errorf("migrate the database: %w: %s", err, output)
	}

	return nil
}

// Start returns once the service is healthy. Any other answer may come from a service that is not ready, or from another
// program that took the port first.
func (p *backendProgram) Start(ctx context.Context, setting string) error {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	port := strconv.Itoa(listener.Addr().(*net.TCPAddr).Port)
	if err := listener.Close(); err != nil {
		return err
	}

	p.URL = "http://127.0.0.1:" + port
	question, err := newHealthQuestion(ctx, p.URL)
	if err != nil {
		return err
	}
	p.output.Reset()
	command := exec.Command(filepath.Join(p.folder, "server"))
	command.Dir, command.Env = p.folder, append([]string{"SERVER_PORT=" + port, setting}, p.environment...)
	command.Stdout, command.Stderr = &p.output, &p.output
	if err := command.Start(); err != nil {
		return fmt.Errorf("start the trading service: %w", err)
	}
	p.running, p.ended = command, make(chan struct{})
	go func() {
		p.endError = command.Wait()
		close(p.ended)
	}()

	deadline := time.After(programStartLimit)
	for !question.IsHealthy() {
		select {
		case <-p.ended:
			p.running = nil
			return fmt.Errorf("the trading service ended while starting: %w\n%s", p.endError, p.output.String())
		case <-deadline:
			return errors.Join(fmt.Errorf("the trading service was not healthy within %s", programStartLimit), p.Stop())
		case <-ctx.Done():
			return errors.Join(ctx.Err(), p.Stop())
		case <-time.After(100 * time.Millisecond):
		}
	}

	return nil
}

// Restart starts the service again with another setting, on the same database.
func (p *backendProgram) Restart(ctx context.Context, setting string) error {
	if err := p.Stop(); err != nil {
		return err
	}

	return p.Start(ctx, setting)
}

// Stop does nothing when the service is not running. It returns only once the service has ended, also when the signal
// fails: until then the service may still write its output.
func (p *backendProgram) Stop() error {
	if p.running == nil {
		return nil
	}
	stopping := p.running
	p.running = nil
	signalError := stopping.Process.Signal(syscall.SIGTERM)
	if signalError != nil {
		signalError = fmt.Errorf("stop the trading service: %w", signalError)
	}
	select {
	case <-p.ended:
		return signalError
	case <-time.After(programStopLimit):
		_ = stopping.Process.Kill()
		<-p.ended
		return errors.Join(signalError,
			fmt.Errorf("the trading service did not stop within %s and was killed", programStopLimit))
	}
}

// LastOutput is the end of what the service printed. It stops the service, because the output may only be read then.
func (p *backendProgram) LastOutput() string {
	_ = p.Stop()
	output := p.output.Bytes()

	return string(output[max(0, len(output)-lastOutputLimit):])
}

// healthQuestion asks a program whether it is ready, as often as needed.
type healthQuestion struct {
	client  http.Client
	request *http.Request
}

func newHealthQuestion(ctx context.Context, address string) (*healthQuestion, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address+"/health", nil)
	if err != nil {
		return nil, err
	}

	return &healthQuestion{client: http.Client{Timeout: healthAnswerLimit}, request: request}, nil
}

// IsHealthy asks once. No answer within healthAnswerLimit is a no.
func (q *healthQuestion) IsHealthy() bool {
	response, err := q.client.Do(q.request)
	if err != nil {
		return false
	}
	_, _ = io.Copy(io.Discard, response.Body)
	_ = response.Body.Close()

	return response.StatusCode == http.StatusOK
}
