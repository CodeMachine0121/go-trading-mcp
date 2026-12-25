package backtest

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

func TestTools_EveryBacktestForwardsTheFillTimingAndTheValidationStart(t *testing.T) {
	assistant := newAssistant(t)
	for _, toolName := range backtestToolNames {
		t.Run(toolName, func(t *testing.T) {
			request, err := assistant.RequestOf(t, toolName, backtestArgumentsWith(map[string]json.RawMessage{
				"fillTiming":          json.RawMessage(`"nextOpen"`),
				"validationStartTime": json.RawMessage(`"2026-01-21T00:00:00Z"`),
			}))

			require.NoError(t, err)
			assert.Contains(t, string(request.Body), `"fillTiming":"nextOpen"`)
			assert.Contains(t, string(request.Body), `"validationStartTime":"2026-01-21T00:00:00Z"`)
		})
	}
}

func TestTools_ABacktestWithNeitherSendsWhatItSentBefore(t *testing.T) {
	assistant := newAssistant(t)
	for _, toolName := range backtestToolNames {
		request, err := assistant.RequestOf(t, toolName, backtestArgumentsWith(nil))

		require.NoError(t, err)
		assert.NotContains(t, string(request.Body), "fillTiming", toolName)
		assert.NotContains(t, string(request.Body), "validationStartTime", toolName)
	}
}

func TestTools_EveryBacktestTeachesShortTermBacktesting(t *testing.T) {
	assistant := newAssistant(t)
	assert.Contains(t, assistant.Tool(t, "trading_backtest_strategy_script").Description,
		"研發策略時給 validationStartTime：只拿調參段調參數，只拿驗證段判斷好壞")
	for _, toolName := range backtestToolNames {
		assert.Contains(t, assistant.ParameterDescription(t, toolName, "fillTiming"), "研發短線策略請用 nextOpen", toolName)
		assert.Contains(t, assistant.ParameterDescription(t, toolName, "validationStartTime"), "兩段各自空手重演", toolName)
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

func TestTools_TheSpotScriptBacktestNoLongerSaysItHasNoEquityCurve(t *testing.T) {
	description := newAssistant(t).Tool(t, "trading_backtest_strategy_script").Description

	assert.NotContains(t, description, "沒有資金曲線")
}

func TestTools_TheSpotScriptBacktestTeachesRiskAdjustedReturns(t *testing.T) {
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

func TestTools_TheOtherBacktestsPointBackToTheRiskAdjustedReturnRules(t *testing.T) {
	assistant := newAssistant(t)
	// Every kind of backtest is read at the same place, so the contract one gets the same rules.
	assert.Contains(t, assistant.ReadingHintOf(t, "trading_get_backtest_run", aContractReportReply),
		assistant.ReadingHintOf(t, "trading_get_backtest_run", aSpotReportReply))
	assert.Contains(t, assistant.Tool(t, "trading_get_backtest_run").Description, "怎麼讀成績單寫在 result.readingHint")
}

func TestTools_LookingAtABacktestRunSaysTheRatiosCameFromTheFullCurve(t *testing.T) {
	hint := newAssistant(t).ReadingHintOf(t, "trading_get_backtest_run", aSpotReportReply)

	assert.Contains(t, hint, "以完整資金曲線")
	assert.Contains(t, hint, "不要用精簡後的 equityCurve 自己估")
}

func TestTools_CondensingABacktestRunLeavesTheRiskAdjustedReturnsAlone(t *testing.T) {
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

func TestTools_TheSpotScriptBacktestTeachesTheBuyAndHoldBenchmark(t *testing.T) {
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

func TestTools_LookingAtABacktestRunSaysAMissingBenchmarkWasNeverComputed(t *testing.T) {
	assistant := newAssistant(t)
	assert.Contains(t, assistant.ReadingHintOf(t, "trading_get_backtest_run", aSpotReportReply),
		"整個欄位不存在表示當時還沒算，要比較就重跑")
	assert.Contains(t, assistant.ReadingHintOf(t, "trading_get_backtest_run", aFinishedSweepReply),
		"缺少買進持有對照三格表示當時還沒算，不是 0")
}
