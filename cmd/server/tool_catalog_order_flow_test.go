package main

import (
	"encoding/json"
	"testing"

	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/domains"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Each kind is pinned next to what it is, so swapping two definitions fails rather than passes.
func TestEveryParameterBoxNamesTheFourKindsTheSameWay(t *testing.T) {
	instructions := serverInstructions(t)
	for _, phrase := range []string{
		"lookbackCount（大於零整數，系統取最大值決定回看根數）、number、",
		"boolean（0 否、非零是）",
		"orderFlowPriceStep（訂單流價位寬度，最細 0.00000001，只限合約且至多一個）",
		`parameters：[{"name":…,"kind":…,"defaultValue":…}]`,
	} {
		assert.Contains(t, instructions, phrase)
	}

	for _, abilityName := range []string{
		"trading_create_strategy_script", "trading_update_strategy_script",
		"trading_calculate_indicator", "trading_calculate_contract_indicator",
		"trading_backtest_strategy_script", "trading_backtest_contract_strategy_script",
	} {
		box, hasBox := boxNamed(abilityNamed(t, abilityName), "parameters")
		require.True(t, hasBox, abilityName)

		assert.Contains(t, box.Description, "旋鈕（見系統說明）", abilityName)
		assert.NotContains(t, box.Description, "只有兩種", abilityName)
	}
}

// Only a run takes this time's values, so only a run has a box for them.
func TestOnlyARunsParameterBoxTalksAboutThisTimesValues(t *testing.T) {
	for abilityName, takesValues := range map[string]bool{
		"trading_create_strategy_script": false, "trading_update_strategy_script": false,
		"trading_calculate_indicator": true, "trading_calculate_contract_indicator": true,
		"trading_backtest_strategy_script": true, "trading_backtest_contract_strategy_script": true,
	} {
		_, hasValuesBox := boxNamed(abilityNamed(t, abilityName), "parameterValues")
		assert.Equal(t, takesValues, hasValuesBox, abilityName)
		box, hasBox := boxNamed(abilityNamed(t, abilityName), "parameters")
		require.True(t, hasBox, abilityName)
		assert.NotContains(t, box.Description, "parameterValues", abilityName)
	}
	assert.Contains(t, serverInstructions(t), `parameterValues：[{"name":…,"value":…}]`)
}

func TestTheContractScriptNoteNamesTheFootprint(t *testing.T) {
	for _, phrase := range []string{
		"Footprint（**訂單流足跡**，indicator.Footprint：PriceStep 價位寬度、Levels 一串 indicator.PriceLevel",
		"Price、BuyVolume（買方主動吃單）、SellVolume（賣方主動吃單）、TradeCount，價位由低到高",
		"Delta 買賣差、PointOfControl 成交最多的價位，平手取低",
		"**訂單流足跡要先宣告一個 kind 為 orderFlowPriceStep 的參數才有**，沒宣告時整份是空的",
		// Remembered in memory only, so a repeat can still be slow.
		"訂單流**不存進資料庫**",
		"重啟、或請求落在另一台分身上時會重拿",
	} {
		assert.Contains(t, contractKCandleScriptNote, phrase)
	}
	assert.NotContains(t, contractKCandleScriptNote, "每次現拿")
}

func TestTheOrderFlowReachIsExplainedWhereverItCanRefuse(t *testing.T) {
	canonical := abilityNamed(t, "trading_backtest_contract_strategy_script").Description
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

	for _, abilityName := range []string{
		"trading_create_strategy_script", "trading_calculate_contract_indicator",
		"trading_backtest_contract_trading_strategy", "trading_create_strategy_bot",
	} {
		description := abilityNamed(t, abilityName).Description
		assert.Contains(t, description, "訂單流", abilityName)
		assert.Contains(t, description, "trading_backtest_contract_strategy_script", abilityName)
	}
	assert.Contains(t, readingHintOf(t, "trading_update_strategy_bot", aStrategyBotReply), "orderFlowRefused 是訂單流超過上限")
}

func TestAnOrderFlowPriceStepIsForwardedUntouched(t *testing.T) {
	declared := `[{"name":"寬","kind":"orderFlowPriceStep","defaultValue":0.5}]`

	request, buildError := apiToolNamed(t, "trading_create_strategy_script").
		BuildRequest(domains.NewToolArgumentsDomain(map[string]json.RawMessage{
			"name":           json.RawMessage(`"足跡"`),
			"script":         json.RawMessage(`"package main"`),
			"marketDataKind": json.RawMessage(`"contractKCandle"`),
			"parameters":     json.RawMessage(declared),
		}))

	require.NoError(t, buildError)
	sentBody := map[string]json.RawMessage{}
	require.NoError(t, json.Unmarshal(request.Body, &sentBody))
	assert.JSONEq(t, declared, string(sentBody["parameters"]))
}

// The comparison refuses nothing up front and offers no stretch to change, so it gets its own words.
func TestTheTradeComparisonSaysWhereAnOrderFlowLimitShowsUp(t *testing.T) {
	description := abilityNamed(t, "trading_compare_contract_trades_with_backtest").Description

	assert.Contains(t, description, "期間由實單決定")
	assert.Contains(t, description, "用了訂單流而超過 31 天時那一列會說出原因，只能改那份交易策略")
}
