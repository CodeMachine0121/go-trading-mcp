package backtest

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

// A spot backtest has one set of rules, so neither spot backtest offers a parameter for choosing
// one. The trading mode lives with both contract backtests (and a contract bot says its
// trading directions instead), which are asserted in their own tests.
//
// Asserted as an absence, because a parameter an assistant can see is a parameter
// it will fill in: it would pick a mode, watch the whole call be refused, and try
// another spelling. The refusal is the trading service's; the wasted round trip is
// this catalogue's.
func TestTools_NoToolOffersATradingModeToChoose(t *testing.T) {
	assistant := newAssistant(t)
	for _, toolName := range []string{
		"trading_backtest_strategy_script",
		"trading_backtest_trading_strategy",
	} {
		t.Run(toolName, func(t *testing.T) {
			tool := assistant.Tool(t, toolName)

			_, isDeclared := tool.Parameter("tradingMode")
			assert.False(t, isDeclared, "這個服務只重演現貨，沒有模式可挑")

			// And the old advice is gone with the parameter. A description still naming
			// the spellings would have the assistant telling somebody to go and
			// change a setting that no longer exists — advice that reads perfectly
			// sensibly and cannot be carried out.
			//
			// **Every parameter's description is read as well as the tool's own**, because
			// that is where the spellings would live.
			for _, removedSpelling := range []string{
				"longShort", "leveragedLong", "shortOnly",
			} {
				assert.NotContains(t, tool.Description, removedSpelling)
				for _, parameter := range tool.Parameters {
					assert.NotContainsf(t, parameter.Description, removedSpelling,
						"那三個拼法還留在 %s 這一格的說明裡", parameter.Name)
				}
			}
		})
	}
}

// Everything the two backtests want is shared, so there is one list and not two copies
// of the backtest conditions.
func TestTools_BothBacktestsReadTheSameConditionsOutOfOneList(t *testing.T) {
	assistant := newAssistant(t)
	scriptBacktest := assistant.Tool(t, "trading_backtest_strategy_script")
	strategyBacktest := assistant.Tool(t, "trading_backtest_trading_strategy")

	// Every condition the trading-strategy backtest declares, apart from the identifier
	// in its address, the script backtest declares too — and word for word, because both
	// read it out of the same shared list. Matching only the names would pass a second
	// copy of the list that had drifted a sentence.
	for _, strategyBacktestParameter := range strategyBacktest.Parameters {
		if strategyBacktestParameter.Name == "id" {
			continue
		}

		scriptBacktestParameter, isDeclared := scriptBacktest.Parameter(strategyBacktestParameter.Name)

		require.True(t, isDeclared,
			"這一欄兩支回測都要，應該還是共用的那一份：%s", strategyBacktestParameter.Name)
		assert.Equal(t, strategyBacktestParameter, scriptBacktestParameter,
			"這一欄在兩支上不一樣，代表共用的那一份被抄成了兩份：%s", strategyBacktestParameter.Name)
	}
}

// Both backtests take the two exit distances, so they live in the shared list rather
// than being added twice. The test for belonging there is one question: does that
// endpoint actually use it.
func TestTools_BothBacktestsTakeTheSameTwoExitDistances(t *testing.T) {
	assistant := newAssistant(t)
	for _, toolName := range []string{
		"trading_backtest_strategy_script",
		"trading_backtest_trading_strategy",
	} {
		t.Run(toolName, func(t *testing.T) {
			for _, parameterName := range []string{"stopLossPercentage", "takeProfitPercentage"} {
				parameter, isDeclared := assistant.Tool(t, toolName).Parameter(parameterName)

				require.True(t, isDeclared,
					"沒有這一欄，助手算不出一組停損的代價：%s", parameterName)
				// A backtest that simulates no exits is the ordinary one, and was the
				// only one until now.
				assert.False(t, parameter.IsRequired)
				// Money and every other exact decimal in this catalogue travels as a
				// string.
				assert.Equal(t, string(apitool.ToolParameterKindString), parameter.Kind)
			}
		})
	}
}

