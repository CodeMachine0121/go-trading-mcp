package main

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

// A contract script backtest goes to the contract backtest with the contract conditions
// the assistant filled in, and only those.
func TestTheContractScriptBacktestForwardsTheContractConditions(t *testing.T) {
	request, err := newAssistant(t).RequestOf(t, "trading_backtest_contract_strategy_script", map[string]json.RawMessage{
		"strategyScriptId":    json.RawMessage(`21`),
		"symbol":              json.RawMessage(`"BTCUSDT"`),
		"aggregationInterval": json.RawMessage(`"1h"`),
		"startTime":           json.RawMessage(`"2026-08-01T00:00:00Z"`),
		"endTime":             json.RawMessage(`"2026-09-01T00:00:00Z"`),
		"initialCapital":      json.RawMessage(`"10000"`),
		"leverage":            json.RawMessage(`"5"`),
		"tradingMode":         json.RawMessage(`"shortOnly"`),
		"slippagePercentage":  json.RawMessage(`"0.05"`),
	})

	require.NoError(t, err)
	assert.Equal(t, apitool.RequestVerbSubmit, request.Verb)
	assert.Equal(t, "/contract-backtests", request.Path)
	body := string(request.Body)
	for _, sent := range []string{
		`"leverage":"5"`, `"tradingMode":"shortOnly"`, `"slippagePercentage":"0.05"`,
		`"symbol":"BTCUSDT"`, `"strategyScriptId":21`, `"aggregationInterval":"1h"`,
	} {
		assert.Contains(t, body, sent)
	}
}

// What the assistant left blank never leaves as a value: the trading service's own
// defaults decide — one times, long and short, no slippage.
func TestTheContractScriptBacktestSendsNothingForWhatWasLeftBlank(t *testing.T) {
	request, err := newAssistant(t).RequestOf(t, "trading_backtest_contract_strategy_script", map[string]json.RawMessage{
		"script":         json.RawMessage(`"package main"`),
		"symbol":         json.RawMessage(`"BTCUSDT"`),
		"startTime":      json.RawMessage(`"2026-08-01T00:00:00Z"`),
		"endTime":        json.RawMessage(`"2026-09-01T00:00:00Z"`),
		"initialCapital": json.RawMessage(`"10000"`),
	})

	require.NoError(t, err)
	for _, blank := range []string{"leverage", "tradingMode", "slippagePercentage"} {
		assert.NotContains(t, string(request.Body), blank)
	}
}

// A backtest without its symbol is held back before it is sent, naming the parameter.
func TestTheContractBacktestsHoldBackAMissingSymbol(t *testing.T) {
	assistant := newAssistant(t)
	for _, abilityName := range []string{
		"trading_backtest_contract_strategy_script",
		"trading_backtest_contract_trading_strategy",
	} {
		t.Run(abilityName, func(t *testing.T) {
			_, err := assistant.RequestOf(t, abilityName, map[string]json.RawMessage{
				"id":             json.RawMessage(`"11"`),
				"startTime":      json.RawMessage(`"2026-08-01T00:00:00Z"`),
				"endTime":        json.RawMessage(`"2026-09-01T00:00:00Z"`),
				"initialCapital": json.RawMessage(`"10000"`),
			})

			require.ErrorIs(t, err, apitool.ErrRequiredArgumentMissing)
			assert.ErrorContains(t, err, "symbol")
		})
	}
}

