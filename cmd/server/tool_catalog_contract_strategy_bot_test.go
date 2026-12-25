package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Reconciling a contract bot's stops points to the backtest that takes contract rules.
func TestToolCatalog_CreatingABotNamesTheBacktestEachKindReconcilesWith(t *testing.T) {
	assistant := newAssistant(t)
	description := assistant.Tool(t, "trading_create_strategy_bot").Description

	assert.Contains(t, description, "止損止盈上線前先用回測對過（帶 stopLossPercentage／takeProfitPercentage）")
	assert.Contains(t, assistant.Tool(t, "trading_backtest_trading_strategy").Description,
		"合約交易策略用 trading_backtest_contract_trading_strategy")
}
