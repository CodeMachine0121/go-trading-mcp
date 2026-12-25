package main

import (
	"encoding/json"
	"maps"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

const (
	aSmartDCAReportReply = `{"id":44,"status":"succeeded","executionMode":"dcaAccumulation","result":{"summary":{"initialCapital":"0","totalReturnRate":0.1425,"winRate":null},` +
		`"closedTrades":[],"totalDepositedCapital":"120000","twr":0.1425,"xirr":0.168,"monthlyWinRate":0.75,` +
		`"dcaBaselineComparison":{"baselineAvgEntryPrice":"102.35","strategyAvgEntryPrice":"100.28","costReductionPct":0.0202,"excessShares":"12.345678901234567891"},` +
		`"monthlyStats":[{"month":"2025-01","deposited":"10000","deployed":"10000","avgEntryPrice":"99.5","monthEndEquity":"10100","monthlyReturnPct":0.01}],` +
		`"deposits":[{"symbol":"0050","amount":"10000"}],"orders":[{"symbol":"0050","reason":"signal"}]}}`
	aSmartDCAWithoutXIRRReply = `{"id":45,"status":"succeeded","result":{"summary":{"totalReturnRate":0},"twr":0,"xirr":null,"monthlyWinRate":null}}`
	aPortfolioReportReply     = `{"id":46,"status":"succeeded","symbol":"0050,2330,2454","result":{"summary":{"totalReturnRate":0.1},"totalTradeCount":42,` +
		`"portfolio":{"symbols":["0050","2330","2454"],"weights":["0.5","0.3","0.2"]},"correlationMatrix":[[1,0.8123456789012345,null],[0.8123456789012345,1,0.1],[null,0.1,1]],` +
		`"symbolResults":[{"symbol":"0050","weight":"0.5","summary":{"totalReturnRate":0.2}}]}}`
	aPortfolioSmartDCAReply = `{"id":47,"status":"succeeded","result":{"summary":{"totalReturnRate":0.1},"twr":0.1,"xirr":0.12,"dcaBaselineComparison":null,` +
		`"symbolResults":[{"symbol":"0050","weight":"1","summary":{},"dcaBaselineComparison":{"costReductionPct":0.02}}]}}`
)

// spotOnlyBacktestBoxes are what a contract backtest does not offer, because it is always refused there.
var spotOnlyBacktestBoxes = []string{"executionMode", "recurringDeposit", "orderSizing", "allowScaleIn", "portfolio"}

var spotBacktestPaths = map[string]string{
	"trading_backtest_strategy_script":  "/backtests",
	"trading_backtest_trading_strategy": "/trading-strategies/11/backtests",
}

func smartDCASettings() map[string]json.RawMessage {
	return map[string]json.RawMessage{
		"executionMode":    json.RawMessage(`"dcaAccumulation"`),
		"recurringDeposit": json.RawMessage(`{"amount":"10000","interval":"monthly","forceDeployDaysBeforeEnd":2}`),
		"orderSizing":      json.RawMessage(`{"mode":"fixedAmount","value":"5000"}`),
	}
}

func portfolioSettings() map[string]json.RawMessage {
	return map[string]json.RawMessage{
		"portfolio": json.RawMessage(`{"symbols":["0050","2330","2454"],"weights":["0.5","0.3","0.2"]}`),
	}
}

func TestTheSpotBacktestsSendExactlyTheSettingsTheyAreGiven(t *testing.T) {
	assistant := newAssistant(t)
	stretch := map[string]json.RawMessage{
		"startTime": json.RawMessage(`"2025-01-01T00:00:00Z"`),
		"endTime":   json.RawMessage(`"2026-01-01T00:00:00Z"`),
	}
	oneSymbol := map[string]json.RawMessage{"symbol": json.RawMessage(`"0050"`)}
	startingCapital := map[string]json.RawMessage{"initialCapital": json.RawMessage(`"10000"`)}
	testCases := []struct {
		name     string
		settings []map[string]json.RawMessage
	}{
		{"an ordinary backtest", []map[string]json.RawMessage{oneSymbol, startingCapital}},
		{"a Smart DCA leaving scale-in and fill timing unsaid", []map[string]json.RawMessage{oneSymbol, smartDCASettings()}},
		{"a Smart DCA that does not scale in", []map[string]json.RawMessage{oneSymbol, smartDCASettings(), {"allowScaleIn": json.RawMessage(`false`)}}},
		{"a portfolio without a single symbol", []map[string]json.RawMessage{startingCapital, portfolioSettings()}},
		{"a portfolio of Smart DCA", []map[string]json.RawMessage{portfolioSettings(), smartDCASettings()}},
		{"nothing to trade, for the trading service to refuse", nil},
	}

	for _, testCase := range testCases {
		for abilityName, path := range spotBacktestPaths {
			t.Run(testCase.name+" "+abilityName, func(t *testing.T) {
				expectedBody := maps.Clone(stretch)
				for _, settings := range testCase.settings {
					maps.Copy(expectedBody, settings)
				}
				arguments := maps.Clone(expectedBody)
				arguments["id"] = json.RawMessage(`11`)

				request, err := assistant.RequestOf(t, abilityName, arguments)

				require.NoError(t, err)
				assert.Equal(t, path, request.Path)
				sent := map[string]json.RawMessage{}
				require.NoError(t, json.Unmarshal(request.Body, &sent))
				assert.Equal(t, expectedBody, sent)
			})
		}
	}
}

func TestOnlyTheSpotBacktestsOfferSmartDCAAndPortfolios(t *testing.T) {
	assistant := newAssistant(t)
	expectedKinds := map[string]apitool.ToolParameterKind{
		"executionMode":    apitool.ToolParameterKindString,
		"recurringDeposit": apitool.ToolParameterKindObject,
		"orderSizing":      apitool.ToolParameterKindObject,
		"allowScaleIn":     apitool.ToolParameterKindBoolean,
		"portfolio":        apitool.ToolParameterKindObject,
	}

	for _, abilityName := range backtestAbilityNames {
		_, isSpot := spotBacktestPaths[abilityName]
		for _, boxName := range spotOnlyBacktestBoxes {
			t.Run(abilityName+" "+boxName, func(t *testing.T) {
				box, isDeclared := assistant.Tool(t, abilityName).Parameter(boxName)

				assert.Equal(t, isSpot, isDeclared)
				if isSpot {
					assert.False(t, box.IsRequired)
					assert.Equal(t, string(expectedKinds[boxName]), box.Kind)
				}
			})
		}
	}
}

func TestAContractBacktestWithoutStartingCapitalIsHeldBack(t *testing.T) {
	assistant := newAssistant(t)
	for _, abilityName := range []string{
		"trading_backtest_contract_strategy_script", "trading_backtest_contract_trading_strategy",
	} {
		_, err := assistant.RequestOf(t, abilityName,
			map[string]json.RawMessage{
				"id":        json.RawMessage(`11`),
				"symbol":    json.RawMessage(`"BTCUSDT"`),
				"startTime": json.RawMessage(`"2026-01-01T00:00:00Z"`),
				"endTime":   json.RawMessage(`"2026-02-01T00:00:00Z"`),
			})

		require.ErrorIs(t, err, apitool.ErrRequiredArgumentMissing, abilityName)
		assert.ErrorContains(t, err, "initialCapital", abilityName)
	}
}

func TestLookingAtABacktestRunTeachesSubmittingASmartDCAAndAPortfolio(t *testing.T) {
	assistant := newAssistant(t)
	guide := assistant.Tool(t, "trading_get_backtest_run").Description
	for _, taught := range []string{
		"executionMode 給 dcaAccumulation", "**只買不賣**", "只限現貨",
		`recurringDeposit：{"amount":"10000","interval":"monthly","forceDeployDaysBeforeEnd":2}`, "weekly", "0 即不強制",
		`orderSizing：{"mode":"fixedAmount","value":"5000"}`, "halfRemainingBudget", "預設 nextOpen",
		`{"symbols":["0050","2330"],"weights":["0.6","0.4"]}`, "最多 10 個同市場標的，權重合計 1",
		"都不能搭 validationStartTime、parameterSweep 或 walkForwardValidation",
		"**使用者沒說入金金額、每次買多少或權重時先問，不要自己填**",
	} {
		assert.Contains(t, guide, taught)
	}

	for abilityName := range spotBacktestPaths {
		description := assistant.Tool(t, abilityName).Description
		assert.Contains(t, description, "定期定額累積", abilityName)
		assert.Contains(t, description, "投資組合", abilityName)
		for _, pointingBox := range []string{"executionMode", "portfolio"} {
			assert.Contains(t, assistant.ParameterDescription(t, abilityName, pointingBox), "trading_get_backtest_run", abilityName)
		}
	}
}

func TestListingBacktestRunsTellsASmartDCAAndAPortfolioApart(t *testing.T) {
	assistant := newAssistant(t)
	description := assistant.Tool(t, "trading_list_backtest_runs").Description
	assert.Contains(t, description, "executionMode 為 dcaAccumulation 的是定期定額累積")
	assert.Contains(t, description, "投資組合的 symbol 是各標的以逗號相連")

	rows := `{"runs":[{"id":31,"symbol":"0050,2330","tradingMode":null,"executionMode":"dcaAccumulation","totalReturnRate":0.12},` +
		`{"id":30,"symbol":"BTCUSDT","tradingMode":null,"executionMode":"singlePosition","totalReturnRate":0.1}],"totalCount":2}`
	assert.Equal(t, rows, assistant.ReplyOf(t, "trading_list_backtest_runs",
		apitool.TradingServiceResponseVo{Outcome: apitool.TradingServiceSucceeded, Content: rows}).Content)
}

func TestAFinishedSmartDCAOrPortfolioKeepsEveryFigureAndGainsItsGuide(t *testing.T) {
	assistant := newAssistant(t)
	testCases := []struct {
		name   string
		reply  string
		guides []string
	}{
		{"a Smart DCA", aSmartDCAReportReply, []string{"先講 twr、xirr 與 dcaBaselineComparison", "不要拿 finalEquity 除以 totalDepositedCapital"}},
		{"a Smart DCA without a money-weighted return", aSmartDCAWithoutXIRRReply, []string{"null 是算不出來，不是 0"}},
		{"a portfolio", aPortfolioReportReply, []string{"先看 excessReturn", "照 portfolio.symbols 的順序"}},
		{"a portfolio of Smart DCA", aPortfolioSmartDCAReply, []string{"請逐標的讀 symbolResults"}},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			hint := assistant.ReadingHintOf(t, "trading_get_backtest_run", testCase.reply)
			for _, guide := range testCase.guides {
				assert.Contains(t, hint, guide)
			}

			original, explained := finishedRunFields(t, testCase.reply), finishedRunFields(t,
				assistant.ReplyOf(t, "trading_get_backtest_run",
					apitool.TradingServiceResponseVo{Outcome: apitool.TradingServiceSucceeded, Content: testCase.reply}).Content)
			delete(explained, "readingHint")
			assert.Equal(t, original, explained)
		})
	}
}

