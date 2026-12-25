package apitool

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/CodeMachine0121/go-trading-mcp/internal/domainerror"
)

const jamesAccessToken = "james-token"

type connector struct {
	apiTools       *ApiToolUseCase
	handler        *Handler
	server         *mcp.Server
	tradingService *MockToolRequestProxy
}

func newConnector(t *testing.T, apiTools ...ApiToolVo) *connector {
	t.Helper()

	toolRequestProxy := NewMockToolRequestProxy(gomock.NewController(t))

	apiToolUseCase := NewApiToolUseCase(toolRequestProxy, WaitLimitsVo{})
	connector := &connector{
		apiTools:       apiToolUseCase,
		handler:        NewHandler(apiToolUseCase),
		server:         mcp.NewServer(&mcp.Implementation{Name: "go-trading-mcp", Version: "test"}, nil),
		tradingService: toolRequestProxy,
	}
	connector.handler.Register(connector.server, apiTools...)

	return connector
}

// offered is what an assistant that connects is told about.
func (connector *connector) offered(t *testing.T) []*mcp.Tool {
	t.Helper()

	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	_, err := connector.server.Connect(context.Background(), serverTransport, nil)
	require.NoError(t, err)
	session, err := mcp.NewClient(&mcp.Implementation{Name: "assistant", Version: "test"}, nil).
		Connect(context.Background(), clientTransport, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = session.Close() })
	listed, err := session.ListTools(context.Background(), nil)
	require.NoError(t, err)

	return listed.Tools
}

func listStrategyScripts() ApiToolVo {
	return ApiToolVo{
		Name: "trading_list_strategy_scripts", Description: "列出策略腳本",
		Verb: RequestVerbRead, Path: "/strategy-scripts",
	}
}

func checkHealth() ApiToolVo {
	return ApiToolVo{
		Name: "trading_health", Description: "確認活著",
		Verb: RequestVerbRead, Path: "/health",
	}
}

func noArguments() map[string]json.RawMessage {
	return map[string]json.RawMessage{}
}

func succeededWith(content string) TradingServiceResponseVo {
	return TradingServiceResponseVo{Outcome: TradingServiceSucceeded, Content: content}
}

func refusedWith(content string) TradingServiceResponseVo {
	return TradingServiceResponseVo{Outcome: TradingServiceRefused, Content: content}
}

func notRecognized() TradingServiceResponseVo {
	return TradingServiceResponseVo{
		Outcome: TradingServiceIdentityNotRecognized, Content: "請重新登入"}
}

func (connector *connector) call(toolName string, accessToken string) ToolResultDto {
	return connector.apiTools.CallApiTool(context.Background(), ToolCallDto{
		ToolName: toolName, Arguments: noArguments(), AccessToken: accessToken})
}

func TestEveryAbilityTravelsUnderTheConnectorAuthorizationTheCallerBrought(t *testing.T) {
	testCases := []struct {
		name     string
		apiTool  ApiToolVo
		toolName string
	}{
		{"個人資源的事", listStrategyScripts(), "trading_list_strategy_scripts"},
		{"看公開資料的事", checkHealth(), "trading_health"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			connector := newConnector(t, testCase.apiTool)
			connector.tradingService.EXPECT().
				Send(gomock.Any(), gomock.Any(), jamesAccessToken).
				Return(succeededWith(`[{"id":1}]`), nil)

			resultDto := connector.call(testCase.toolName, jamesAccessToken)

			assert.Equal(t, ToolOutcomeSucceeded, resultDto.Outcome)
			assert.Equal(t, `[{"id":1}]`, resultDto.Content)
		})
	}
}

func TestAConnectorAuthorizationTheTradingServiceDoesNotRecognizeAsksToReconnectWithoutRetrying(t *testing.T) {
	connector := newConnector(t, listStrategyScripts())
	connector.tradingService.EXPECT().
		Send(gomock.Any(), gomock.Any(), jamesAccessToken).
		Return(notRecognized(), nil).
		Times(1)

	resultDto := connector.call("trading_list_strategy_scripts", jamesAccessToken)

	assert.Equal(t, ToolOutcomeReconnectRequired, resultDto.Outcome)
	assert.Contains(t, resultDto.Content, "/mcp")
	assert.Contains(t, resultDto.Content, "重新連線")
}