// Three things about these two parameters cannot be discovered before sending, and each
// one is wrong in its own way if guessed. Leaving them out simulates nothing, so an
// assistant guessing "a sensible default stop" believes it reconciled something it
// did not. The distances are measured from the entry fill, so the pair sitting on a
// bot — same names, measured from the latest price — is accepted here and answers a
// different question. And a candle reaching both levels counts as the stop, which is
// the only one of the three that moves the numbers the *worse* way: a surprise in the
// good direction gets read as good news, one in the bad direction gets read as a bug.
func TestTools_TheExitDistancesSayWhatCannotBeDiscoveredBySending(t *testing.T) {
	assistant := newAssistant(t)
	backtest := assistant.Tool(t, "trading_backtest_strategy_script")

	stopLoss, isDeclared := backtest.Parameter("stopLossPercentage")
	require.True(t, isDeclared)

	assert.Contains(t, stopLoss.Description, "不給就是不模擬止損")
	assert.Contains(t, stopLoss.Description, "進場價")
	assert.Contains(t, stopLoss.Description, "同名、不同事")
	// The range is the trading service's to say.
	assistant.AssertRefusalReaches(t, "trading_backtest_strategy_script", "停損距離不得超過 100%——那會讓價格變成負數")

	takeProfit, isDeclared := backtest.Parameter("takeProfitPercentage")
	require.True(t, isDeclared)

	assert.Contains(t, takeProfit.Description, "同一根同時碰到止損與止盈算止損")
}

// A report card with the exits simulated needs one more number read off it, and the
// guide that arrives with it is the only place an assistant learns that.
func TestTools_BacktestingAScriptSaysWhyTheStopCountMatters(t *testing.T) {
	hint := newAssistant(t).ReadingHintOf(t, "trading_get_backtest_run", aSpotReportReply)

	assert.Contains(t, hint, "stopLossExitCount")
	// The whole sentence, so the pointer to each trade's own reason cannot be lost.
	assert.Contains(t, hint, "每筆交易的 exitReason 說它怎麼出場")
}

// The cost rates live in the shared list for the same reason the exit distances do:
// both backtests take them, because a set of rules has no opinion about what its
// owner's broker charges. Sharing the list is what makes "the same on both" a fact
// rather than a rule somebody has to remember.
func TestTools_BothBacktestsTakeTheSameTwoCostRates(t *testing.T) {
	assistant := newAssistant(t)
	for _, toolName := range []string{
		"trading_backtest_strategy_script",
		"trading_backtest_trading_strategy",
	} {
		t.Run(toolName, func(t *testing.T) {
			for _, parameterName := range []string{"entryCostPercentage", "exitCostPercentage"} {
				parameter, isDeclared := assistant.Tool(t, toolName).Parameter(parameterName)

				require.True(t, isDeclared,
					"沒有這一欄，助手每一次重演都在比一個交易免費的世界：%s", parameterName)
				// A backtest that pays nothing is the ordinary one, and was the only
				// one until now.
				assert.False(t, parameter.IsRequired)
				assert.Equal(t, string(apitool.ToolParameterKindString), parameter.Kind)
			}
		})
	}
}

// Guessing wrong about these two is not like guessing wrong about anything else in
// this catalogue. Every other bad guess comes back as a refusal or as numbers that
// look odd; a missing cost rate comes back as **a better report card**, and nothing
// anywhere says so.
//
// Worse, the bias grows with how often the strategy trades — which ruins the one job
// the assistant is asked to do most, putting two strategies side by side. So the
// description has to name that job, not merely describe the field.
func TestTools_TheCostRatesSayWhatCannotBeDiscoveredBySending(t *testing.T) {
	assistant := newAssistant(t)
	backtest := assistant.Tool(t, "trading_backtest_strategy_script")

	entryCost, isDeclared := backtest.Parameter("entryCostPercentage")
	require.True(t, isDeclared)

	assert.Contains(t, entryCost.Description, "不給就是不計")
	assert.Contains(t, entryCost.Description, "偏樂觀")
	assert.Contains(t, entryCost.Description, "比較不同交易頻率時務必填")
	// The range is the trading service's to say.
	assistant.AssertRefusalReaches(t, "trading_backtest_strategy_script", "進場成本率不得超過 100%——成本不會超過成交金額本身")

	exitCost, isDeclared := backtest.Parameter("exitCostPercentage")
	require.True(t, isDeclared)

	// The one rule these two break that the exit distances keep: a blank here is not
	// "no charge", it is "the same as the entry". An assistant carrying the exit
	// distances' rule across would believe it had set up a free exit.
	assert.Contains(t, exitCost.Description, "沿用 entryCostPercentage")
	// It cannot see the person's broker, so the usual numbers have to be here.
	assert.Contains(t, exitCost.Description, "台股買 0.0855")
	assert.Contains(t, exitCost.Description, "賣 0.3855")
	assert.Contains(t, exitCost.Description, "幣安吃單各 0.1")
}

