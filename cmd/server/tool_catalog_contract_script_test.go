package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Where a contract script can go — a contract bot included — said before the assistant
// takes it there, and never rewritten into a spot one to fit a spot bot.
func TestToolCatalog_TheContractScriptNoteSaysWhereItCanGo(t *testing.T) {
	assistant := newAssistant(t)
	assert.Contains(t, assistant.Tool(t, "trading_calculate_contract_indicator").Description, "算式須收 []indicator.ContractKCandle")
	assert.Contains(t, assistant.Tool(t, "trading_backtest_contract_strategy_script").Description, "一支吃合約行情的策略腳本")
	assert.Contains(t, assistant.Tool(t, "trading_create_trading_strategy").Description, "吃合約行情的掛合約機器人")

	description := assistant.Tool(t, "trading_create_strategy_script").Description
	assert.Contains(t, description, "使用者要的是合約腳本時，不要改寫成吃 K 線的去湊")
	// The old sentences would now turn a person away from things that work.
	for _, definition := range assistant.Tools() {
		for _, outdated := range []string{
			"持倉統計只留三十天", "重演、交易策略、策略機器人還不能用它", "策略機器人目前只跑 K 線", "直接告訴他目前做不到",
		} {
			assert.NotContains(t, definition.Description, outdated, definition.Name)
		}
	}
}

// The shape of a contract bar is taught in one place only, and every other tool that has
// the assistant write or run a contract script points there: two wordings of one shape get
// a script that fits only one of them.
func TestToolCatalog_TheContractScriptShapeIsTaughtOnceInBothPlaces(t *testing.T) {
	assistant := newAssistant(t)
	for _, definition := range assistant.Tools() {
		if definition.Name != "trading_create_strategy_script" {
			assert.NotContains(t, definition.Description, "FundingSettledInBar", definition.Name)
		}
	}
	assert.Contains(t, assistant.Tool(t, "trading_create_strategy_script").Description, "FundingSettledInBar")
	assert.Contains(t, assistant.Tool(t, "trading_update_strategy_script").Description, "合約行情的欄位見 trading_create_strategy_script")
	assert.Contains(t, assistant.Tool(t, "trading_calculate_contract_indicator").Description, "算式須收 []indicator.ContractKCandle")
}
