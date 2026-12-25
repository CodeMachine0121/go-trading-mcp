package application_test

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

	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/domains"
	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/dto"
	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/vo"
)

// replayStrategyScript is a replay ability, which waits longer and condenses.
func replayStrategyScript() domains.ApiToolDomain {
	return domains.NewApiToolDomain(
		"trading_backtest_strategy_script", "重演", vo.RequestVerbSubmit, "/backtests",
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
		DoAndReturn(func(_ context.Context, request vo.TradingServiceRequestVo, _ string) (vo.TradingServiceResponseVo, error) {
			assert.Equal(t, 120*time.Second, request.ResponseWaitLimit)

			return succeededWith(aLongReplayResult()), nil
		})

	resultDto := connector.call("trading_backtest_strategy_script", jamesAccessToken)

	require.Equal(t, dto.ToolOutcomeSucceeded, resultDto.Outcome)
	assert.Contains(t, resultDto.Content, `"equityCurvePointTotalCount":1000`)
	assert.Contains(t, resultDto.Content, `"summary":{"finalEquity":"1"}`)
}

func TestARefusedReplayReachesTheAssistantInTheTradingServicesWords(t *testing.T) {
	connector := newConnector(t, replayStrategyScript())
	connector.tradingService.EXPECT().
		Send(gomock.Any(), gomock.Any(), "james-token").
		Return(refusedWith(`{"message":"驗證起點必須落在期間之內","field":"validationStartTime"}`), nil)

	resultDto := connector.call("trading_backtest_strategy_script", jamesAccessToken)

	assert.Equal(t, dto.ToolOutcomeRefusedByTradingService, resultDto.Outcome)
	assert.Equal(t, `{"message":"驗證起點必須落在期間之內","field":"validationStartTime"}`, resultDto.Content)
}

// A slippage the trading service refuses reaches the assistant in its own words: the
// connector forwards the number untouched and never judges it on its own.
func TestARefusedSlippageReachesTheAssistantInTheTradingServicesWords(t *testing.T) {
	const refusal = `{"message":"backtest validation failed: 滑點不得為負——負的滑點等於每一筆都成交得比市價好","field":"slippage"}`

	for _, spotReplay := range []domains.ApiToolDomain{
		domains.NewApiToolDomain("trading_backtest_strategy_script", "重演", vo.RequestVerbSubmit, "/backtests",
			vo.NewToolParameterVo("slippagePercentage", vo.ToolParameterKindString, "滑點", false, vo.ToolParameterInBody)),
		domains.NewApiToolDomain("trading_backtest_trading_strategy", "重演", vo.RequestVerbSubmit, "/trading-strategies/{id}/backtests",
			vo.NewToolParameterVo("id", vo.ToolParameterKindInteger, "哪一份", true, vo.ToolParameterInPath),
			vo.NewToolParameterVo("slippagePercentage", vo.ToolParameterKindString, "滑點", false, vo.ToolParameterInBody)),
	} {
		t.Run(spotReplay.Name(), func(t *testing.T) {
			connector := newConnector(t, spotReplay)
			connector.tradingService.EXPECT().
				Send(gomock.Any(), gomock.Any(), "james-token").
				DoAndReturn(func(_ context.Context, request vo.TradingServiceRequestVo, _ string) (vo.TradingServiceResponseVo, error) {
					assert.Contains(t, string(request.Body), `"slippagePercentage":"-1"`)

					return refusedWith(refusal), nil
				})

			resultDto := connector.apiTools.CallApiTool(context.Background(), dto.ToolCallDto{
				ToolName: spotReplay.Name(),
				Arguments: map[string]json.RawMessage{
					"id":                 json.RawMessage(`11`),
					"slippagePercentage": json.RawMessage(`"-1"`),
				},
				AccessToken: jamesAccessToken,
			})

			assert.Equal(t, dto.ToolOutcomeRefusedByTradingService, resultDto.Outcome)
			assert.Equal(t, refusal, resultDto.Content)
		})
	}
}
