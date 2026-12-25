package backtest

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool/apitooltest"
)

// newAssistant is offered the tools of this feature.
func newAssistant(t *testing.T) *apitooltest.Assistant {
	t.Helper()

	return apitooltest.NewAssistant(t, apitooltest.WaitLimits, func(server *mcp.Server, toolHandler *apitool.Handler) {
		Register(server, Deps{ToolHandler: toolHandler})
	})
}

const jamesAccessToken = "james-token"

type connector struct {
	apiTools       *apitool.APIToolUseCase
	tradingService *apitool.MockToolRequestProxy
}

func newConnector(t *testing.T, apiTools ...apitool.APIToolVo) *connector {
	t.Helper()

	toolRequestProxy := apitool.NewMockToolRequestProxy(t)

	apiToolUseCase := apitool.NewAPIToolUseCase(toolRequestProxy, apitool.WaitLimitsVo{Backtest: 120 * time.Second})
	for _, apiTool := range apiTools {
		apiToolUseCase.Declare(apiTool)
	}

	return &connector{apiTools: apiToolUseCase, tradingService: toolRequestProxy}
}

func (c *connector) call(toolName string, accessToken string) apitool.ToolResultDto {
	return c.apiTools.Call(context.Background(), apitool.ToolCallDto{
		ToolName: toolName, Arguments: map[string]json.RawMessage{}, AccessToken: accessToken})
}

func succeededWith(content string) apitool.TradingServiceResponseVo {
	return apitool.TradingServiceResponseVo{Outcome: apitool.TradingServiceSucceeded, Content: content}
}

func refusedWith(content string) apitool.TradingServiceResponseVo {
	return apitool.TradingServiceResponseVo{Outcome: apitool.TradingServiceRefused, Content: content}
}

// backtestStrategyScript is a backtest tool, which waits longer and condenses.
func backtestStrategyScript() apitool.APIToolVo {
	return apitool.APIToolVo{
		Name: "trading_backtest_strategy_script", Description: "重演",
		Verb: apitool.RequestVerbSubmit, Path: "/backtests",
		WaitTier: apitool.WaitTierBacktest,
		Condense: func(content string) string {
			return NewBacktestResultDomain(content).Condense()
		},
	}
}

func aLongBacktestResult() string {
	equityPoints := make([]string, 0, 1000)
	for pointIndex := range 1000 {
		equityPoints = append(equityPoints, fmt.Sprintf(`{"equity":"%d"}`, pointIndex))
	}

	return `{"summary":{"finalEquity":"1"},"equityCurve":[` + strings.Join(equityPoints, ",") + `]}`
}

func TestTools_ABacktestWaitsLongerAndReachesTheAssistantCondensed(t *testing.T) {
	connector := newConnector(t, backtestStrategyScript())
	connector.tradingService.EXPECT().
		Send(mock.Anything, mock.Anything, "james-token").
		RunAndReturn(func(_ context.Context, request apitool.TradingServiceRequestVo, _ string) (apitool.TradingServiceResponseVo, error) {
			assert.Equal(t, 120*time.Second, request.ResponseWaitLimit)

			return succeededWith(aLongBacktestResult()), nil
		}).Once()

	resultDto := connector.call("trading_backtest_strategy_script", jamesAccessToken)

	require.Equal(t, apitool.ToolOutcomeSucceeded, resultDto.Outcome)
	assert.Contains(t, resultDto.Content, `"equityCurvePointTotalCount":1000`)
	assert.Contains(t, resultDto.Content, `"summary":{"finalEquity":"1"}`)
}

func TestTools_ARefusedBacktestReachesTheAssistantInTheTradingServicesWords(t *testing.T) {
	connector := newConnector(t, backtestStrategyScript())
	connector.tradingService.EXPECT().
		Send(mock.Anything, mock.Anything, "james-token").
		Return(refusedWith(`{"message":"驗證起點必須落在期間之內","field":"validationStartTime"}`), nil).Once()

	resultDto := connector.call("trading_backtest_strategy_script", jamesAccessToken)

	assert.Equal(t, apitool.ToolOutcomeRefusedByTradingService, resultDto.Outcome)
	assert.Equal(t, `{"message":"驗證起點必須落在期間之內","field":"validationStartTime"}`, resultDto.Content)
}