// A contract trading strategy backtest goes under the trading strategy it backtests, and is
// told its trading mode by the run: a trading strategy no longer says its own direction.
func TestTheContractTradingStrategyBacktestIsToldItsTradingModeByTheRun(t *testing.T) {
	assistant := newAssistant(t)
	ability := assistant.Tool(t, "trading_backtest_contract_trading_strategy")
	tradingMode, isDeclared := ability.Parameter("tradingMode")
	assert.True(t, isDeclared)
	assert.Contains(t, tradingMode.Description, "longShort（預設，多空反手）／longOnly／shortOnly")
	assert.Contains(t, assistant.Tool(t, "trading_create_trading_strategy").Description, "合約回測（tradingMode）")
	assert.NotContains(t, ability.Description, "沒有 tradingMode 那一格")
	assert.NotContains(t, ability.Description, "要換交易模式請用 trading_update_trading_strategy")

	form := map[string]json.RawMessage{
		"id":             json.RawMessage(`"11"`),
		"symbol":         json.RawMessage(`"BTCUSDT"`),
		"startTime":      json.RawMessage(`"2026-08-01T00:00:00Z"`),
		"endTime":        json.RawMessage(`"2026-09-01T00:00:00Z"`),
		"initialCapital": json.RawMessage(`"10000"`),
		"leverage":       json.RawMessage(`"3"`),
	}
	leftOutRequest, err := assistant.RequestOf(t, "trading_backtest_contract_trading_strategy", form)
	require.NoError(t, err)
	assert.Equal(t, "/trading-strategies/11/contract-backtests", leftOutRequest.Path)
	assert.Contains(t, string(leftOutRequest.Body), `"leverage":"3"`)
	// Left out, the trading service backtests long and short; the connector fills nothing in.
	assert.NotContains(t, string(leftOutRequest.Body), "tradingMode")

	form["tradingMode"] = json.RawMessage(`"shortOnly"`)
	givenRequest, err := assistant.RequestOf(t, "trading_backtest_contract_trading_strategy", form)
	require.NoError(t, err)
	assert.Contains(t, string(givenRequest.Body), `"tradingMode":"shortOnly"`)
}

// Both contract backtests' trading mode names exactly the three spellings there are.
func TestBothContractBacktestsOfferTheThreeTradingModes(t *testing.T) {
	assistant := newAssistant(t)
	for _, abilityName := range []string{
		"trading_backtest_contract_strategy_script",
		"trading_backtest_contract_trading_strategy",
	} {
		t.Run(abilityName, func(t *testing.T) {
			tradingMode, isDeclared := assistant.Tool(t, abilityName).Parameter("tradingMode")
			require.True(t, isDeclared)
			assert.False(t, tradingMode.IsRequired)

			for _, spelling := range []string{"longShort", "longOnly", "shortOnly"} {
				assert.Contains(t, tradingMode.Description, spelling)
			}
			assert.NotContains(t, tradingMode.Description, "spot")
		})
	}
}

// Both contract backtests read the account rules out of one list, and that list is the
// spot one — word for word — without what only spot can do, and with the leverage and the
// trading mode. The symbol and the starting capital are its own, because it demands them.
func TestBothContractBacktestsShareOneListExtendingTheSpotOne(t *testing.T) {
	assistant := newAssistant(t)
	scriptBacktest := assistant.Tool(t, "trading_backtest_contract_strategy_script")
	strategyBacktest := assistant.Tool(t, "trading_backtest_contract_trading_strategy")
	spotBacktest := assistant.Tool(t, "trading_backtest_trading_strategy")

	for _, strategyBacktestBox := range strategyBacktest.Parameters {
		if strategyBacktestBox.Name == "id" {
			continue
		}
		scriptBacktestBox, isDeclared := scriptBacktest.Parameter(strategyBacktestBox.Name)
		require.Truef(t, isDeclared, "兩支合約重演都要這一格：%s", strategyBacktestBox.Name)
		assert.Equal(t, strategyBacktestBox, scriptBacktestBox)
	}

	notShared := map[string]bool{"id": true, "symbol": true, "initialCapital": true}
	for _, spotOnlyBox := range spotOnlyBacktestBoxes {
		notShared[spotOnlyBox] = true
	}
	for _, spotBox := range spotBacktest.Parameters {
		if notShared[spotBox.Name] {
			continue
		}
		contractBox, isDeclared := strategyBacktest.Parameter(spotBox.Name)
		require.Truef(t, isDeclared, "合約重演少了現貨那一格：%s", spotBox.Name)
		assert.Equal(t, spotBox, contractBox)
	}

	for _, contractOnlyBox := range []string{"leverage", "tradingMode"} {
		box, isDeclared := strategyBacktest.Parameter(contractOnlyBox)
		require.Truef(t, isDeclared, "合約重演要有這一格：%s", contractOnlyBox)
		assert.NotEmpty(t, box.Description)
	}
}

