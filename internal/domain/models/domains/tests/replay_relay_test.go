package domains_test

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/domains"
)

const jamesAccessToken = "james-token"

type connector struct {
	apiTools       *apitool.ApiToolUseCase
	tradingService *apitool.MockToolRequestProxy
}

func newConnector(t *testing.T, apiTools ...apitool.ApiToolDomain) *connector {
	t.Helper()

	toolRequestProxy := apitool.NewMockToolRequestProxy(gomock.NewController(t))

	apiToolUseCase := apitool.NewApiToolUseCase(toolRequestProxy, apitool.WaitLimitsVo{})
	for _, apiTool := range apiTools {
		apiToolUseCase.Declare(apiTool)
	}

	return &connector{apiTools: apiToolUseCase, tradingService: toolRequestProxy}
}

func (connector *connector) call(toolName string, accessToken string) apitool.ToolResultDto {
	return connector.apiTools.CallApiTool(context.Background(), apitool.ToolCallDto{
		ToolName: toolName, Arguments: map[string]json.RawMessage{}, AccessToken: accessToken})
}

func succeededWith(content string) apitool.TradingServiceResponseVo {
	return apitool.TradingServiceResponseVo{Outcome: apitool.TradingServiceSucceeded, Content: content}
}

func refusedWith(content string) apitool.TradingServiceResponseVo {
	return apitool.TradingServiceResponseVo{Outcome: apitool.TradingServiceRefused, Content: content}
}

// replayStrategyScript is a replay ability, which waits longer and condenses.
func replayStrategyScript() apitool.ApiToolDomain {
	return apitool.NewApiToolDomain(
		"trading_backtest_strategy_script", "重演", apitool.RequestVerbSubmit, "/backtests",
	).Waiting(120 * time.Second).CondensedBy(func(content string) string {
		return domains.NewReplayResultDomain(content).ToCondensedContent()
	})
}

func aLongReplayResult() string {
	equityPoints := make([]string, 0, 1000)
	for pointIndex := range 1000 {
		equityPoints = append(equityPoints, fmt.Sprintf(`{"equity":"%d"}`, pointIndex))
	}

	return `{"summary":{"finalEquity":"1"},"equityCurve":[` + strings.Join(equityPoints, ",") + `]}`
}

func TestAReplayWaitsLongerAndReachesTheAssistantCondensed(t *testing.T) {
	connector := newConnector(t, replayStrategyScript())
	connector.tradingService.EXPECT().
		Send(gomock.Any(), gomock.Any(), "james-token").
		DoAndReturn(func(_ context.Context, request apitool.TradingServiceRequestVo, _ string) (apitool.TradingServiceResponseVo, error) {
			assert.Equal(t, 120*time.Second, request.ResponseWaitLimit)

			return succeededWith(aLongReplayResult()), nil
		})

	resultDto := connector.call("trading_backtest_strategy_script", jamesAccessToken)

	require.Equal(t, apitool.ToolOutcomeSucceeded, resultDto.Outcome)
	assert.Contains(t, resultDto.Content, `"equityCurvePointTotalCount":1000`)
	assert.Contains(t, resultDto.Content, `"summary":{"finalEquity":"1"}`)
}

func TestARefusedReplayReachesTheAssistantInTheTradingServicesWords(t *testing.T) {
	connector := newConnector(t, replayStrategyScript())
	connector.tradingService.EXPECT().
		Send(gomock.Any(), gomock.Any(), "james-token").
		Return(refusedWith(`{"message":"驗證起點必須落在期間之內","field":"validationStartTime"}`), nil)

	resultDto := connector.call("trading_backtest_strategy_script", jamesAccessToken)

	assert.Equal(t, apitool.ToolOutcomeRefusedByTradingService, resultDto.Outcome)
	assert.Equal(t, `{"message":"驗證起點必須落在期間之內","field":"validationStartTime"}`, resultDto.Content)
}

