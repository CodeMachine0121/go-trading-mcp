package tradejournal

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The comparison refuses nothing up front and offers no stretch to change, so it gets its own words.
func TestTools_TheTradeComparisonSaysWhereAnOrderFlowLimitShowsUp(t *testing.T) {
	description := newAssistant(t).Tool(t, "trading_compare_contract_trades_with_backtest").Description

	assert.Contains(t, description, "期間由實單決定")
	assert.Contains(t, description, "用了訂單流而超過 31 天時那一列會說出原因，只能改那份交易策略")
}

func TestTools_RecordingATradeSendsTheFirstEntryFillNested(t *testing.T) {
	request := buildTradeJournalRequest(t, "trading_record_contract_trade", map[string]json.RawMessage{
		"symbol":         json.RawMessage(`"BTCUSDT"`),
		"direction":      json.RawMessage(`"long"`),
		"leverage":       json.RawMessage(`"10"`),
		"firstEntryFill": json.RawMessage(`{"kind":"entry","price":"97905","quantity":"0.03"}`),
	})

	assert.JSONEq(t,
		`{"symbol":"BTCUSDT","direction":"long","leverage":"10","firstEntryFill":{"kind":"entry","price":"97905","quantity":"0.03"}}`,
		string(request.Body))
}

func TestTools_RecordingATradeRequiresOnlyWhatTheTradingServiceRequires(t *testing.T) {
	tool := newAssistant(t).Tool(t, "trading_record_contract_trade")

	for parameterName, isRequired := range map[string]bool{
		"symbol": true, "direction": true, "firstEntryFill": true,
		"leverage": false, "tradingStrategyId": false, "setupTagIds": false,
		"plan": false,
	} {
		parameter, isDeclared := tool.Parameter(parameterName)

		require.True(t, isDeclared, parameterName)
		assert.Equal(t, isRequired, parameter.IsRequired, parameterName)
	}
}

func TestTools_EachToolRequiresOnlyWhatTheTradingServiceRequires(t *testing.T) {
	assistant := newAssistant(t)
	testCases := []struct {
		toolName     string
		requiredness map[string]bool
	}{
		{"trading_add_contract_trade_fill", map[string]bool{
			"id": true, "kind": true, "price": true, "quantity": true, "filledAt": false, "liquidity": false, "fee": false,
		}},
		{"trading_update_contract_trade_fill", map[string]bool{"id": true, "fillId": true, "kind": true, "price": true, "quantity": true}},
		{"trading_update_contract_trade_plan", map[string]bool{
			"id": true, "plannedStopLossPrice": false, "plannedTakeProfitPrice": false, "entryReason": false, "confidence": false,
		}},
		{"trading_add_contract_trade_note", map[string]bool{"id": true, "content": true}},
		{"trading_write_contract_trade_review", map[string]bool{
			"id": true, "executionScore": true, "wentWell": false, "wentWrong": false, "nextTime": false, "mistakeTagIds": false,
		}},
		{"trading_set_contract_trade_setup_tags", map[string]bool{"id": true, "setupTagIds": true}},
		{"trading_list_contract_trades", map[string]bool{"status": false, "symbol": false, "period": false, "limit": false}},
		{"trading_get_contract_trade_statistics", map[string]bool{"period": false}},
		{"trading_save_trade_journal_settings", map[string]bool{"makerFeeRate": false, "takerFeeRate": false}},
		{"trading_create_trade_tag", map[string]bool{"kind": true, "name": true}},
		{"trading_rename_trade_tag", map[string]bool{"id": true, "name": true}},
	}

	for _, testCase := range testCases {
		t.Run(testCase.toolName, func(t *testing.T) {
			tool := assistant.Tool(t, testCase.toolName)
			for parameterName, isRequired := range testCase.requiredness {
				parameter, isDeclared := tool.Parameter(parameterName)

				require.True(t, isDeclared, parameterName)
				assert.Equal(t, isRequired, parameter.IsRequired, parameterName)
			}
		})
	}
}

