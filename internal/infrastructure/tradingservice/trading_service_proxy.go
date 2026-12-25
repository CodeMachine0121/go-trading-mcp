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

// answerSizeCeiling is the most of one answer this connector will read.
//
// The trading service is trusted, but "trusted" is about intent and this is about
// accident: a query that matches far more than expected, a stuck stream, a reply
// that is not what it claims. Reading without a ceiling turns any of those into this
// process running out of memory.
//
// Sixteen mebibytes is far above the largest honest answer here (a thousand candles
// is a few hundred kilobytes; a backtest with its trade detail, a few megabytes).
const answerSizeCeiling = 16 << 20

// bodyDrainCeiling is the most residual response body drained before closing so
// HTTP/1.1 Keep-Alive connections return to the idle pool without letting an oversized
// or runaway response stream tie up memory or bandwidth.
const bodyDrainCeiling = 64 << 10

// methodsPerVerbs is the one place an ask becomes an HTTP method.
//
// One place, so that the domain never has to hold an HTTP word, and so that moving to
// a trading service that speaks something else is a change here and nowhere else.
var methodsPerVerbs = map[apitool.RequestVerb]string{
	apitool.RequestVerbRead:    http.MethodGet,
	apitool.RequestVerbSubmit:  http.MethodPost,
	apitool.RequestVerbReplace: http.MethodPut,
	apitool.RequestVerbRemove:  http.MethodDelete,
}

// TradingServiceProxy is how this connector talks to the trading service, and the
// only thing in it that knows HTTP exists.
//
// It hides two ways of talking behind one: an ordinary ask, and staying on a line for
// a while to see what comes through. The domain writes a wait limit on the request and
// knows nothing else about it — which is what stops "is this the streaming one?" from
// becoming a branch that every future change has to remember to keep in step.
//
// How long an ask waits is decided per ask rather than once for the whole client: the
// usual wait for most abilities, and a longer one for those the request says take
// longer. A single client-wide timeout would cut every backtest off at the usual wait.
type TradingServiceProxy struct {
	baseUrl        string
	httpClient     *http.Client
	requestTimeout time.Duration
}

func NewTradingServiceProxy(baseUrl string, requestTimeout time.Duration) *TradingServiceProxy {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.MaxIdleConns = 100
	transport.MaxIdleConnsPerHost = 64
	transport.IdleConnTimeout = 90 * time.Second

	return &TradingServiceProxy{
		baseUrl:        strings.TrimSuffix(baseUrl, "/"),
		httpClient:     &http.Client{Transport: transport},
		requestTimeout: requestTimeout,
	}
}

// Send carries out one ask.
func (tradingServiceProxy *TradingServiceProxy) Send(
	ctx context.Context,
	request apitool.TradingServiceRequestVo,
	accessToken string,
) (apitool.TradingServiceResponseVo, error) {
	question := questionVo{
		method: methodsPerVerbs[request.Verb], path: request.Path, query: request.Query,
		body: request.Body, contentType: "application/json", accepting: "application/json", accessToken: accessToken,
	}

	if request.LiveUpdateWaitLimit > 0 {
		watchCtx, stopWatching := context.WithTimeout(ctx, request.LiveUpdateWaitLimit)
		defer stopWatching()

		question.accepting = "text/event-stream"
		httpResponse, sendError := tradingServiceProxy.ask(watchCtx, question) //nolint:bodyclose // closed by FirstUpdate
		if sendError != nil {
			return apitool.TradingServiceResponseVo{}, sendError
		}

		return liveAnswer{httpResponse: httpResponse, waitLimit: request.LiveUpdateWaitLimit}.FirstUpdate()
	}

	// The wait covers reading the answer as well as sending the ask, so it is held
	// until this returns.
	responseWaitLimit := tradingServiceProxy.requestTimeout
	if request.ResponseWaitLimit > 0 {
		responseWaitLimit = request.ResponseWaitLimit
	}
	askCtx, stopWaiting := context.WithTimeout(ctx, responseWaitLimit)
	defer stopWaiting()

	httpResponse, sendError := tradingServiceProxy.ask(askCtx, question) //nolint:bodyclose // closed by Response
	if sendError != nil {
		return apitool.TradingServiceResponseVo{}, sendError
	}

	return wholeAnswer{httpResponse: httpResponse}.Response(askCtx)
}