// The contract script backtest says how a contract account is backtested, the other one points
// to it, and the figures an assistant would otherwise misread are explained on the result.
func TestBothContractBacktestsSayHowTheContractAccountIsBacktested(t *testing.T) {
	assistant := newAssistant(t)
	scriptBacktest := assistant.Tool(t, "trading_backtest_contract_strategy_script").Description
	for _, phrase := range []string{
		"逐倉合約帳戶", "成本照名目（保證金 × 槓桿）收", "資金費率一律計入", "強平看標記價格", "還沒有交易規格的標的會被拒絕",
	} {
		assert.Contains(t, scriptBacktest, phrase)
	}

	strategyBacktest := assistant.Tool(t, "trading_backtest_contract_trading_strategy").Description
	assert.Contains(t, strategyBacktest, "合約帳戶規則與訂單流上限見 trading_backtest_contract_strategy_script")

	hint := assistant.ReadingHintOf(t, "trading_get_backtest_run", aContractReportReply)
	for _, phrase := range []string{
		"liquidationExitCount", "totalFundingFee（負為淨收入）", "shortWinRate", "blockedOpeningCount", "maintenanceMarginBasis",
		"成本照名目收", "離進場價近的先到",
	} {
		assert.Contains(t, hint, phrase)
	}
	assert.NotContains(t, assistant.ReadingHintOf(t, "trading_get_backtest_run", aSpotReportReply), "liquidationExitCount")
}

// The spot backtests still take no leverage; slippage is shared with them, so it is no longer a contract parameter.
func TestTheSpotBacktestsTakeNoneOfTheContractBoxes(t *testing.T) {
	assistant := newAssistant(t)
	for _, abilityName := range []string{
		"trading_backtest_strategy_script",
		"trading_backtest_trading_strategy",
	} {
		t.Run(abilityName, func(t *testing.T) {
			_, isDeclared := assistant.Tool(t, abilityName).Parameter("leverage")
			assert.False(t, isDeclared)
		})
	}
}

// Slippage is one parameter, declared once and shared word for word by every backtest, spot and contract.
func TestEveryBacktestDeclaresTheSameSingleSlippageBox(t *testing.T) {
	assistant := newAssistant(t)
	spotBox, isDeclared := assistant.Tool(t, "trading_backtest_strategy_script").Parameter("slippagePercentage")
	require.True(t, isDeclared)

	for _, abilityName := range []string{
		"trading_backtest_trading_strategy",
		"trading_backtest_contract_strategy_script",
		"trading_backtest_contract_trading_strategy",
	} {
		t.Run(abilityName, func(t *testing.T) {
			declaredCount := 0
			for _, parameter := range assistant.Tool(t, abilityName).Parameters {
				if parameter.Name == "slippagePercentage" {
					declaredCount++
					assert.Equal(t, spotBox, parameter)
				}
			}
			assert.Equal(t, 1, declaredCount)
		})
	}
}