func TestTools_RecordingATradeTellsTheAssistantWhatToReportBack(t *testing.T) {
	description := newAssistant(t).Tool(t, "trading_record_contract_trade").Description

	for _, phrase := range []string{"回覆時說出編號、開倉均價、計畫風險與時間"} {
		assert.Contains(t, description, phrase)
	}
}

func TestTools_RecordingATradeForwardsTheTradingStrategyItFollowed(t *testing.T) {
	assistant := newAssistant(t)
	request := buildTradeJournalRequest(t, "trading_record_contract_trade", map[string]json.RawMessage{
		"symbol":            json.RawMessage(`"BTCUSDT"`),
		"direction":         json.RawMessage(`"long"`),
		"firstEntryFill":    json.RawMessage(`{"price":"97905","quantity":"0.03"}`),
		"tradingStrategyId": json.RawMessage(`5`),
	})

	assert.Contains(t, string(request.Body), `"tradingStrategyId":5`)
	for _, phrase := range []string{"須為使用者自己的、同一種行情", "不給即自行判斷"} {
		assert.Contains(t, assistant.ParameterDescription(t, "trading_record_contract_trade", "tradingStrategyId"), phrase)
	}
	assistant.AssertRefusalReaches(t, "trading_record_contract_trade", "只能指名合約交易策略")
}

func TestTools_LeavingOutTheFillTimeLeavesItToTheTradingService(t *testing.T) {
	request := buildTradeJournalRequest(t, "trading_add_contract_trade_fill", map[string]json.RawMessage{
		"id":       json.RawMessage(`"27"`),
		"kind":     json.RawMessage(`"entry"`),
		"price":    json.RawMessage(`"97960"`),
		"quantity": json.RawMessage(`"0.021"`),
	})

	assert.NotContains(t, string(request.Body), "filledAt")
	assert.NotContains(t, string(request.Body), "fee")
}

func TestTools_GivenFillTimeIsForwarded(t *testing.T) {
	request := buildTradeJournalRequest(t, "trading_add_contract_trade_fill", map[string]json.RawMessage{
		"id":       json.RawMessage(`"27"`),
		"kind":     json.RawMessage(`"exit"`),
		"filledAt": json.RawMessage(`"2026-09-26T16:40:00+08:00"`),
		"price":    json.RawMessage(`"100420"`),
		"quantity": json.RawMessage(`"0.051"`),
	})

	assert.Contains(t, string(request.Body), `"filledAt":"2026-09-26T16:40:00+08:00"`)
}

func TestTools_TheFillTimeSaysNowIsTheDefaultAndHowToReportIt(t *testing.T) {
	assistant := newAssistant(t)
	for _, toolName := range []string{"trading_add_contract_trade_fill", "trading_update_contract_trade_fill"} {
		filledAt, isDeclared := assistant.Tool(t, toolName).Parameter("filledAt")

		require.True(t, isDeclared, toolName)
		assert.False(t, filledAt.IsRequired, toolName)
		for _, phrase := range []string{"省略即以現在記下", "回覆後說出時間請他確認"} {
			assert.Contains(t, filledAt.Description, phrase, toolName)
		}
	}
	assert.Contains(t, assistant.ParameterDescription(t, "trading_record_contract_trade", "firstEntryFill"), `"filledAt":"2026-09-27T14:03:00+08:00"`)
}

func TestTools_EveryPriceParameterWarnsThatAReferencePriceIsNotTheRecordedPrice(t *testing.T) {
	assistant := newAssistant(t)
	testCases := []struct {
		toolName        string
		parameterName   string
		requiredPhrases []string
	}{
		{"trading_add_contract_trade_fill", "price", []string{"使用者說的實際開倉價或平倉價，不是機器人參考價", "先問他"}},
		{"trading_update_contract_trade_fill", "price", []string{"使用者說的實際開倉價或平倉價，不是機器人參考價", "先問他"}},
		{"trading_record_contract_trade", "firstEntryFill", []string{"使用者說的實際開倉價"}},
	}

	for _, testCase := range testCases {
		for _, phrase := range testCase.requiredPhrases {
			assert.Contains(t, assistant.ParameterDescription(t, testCase.toolName, testCase.parameterName), phrase, testCase.toolName)
		}
	}
}

