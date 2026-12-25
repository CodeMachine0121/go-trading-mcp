package main

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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
