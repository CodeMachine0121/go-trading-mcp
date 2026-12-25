package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

// backtestAbilityNames are the four tools that backtest, spot and contract, a script
// and a trading strategy.
var backtestAbilityNames = []string{
	"trading_backtest_strategy_script",
	"trading_backtest_trading_strategy",
	"trading_backtest_contract_strategy_script",
	"trading_backtest_contract_trading_strategy",
}

func backtestArgumentsWith(extra map[string]json.RawMessage) map[string]json.RawMessage {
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

	return arguments
}

func TestEveryBacktestForwardsTheFillTimingAndTheValidationStart(t *testing.T) {
	assistant := newAssistant(t)
	for _, abilityName := range backtestAbilityNames {
		t.Run(abilityName, func(t *testing.T) {
			request, err := assistant.RequestOf(t, abilityName, backtestArgumentsWith(map[string]json.RawMessage{
				"fillTiming":          json.RawMessage(`"nextOpen"`),
				"validationStartTime": json.RawMessage(`"2026-01-21T00:00:00Z"`),
			}))

			require.NoError(t, err)
			assert.Contains(t, string(request.Body), `"fillTiming":"nextOpen"`)
			assert.Contains(t, string(request.Body), `"validationStartTime":"2026-01-21T00:00:00Z"`)
		})
	}
}

