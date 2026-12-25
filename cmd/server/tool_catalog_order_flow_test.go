package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Each kind is pinned next to what it is, so swapping two definitions fails rather than passes.
func TestToolCatalog_EveryParameterParameterNamesTheFourKindsTheSameWay(t *testing.T) {
	assistant := newAssistant(t)
	instructions := serverInstructions(t)
	for _, phrase := range []string{
		"lookbackCount（大於零整數，系統取最大值決定回看根數）、number、",
		"boolean（0 否、非零是）",
		"orderFlowPriceStep（訂單流價位寬度，最細 0.00000001，只限合約且至多一個）",
		`parameters：[{"name":…,"kind":…,"defaultValue":…}]`,
	} {
		assert.Contains(t, instructions, phrase)
	}

	for _, toolName := range []string{
		"trading_create_strategy_script", "trading_update_strategy_script",
		"trading_calculate_indicator", "trading_calculate_contract_indicator",
		"trading_backtest_strategy_script", "trading_backtest_contract_strategy_script",
	} {
		parameter, hasParameter := assistant.Tool(t, toolName).Parameter("parameters")
		require.True(t, hasParameter, toolName)

		assert.Contains(t, parameter.Description, "旋鈕（見系統說明）", toolName)
		assert.NotContains(t, parameter.Description, "只有兩種", toolName)
	}
}

// Only a run takes this time's values, so only a run has a parameter for them.
func TestToolCatalog_OnlyARunsParameterParameterTalksAboutThisTimesValues(t *testing.T) {
	assistant := newAssistant(t)
	for toolName, takesValues := range map[string]bool{
		"trading_create_strategy_script": false, "trading_update_strategy_script": false,
		"trading_calculate_indicator": true, "trading_calculate_contract_indicator": true,
		"trading_backtest_strategy_script": true, "trading_backtest_contract_strategy_script": true,
	} {
		_, hasValuesParameter := assistant.Tool(t, toolName).Parameter("parameterValues")
		assert.Equal(t, takesValues, hasValuesParameter, toolName)
		parameter, hasParameter := assistant.Tool(t, toolName).Parameter("parameters")
		require.True(t, hasParameter, toolName)
		assert.NotContains(t, parameter.Description, "parameterValues", toolName)
	}
	assert.Contains(t, serverInstructions(t), `parameterValues：[{"name":…,"value":…}]`)
}

func TestToolCatalog_TheOrderFlowReachIsExplainedWhereverItCanRefuse(t *testing.T) {
	assistant := newAssistant(t)
	canonical := assistant.Tool(t, "trading_backtest_contract_strategy_script").Description
	for _, phrase := range []string{
		"一次至多 31 個 UTC 日曆日，回看根數與暖機都算在內",
		"單格至多 1,000 價位、一次至多 2,000,000 價位",
		"暖機取宣告的最大回看根數，**沒宣告就用 200 根**",
		"交易策略則把各來源換算成最細刻度後取最大",
		"機器人沒有暖機，每個來源各算「自己的回看根數 × 刻度」，超過時那個標的停擺（orderFlowRefused）",
		"縮短區間、宣告較小的回看根數、換細一點的刻度，或放寬 orderFlowPriceStep",
	} {
		assert.Contains(t, canonical, phrase)
	}

	for _, toolName := range []string{
		"trading_create_strategy_script", "trading_calculate_contract_indicator",
		"trading_backtest_contract_trading_strategy", "trading_create_strategy_bot",
	} {
		description := assistant.Tool(t, toolName).Description
		assert.Contains(t, description, "訂單流", toolName)
		assert.Contains(t, description, "trading_backtest_contract_strategy_script", toolName)
	}
	assert.Contains(t, assistant.ReadingHintOf(t, "trading_update_strategy_bot", aStrategyBotReply), "orderFlowRefused 是訂單流超過上限")
}