// finishedRunFields is a run's report field by field, each as the bytes it was written in.
func finishedRunFields(t *testing.T, reply string) map[string]json.RawMessage {
	t.Helper()

	detail := struct {
		Result map[string]json.RawMessage `json:"result"`
	}{}
	require.NoError(t, json.Unmarshal([]byte(reply), &detail))

	return detail.Result
}

func TestASmartDCAThatIsNotFinishedOrOnlySubmittedIsHandedOnUntouched(t *testing.T) {
	assistant := newAssistant(t)
	for _, status := range []string{"queued", "running"} {
		reply := `{"id":44,"status":"` + status + `","progressPercent":40,"executionMode":"dcaAccumulation","result":null}`
		assert.Equal(t, reply, assistant.ReplyOf(t, "trading_get_backtest_run",
			apitool.TradingServiceResponseVo{Outcome: apitool.TradingServiceSucceeded, Content: reply}).Content)

		for abilityName := range spotBacktestPaths {
			assert.Equal(t, reply, assistant.ReplyOf(t, abilityName,
				apitool.TradingServiceResponseVo{Outcome: apitool.TradingServiceSucceeded, Content: reply}).Content, abilityName)
		}
	}
}

func TestARefusedSmartDCAOrPortfolioReachesTheAssistantWordForWord(t *testing.T) {
	assistant := newAssistant(t)
	refusals := []string{
		`{"message":"權重加起來要等於 1，這次是 0.9","field":"portfolio.weights"}`,
		`{"message":"期末強制買進的天數不得為負——不要強制買進請填 0","field":"recurringDeposit.forceDeployDaysBeforeEnd"}`,
		`{"message":"定期定額累積從零開始、只靠定期入金，不能另外給初始資金","field":"initialCapital"}`,
		`{"message":"初始資金必須大於零","field":"initialCapital"}`,
		`{"message":"一定要指定交易標的","field":"symbol"}`,
		`{"message":"json: cannot unmarshal string into Go struct field"}`,
	}

	for _, refusal := range refusals {
		for abilityName := range spotBacktestPaths {
			relayed := assistant.ReplyOf(t, abilityName, apitool.TradingServiceResponseVo{
				Outcome: apitool.TradingServiceRefused, Content: refusal,
			})

			assert.True(t, relayed.IsError, abilityName)
			assert.Equal(t, refusal, relayed.Content, abilityName)
		}
	}
}