// A slippage the trading service refuses reaches the assistant in its own words: the
// connector forwards the number untouched and never judges it on its own.
func TestARefusedSlippageReachesTheAssistantInTheTradingServicesWords(t *testing.T) {
	const refusal = `{"message":"backtest validation failed: 滑點不得為負——負的滑點等於每一筆都成交得比市價好","field":"slippage"}`

	for _, spotReplay := range []apitool.ApiToolDomain{
		apitool.NewApiToolDomain("trading_backtest_strategy_script", "重演", apitool.RequestVerbSubmit, "/backtests",
			apitool.NewToolParameterVo("slippagePercentage", apitool.ToolParameterKindString, "滑點", false, apitool.ToolParameterInBody)),
		apitool.NewApiToolDomain("trading_backtest_trading_strategy", "重演", apitool.RequestVerbSubmit, "/trading-strategies/{id}/backtests",
			apitool.NewToolParameterVo("id", apitool.ToolParameterKindInteger, "哪一份", true, apitool.ToolParameterInPath),
			apitool.NewToolParameterVo("slippagePercentage", apitool.ToolParameterKindString, "滑點", false, apitool.ToolParameterInBody)),
	} {
		t.Run(spotReplay.Name(), func(t *testing.T) {
			connector := newConnector(t, spotReplay)
			connector.tradingService.EXPECT().
				Send(gomock.Any(), gomock.Any(), "james-token").
				DoAndReturn(func(_ context.Context, request apitool.TradingServiceRequestVo, _ string) (apitool.TradingServiceResponseVo, error) {
					assert.Contains(t, string(request.Body), `"slippagePercentage":"-1"`)

					return refusedWith(refusal), nil
				})

			resultDto := connector.apiTools.CallApiTool(context.Background(), apitool.ToolCallDto{
				ToolName: spotReplay.Name(),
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

func TestAReplayAbilityWaitsLongerAndCondensesOnlyWhatSucceeded(t *testing.T) {
	longContent := aReplayResultWith(500, 0, "")
	replay := apitool.NewApiToolDomain(
		"trading_backtest_strategy_script", "重演", apitool.RequestVerbSubmit, "/backtests",
	).Waiting(120 * time.Second).CondensedBy(func(content string) string {
		return domains.NewReplayResultDomain(content).ToCondensedContent()
	})

	request, buildError := replay.BuildRequest(apitool.NewToolArgumentsDomain(nil))
	require.NoError(t, buildError)
	assert.Equal(t, 120*time.Second, request.ResponseWaitLimit)

	succeeded := replay.Relayed(apitool.TradingServiceResponseVo{Outcome: apitool.TradingServiceSucceeded, Content: longContent})
	assert.NotEqual(t, longContent, succeeded.Content)
	assert.Contains(t, succeeded.Content, `"equityCurvePointTotalCount":500`)

	refused := replay.Relayed(apitool.TradingServiceResponseVo{Outcome: apitool.TradingServiceRefused, Content: longContent})
	assert.Equal(t, longContent, refused.Content)
}

func TestAnOrdinaryAbilityNeitherWaitsLongerNorCondenses(t *testing.T) {
	longContent := aReplayResultWith(500, 0, "")
	ordinary := apitool.NewApiToolDomain("trading_list_k_candles", "查 K 線", apitool.RequestVerbRead, "/k-candles")

	request, buildError := ordinary.BuildRequest(apitool.NewToolArgumentsDomain(nil))
	require.NoError(t, buildError)
	assert.Zero(t, request.ResponseWaitLimit)

	relayed := ordinary.Relayed(apitool.TradingServiceResponseVo{Outcome: apitool.TradingServiceSucceeded, Content: longContent})
	assert.Equal(t, longContent, relayed.Content)
}

func TestEveryCondensationKindCondensesOnlyWhenSucceeded(t *testing.T) {
	testCases := []struct {
		name               string
		tool               apitool.ApiToolDomain
		largePayload       string
		expectedMarkerJson string
	}{
		{
			name: "replay result",
			tool: apitool.NewApiToolDomain("replay", "重演", apitool.RequestVerbRead, "/r").CondensedBy(func(content string) string {
				return domains.NewReplayResultDomain(content).ToCondensedContent()
			}),
			largePayload:       aReplayResultWith(300, 0, ""),
			expectedMarkerJson: `"equityCurvePointTotalCount":300`,
		},
		{
			name: "strategy script list",
			tool: apitool.NewApiToolDomain("scripts", "清單", apitool.RequestVerbRead, "/s").CondensedBy(func(content string) string {
				return domains.NewStrategyScriptListResponseDomain(content).ToCondensedContent()
			}),
			largePayload:       `{"mine":[{"id":1,"script":"package main"}],"adopted":[]}`,
			expectedMarkerJson: `"scriptOmitted":true`,
		},
		{
			name: "strategy bot runs",
			tool: apitool.NewApiToolDomain("runs", "紀錄", apitool.RequestVerbRead, "/b").CondensedBy(func(content string) string {
				return domains.NewStrategyBotRunsResponseDomain(content).ToCondensedContent()
			}),
			largePayload:       aBotRunsArrayWith(55),
			expectedMarkerJson: `"totalCount":55`,
		},
		{
			name: "k candle series",
			tool: apitool.NewApiToolDomain("series", "序列", apitool.RequestVerbRead, "/k").CondensedBy(func(content string) string {
				return domains.NewKCandleSeriesResponseDomain(content).ToCondensedContent()
			}),
			largePayload:       aKCandleSeriesWith(250),
			expectedMarkerJson: `"kCandleTotalCount":250`,
		},
		{
			name: "chart drawing board",
			tool: apitool.NewApiToolDomain("board", "繪圖板", apitool.RequestVerbRead, "/d").CondensedBy(func(content string) string {
				return domains.NewChartDrawingBoardResponseDomain(content).ToCondensedContent()
			}),
			largePayload:       `{"market":"spot","symbol":"BTCUSDT","revision":1,"drawings":[` + aBrushDrawingWith(1, 30) + `]}`,
			expectedMarkerJson: `"anchorTotalCount":30`,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			succeeded := testCase.tool.Relayed(apitool.TradingServiceResponseVo{
				Outcome: apitool.TradingServiceSucceeded, Content: testCase.largePayload})
			assert.Contains(t, succeeded.Content, testCase.expectedMarkerJson)

			refused := testCase.tool.Relayed(apitool.TradingServiceResponseVo{
				Outcome: apitool.TradingServiceRefused, Content: testCase.largePayload})
			assert.Equal(t, testCase.largePayload, refused.Content)

			unrecognized := testCase.tool.Relayed(apitool.TradingServiceResponseVo{
				Outcome: apitool.TradingServiceIdentityNotRecognized, Content: testCase.largePayload})
			assert.Equal(t, testCase.largePayload, unrecognized.Content)
		})
	}
}