func (tradingServiceProxy *TradingServiceProxy) Inspect(
	ctx context.Context,
	accessToken string,
) (connectorauthorization.ConnectorAuthorizationInspectionVo, error) {
	askCtx, stopWaiting := context.WithTimeout(ctx, tradingServiceProxy.requestTimeout)
	defer stopWaiting()

	httpResponse, sendError := tradingServiceProxy.ask(askCtx, questionVo{ //nolint:bodyclose // closed by drainAndClose
		method: http.MethodPost, path: "/oauth/introspection",
		body:        []byte(url.Values{"token": {accessToken}}.Encode()),
		contentType: "application/x-www-form-urlencoded", accepting: "application/json",
	})
	if sendError != nil {
		return connectorauthorization.ConnectorAuthorizationInspectionVo{}, sendError
	}
	defer drainAndClose(httpResponse.Body)

	if httpResponse.StatusCode != http.StatusOK {
		return connectorauthorization.ConnectorAuthorizationInspectionVo{}, fmt.Errorf(
			"%w：確認外掛授權時交易服務回了 %d", domainerror.ErrTradingServiceUnreachable, httpResponse.StatusCode)
	}

	var inspection connectorAuthorizationInspectionWire
	decodeError := json.NewDecoder(io.LimitReader(httpResponse.Body, answerSizeCeiling)).Decode(&inspection)
	switch {
	case decodeError == nil:
		return inspection.ToConnectorAuthorizationInspectionVo(), nil
	case hasTimedOut(askCtx, decodeError):
		return connectorauthorization.ConnectorAuthorizationInspectionVo{}, transportError(askCtx, decodeError)
	default:
		return connectorauthorization.ConnectorAuthorizationInspectionVo{}, fmt.Errorf(
			"%w：交易服務回了一份看不懂的外掛授權確認", domainerror.ErrTradingServiceUnreachable)
	}
}

// questionVo is one request as it goes over the wire.
type questionVo struct {
	method string
	path   string
	query  map[string]string
	body   []byte
	// contentType is only sent together with a body.
	contentType string
	accepting   string
	// accessToken is empty when the caller brought none, and when the question is about a token.
	accessToken string
}

// ask is the one place a request actually leaves this process. The caller closes the body of the answer.
func (tradingServiceProxy *TradingServiceProxy) ask(ctx context.Context, question questionVo) (*http.Response, error) {
	query := url.Values{}
	for name, value := range question.query {
		query.Set(name, value)
	}
	address := tradingServiceProxy.baseUrl + question.path
	if len(query) > 0 {
		address += "?" + query.Encode()
	}

	httpRequest, buildError := http.NewRequestWithContext(ctx, question.method, address, bytes.NewReader(question.body))
	if buildError != nil {
		return nil, fmt.Errorf("%w：%s", domainerror.ErrTradingServiceUnreachable, buildError.Error())
	}
	httpRequest.Header.Set("Accept", question.accepting)
	if len(question.body) > 0 {
		httpRequest.Header.Set("Content-Type", question.contentType)
	}
	if question.accessToken != "" {
		httpRequest.Header.Set("Authorization", "Bearer "+question.accessToken)
	}

	httpResponse, sendError := tradingServiceProxy.httpClient.Do(httpRequest)
	if sendError != nil {
		return nil, transportError(ctx, sendError)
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

func responseOf(statusCode int, content string) apitool.TradingServiceResponseVo {
	outcome := outcomeOf(statusCode)
	if outcome == apitool.TradingServiceSucceeded && strings.TrimSpace(content) == "" {
		content = "已完成（交易服務沒有回傳內容）"
	}

	return apitool.TradingServiceResponseVo{Outcome: outcome, Content: content}
}