// A slippage the trading service refuses reaches the assistant in its own words: the
// connector forwards the number untouched and never judges it on its own.
func TestTools_ARefusedSlippageReachesTheAssistantInTheTradingServicesWords(t *testing.T) {
	const refusal = `{"message":"backtest validation failed: 滑點不得為負——負的滑點等於每一筆都成交得比市價好","field":"slippage"}`

	for _, spotBacktest := range []apitool.APIToolVo{
		{
			Name: "trading_backtest_strategy_script", Description: "重演",
			Verb: apitool.RequestVerbSubmit, Path: "/backtests",
			Parameters: []apitool.ToolParameterVo{
				apitool.NewOptionalBodyParameterVo("slippagePercentage", apitool.ToolParameterKindString, "滑點"),
			},
		},
		{
			Name: "trading_backtest_trading_strategy", Description: "重演",
			Verb: apitool.RequestVerbSubmit, Path: "/trading-strategies/{id}/backtests",
			Parameters: []apitool.ToolParameterVo{
				apitool.NewPathParameterVo("id", "哪一份"),
				apitool.NewOptionalBodyParameterVo("slippagePercentage", apitool.ToolParameterKindString, "滑點"),
			},
		},
	} {
		t.Run(spotBacktest.Name, func(t *testing.T) {
			connector := newConnector(t, spotBacktest)
			connector.tradingService.EXPECT().
				Send(mock.Anything, mock.Anything, "james-token").
				RunAndReturn(func(_ context.Context, request apitool.TradingServiceRequestVo, _ string) (apitool.TradingServiceResponseVo, error) {
					assert.Contains(t, string(request.Body), `"slippagePercentage":"-1"`)

					return refusedWith(refusal), nil
				}).Once()

			resultDto := connector.apiTools.Call(context.Background(), apitool.ToolCallDto{
				ToolName: spotBacktest.Name,
				Arguments: map[string]json.RawMessage{
					"id":                 json.RawMessage(`11`),
					"slippagePercentage": json.RawMessage(`"-1"`),
				},
				AccessToken: jamesAccessToken,
			})

			assert.Equal(t, apitool.ToolOutcomeRefusedByTradingService, resultDto.Outcome)
			assert.Equal(t, refusal, resultDto.Content)
		})
	}
}

func TestTools_ABacktestToolWaitsLongerAndCondensesOnlyWhatSucceeded(t *testing.T) {
	longContent := aBacktestResultWith(500, 0, "")
	backtest := apitool.APIToolVo{
		Name: "trading_backtest_strategy_script", Description: "重演",
		Verb: apitool.RequestVerbSubmit, Path: "/backtests",
		WaitTier: apitool.WaitTierBacktest,
		Condense: func(content string) string {
			return NewBacktestResultDomain(content).Condense()
		},
	}.ToDomain(apitool.WaitLimitsVo{Backtest: 120 * time.Second})

	request, err := backtest.BuildRequest(apitool.NewToolArgumentsDomain(nil))
	require.NoError(t, err)
	assert.Equal(t, 120*time.Second, request.ResponseWaitLimit)

	succeeded := backtest.Relay(apitool.TradingServiceResponseVo{Outcome: apitool.TradingServiceSucceeded, Content: longContent})
	assert.NotEqual(t, longContent, succeeded.Content)
	assert.Contains(t, succeeded.Content, `"equityCurvePointTotalCount":500`)

	refused := backtest.Relay(apitool.TradingServiceResponseVo{Outcome: apitool.TradingServiceRefused, Content: longContent})
	assert.Equal(t, longContent, refused.Content)
}

func TestTools_AnOrdinaryToolNeitherWaitsLongerNorCondenses(t *testing.T) {
	longContent := aBacktestResultWith(500, 0, "")
	ordinary := apitool.APIToolVo{
		Name: "trading_list_k_candles", Description: "查 K 線",
		Verb: apitool.RequestVerbRead, Path: "/k-candles",
	}.ToDomain(apitool.WaitLimitsVo{})

	request, err := ordinary.BuildRequest(apitool.NewToolArgumentsDomain(nil))
	require.NoError(t, err)
	assert.Zero(t, request.ResponseWaitLimit)

	relayed := ordinary.Relay(apitool.TradingServiceResponseVo{Outcome: apitool.TradingServiceSucceeded, Content: longContent})
	assert.Equal(t, longContent, relayed.Content)
}
