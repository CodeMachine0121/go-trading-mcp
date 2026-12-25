//go:build acceptance

package acceptance

import (
	"bytes"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

const (
	connectorPublicBaseURL = "https://connector.example.com"
	tradingPublicURL       = "https://trading.example.com"
	startAttemptLimit      = 5
	startWaitLimit         = 30 * time.Second
	answerWaitLimit        = 30 * time.Second
	// stopWaitLimit is longer than the time the program gives accepted requests to finish.
	stopWaitLimit = 20 * time.Second
)

// connector is the built program, running with settings of its own.
type connector struct {
	URL string

	command *exec.Cmd
	output  *programOutput
	// ended is closed once the program has ended; endError is only read after that.
	ended    chan struct{}
	endError error
}

// programOutput collects what the program prints while the test reads it.
type programOutput struct {
	mutex   sync.Mutex
	content bytes.Buffer
}

func (o *programOutput) Write(data []byte) (int, error) {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	return o.content.Write(data)
}

func (o *programOutput) String() string {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	return o.content.String()
}

// unreachableURL is an address nothing listens on.
func unreachableURL(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	require.NoError(t, listener.Close())

	return "http://" + listener.Addr().String()
}

// startConnector starts the program against the backend and returns once it answers. Settings are "NAME=value" and come
// after the ones every test shares. The program gets no other environment and an empty working folder, so that neither
// the developer's variables nor a .env file reach it.
func startConnector(t *testing.T, backendURL string, settings ...string) *connector {
	t.Helper()
	for range startAttemptLimit {
		if started, isListening := tryStartConnector(t, backendURL, settings); isListening {
			return started
		}
	}
	require.FailNow(t, "the connector could not listen on any of the ports it was given")

	return nil
}

// tryStartConnector returns false when the program ended before it answered, as it does when another program took the
// port between finding it and listening on it.
func tryStartConnector(t *testing.T, backendURL string, settings []string) (*connector, bool) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	port := strconv.Itoa(listener.Addr().(*net.TCPAddr).Port)
	require.NoError(t, listener.Close())

	started := &connector{
		URL:     "http://127.0.0.1:" + port,
		command: exec.Command(serverBinaryPath),
		output:  &programOutput{},
		ended:   make(chan struct{}),
	}
	started.command.Dir = t.TempDir()
	started.command.Env = append([]string{
		"SERVER_PORT=" + port,
		"PUBLIC_BASE_URL=" + connectorPublicBaseURL,
		"TRADING_SERVICE_BASE_URL=" + backendURL,
		"TRADING_SERVICE_PUBLIC_URL=" + tradingPublicURL,
	}, settings...)
	started.command.Stdout, started.command.Stderr = started.output, started.output
	require.NoError(t, started.command.Start())
	go func() {
		started.endError = started.command.Wait()
		close(started.ended)
	}()
	t.Cleanup(func() {
		_ = started.command.Process.Kill()
		<-started.ended
		if t.Failed() {
			t.Logf("output of the connector:\n%s", started.output)
		}
	})

	deadline := time.Now().Add(startWaitLimit)
	for time.Now().Before(deadline) {
		select {
		case <-started.ended:
			t.Logf("the connector ended while starting: %v\n%s", started.endError, started.output)
			return nil, false
		case <-time.After(20 * time.Millisecond):
		}
		if started.IsHealthy() {
			return started, true
		}
	}
	require.FailNow(t, "the connector did not answer in time", started.output.String())

	return nil, false
}

// IsHealthy reports whether the program itself answers. Any other answer may come from another program that took the
// port first.
func (c *connector) IsHealthy() bool {
	request, err := http.NewRequest(http.MethodGet, c.URL+"/health", nil)
	if err != nil {
		return false
	}
	answer, err := send(request)

	return err == nil && answer.status == http.StatusOK
}