// A costed report card carries one more number and quietly changes the meaning of two
// it already had. The last of those is the expensive one: an assistant still reading
// profit as the price move will call a round trip that earned less than its fees a
// winning trade — exactly the misreading this whole change exists to remove.
func TestTools_BothBacktestsSayHowToReadACostedReportCard(t *testing.T) {
	assistant := newAssistant(t)
	hint := assistant.ReadingHintOf(t, "trading_get_backtest_run", aSpotReportReply)
	assert.Contains(t, hint, "totalTransactionCost 是總成本")
	assert.Contains(t, hint, "profit 與勝率都是扣成本後的淨額")

	// Both backtests send the assistant to that one report card.
	assert.Contains(t, assistant.Tool(t, "trading_backtest_strategy_script").Description, "用 trading_get_backtest_run 看結果")
	assert.Contains(t, assistant.Tool(t, "trading_backtest_trading_strategy").Description, "看結果與排隊規則同 trading_backtest_strategy_script")
}

// **This is the mechanical half of the slice.** The connector forwards only the names
// it declares, so taking the two parameters off the list is what actually stops a borrowed
// backtest leaving here — a description that merely stopped mentioning them would leave
// an assistant able to send one and watch it work.
func TestTools_NeitherBacktestTakesALeverage(t *testing.T) {
	assistant := newAssistant(t)
	for _, toolName := range []string{
		"trading_backtest_strategy_script",
		"trading_backtest_trading_strategy",
	} {
		t.Run(toolName, func(t *testing.T) {
			for _, parameterName := range []string{"leverage", "maintenanceMarginRate"} {
				_, isDeclared := assistant.Tool(t, toolName).Parameter(parameterName)

				assert.False(t, isDeclared,
					"這個服務借不到錢，這一欄只會讓助手送出一個必定被拒絕的值：%s", parameterName)
			}
		})
	}
}

// A multiplier the assistant sends anyway never leaves here. The connector forwards
// only what it declares, so an undeclared parameter is dropped — and the trading service
// would have refused it in any case.
func TestTools_AFilledInLeverageNeverLeavesTheConnector(t *testing.T) {
	request, err := newAssistant(t).RequestOf(t, "trading_backtest_strategy_script", map[string]json.RawMessage{
		"symbol":                json.RawMessage(`"BTCUSDT"`),
		"startTime":             json.RawMessage(`"2026-09-01T00:00:00Z"`),
		"endTime":               json.RawMessage(`"2026-09-10T00:00:00Z"`),
		"initialCapital":        json.RawMessage(`"10000"`),
		"leverage":              json.RawMessage(`"5"`),
		"maintenanceMarginRate": json.RawMessage(`"0.5"`),
	})

	require.NoError(t, err)
	assert.NotContains(t, string(request.Body), "leverage")
	assert.NotContains(t, string(request.Body), "maintenanceMarginRate")
	// The conditions that are still real go out untouched, so this is not passing
	// because the body came back empty.
	assert.Contains(t, string(request.Body), `"initialCapital":"10000"`)
}

// The entry charge is taken of what was put down, because that is the whole of what a
// spot position has in the market. It used to say "exposure", which was the stake
// multiplied by a loan — and the loan is gone.
func TestTools_TheEntryCostIsTakenOfWhatWasPutDown(t *testing.T) {
	entryCost, isDeclared := newAssistant(t).Tool(t, "trading_backtest_strategy_script").Parameter("entryCostPercentage")
	require.True(t, isDeclared)

	assert.Contains(t, entryCost.Description, "佔押下去的金額（合約為名目）")
	assert.NotContains(t, entryCost.Description, "曝險金額")
	assert.NotContains(t, entryCost.Description, "槓桿")
}

// Both spot backtests say what they backtest — and, just as importantly, where the rest
// went.
//
// The second half is the part an assistant cannot work out from the parameters. A missing
// parameter reads as "not supported yet, try another way", and the way it tries is bending
// somebody's spot strategy into a shape that produces a report card for trades they
// did not mean. So each one names the contract backtest to use instead.
func TestTools_BothBacktestsSayTheyOnlyEverTradeSpot(t *testing.T) {
	assistant := newAssistant(t)
	testCases := []struct {
		toolName string
		mustSay  []string
	}{
		{"trading_backtest_strategy_script", []string{
			"**現貨**行情", "只買進與賣出平倉，沒有放空、槓桿或交易模式", "改用 trading_backtest_contract_strategy_script",
		}},
		{"trading_backtest_trading_strategy", []string{
			"只重演現貨", "放空、槓桿或合約交易策略用 trading_backtest_contract_trading_strategy",
		}},
	}

	for _, testCase := range testCases {
		t.Run(testCase.toolName, func(t *testing.T) {
			tool := assistant.Tool(t, testCase.toolName)

			for _, phrase := range testCase.mustSay {
				assert.Contains(t, tool.Description, phrase)
			}
			for _, parameterName := range []string{"tradingMode", "leverage"} {
				_, isDeclared := tool.Parameter(parameterName)
				assert.False(t, isDeclared, parameterName)
			}
			assert.NotContains(t, tool.Description, "這個服務目前不做")
			assert.NotContains(t, tool.Description, "這個服務目前只重演現貨")
		})
	}
}