// Writing a trading strategy says which market it eats and offers no trading mode: the
// trading service refuses a whole write that carries one, so a mode the assistant sends
// anyway is dropped rather than forwarded to be refused.
func TestWritingATradingStrategySaysItsKindAndOffersNoTradingMode(t *testing.T) {
	assistant := newAssistant(t)
	for _, abilityName := range []string{
		"trading_create_trading_strategy",
		"trading_update_trading_strategy",
	} {
		t.Run(abilityName, func(t *testing.T) {
			ability := assistant.Tool(t, abilityName)

			marketDataKind, isDeclared := ability.Parameter("marketDataKind")
			require.True(t, isDeclared)
			for _, phrase := range []string{"建立後不得更換", "每個來源的腳本都要吃同一種"} {
				assert.Contains(t, marketDataKind.Description, phrase)
			}

			_, isDeclared = ability.Parameter("tradingMode")
			assert.False(t, isDeclared, "交易策略不再有交易模式，這一格在助理就會填")
		})
	}

	assert.Contains(t, serverInstructions(t), "marketDataKind：kCandle（現貨 K 線，建立時的預設）或 contractKCandle（永續合約）")
	assert.Contains(t, assistant.Tool(t, "trading_update_trading_strategy").Description, "marketDataKind 不給時保留原本的")

	request, err := assistant.RequestOf(t, "trading_update_trading_strategy", map[string]json.RawMessage{
		"id":            json.RawMessage(`"11"`),
		"name":          json.RawMessage(`"合約黃金交叉"`),
		"signalSources": json.RawMessage(`[]`),
		"buyCondition":  json.RawMessage(`{}`),
		"sellCondition": json.RawMessage(`{}`),
		"tradingMode":   json.RawMessage(`"longOnly"`),
	})
	require.NoError(t, err)
	assert.NotContains(t, string(request.Body), "tradingMode")
	assert.NotContains(t, string(request.Body), "marketDataKind")
}

// Each contract backtest says which kind of script or trading strategy gets it refused,
// and where that one goes instead.
func TestTheContractBacktestsSayWhatTheyRefuseAndWhereItGoes(t *testing.T) {
	assistant := newAssistant(t)
	assert.Contains(t, assistant.Tool(t, "trading_backtest_contract_strategy_script").Description,
		"吃 K 線的用 trading_backtest_strategy_script")
	assert.Contains(t, assistant.Tool(t, "trading_backtest_contract_trading_strategy").Description,
		"吃 K 線的用 trading_backtest_trading_strategy")
}

// A rewrite keeps only the market kind when it is left out; the trading mode is no longer
// one of the exceptions, because it is no longer there at all.
func TestRewritingATradingStrategySaysOnlyTheKindIsKept(t *testing.T) {
	description := newAssistant(t).Tool(t, "trading_update_trading_strategy").Description

	assert.Contains(t, description, "只有 marketDataKind 不給時保留原本的")
	assert.NotContains(t, description, "與 tradingMode")
	assert.NotContains(t, description, "可以換交易模式")
}

// Sources may read different intervals, and an assistant reading the backtest's interval or warm-up
// must know it is the finest one and that coarser sources only hear finished bars.
func TestTradingStrategyToolsExplainSourcesOnDifferentIntervals(t *testing.T) {
	assistant := newAssistant(t)
	for _, abilityName := range []string{"trading_backtest_trading_strategy", "trading_backtest_contract_trading_strategy"} {
		description := assistant.Tool(t, abilityName).Description

		assert.Contains(t, description, "各來源刻度不同時，以最細的為步調，較粗的只聽已走完的最後一根", abilityName)
	}

	for _, abilityName := range []string{"trading_backtest_strategy_script", "trading_backtest_contract_strategy_script"} {
		assert.NotContains(t, assistant.Tool(t, abilityName).Description, "各來源刻度不同", abilityName)
	}

	for _, abilityName := range []string{"trading_create_trading_strategy", "trading_update_trading_strategy"} {
		signalSources, declared := assistant.Tool(t, abilityName).Parameter("signalSources")

		require.True(t, declared, abilityName)
		assert.Contains(t, signalSources.Description, "各來源刻度可以不同", abilityName)
	}
}

func TestBacktestToolsSayEachRunSeesOnlyItsLookback(t *testing.T) {
	assert.Contains(t, newAssistant(t).Tool(t, "trading_backtest_strategy_script").Description,
		"每一格只看得到腳本宣告的最大回看根數，指標需要幾根就宣告多大")
}
