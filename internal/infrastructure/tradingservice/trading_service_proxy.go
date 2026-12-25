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
// is a few hundred kilobytes; a replay with its trade detail, a few megabytes).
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
// longer. A single client-wide timeout would cut every replay off at the usual wait.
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
	if request.LiveUpdateWaitLimit > 0 {
		watchCtx, stopWatching := context.WithTimeout(ctx, request.LiveUpdateWaitLimit)
		defer stopWatching()

		httpResponse, sendError := tradingServiceProxy.send(watchCtx, request, accessToken, "text/event-stream") //nolint:bodyclose // closed by FirstUpdate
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

	httpResponse, sendError := tradingServiceProxy.send(askCtx, request, accessToken, "application/json") //nolint:bodyclose // closed by drainAndClose
	if sendError != nil {
		return apitool.TradingServiceResponseVo{}, sendError
	}
	defer drainAndClose(httpResponse.Body)

	// One byte past the ceiling tells an answer that just fits from one that was cut.
	content, readError := io.ReadAll(io.LimitReader(httpResponse.Body, answerSizeCeiling+1))
	if readError != nil {
		return apitool.TradingServiceResponseVo{}, tradingServiceProxy.transportError(askCtx, readError)
	}

	// Decided before the answer becomes a string, which would copy all of it. A refusal that was cut is still a refusal,
	// and an unknown identity still asks to reconnect.
	if len(content) > answerSizeCeiling && outcomeOf(httpResponse.StatusCode) == apitool.TradingServiceSucceeded {
		return apitool.TradingServiceResponseVo{}, fmt.Errorf(
			"%w：超過 %d MiB", domainerror.ErrTradingServiceAnswerTooLarge, answerSizeCeiling>>20)
	}

	return responseOf(
		httpResponse.StatusCode, string(content[:min(len(content), answerSizeCeiling)])), nil
}

func (tradingServiceProxy *TradingServiceProxy) Inspect(
	ctx context.Context,
	accessToken string,
) (connectorauthorization.ConnectorAuthorizationInspectionVo, error) {
	askCtx, stopWaiting := context.WithTimeout(ctx, tradingServiceProxy.requestTimeout)
	defer stopWaiting()

	httpRequest, buildError := http.NewRequestWithContext(
		askCtx, http.MethodPost, tradingServiceProxy.baseUrl+"/oauth/introspection",
		strings.NewReader(url.Values{"token": {accessToken}}.Encode()))
	if buildError != nil {
		return connectorauthorization.ConnectorAuthorizationInspectionVo{}, fmt.Errorf(
			"%w：%s", domainerror.ErrTradingServiceUnreachable, buildError.Error())
	}

	httpRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	httpRequest.Header.Set("Accept", "application/json")

	httpResponse, sendError := tradingServiceProxy.httpClient.Do(httpRequest) //nolint:bodyclose // closed by drainAndClose
	if sendError != nil {
		return connectorauthorization.ConnectorAuthorizationInspectionVo{}, tradingServiceProxy.transportError(askCtx, sendError)
	}
	defer drainAndClose(httpResponse.Body)

	if httpResponse.StatusCode != http.StatusOK {
		return connectorauthorization.ConnectorAuthorizationInspectionVo{}, fmt.Errorf(
			"%w：確認外掛授權時交易服務回了 %d", domainerror.ErrTradingServiceUnreachable, httpResponse.StatusCode)
	}

	var inspection connectorAuthorizationInspectionWire
	if decodeError := json.NewDecoder(
		io.LimitReader(httpResponse.Body, answerSizeCeiling)).Decode(&inspection); decodeError != nil {
		if errors.Is(decodeError, context.DeadlineExceeded) || errors.Is(askCtx.Err(), context.DeadlineExceeded) {
			return connectorauthorization.ConnectorAuthorizationInspectionVo{}, tradingServiceProxy.transportError(askCtx, decodeError)
		}

		return connectorauthorization.ConnectorAuthorizationInspectionVo{}, fmt.Errorf(
			"%w：交易服務回了一份看不懂的外掛授權確認", domainerror.ErrTradingServiceUnreachable)
	}

	return inspection.ToConnectorAuthorizationInspectionVo(), nil
}

// send is the one place a request actually leaves this process.
func (tradingServiceProxy *TradingServiceProxy) send(
	ctx context.Context,
	request apitool.TradingServiceRequestVo,
	accessToken string,
	accepting string,
) (*http.Response, error) {
	query := url.Values{}
	for name, value := range request.Query {
		query.Set(name, value)
	}

	address := tradingServiceProxy.baseUrl + request.Path
	if len(query) > 0 {
		address += "?" + query.Encode()
	}

	httpRequest, buildError := http.NewRequestWithContext(
		ctx, methodsPerVerbs[request.Verb], address, bytes.NewReader(request.Body))
	if buildError != nil {
		return nil, fmt.Errorf("%w：%s", domainerror.ErrTradingServiceUnreachable, buildError.Error())
	}

	httpRequest.Header.Set("Accept", accepting)
	if len(request.Body) > 0 {
		httpRequest.Header.Set("Content-Type", "application/json")
	}

	if accessToken != "" {
		httpRequest.Header.Set("Authorization", "Bearer "+accessToken)
	}

	httpResponse, sendError := tradingServiceProxy.httpClient.Do(httpRequest)
	if sendError != nil {
		return nil, tradingServiceProxy.transportError(ctx, sendError)
	}

	return httpResponse, nil
}

func (tradingServiceProxy *TradingServiceProxy) transportError(ctx context.Context, cause error) error {
	if errors.Is(cause, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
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