func TestARefusalComesBackInTheTradingServicesOwnWords(t *testing.T) {
	connector := newConnector(t, listStrategyScripts())
	connector.tradingService.EXPECT().
		Send(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(refusedWith("帳號尚未開通，請寄信至 admin@example.com"), nil)

	resultDto := connector.call("trading_list_strategy_scripts", jamesAccessToken)

	assert.Equal(t, ToolOutcomeRefusedByTradingService, resultDto.Outcome)
	assert.Equal(t, "帳號尚未開通，請寄信至 admin@example.com", resultDto.Content)
}

func TestNotReachingTheTradingServiceIsNotToldAsTheCallersMistake(t *testing.T) {
	connector := newConnector(t, checkHealth())
	connector.tradingService.EXPECT().
		Send(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(TradingServiceResponseVo{}, errors.New("dial tcp: connection refused"))

	resultDto := connector.call("trading_health", jamesAccessToken)

	assert.Equal(t, ToolOutcomeTradingServiceUnreachable, resultDto.Outcome)
	assert.Contains(t, resultDto.Content, domainerror.ErrTradingServiceUnreachable.Error())
	assert.NotContains(t, resultDto.Content, "重新連線")
}

func TestAHalfFilledFormNamesTheMissingBoxAndIsNotSent(t *testing.T) {
	connector := newConnector(t, ApiToolVo{
		Name: "trading_sync_k_candle_history", Description: "同步歷史",
		Verb: RequestVerbSubmit, Path: "/k-candles/history",
		Parameters: []ToolParameterVo{
			NewRequiredBodyParameterVo("symbol", ToolParameterKindString, "標的"),
			NewRequiredBodyParameterVo("lookbackDays", ToolParameterKindInteger, "天數"),
		},
	})

	resultDto := connector.apiTools.CallApiTool(context.Background(), ToolCallDto{
		ToolName:    "trading_sync_k_candle_history",
		Arguments:   map[string]json.RawMessage{"symbol": json.RawMessage(`"BTCUSDT"`)},
		AccessToken: jamesAccessToken,
	})

	assert.Equal(t, ToolOutcomeInvalidArguments, resultDto.Outcome)
	assert.Contains(t, resultDto.Content, "lookbackDays")
}

// The proxy expects no call: what was never declared has no address to send anything to.
func TestAnAbilityNeverDeclaredIsRefusedAndNothingIsSent(t *testing.T) {
	connector := newConnector(t, checkHealth())

	resultDto := connector.call("trading_no_such_ability", jamesAccessToken)

	assert.Equal(t, ToolOutcomeInvalidArguments, resultDto.Outcome)
	assert.Equal(t, "外掛沒有這個能力", resultDto.Content)
}

func TestListingAbilitiesDescribesEveryOneOfThem(t *testing.T) {
	connector := newConnector(t, listStrategyScripts(), checkHealth())

	definitionDtos := connector.offered(t)

	require.Len(t, definitionDtos, 2)

	describedNames := map[string]bool{}
	for _, definitionDto := range definitionDtos {
		assert.NotEmpty(t, definitionDto.Description, definitionDto.Name)
		describedNames[definitionDto.Name] = true
	}

	assert.Equal(t,
		map[string]bool{"trading_list_strategy_scripts": true, "trading_health": true},
		describedNames)
}

func TestAnAbilityDeclaredTwiceStopsTheConnectorFromStarting(t *testing.T) {
	assert.PanicsWithValue(t, `api tool "trading_health" is declared twice`, func() {
		newConnector(t, checkHealth(), listStrategyScripts(), checkHealth())
	})
}

func TestAnAbilityAnotherFeatureDeclaredStopsTheConnectorFromStarting(t *testing.T) {
	connector := newConnector(t, checkHealth())

	assert.PanicsWithValue(t, `api tool "trading_health" is declared twice`, func() {
		connector.handler.Register(connector.server, listStrategyScripts(), checkHealth())
	})
}

func TestAbilitiesOfDifferentNamesAreAllOffered(t *testing.T) {
	assert.NotPanics(t, func() {
		assert.Len(t, newConnector(t, checkHealth(), listStrategyScripts()).offered(t), 2)
	})
}