func TestABacktestWithNeitherSendsWhatItSentBefore(t *testing.T) {
	assistant := newAssistant(t)
	for _, abilityName := range backtestAbilityNames {
		request, err := assistant.RequestOf(t, abilityName, backtestArgumentsWith(nil))

		require.NoError(t, err)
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
	backtestWaiting := map[string]bool{
		"trading_compare_contract_trades_with_backtest": true,
		"trading_compare_spot_trades_with_backtest":     true,
		"trading_get_backtest_run":                      true,
		"trading_get_symbol_screening_run":              true,
	}

	foundLong := 0
	foundBacktest := 0
	for _, apiTool := range newAssistant(t).Tools() {
		request, err := apiTool.RequestFrom(t, backtestArgumentsWith(map[string]json.RawMessage{
			"market": json.RawMessage(`"crypto"`),
		}))
		if err != nil {
			continue
		}

		switch {
		case longWaiting[apiTool.Name]:
			foundLong++
			assert.Equal(t, 210*time.Second, request.ResponseWaitLimit, apiTool.Name)
		case backtestWaiting[apiTool.Name]:
			foundBacktest++
			assert.Equal(t, 300*time.Second, request.ResponseWaitLimit, apiTool.Name)
		default:
			assert.Zero(t, request.ResponseWaitLimit,
				"只有長耗時同步能力、當場重演與看一筆輪次該等比較久：%s", apiTool.Name)
		}
	}

	assert.Equal(t, len(longWaiting), foundLong, "七件長耗時能力都要在清單上且套用較長等待")
	assert.Equal(t, len(backtestWaiting), foundBacktest, "四件重演等待能力都要在清單上")
}

func TestOnlyLookingAtABacktestRunCondensesWhatItHandsOn(t *testing.T) {
	equityPoints := make([]string, 0, 300)
	for pointIndex := range 300 {
		equityPoints = append(equityPoints, fmt.Sprintf(`{"equity":"%d"}`, pointIndex))
	}
	longResult := `{"summary":{},"equityCurve":[` + strings.Join(equityPoints, ",") + `]}`
	succeeded := apitool.TradingServiceResponseVo{Outcome: apitool.TradingServiceSucceeded, Content: longResult}

	for _, apiTool := range newAssistant(t).Tools() {
		relayed := apiTool.ReplyTo(t, succeeded).Content
		if apiTool.Name == "trading_get_backtest_run" {
			assert.Contains(t, relayed, `"equityCurvePointTotalCount":300`)
			continue
		}
		assert.Equal(t, longResult, relayed, "只有看一筆回測輪次會精簡：%s", apiTool.Name)
	}
}

func TestEveryBacktestTeachesShortTermBacktesting(t *testing.T) {
	assistant := newAssistant(t)
	assert.Contains(t, assistant.Tool(t, "trading_backtest_strategy_script").Description,
		"研發策略時給 validationStartTime：只拿調參段調參數，只拿驗證段判斷好壞")
	for _, abilityName := range backtestAbilityNames {
		assert.Contains(t, assistant.ParameterDescription(t, abilityName, "fillTiming"), "研發短線策略請用 nextOpen", abilityName)
		assert.Contains(t, assistant.ParameterDescription(t, abilityName, "validationStartTime"), "兩段各自空手重演", abilityName)
	}

	for _, reply := range []string{aSpotReportReply, aContractReportReply} {
		hint := assistant.ReadingHintOf(t, "trading_get_backtest_run", reply)
		for _, taught := range []string{
			"只拿 inSample 調參數，只拿 validation 判斷好壞",
			"profitFactor 一筆都沒虧時是 null", "costToGrossProfitRatio 價差沒賺時是 null",
			"不要數明細",
		} {
			assert.Contains(t, hint, taught)
		}
	}
}

func TestTheSpotScriptBacktestNoLongerSaysItHasNoEquityCurve(t *testing.T) {
	description := newAssistant(t).Tool(t, "trading_backtest_strategy_script").Description

	assert.NotContains(t, description, "沒有資金曲線")
}

func TestTheSpotScriptBacktestTeachesRiskAdjustedReturns(t *testing.T) {
	hint := newAssistant(t).ReadingHintOf(t, "trading_get_backtest_run", aSpotReportReply)

	for _, taught := range []string{
		"sharpeRatio／sortinoRatio／calmarRatio",
		"每日報酬年化", "台股 252 天、加密貨幣與合約 365 天", "無風險利率 0",
		"**null 是不適用，不是 0**",
		"期間很短時不可靠",
	} {
		assert.Contains(t, hint, taught)
	}
}

func TestTheOtherBacktestsPointBackToTheRiskAdjustedReturnRules(t *testing.T) {
	assistant := newAssistant(t)
	// Every kind of backtest is read at the same place, so the contract one gets the same rules.
	assert.Contains(t, assistant.ReadingHintOf(t, "trading_get_backtest_run", aContractReportReply),
		assistant.ReadingHintOf(t, "trading_get_backtest_run", aSpotReportReply))
	assert.Contains(t, assistant.Tool(t, "trading_get_backtest_run").Description, "怎麼讀成績單寫在 result.readingHint")
}

func TestLookingAtABacktestRunSaysTheRatiosCameFromTheFullCurve(t *testing.T) {
	hint := newAssistant(t).ReadingHintOf(t, "trading_get_backtest_run", aSpotReportReply)

	assert.Contains(t, hint, "以完整資金曲線")
	assert.Contains(t, hint, "不要用精簡後的 equityCurve 自己估")
}

func TestCondensingABacktestRunLeavesTheRiskAdjustedReturnsAlone(t *testing.T) {
	assistant := newAssistant(t)
	equityPoints := make([]string, 0, 50000)
	for pointIndex := range 50000 {
		equityPoints = append(equityPoints, fmt.Sprintf(`{"equity":"%d"}`, pointIndex))
	}
	testCases := []struct {
		name            string
		summary         string
		expectedSummary map[string]any
	}{
		{
			name:    "a report with the ratios",
			summary: `{"sharpeRatio":1.2345678,"sortinoRatio":null,"calmarRatio":-0.5}`,
			expectedSummary: map[string]any{
				"sharpeRatio": 1.2345678, "sortinoRatio": nil, "calmarRatio": -0.5,
			},
		},
		{
			name:            "a report stored before the ratios existed",
			summary:         `{"totalReturnRate":0.1}`,
			expectedSummary: map[string]any{"totalReturnRate": 0.1},
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			result := `{"summary":` + testCase.summary + `,"equityCurve":[` + strings.Join(equityPoints, ",") + `]}`
			relayed := assistant.ReplyOf(t, "trading_get_backtest_run", apitool.TradingServiceResponseVo{Outcome: apitool.TradingServiceSucceeded, Content: result}).Content

			condensed := struct {
				Summary     map[string]any    `json:"summary"`
				EquityCurve []json.RawMessage `json:"equityCurve"`
			}{}
			require.NoError(t, json.Unmarshal([]byte(relayed), &condensed))
			assert.Len(t, condensed.EquityCurve, 200)
			assert.Equal(t, testCase.expectedSummary, condensed.Summary)
		})
	}
}

func TestTheSpotScriptBacktestTeachesTheBuyAndHoldBenchmark(t *testing.T) {
	hint := newAssistant(t).ReadingHintOf(t, "trading_get_backtest_run", aSpotReportReply)

	for _, taught := range []string{
		"totalReturnRate−buyAndHoldTotalReturnRate", "-0.05 即落後 5 個百分點",
		"買進持有是同標的同期間全押做多抱到最後", "付同樣的進場成本與滑點",
		"合約為一倍做多、不計資金費率、不會強平",
		"**判斷好壞先看 excessReturn**", "再與兩邊的最大回撤一起讀",
		"整個欄位不存在表示當時還沒算，要比較就重跑",
	} {
		assert.Contains(t, hint, taught)
	}
}

func TestLookingAtABacktestRunSaysAMissingBenchmarkWasNeverComputed(t *testing.T) {
	assistant := newAssistant(t)
	assert.Contains(t, assistant.ReadingHintOf(t, "trading_get_backtest_run", aSpotReportReply),
		"整個欄位不存在表示當時還沒算，要比較就重跑")
	assert.Contains(t, assistant.ReadingHintOf(t, "trading_get_backtest_run", aFinishedSweepReply),
		"缺少買進持有對照三格表示當時還沒算，不是 0")
}
