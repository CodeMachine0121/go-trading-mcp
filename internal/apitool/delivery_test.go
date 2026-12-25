package apitool

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

const (
	callerAuthorization = "Bearer connector-authorization"
	// callTimeLimit ends a call nobody answers, so that it does not last as long as go test lets it.
	callTimeLimit = 5 * time.Second
)

// connectedAssistant is an assistant connected over HTTP with these headers, and the trading service its calls reach.
func connectedAssistant(t *testing.T, callerHeaders map[string]string) (*mcp.ClientSession, *MockToolRequestProxy) {
	t.Helper()

	tradingService := NewMockToolRequestProxy(t)
	server := mcp.NewServer(&mcp.Implementation{Name: "go-trading-mcp", Version: "test"}, nil)
	server.AddReceivingMiddleware(answeringEveryRequest)
	NewHandler(NewAPIToolUseCase(tradingService, WaitLimitsVo{LiveUpdate: time.Second})).Register(server,
		APIToolVo{
			Name: "trading_health", Description: "確認交易服務活著",
			Verb: RequestVerbRead, Path: "/health",
		},
		APIToolVo{
			Name: "trading_list_strategy_scripts", Description: "列出你的策略腳本",
			Verb: RequestVerbRead, Path: "/strategy-scripts",
		},
		APIToolVo{
			Name: "trading_peek_live_k_candle", Description: "看一眼即時更新。unavailable 表示分不到名額，**不會自己好**，要改觀察清單",
			Verb: RequestVerbRead, Path: "/k-candles/live",
			Parameters: []ToolParameterVo{
				NewRequiredQueryParameterVo("symbol", ToolParameterKindString, "交易標的"),
			},
			WaitTier: WaitTierLiveUpdate,
		},
		APIToolVo{
			Name: "trading_get_k_candle", Description: "讀一根 K 線",
			Verb: RequestVerbRead, Path: "/k-candles/{symbol}/{openTime}",
			Parameters: []ToolParameterVo{
				NewPathParameterVo("symbol", "交易標的"),
				NewPathParameterVo("openTime", "起始時間"),
			},
		},
	)

	connectorStandIn := httptest.NewServer(mcp.NewStreamableHTTPHandler(
		func(*http.Request) *mcp.Server { return server }, nil))
	t.Cleanup(connectorStandIn.Close)

	transport := &mcp.StreamableClientTransport{
		Endpoint:   connectorStandIn.URL,
		HTTPClient: &http.Client{Transport: headerAdding{headers: callerHeaders}},
	}

	assistantSession, err := mcp.NewClient(
		&mcp.Implementation{Name: "assistant", Version: "test"}, nil).
		Connect(context.Background(), transport, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = assistantSession.Close() })

	return assistantSession, tradingService
}

func authorizedAssistant(t *testing.T) (*mcp.ClientSession, *MockToolRequestProxy) {
	t.Helper()

	return connectedAssistant(t, map[string]string{"Authorization": callerAuthorization})
}

// answeringEveryRequest answers with an error when the goroutine of a request ends without an answer, as it does when a
// mock refuses a call. The assistant would wait for that answer, and closing the server would wait for that request.
func answeringEveryRequest(next mcp.MethodHandler) mcp.MethodHandler {
	return func(ctx context.Context, method string, request mcp.Request) (mcp.Result, error) {
		var result mcp.Result
		err := errors.New("the request ended without an answer")
		ended := make(chan struct{})
		go func() {
			defer close(ended)
			result, err = next(ctx, method, request)
		}()
		<-ended

		return result, err
	}
}

type headerAdding struct {
	headers map[string]string
}

func (h headerAdding) RoundTrip(request *http.Request) (*http.Response, error) {
	for name, value := range h.headers {
		request.Header.Set(name, value)
	}

	return http.DefaultTransport.RoundTrip(request)
}

// forwardedCall is what reached the trading service. The test compares it, not the mock: a mock that refuses a call does
// so in the goroutine of the server, which cannot fail the test at once.
type forwardedCall struct {
	request     TradingServiceRequestVo
	accessToken string
}

// answersOnce lets the trading service be asked exactly once. What it was asked can be read after the call.
func answersOnce(tradingService *MockToolRequestProxy, response TradingServiceResponseVo) *forwardedCall {
	forwarded := &forwardedCall{}
	tradingService.EXPECT().
		Send(mock.Anything, mock.Anything, mock.Anything).
		RunAndReturn(func(
			_ context.Context, request TradingServiceRequestVo, accessToken string,
		) (TradingServiceResponseVo, error) {
			*forwarded = forwardedCall{request: request, accessToken: accessToken}

			return response, nil
		}).Once()

	return forwarded
}

// callTool gives up after callTimeLimit.
func callTool(
	t *testing.T, assistantSession *mcp.ClientSession, call *mcp.CallToolParams,
) (*mcp.CallToolResult, error) {
	t.Helper()

	ctx, stopWaiting := context.WithTimeout(t.Context(), callTimeLimit)
	defer stopWaiting()

	return assistantSession.CallTool(ctx, call)
}