// The report card no longer carries a count of positions taken off because the money
// behind them ran out, so no description may promise one.
//
// Asserted as an absence, because this is how it would come back: a sentence about a
// figure the assistant then goes looking for, does not find, and answers around.
func TestTools_NoBacktestPromisesAWipeOutCount(t *testing.T) {
	assistant := newAssistant(t)
	for _, toolName := range []string{
		"trading_backtest_strategy_script",
		"trading_backtest_trading_strategy",
	} {
		assert.NotContains(t, assistant.Tool(t, toolName).Description, "liquidationExitCount", toolName)
	}

	hint := assistant.ReadingHintOf(t, "trading_get_backtest_run", aSpotReportReply)
	assert.NotContains(t, hint, "liquidationExitCount")
	// The figure that is still on the report card is still described, so this is not
	// passing because the guide lost its report-card paragraph altogether.
	assert.Contains(t, hint, "totalTransactionCost")
}

// Both spot backtests offer slippage, optional, as a string — the same parameter a contract backtest has.
func TestTools_BothSpotBacktestsOfferSlippageWithoutDemandingIt(t *testing.T) {
	assistant := newAssistant(t)
	for _, toolName := range []string{
		"trading_backtest_strategy_script",
		"trading_backtest_trading_strategy",
	} {
		t.Run(toolName, func(t *testing.T) {
			parameter, isDeclared := assistant.Tool(t, toolName).Parameter("slippagePercentage")

			require.True(t, isDeclared)
			assert.False(t, parameter.IsRequired)
			assert.Equal(t, string(apitool.ToolParameterKindString), parameter.Kind)
		})
	}
}

// Like a missing cost rate, a missing slippage comes back as a better report card, so the
// description has to say so, and say which fills move.
func TestTools_TheSlippageParameterSaysWhatCannotBeDiscoveredBySending(t *testing.T) {
	assistant := newAssistant(t)
	parameter, isDeclared := assistant.Tool(t, "trading_backtest_strategy_script").Parameter("slippagePercentage")
	require.True(t, isDeclared)

	assert.Contains(t, parameter.Description, "每次成交的不利滑點（強平不算）")
	assert.Contains(t, parameter.Description, "不給就是不計，成績偏樂觀")
	// The range is the trading service's to say.
	assistant.AssertRefusalReaches(t, "trading_backtest_strategy_script", "滑點不得為負——負的滑點等於每一筆都成交得比市價好")
	assistant.AssertRefusalReaches(t, "trading_backtest_strategy_script", "滑點不得超過 100%——那會讓賣出的成交價變成負數")
}

// What the assistant gives is sent as it is; what it leaves blank is not sent at all.
func TestTools_TheSpotBacktestsForwardSlippageOnlyWhenGiven(t *testing.T) {
	assistant := newAssistant(t)
	for toolName, path := range map[string]string{
		"trading_backtest_strategy_script":  "/backtests",
		"trading_backtest_trading_strategy": "/trading-strategies/11/backtests",
	} {
		t.Run(toolName, func(t *testing.T) {
			arguments := map[string]json.RawMessage{
				"id":             json.RawMessage(`11`),
				"symbol":         json.RawMessage(`"BTCUSDT"`),
				"startTime":      json.RawMessage(`"2026-09-01T00:00:00Z"`),
				"endTime":        json.RawMessage(`"2026-09-10T00:00:00Z"`),
				"initialCapital": json.RawMessage(`"10000"`),
			}

			blank, err := assistant.RequestOf(t, toolName, arguments)
			require.NoError(t, err)
			assert.Equal(t, path, blank.Path)
			assert.NotContains(t, string(blank.Body), "slippagePercentage")
			assert.Contains(t, string(blank.Body), `"initialCapital":"10000"`)

			arguments["slippagePercentage"] = json.RawMessage(`"0.05"`)
			given, err := assistant.RequestOf(t, toolName, arguments)
			require.NoError(t, err)
			assert.Contains(t, string(given.Body), `"slippagePercentage":"0.05"`)
		})
	}
}
