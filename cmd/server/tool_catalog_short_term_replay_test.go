package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/domains"
	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/vo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// replayAbilityNames are the four abilities that replay, spot and contract, a script
// and a trading strategy.
var replayAbilityNames = []string{
	"trading_backtest_strategy_script",
	"trading_backtest_trading_strategy",
	"trading_backtest_contract_strategy_script",
	"trading_backtest_contract_trading_strategy",
}

func replayArgumentsWith(extra map[string]json.RawMessage) domains.ToolArgumentsDomain {
	arguments := map[string]json.RawMessage{
		"id":             json.RawMessage(`11`),
		"script":         json.RawMessage(`"package main"`),
		"symbol":         json.RawMessage(`"BTCUSDT"`),
		"startTime":      json.RawMessage(`"2026-01-01T00:00:00Z"`),
		"endTime":        json.RawMessage(`"2026-02-01T00:00:00Z"`),
		"initialCapital": json.RawMessage(`"10000"`),
	}
	for name, value := range extra {
		arguments[name] = value
	}

	return domains.NewToolArgumentsDomain(arguments)
}

func TestEveryReplayForwardsTheFillTimingAndTheValidationStart(t *testing.T) {
	for _, abilityName := range replayAbilityNames {
		t.Run(abilityName, func(t *testing.T) {
			request, buildError := apiToolNamed(t, abilityName).BuildRequest(replayArgumentsWith(map[string]json.RawMessage{
				"fillTiming":          json.RawMessage(`"nextOpen"`),
				"validationStartTime": json.RawMessage(`"2026-01-21T00:00:00Z"`),
			}))

			require.NoError(t, buildError)
			assert.Contains(t, string(request.Body), `"fillTiming":"nextOpen"`)
			assert.Contains(t, string(request.Body), `"validationStartTime":"2026-01-21T00:00:00Z"`)
		})
	}
}

func TestAReplayWithNeitherSendsWhatItSentBefore(t *testing.T) {
	for _, abilityName := range replayAbilityNames {
		request, buildError := apiToolNamed(t, abilityName).BuildRequest(replayArgumentsWith(nil))

		require.NoError(t, buildError)
		assert.NotContains(t, string(request.Body), "fillTiming", abilityName)
		assert.NotContains(t, string(request.Body), "validationStartTime", abilityName)
	}
}

func TestEachAbilityWaitsAsLongAsItsTierSaysAndNoLonger(t *testing.T) {
	longWaiting := map[string]bool{
		"trading_calculate_indicator":          true,
		"trading_calculate_contract_indicator": true,
		"trading_run_strategy_bot_now":         true,
		"trading_add_to_contract_watchlist":    true,
		"trading_add_to_watchlist":             true,
		"trading_backfill_k_candles":           true,
		"trading_backfill_contract_k_candles":  true,
	}
	replayWaiting := map[string]bool{
		"trading_compare_contract_trades_with_backtest": true,
		"trading_compare_spot_trades_with_backtest":     true,
		"trading_get_backtest_run":                      true,
		"trading_get_symbol_screening_run":              true,
	}

	foundLong := 0
	foundReplay := 0
	for _, apiTool := range apiToolCatalog(10*time.Second, 210*time.Second, 300*time.Second) {
		request, buildError := apiTool.BuildRequest(replayArgumentsWith(map[string]json.RawMessage{
			"market": json.RawMessage(`"crypto"`),
		}))
		if buildError != nil {
			continue
		}

		switch {
		case longWaiting[apiTool.Name()]:
			foundLong++
			assert.Equal(t, 210*time.Second, request.ResponseWaitLimit, apiTool.Name())
		case replayWaiting[apiTool.Name()]:
			foundReplay++
			assert.Equal(t, 300*time.Second, request.ResponseWaitLimit, apiTool.Name())
		default:
			assert.Zero(t, request.ResponseWaitLimit,
				"只有長耗時同步能力、當場重演與看一筆輪次該等比較久：%s", apiTool.Name())
		}
	}

	assert.Equal(t, len(longWaiting), foundLong, "七件長耗時能力都要在清單上且套用較長等待")
	assert.Equal(t, len(replayWaiting), foundReplay, "四件重演等待能力都要在清單上")
}

func TestOnlyLookingAtABacktestRunCondensesWhatItHandsOn(t *testing.T) {
	equityPoints := make([]string, 0, 300)
	for pointIndex := range 300 {
		equityPoints = append(equityPoints, fmt.Sprintf(`{"equity":"%d"}`, pointIndex))
	}
	longResult := `{"summary":{},"equityCurve":[` + strings.Join(equityPoints, ",") + `]}`
	succeeded := vo.TradingServiceResponseVo{Outcome: vo.TradingServiceSucceeded, Content: longResult}

	for _, apiTool := range apiToolCatalog(10*time.Second, 210*time.Second, 300*time.Second) {
		relayed := apiTool.Relayed(succeeded).Content
		if apiTool.Name() == "trading_get_backtest_run" {
			assert.Contains(t, relayed, `"equityCurvePointTotalCount":300`)
			continue
		}
		assert.Equal(t, longResult, relayed, "只有看一筆回測輪次會精簡：%s", apiTool.Name())
	}
}

func TestEveryReplayTeachesShortTermReplaying(t *testing.T) {
	canonical := apiToolNamed(t, "trading_backtest_strategy_script").ToDefinitionDto().Description
	for _, taught := range []string{
		"fillTiming 用 nextOpen",
		"只拿 inSample 調參數，只拿 validation 判斷這支策略好不好",
		"profitFactor", "expectancy", "averageHoldingSeconds", "maximumConsecutiveLossCount", "costToGrossProfitRatio",
		"一筆都沒虧時是 null", "價差本身沒賺時是 null",
		"不要數交易明細",
	} {
		assert.Contains(t, canonical, taught)
	}

	for _, abilityName := range replayAbilityNames {
		if abilityName == "trading_backtest_strategy_script" {
			continue
		}
		description := apiToolNamed(t, abilityName).ToDefinitionDto().Description
		assert.Contains(t, description, "fillTiming=nextOpen", abilityName)
		assert.Contains(t, description, "validationStartTime", abilityName)
		assert.Contains(t, description, "trading_backtest_strategy_script", abilityName)
	}
}

func TestTheSpotScriptReplayNoLongerSaysItHasNoEquityCurve(t *testing.T) {
	description := apiToolNamed(t, "trading_backtest_strategy_script").ToDefinitionDto().Description

	assert.NotContains(t, description, "沒有資金曲線")
}