func textOf(t *testing.T, result *mcp.CallToolResult) string {
	t.Helper()

	require.NotEmpty(t, result.Content)
	textContent, isText := result.Content[0].(*mcp.TextContent)
	require.True(t, isText)

	return textContent.Text
}

func TestHandler_TheAssistantIsShownEveryToolWithItsFormAndNoSignInNote(t *testing.T) {
	assistantSession, _ := authorizedAssistant(t)

	listed, err := assistantSession.ListTools(context.Background(), nil)

	require.NoError(t, err)

	toolsPerNames := map[string]*mcp.Tool{}
	for _, tool := range listed.Tools {
		toolsPerNames[tool.Name] = tool
		assert.NotContains(t, tool.Description, "trading_sign_in")
		assert.NotContains(t, tool.Description, "需要身分")
	}

	assert.NotContains(t, toolsPerNames, "trading_sign_in")
	assert.NotContains(t, toolsPerNames, "trading_sign_out")
	assert.NotContains(t, toolsPerNames, "trading_renew_session")
	assert.Contains(t, toolsPerNames, "trading_health")

	encodedSchema, _ := json.Marshal(toolsPerNames["trading_get_k_candle"].InputSchema)
	assert.Contains(t, string(encodedSchema), `"symbol"`)
	assert.Contains(t, string(encodedSchema), `"openTime"`)
	assert.Contains(t, string(encodedSchema), `"required"`)
}

func TestHandler_EveryToolForwardsTheCallersConnectorAuthorization(t *testing.T) {
	testCases := []struct {
		name      string
		toolName  string
		arguments map[string]any
	}{
		{"the user's own data", "trading_list_strategy_scripts", nil},
		{"public data", "trading_get_k_candle",
			map[string]any{"symbol": "BTCUSDT", "openTime": "2026-08-28T09:00:00Z"}},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			assistantSession, tradingService := authorizedAssistant(t)
			forwarded := answersOnce(tradingService, succeededWith(`[{"id":9}]`))

			result, err := callTool(t, assistantSession,
				&mcp.CallToolParams{Name: testCase.toolName, Arguments: testCase.arguments})

			require.NoError(t, err)
			assert.Equal(t, "connector-authorization", forwarded.accessToken)
			assert.False(t, result.IsError)
			assert.Equal(t, `[{"id":9}]`, textOf(t, result))
		})
	}
}

func TestHandler_AnAuthorizationTheTradingServiceDoesNotRecognizeAsksToReconnectFromClaudeCode(t *testing.T) {
	assistantSession, tradingService := authorizedAssistant(t)
	forwarded := answersOnce(tradingService, notRecognized())

	result, err := callTool(t, assistantSession, &mcp.CallToolParams{Name: "trading_list_strategy_scripts"})

	require.NoError(t, err)
	assert.Equal(t, "connector-authorization", forwarded.accessToken)
	assert.True(t, result.IsError)
	assert.Contains(t, textOf(t, result), "/mcp")
	assert.Contains(t, textOf(t, result), "重新連線")
}

func TestHandler_AnAuthorizationThatIsNotABearerProofIsNotForwarded(t *testing.T) {
	assistantSession, tradingService := connectedAssistant(t,
		map[string]string{"Authorization": "Basic amFtZXM6c2VjcmV0"})
	forwarded := answersOnce(tradingService, succeededWith(`[]`))

	result, err := callTool(t, assistantSession, &mcp.CallToolParams{Name: "trading_list_strategy_scripts"})

	require.NoError(t, err)
	assert.Empty(t, forwarded.accessToken)
	assert.False(t, result.IsError)
}

func TestHandler_AnAccountNobodyHasLetInYetIsRefusedInTheTradingServicesOwnWords(t *testing.T) {
	assistantSession, tradingService := authorizedAssistant(t)
	forwarded := answersOnce(tradingService, refusedWith(
		`{"message":"帳號尚未開通，請寄信申請開通","activationInstruction":{"requestMailbox":"gatekeeper@example.com"}}`))

	result, err := callTool(t, assistantSession, &mcp.CallToolParams{Name: "trading_list_strategy_scripts"})

	require.NoError(t, err)
	assert.Equal(t, "connector-authorization", forwarded.accessToken)
	assert.True(t, result.IsError)
	assert.Contains(t, textOf(t, result), "帳號尚未開通")
	assert.Contains(t, textOf(t, result), "gatekeeper@example.com")
	assert.NotContains(t, textOf(t, result), "重新連線")
}

func TestHandler_EveryAttemptLeavesATraceThatNamesNoSecret(t *testing.T) {
	var recorded bytes.Buffer
	previousLogger := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&recorded, nil)))
	t.Cleanup(func() { slog.SetDefault(previousLogger) })

	assistantSession, tradingService := authorizedAssistant(t)
	forwarded := answersOnce(tradingService, succeededWith(`{"email":"james@example.com"}`))

	_, _ = callTool(t, assistantSession, &mcp.CallToolParams{Name: "trading_health"})

	assert.Equal(t, "connector-authorization", forwarded.accessToken)

	trace := recorded.String()

	assert.Contains(t, trace, "trading_health")
	assert.Contains(t, trace, "outcome=succeeded")
	assert.NotContains(t, trace, "connector-authorization")
	assert.NotContains(t, trace, "james@example.com")
}

