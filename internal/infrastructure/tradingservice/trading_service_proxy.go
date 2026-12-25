package tradingservice

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
	"github.com/CodeMachine0121/go-trading-mcp/internal/connectorauthorization"
	"github.com/CodeMachine0121/go-trading-mcp/internal/domainerror"
)

// answerSizeCeiling is the most this connector reads of one answer, so that a query that matches too much or a stream
// that never ends cannot use up the memory. The largest honest answer, a backtest with its trades, is a few megabytes.
const answerSizeCeiling = 16 << 20

// bodyDrainCeiling is the most that is read from an answer nobody needs before it is closed. Read to its end, its
// connection can be used again; a longer one is not worth it.
const bodyDrainCeiling = 64 << 10

// methodsByVerb is the one place a request verb becomes an HTTP method.
var methodsByVerb = map[apitool.RequestVerb]string{
	apitool.RequestVerbRead:    http.MethodGet,
	apitool.RequestVerbSubmit:  http.MethodPost,
	apitool.RequestVerbReplace: http.MethodPut,
	apitool.RequestVerbRemove:  http.MethodDelete,
}

// TradingServiceProxy is how this connector talks to the trading service, and the only code that knows it speaks HTTP.
//
// How long to wait is decided for each request and not once for the client: one limit for all would cut every backtest
// off at the usual wait.
type TradingServiceProxy struct {
	baseURL        string
	httpClient     *http.Client
	requestTimeout time.Duration
}

// NewTradingServiceProxy takes the usual wait for an answer, which holds for a request that does not bring its own.
func NewTradingServiceProxy(baseURL string, requestTimeout time.Duration) *TradingServiceProxy {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.MaxIdleConns = 100
	transport.MaxIdleConnsPerHost = 64
	transport.IdleConnTimeout = 90 * time.Second

	return &TradingServiceProxy{
		baseURL:        strings.TrimSuffix(baseURL, "/"),
		httpClient:     &http.Client{Transport: transport},
		requestTimeout: requestTimeout,
	}
}

// Send carries out one request. With a LiveUpdateWaitLimit it stays on the line for the first update; otherwise it
// reads one whole answer.
func (t *TradingServiceProxy) Send(
	ctx context.Context,
	request apitool.TradingServiceRequestVo,
	accessToken string,
) (apitool.TradingServiceResponseVo, error) {
	wireRequest := wireRequestVo{
		method: methodsByVerb[request.Verb], path: request.Path, query: request.Query,
		body: request.Body, contentType: "application/json", accepting: "application/json", accessToken: accessToken,
	}

	if request.LiveUpdateWaitLimit > 0 {
		ctx, stopWatching := context.WithTimeout(ctx, request.LiveUpdateWaitLimit)
		defer stopWatching()

		wireRequest.accepting = "text/event-stream"
		httpResponse, err := t.send(ctx, wireRequest) //nolint:bodyclose // closed by FirstUpdate
		if err != nil {
			return apitool.TradingServiceResponseVo{}, err
		}

		return liveAnswer{httpResponse: httpResponse, waitLimit: request.LiveUpdateWaitLimit}.FirstUpdate()
	}

	// The wait covers reading the answer as well as sending the request, so it is held until this returns.
	responseWaitLimit := t.requestTimeout
	if request.ResponseWaitLimit > 0 {
		responseWaitLimit = request.ResponseWaitLimit
	}
	ctx, stopWaiting := context.WithTimeout(ctx, responseWaitLimit)
	defer stopWaiting()

	httpResponse, err := t.send(ctx, wireRequest) //nolint:bodyclose // closed by Response
	if err != nil {
		return apitool.TradingServiceResponseVo{}, err
	}

	return wholeAnswer{httpResponse: httpResponse}.Response(ctx)
}

