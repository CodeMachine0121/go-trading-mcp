package backtest

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

// A contract script backtest goes to the contract backtest with the contract conditions
// the assistant filled in, and only those.
func TestTools_TheContractScriptBacktestForwardsTheContractConditions(t *testing.T) {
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
func TestTools_TheContractScriptBacktestSendsNothingForWhatWasLeftBlank(t *testing.T) {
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
func TestTools_TheContractBacktestsHoldBackAMissingSymbol(t *testing.T) {
	assistant := newAssistant(t)
	for _, toolName := range []string{
		"trading_backtest_contract_strategy_script",
		"trading_backtest_contract_trading_strategy",
	} {
		t.Run(toolName, func(t *testing.T) {
			_, err := assistant.RequestOf(t, toolName, map[string]json.RawMessage{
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

// Both contract backtests' trading mode names exactly the three spellings there are.
func TestTools_BothContractBacktestsOfferTheThreeTradingModes(t *testing.T) {
	assistant := newAssistant(t)
	for _, toolName := range []string{
		"trading_backtest_contract_strategy_script",
		"trading_backtest_contract_trading_strategy",
	} {
		t.Run(toolName, func(t *testing.T) {
			tradingMode, isDeclared := assistant.Tool(t, toolName).Parameter("tradingMode")
			require.True(t, isDeclared)
			assert.False(t, tradingMode.IsRequired)

			for _, spelling := range []string{"longShort", "longOnly", "shortOnly"} {
				assert.Contains(t, tradingMode.Description, spelling)
			}
			assert.NotContains(t, tradingMode.Description, "spot")
		})
	}
}

// spotOnlyBacktestParameters are what a contract backtest does not offer, because it is always refused there.
var spotOnlyBacktestParameters = []string{"executionMode", "recurringDeposit", "orderSizing", "allowScaleIn", "portfolio"}

// Both contract backtests read the account rules out of one list, and that list is the
// spot one — word for word — without what only spot can do, and with the leverage and the
// trading mode. The symbol and the starting capital are its own, because it demands them.
func TestTools_BothContractBacktestsShareOneListExtendingTheSpotOne(t *testing.T) {
	assistant := newAssistant(t)
	scriptBacktest := assistant.Tool(t, "trading_backtest_contract_strategy_script")
	strategyBacktest := assistant.Tool(t, "trading_backtest_contract_trading_strategy")
	spotBacktest := assistant.Tool(t, "trading_backtest_trading_strategy")

	for _, strategyBacktestParameter := range strategyBacktest.Parameters {
		if strategyBacktestParameter.Name == "id" {
			continue
		}
		scriptBacktestParameter, isDeclared := scriptBacktest.Parameter(strategyBacktestParameter.Name)
		require.Truef(t, isDeclared, "兩支合約重演都要這一格：%s", strategyBacktestParameter.Name)
		assert.Equal(t, strategyBacktestParameter, scriptBacktestParameter)
	}

	notShared := map[string]bool{"id": true, "symbol": true, "initialCapital": true}
	for _, spotOnlyParameter := range spotOnlyBacktestParameters {
		notShared[spotOnlyParameter] = true
	}
	for _, spotParameter := range spotBacktest.Parameters {
		if notShared[spotParameter.Name] {
			continue
		}
		contractParameter, isDeclared := strategyBacktest.Parameter(spotParameter.Name)
		require.Truef(t, isDeclared, "合約重演少了現貨那一格：%s", spotParameter.Name)
		assert.Equal(t, spotParameter, contractParameter)
	}

	for _, contractOnlyParameter := range []string{"leverage", "tradingMode"} {
		parameter, isDeclared := strategyBacktest.Parameter(contractOnlyParameter)
		require.Truef(t, isDeclared, "合約重演要有這一格：%s", contractOnlyParameter)
		assert.NotEmpty(t, parameter.Description)
	}
}

const aSpotReportReply = `{"id":40,"status":"succeeded","result":{"summary":{"totalReturnRate":0.1}}}`

const aContractReportReply = `{"id":41,"status":"succeeded","result":{"summary":{"totalReturnRate":0.1,"liquidationExitCount":0}}}`

// The contract script backtest says how a contract account is backtested, the other one points
// to it, and the figures an assistant would otherwise misread are explained on the result.
func TestTools_BothContractBacktestsSayHowTheContractAccountIsBacktested(t *testing.T) {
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
func TestTools_TheSpotBacktestsTakeNoneOfTheContractParameters(t *testing.T) {
	assistant := newAssistant(t)
	for _, toolName := range []string{
		"trading_backtest_strategy_script",
		"trading_backtest_trading_strategy",
	} {
		t.Run(toolName, func(t *testing.T) {
			_, isDeclared := assistant.Tool(t, toolName).Parameter("leverage")
			assert.False(t, isDeclared)
		})
	}
}

// Slippage is one parameter, declared once and shared word for word by every backtest, spot and contract.
func TestTools_EveryBacktestDeclaresTheSameSingleSlippageParameter(t *testing.T) {
	assistant := newAssistant(t)
	spotParameter, isDeclared := assistant.Tool(t, "trading_backtest_strategy_script").Parameter("slippagePercentage")
	require.True(t, isDeclared)

	for _, toolName := range []string{
		"trading_backtest_trading_strategy",
		"trading_backtest_contract_strategy_script",
		"trading_backtest_contract_trading_strategy",
	} {
		t.Run(toolName, func(t *testing.T) {
			declaredCount := 0
			for _, parameter := range assistant.Tool(t, toolName).Parameters {
				if parameter.Name == "slippagePercentage" {
					declaredCount++
					assert.Equal(t, spotParameter, parameter)
				}
			}
			assert.Equal(t, 1, declaredCount)
		})
	}
}

// Each contract backtest says which kind of script or trading strategy gets it refused,
// and where that one goes instead.
func TestTools_TheContractBacktestsSayWhatTheyRefuseAndWhereItGoes(t *testing.T) {
	assistant := newAssistant(t)
	assert.Contains(t, assistant.Tool(t, "trading_backtest_contract_strategy_script").Description,
		"吃 K 線的用 trading_backtest_strategy_script")
	assert.Contains(t, assistant.Tool(t, "trading_backtest_contract_trading_strategy").Description,
		"吃 K 線的用 trading_backtest_trading_strategy")
}

func TestTools_BacktestToolsSayEachRunSeesOnlyItsLookback(t *testing.T) {
	assert.Contains(t, newAssistant(t).Tool(t, "trading_backtest_strategy_script").Description,
		"每一格只看得到腳本宣告的最大回看根數，指標需要幾根就宣告多大")
}