func TestHandler_AMissingParameterIsAnsweredWithoutAskingTheTradingService(t *testing.T) {
	// The trading service expects no call.
	assistantSession, _ := connectedAssistant(t, nil)

	result, err := callTool(t, assistantSession, &mcp.CallToolParams{
		Name:      "trading_get_k_candle",
		Arguments: map[string]any{"symbol": "BTCUSDT"},
	})

	require.NoError(t, err)
	assert.True(t, result.IsError)
	assert.Contains(t, textOf(t, result), "openTime")
}

func TestHandler_AToolThisConnectorDoesNotHaveIsNotOfferedAtAll(t *testing.T) {
	assistantSession, _ := authorizedAssistant(t)

	_, err := callTool(t, assistantSession, &mcp.CallToolParams{Name: "trading_place_an_order"})

	require.Error(t, err)
	assert.True(t, strings.Contains(strings.ToLower(err.Error()), "unknown") ||
		strings.Contains(err.Error(), "trading_place_an_order"))
}

func TestHandler_ArgumentsThatAreNoObjectAreAnsweredRatherThanCrashed(t *testing.T) {
	assistantSession, _ := authorizedAssistant(t)

	result, err := callTool(t, assistantSession, &mcp.CallToolParams{
		Name:      "trading_health",
		Arguments: 5,
	})

	require.NoError(t, err)
	assert.True(t, result.IsError)
	assert.Contains(t, textOf(t, result), "不是一組可以讀的資料")
}

func TestHandler_ATraceSaysWhichKindOfFailureItWas(t *testing.T) {
	var recorded bytes.Buffer
	previousLogger := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&recorded, nil)))
	t.Cleanup(func() { slog.SetDefault(previousLogger) })

	assistantSession, tradingService := connectedAssistant(t, nil)
	forwarded := answersOnce(tradingService, refusedWith(`{"message":"這根 K 線不存在"}`))

	_, _ = callTool(t, assistantSession, &mcp.CallToolParams{
		Name:      "trading_get_k_candle",
		Arguments: map[string]any{"symbol": "BTCUSDT", "openTime": "2026-08-28T09:00:00Z"},
	})

	assert.Empty(t, forwarded.accessToken)

	trace := recorded.String()

	assert.Contains(t, trace, "outcome=refusedByTradingService")
	assert.NotContains(t, trace, "這根 K 線不存在",
		"回覆內容不進紀錄——它可能裝著使用者的資料")
}

func TestHandler_AToolWithNoLiveSlotSaysSoAndSaysItWillNotFixItself(t *testing.T) {
	assistantSession, tradingService := connectedAssistant(t, nil)
	forwarded := answersOnce(tradingService, succeededWith(`{"symbol":"2330","status":"unavailable"}`))

	result, err := callTool(t, assistantSession, &mcp.CallToolParams{
		Name:      "trading_peek_live_k_candle",
		Arguments: map[string]any{"symbol": "2330"},
	})

	require.NoError(t, err)
	assert.Equal(t, TradingServiceRequestVo{
		Verb:                RequestVerbRead,
		Path:                "/k-candles/live",
		Query:               map[string]string{"symbol": "2330"},
		LiveUpdateWaitLimit: time.Second,
	}, forwarded.request)
	assert.Empty(t, forwarded.accessToken)
	assert.False(t, result.IsError, "分不到名額是查到的事，不是這次呼叫做錯了")
	assert.Contains(t, textOf(t, result), "unavailable")

	listed, _ := assistantSession.ListTools(context.Background(), nil)
	for _, tool := range listed.Tools {
		if tool.Name == "trading_peek_live_k_candle" {
			assert.Contains(t, tool.Description, "不會自己好",
				"助理要知道這一種等下去也不會好，得去改觀察清單")
			assert.Contains(t, tool.Description, "觀察清單")
		}
	}
}

func TestHandler_ARefusalReachesTheAssistantInTheTradingServicesOwnWordsAndIsMarkedAsOne(t *testing.T) {
	assistantSession, tradingService := connectedAssistant(t, nil)
	forwarded := answersOnce(tradingService, refusedWith(`{"message":"這根 K 線不存在"}`))

	result, err := callTool(t, assistantSession, &mcp.CallToolParams{
		Name: "trading_get_k_candle",
		Arguments: map[string]any{
			"symbol": "BTCUSDT", "openTime": "2026-08-28T09:00:00Z"},
	})

	require.NoError(t, err)
	assert.Empty(t, forwarded.accessToken)
	assert.True(t, result.IsError)
	assert.Contains(t, textOf(t, result), "這根 K 線不存在")
}