var everyTradeJournalTool = []string{
	"trading_record_contract_trade",
	"trading_add_contract_trade_fill",
	"trading_update_contract_trade_fill",
	"trading_remove_contract_trade_fill",
	"trading_update_contract_trade_plan",
	"trading_add_contract_trade_note",
	"trading_write_contract_trade_review",
	"trading_set_contract_trade_setup_tags",
	"trading_list_contract_trades",
	"trading_get_contract_trade",
	"trading_delete_contract_trade",
	"trading_get_contract_trade_statistics",
	"trading_compare_contract_trades_with_backtest",
	"trading_get_trade_journal_settings",
	"trading_save_trade_journal_settings",
	"trading_list_trade_tags",
	"trading_create_trade_tag",
	"trading_rename_trade_tag",
	"trading_delete_trade_tag",
}

func TestTools_EveryToolSaysWhatWillGetItRefused(t *testing.T) {
	assistant := newAssistant(t)
	testCases := []struct {
		toolName        string
		requiredPhrases []string
	}{
		{"trading_record_contract_trade", []string{
			"同一標的同一方向已有持倉中會被拒絕", "trading_add_contract_trade_fill", "多筆依序送", "中途被拒就停下",
		}},
		{"trading_add_contract_trade_fill", []string{"加倉、減倉或平倉", "減倉超過持倉會被拒絕", "先平倉", "寫檢討"}},
		{"trading_update_contract_trade_fill", []string{"整筆取代", "平倉後已鎖定", "加附註", "刪除重記"}},
		{"trading_remove_contract_trade_fill", []string{"持倉中交易", "不能刪到沒有開倉"}},
		{"trading_update_contract_trade_plan", []string{"整份取代", "平倉後已鎖定", "trading_add_contract_trade_note"}},
		{"trading_add_contract_trade_note", []string{"任何狀態都能加"}},
		{"trading_write_contract_trade_review", []string{"平倉後才能寫", "寫或改", "整份取代"}},
		{"trading_set_contract_trade_setup_tags", []string{"整組取代", "空陣列即全部拿掉"}},
		{"trading_list_contract_trades", []string{"預設最近 20 筆", "由新到舊", "說出總數", "status=closed"}},
		{"trading_get_contract_trade", []string{"不要說成 0"}},
		{"trading_delete_contract_trade", []string{"刪除前必須先向使用者確認是哪一筆", "不要猜", "全部紀錄"}},
		{"trading_get_contract_trade_statistics", []string{"只計期間內平倉", "不是 0%", "沒設止損的不計入 R"}},
		{"trading_compare_contract_trades_with_backtest", []string{"需要時間", "單列重演失敗時實盤照常", "不要立刻重送"}},
		{"trading_get_trade_journal_settings", []string{"未設定"}},
		{"trading_save_trade_journal_settings", []string{"不得為負", "合約日誌", "舊紀錄不變", "整組取代"}},
		{"trading_list_trade_tags", []string{"兩本日誌共用"}},
		{"trading_create_trade_tag", []string{"同一類不能重名", "不同類可以"}},
		{"trading_rename_trade_tag", []string{"跟著改名"}},
		{"trading_delete_trade_tag", []string{"還貼在交易上的不能刪", "說出還有幾筆"}},
	}
	require.Len(t, testCases, len(everyTradeJournalTool))

	for _, testCase := range testCases {
		t.Run(testCase.toolName, func(t *testing.T) {
			description := assistant.Tool(t, testCase.toolName).Description
			for _, phrase := range testCase.requiredPhrases {
				assert.Contains(t, description, phrase)
			}
		})
	}

	// What these no longer spell out, the trading service says itself.
	assistant.AssertRefusalReaches(t, "trading_add_contract_trade_fill", "這筆交易已經平倉，不能再加倉或減倉")
	assistant.AssertRefusalReaches(t, "trading_delete_trade_tag", "還有 3 筆交易貼著它，請先從交易上移除或改名")
}