// AskToStop sends the signal a deployment stops the program with.
func (c *connector) AskToStop(t *testing.T) {
	t.Helper()
	require.NoError(t, c.command.Process.Signal(syscall.SIGTERM))
}

// ExitCode waits for the program to end.
func (c *connector) ExitCode(t *testing.T) int {
	t.Helper()
	select {
	case <-c.ended:
	case <-time.After(stopWaitLimit):
		require.FailNow(t, "the connector did not stop in time", c.output.String())
	}

	return c.command.ProcessState.ExitCode()
}

// httpAnswer is one HTTP response, read to its end.
type httpAnswer struct {
	status int
	header http.Header
	body   []byte
}

// Get reads one address of the connector without a token.
func (c *connector) Get(t *testing.T, path string) httpAnswer {
	t.Helper()
	request, err := http.NewRequest(http.MethodGet, c.URL+path, nil)
	require.NoError(t, err)
	answer, err := send(request)
	require.NoError(t, err)

	return answer
}

// Ask sends one MCP message with the token, and fails unless it is answered with 200.
func (c *connector) Ask(t *testing.T, message string) httpAnswer {
	t.Helper()
	answer, err := c.Post(message, liveToken, "identity")
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, answer.status, string(answer.body))

	return answer
}

// Post sends one MCP message as an assistant does. An empty token sends none. It takes no *testing.T, so that a test
// may use it from another goroutine.
func (c *connector) Post(message, token, acceptEncoding string) (httpAnswer, error) {
	request, err := http.NewRequest(http.MethodPost, c.URL+"/mcp", strings.NewReader(message))
	if err != nil {
		return httpAnswer{}, err
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json, text/event-stream")
	request.Header.Set("Accept-Encoding", acceptEncoding)
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}

	return send(request)
}

func send(request *http.Request) (httpAnswer, error) {
	client := http.Client{Timeout: answerWaitLimit}
	response, err := client.Do(request)
	if err != nil {
		return httpAnswer{}, err
	}
	defer func() { _ = response.Body.Close() }()
	body, err := io.ReadAll(response.Body)

	return httpAnswer{status: response.StatusCode, header: response.Header, body: body}, err
}

// listedTool is one entry of tools/list, with the parts of its input schema a test needs to fill it in.
type listedTool struct {
	Name        string `json:"name"`
	InputSchema struct {
		Properties map[string]struct {
			Type string `json:"type"`
		} `json:"properties"`
	} `json:"inputSchema"`
}

const listToolsMessage = `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}`

// ListedTools returns what the connector offers, in the order it lists them.
func (c *connector) ListedTools(t *testing.T) []listedTool {
	t.Helper()
	listed := struct {
		Result struct {
			Tools []listedTool `json:"tools"`
		} `json:"result"`
	}{}
	require.NoError(t, json.Unmarshal(c.Ask(t, listToolsMessage).body, &listed))

	return listed.Result.Tools
}

// toolReply is what the assistant reads of one tool call.
type toolReply struct {
	Text    string
	IsError bool
}

// CallTool calls one tool with the token. The arguments are any value that encodes to a JSON object.
func (c *connector) CallTool(t *testing.T, name string, arguments any) toolReply {
	t.Helper()
	return readToolReply(t, c.Ask(t, callToolMessage(t, name, arguments)).body)
}

func callToolMessage(t *testing.T, name string, arguments any) string {
	t.Helper()
	encoded, err := json.Marshal(arguments)
	require.NoError(t, err)

	return `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"` + name + `","arguments":` + string(encoded) + `}}`
}

func readToolReply(t *testing.T, body []byte) toolReply {
	t.Helper()
	answered := struct {
		Result struct {
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
			IsError bool `json:"isError"`
		} `json:"result"`
	}{}
	require.NoError(t, json.Unmarshal(body, &answered), string(body))
	require.Len(t, answered.Result.Content, 1, string(body))

	return toolReply{Text: answered.Result.Content[0].Text, IsError: answered.Result.IsError}
}