// Inspect gets the verdict on a token. An answer that is not a verdict is an error, never a rejection.
func (t *TradingServiceProxy) Inspect(
	ctx context.Context,
	accessToken string,
) (connectorauthorization.ConnectorAuthorizationInspectionVo, error) {
	ctx, stopWaiting := context.WithTimeout(ctx, t.requestTimeout)
	defer stopWaiting()

	httpResponse, err := t.send(ctx, wireRequestVo{ //nolint:bodyclose // closed by drainAndClose
		method: http.MethodPost, path: "/oauth/introspection",
		body:        []byte(url.Values{"token": {accessToken}}.Encode()),
		contentType: "application/x-www-form-urlencoded", accepting: "application/json",
	})
	if err != nil {
		return connectorauthorization.ConnectorAuthorizationInspectionVo{}, err
	}
	defer drainAndClose(httpResponse.Body)

	if httpResponse.StatusCode != http.StatusOK {
		return connectorauthorization.ConnectorAuthorizationInspectionVo{}, fmt.Errorf(
			"%w：確認外掛授權時交易服務回了 %d", domainerror.ErrTradingServiceUnreachable, httpResponse.StatusCode)
	}

	var inspection connectorAuthorizationInspectionWire
	err = json.NewDecoder(io.LimitReader(httpResponse.Body, answerSizeCeiling)).Decode(&inspection)
	switch {
	case err == nil:
		return inspection.ToConnectorAuthorizationInspectionVo(), nil
	case hasTimedOut(ctx, err):
		return connectorauthorization.ConnectorAuthorizationInspectionVo{}, transportError(ctx, err)
	default:
		return connectorauthorization.ConnectorAuthorizationInspectionVo{}, fmt.Errorf(
			"%w：交易服務回了一份看不懂的外掛授權確認", domainerror.ErrTradingServiceUnreachable)
	}
}

// wireRequestVo is one request as it goes over the wire.
type wireRequestVo struct {
	method string
	path   string
	query  map[string]string
	body   []byte
	// contentType is only sent together with a body.
	contentType string
	accepting   string
	// accessToken is empty when the caller brought none, and when the request is about a token.
	accessToken string
}

// send is the one place a request actually leaves this process. The caller closes the body of the answer.
func (t *TradingServiceProxy) send(ctx context.Context, wireRequest wireRequestVo) (*http.Response, error) {
	query := url.Values{}
	for name, value := range wireRequest.query {
		query.Set(name, value)
	}
	address := t.baseURL + wireRequest.path
	if len(query) > 0 {
		address += "?" + query.Encode()
	}

	httpRequest, err := http.NewRequestWithContext(ctx, wireRequest.method, address, bytes.NewReader(wireRequest.body))
	if err != nil {
		return nil, fmt.Errorf("%w：%s", domainerror.ErrTradingServiceUnreachable, err.Error())
	}
	httpRequest.Header.Set("Accept", wireRequest.accepting)
	if len(wireRequest.body) > 0 {
		httpRequest.Header.Set("Content-Type", wireRequest.contentType)
	}
	if wireRequest.accessToken != "" {
		httpRequest.Header.Set("Authorization", "Bearer "+wireRequest.accessToken)
	}

	httpResponse, err := t.httpClient.Do(httpRequest)
	if err != nil {
		return nil, transportError(ctx, err)
	}

	return httpResponse, nil
}

func hasTimedOut(ctx context.Context, cause error) bool {
	return errors.Is(cause, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded)
}

// transportError tells a wait that ran out from a trading service that could not be reached.
func transportError(ctx context.Context, cause error) error {
	if hasTimedOut(ctx, cause) {
		return fmt.Errorf("%w：%s", domainerror.ErrTradingServiceTimedOut, cause.Error())
	}

	return fmt.Errorf("%w：%s", domainerror.ErrTradingServiceUnreachable, cause.Error())
}

func drainAndClose(body io.ReadCloser) {
	_, _ = io.Copy(io.Discard, io.LimitReader(body, bodyDrainCeiling))
	_ = body.Close()
}

// outcomeOf is the verdict a status stands for. Unauthorized is singled out because it is answered by reconnecting, not
// rewording.
func outcomeOf(statusCode int) apitool.TradingServiceOutcome {
	switch {
	case statusCode == http.StatusUnauthorized:
		return apitool.TradingServiceIdentityNotRecognized
	case statusCode < http.StatusOK || statusCode >= http.StatusMultipleChoices:
		return apitool.TradingServiceRefused
	default:
		return apitool.TradingServiceSucceeded
	}
}

func toResponse(statusCode int, content string) apitool.TradingServiceResponseVo {
	outcome := outcomeOf(statusCode)
	if outcome == apitool.TradingServiceSucceeded && strings.TrimSpace(content) == "" {
		content = "已完成（交易服務沒有回傳內容）"
	}

	return apitool.TradingServiceResponseVo{Outcome: outcome, Content: content}
}