func TestTools_TheDefaultsTheDescriptionsPromiseAreLeftToTheTradingService(t *testing.T) {
	listRequest := buildTradeJournalRequest(t, "trading_list_contract_trades", map[string]json.RawMessage{})
	assert.Empty(t, listRequest.Query)

	givenLimit := buildTradeJournalRequest(t, "trading_list_contract_trades", map[string]json.RawMessage{
		"status": json.RawMessage(`"closed"`),
		"limit":  json.RawMessage(`50`),
	})
	assert.Equal(t, map[string]string{"status": "closed", "limit": "50"}, givenLimit.Query)

	statisticsRequest := buildTradeJournalRequest(t, "trading_get_contract_trade_statistics", map[string]json.RawMessage{})
	assert.Empty(t, statisticsRequest.Query)
	assert.Contains(t, newAssistant(t).ParameterDescription(t, "trading_get_contract_trade_statistics", "period"), "省略即最近 30 天")
}

func TestTools_NoTradeJournalToolLetsTheAssistantNameAnOwner(t *testing.T) {
	assistant := newAssistant(t)
	for _, toolName := range everyTradeJournalTool {
		for _, parameter := range assistant.Tool(t, toolName).Parameters {
			assert.NotContains(t, strings.ToLower(parameter.Name), "owner", toolName)
			assert.NotContains(t, strings.ToLower(parameter.Name), "user", toolName)
		}
	}
}

func TestTools_OnlyTheBacktestComparisonWaitsLikeABacktest(t *testing.T) {
	assistant := newAssistant(t)
	for _, toolName := range everyTradeJournalTool {
		filledIn := assistant.EveryArgument()
		filledIn["id"] = json.RawMessage(`"7"`)

		request := buildTradeJournalRequest(t, toolName, filledIn)

		if toolName == "trading_compare_contract_trades_with_backtest" {
			assert.Equal(t, 300*time.Second, request.ResponseWaitLimit)
			continue
		}
		assert.Zero(t, request.ResponseWaitLimit, toolName)
	}
}

func TestTools_RecordingATradeShowsAnEntryRecordAndItsRequiredFields(t *testing.T) {
	description := newAssistant(t).ParameterDescription(t, "trading_record_contract_trade", "firstEntryFill")

	assert.Contains(t, description, `"kind":"entry"`)
	assert.Contains(t, description, "price（使用者說的實際開倉價）與 quantity 必填")
}

func TestTools_NoContractJournalToolSpeaksOfFills(t *testing.T) {
	assistant := newAssistant(t)
	for _, toolName := range everyTradeJournalTool {
		definition := assistant.Tool(t, toolName)
		assert.NotContains(t, definition.Description, "成交", toolName)
		for _, parameter := range definition.Parameters {
			assert.NotContains(t, parameter.Description, "成交", "%s 的 %s", toolName, parameter.Name)
		}
	}
}

func TestTools_ContractRecordsAreCalledByTheirPositionNames(t *testing.T) {
	assistant := newAssistant(t)
	kind := assistant.ParameterDescription(t, "trading_add_contract_trade_fill", "kind")
	for _, phrase := range []string{"開倉", "加倉", "減倉", "平倉"} {
		assert.Contains(t, kind, phrase)
	}
	assert.Contains(t, assistant.ParameterDescription(t, "trading_add_contract_trade_fill", "price"), "開倉價或平倉價")
}

func TestTools_LeavingLiquidityOutIsSaidToMeanTaker(t *testing.T) {
	assistant := newAssistant(t)
	assert.Contains(t, assistant.ParameterDescription(t, "trading_add_contract_trade_fill", "liquidity"), "taker（吃單，預設）")
	assert.Contains(t, assistant.ParameterDescription(t, "trading_record_contract_trade", "firstEntryFill"), "liquidity 省略即吃單")
}
