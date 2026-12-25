package tradejournal

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

var everySpotTradeJournalTool = []string{
	"trading_record_spot_trade",
	"trading_add_spot_trade_fill",
	"trading_update_spot_trade_fill",
	"trading_remove_spot_trade_fill",
	"trading_update_spot_trade_plan",
	"trading_add_spot_trade_note",
	"trading_write_spot_trade_review",
	"trading_set_spot_trade_setup_tags",
	"trading_list_spot_trades",
	"trading_get_spot_trade",
	"trading_delete_spot_trade",
	"trading_get_spot_trade_statistics",
	"trading_compare_spot_trades_with_backtest",
}

func buildTradeJournalRequest(
	t *testing.T,
	toolName string,
	parameters map[string]json.RawMessage,
) apitool.TradingServiceRequestVo {
	t.Helper()

	request, err := newAssistant(t).RequestOf(t, toolName, parameters)
	require.NoError(t, err)

	return request
}

func TestTools_EverySpotToolAsksTheRightWayAtTheRightAddress(t *testing.T) {
	assistant := newAssistant(t)
	testCases := []struct {
		toolName     string
		expectedVerb apitool.RequestVerb
		expectedPath string
	}{
		{"trading_record_spot_trade", apitool.RequestVerbSubmit, "/spot-trade-records"},
		{"trading_add_spot_trade_fill", apitool.RequestVerbSubmit, "/spot-trade-records/7/fills"},
		{"trading_update_spot_trade_fill", apitool.RequestVerbReplace, "/spot-trade-records/7/fills/3"},
		{"trading_remove_spot_trade_fill", apitool.RequestVerbRemove, "/spot-trade-records/7/fills/3"},
		{"trading_update_spot_trade_plan", apitool.RequestVerbReplace, "/spot-trade-records/7/plan"},
		{"trading_add_spot_trade_note", apitool.RequestVerbSubmit, "/spot-trade-records/7/notes"},
		{"trading_write_spot_trade_review", apitool.RequestVerbReplace, "/spot-trade-records/7/review"},
		{"trading_set_spot_trade_setup_tags", apitool.RequestVerbReplace, "/spot-trade-records/7/setup-tags"},
		{"trading_list_spot_trades", apitool.RequestVerbRead, "/spot-trade-records"},
		{"trading_get_spot_trade", apitool.RequestVerbRead, "/spot-trade-records/7"},
		{"trading_delete_spot_trade", apitool.RequestVerbRemove, "/spot-trade-records/7"},
		{"trading_get_spot_trade_statistics", apitool.RequestVerbRead, "/spot-trade-records/statistics"},
		{"trading_compare_spot_trades_with_backtest", apitool.RequestVerbRead, "/trading-strategies/7/spot-trade-comparison"},
	}
	require.Len(t, testCases, len(everySpotTradeJournalTool))

	for _, testCase := range testCases {
		t.Run(testCase.toolName, func(t *testing.T) {
			filledIn := assistant.EveryArgument()
			filledIn["id"] = json.RawMessage(`"7"`)
			filledIn["fillId"] = json.RawMessage(`"3"`)

			request := buildTradeJournalRequest(t, testCase.toolName, filledIn)

			assert.Equal(t, testCase.expectedVerb, request.Verb)
			assert.Equal(t, testCase.expectedPath, request.Path)
		})
	}
}

func TestTools_RecordingASpotTradeSendsTheFirstBuyNested(t *testing.T) {
	request := buildTradeJournalRequest(t, "trading_record_spot_trade", map[string]json.RawMessage{
		"symbol":       json.RawMessage(`"2330"`),
		"firstBuyFill": json.RawMessage(`{"price":"1050","quantity":"1000"}`),
		"plan":         json.RawMessage(`{"plannedStopLossPrice":"1000"}`),
	})

	assert.JSONEq(t,
		`{"symbol":"2330","firstBuyFill":{"price":"1050","quantity":"1000"},"plan":{"plannedStopLossPrice":"1000"}}`,
		string(request.Body))
}

func TestTools_ASpotTradeOffersNoDirectionAndNoLeverage(t *testing.T) {
	assistant := newAssistant(t)
	for _, toolName := range everySpotTradeJournalTool {
		for _, forbiddenParameter := range []string{"direction", "leverage", "liquidity"} {
			_, isDeclared := assistant.Tool(t, toolName).Parameter(forbiddenParameter)
			assert.False(t, isDeclared, "%s 不該有 %s", toolName, forbiddenParameter)
		}
	}
}

func TestTools_EachSpotToolRequiresOnlyWhatTheTradingServiceRequires(t *testing.T) {
	assistant := newAssistant(t)
	testCases := []struct {
		toolName     string
		requiredness map[string]bool
	}{
		{"trading_record_spot_trade", map[string]bool{
			"symbol": true, "firstBuyFill": true, "plan": false, "tradingStrategyId": false, "setupTagIds": false,
		}},
		{"trading_add_spot_trade_fill", map[string]bool{
			"id": true, "kind": true, "price": true, "quantity": true, "filledAt": false, "fee": false,
		}},
		{"trading_update_spot_trade_fill", map[string]bool{
			"id": true, "fillId": true, "kind": true, "price": true, "quantity": true, "filledAt": false, "fee": false,
		}},
		{"trading_remove_spot_trade_fill", map[string]bool{"id": true, "fillId": true}},
		{"trading_update_spot_trade_plan", map[string]bool{
			"id": true, "plannedStopLossPrice": false, "plannedTakeProfitPrice": false, "entryReason": false, "confidence": false,
		}},
		{"trading_add_spot_trade_note", map[string]bool{"id": true, "content": true}},
		{"trading_write_spot_trade_review", map[string]bool{
			"id": true, "executionScore": true, "wentWell": false, "wentWrong": false, "nextTime": false, "mistakeTagIds": false,
		}},
		{"trading_set_spot_trade_setup_tags", map[string]bool{"id": true, "setupTagIds": true}},
		{"trading_list_spot_trades", map[string]bool{
			"status": false, "symbol": false, "market": false, "period": false, "limit": false,
		}},
		{"trading_get_spot_trade", map[string]bool{"id": true}},
		{"trading_delete_spot_trade", map[string]bool{"id": true}},
		{"trading_get_spot_trade_statistics", map[string]bool{"period": false}},
		{"trading_compare_spot_trades_with_backtest", map[string]bool{"id": true}},
	}
	require.Len(t, testCases, len(everySpotTradeJournalTool))

	for _, testCase := range testCases {
		t.Run(testCase.toolName, func(t *testing.T) {
			tool := assistant.Tool(t, testCase.toolName)
			require.Len(t, tool.Parameters, len(testCase.requiredness), "宣告了沒被釘住的欄位")
			for parameterName, isRequired := range testCase.requiredness {
				parameter, isDeclared := tool.Parameter(parameterName)

				require.True(t, isDeclared, parameterName)
				assert.Equal(t, isRequired, parameter.IsRequired, parameterName)
			}
		})
	}
}

func TestTools_EverySpotToolSaysWhatWillGetItRefusedAndWhatToDo(t *testing.T) {
	assistant := newAssistant(t)
	testCases := []struct {
		toolName        string
		requiredPhrases []string
	}{
		{"trading_record_spot_trade", []string{
			"只有先買後賣，沒有做空與槓桿", "同一標的已有持有中會被拒絕", "trading_add_spot_trade_fill", "說出編號與時間",
			"多筆依序送", "中途被拒就停下",
		}},
		{"trading_add_spot_trade_fill", []string{"賣出超過持有會被拒絕", "已平倉", "說出淨損益", "寫檢討"}},
		{"trading_update_spot_trade_fill", []string{"整筆取代", "平倉後已鎖定", "刪除重記"}},
		{"trading_remove_spot_trade_fill", []string{"持有中交易", "不能刪到沒有買進"}},
		{"trading_update_spot_trade_plan", []string{"整份取代", "平倉後已鎖定", "trading_add_spot_trade_note"}},
		{"trading_add_spot_trade_note", []string{"任何狀態都能加"}},
		{"trading_write_spot_trade_review", []string{"平倉後才能寫", "寫或改", "整份取代"}},
		{"trading_set_spot_trade_setup_tags", []string{"整組取代", "空陣列即全部拿掉"}},
		{"trading_list_spot_trades", []string{"預設最近 20 筆", "由新到舊", "說出總數", "status=closed"}},
		{"trading_get_spot_trade", []string{"算不出來的項目照原話說", "不要說成 0"}},
		{"trading_delete_spot_trade", []string{"刪除前必須先向使用者確認是哪一筆", "不要猜", "全部紀錄"}},
		{"trading_get_spot_trade_statistics", []string{"台股與加密貨幣分兩組", "金額不跨幣別加總", "以幾筆計", "不是 0%", "只計期間內平倉"}},
		{"trading_compare_spot_trades_with_backtest", []string{"重演不計成本", "需要時間", "實盤照常", "不要立刻重送"}},
	}
	require.Len(t, testCases, len(everySpotTradeJournalTool))

	for _, testCase := range testCases {
		t.Run(testCase.toolName, func(t *testing.T) {
			description := assistant.Tool(t, testCase.toolName).Description
			for _, phrase := range testCase.requiredPhrases {
				assert.Contains(t, description, phrase)
			}
		})
	}
}

func TestTools_SpotQuantitiesPricesAndFeesSayWhatTheAssistantMustKnow(t *testing.T) {
	assistant := newAssistant(t)
	for _, toolName := range []string{"trading_add_spot_trade_fill", "trading_update_spot_trade_fill"} {
		for _, phrase := range []string{"台股以股計、須為整數", "1,000 股", "請他確認"} {
			assert.Contains(t, assistant.ParameterDescription(t, toolName, "quantity"), phrase, toolName)
		}
		for _, phrase := range []string{"沒說即 0", "併入證交稅"} {
			assert.Contains(t, assistant.ParameterDescription(t, toolName, "fee"), phrase, toolName)
		}
		assert.Contains(t, assistant.ParameterDescription(t, toolName, "price"), "不是機器人參考價；沒說先問他", toolName)
		assert.Contains(t, assistant.ParameterDescription(t, toolName, "filledAt"), "省略即以現在記下；回覆後說出時間請他確認", toolName)
	}

	firstBuyFill := assistant.ParameterDescription(t, "trading_record_spot_trade", "firstBuyFill")
	for _, phrase := range []string{"台股以股計、須為整數", "沒說即 0", "使用者說的實際買進價", `"kind":"buy"`} {
		assert.Contains(t, firstBuyFill, phrase)
	}
}

func TestTools_ASpotPlanSaysWhichSideTheStopBelongsOn(t *testing.T) {
	assistant := newAssistant(t)
	testCases := []struct {
		toolName      string
		parameterName string
	}{
		{"trading_update_spot_trade_plan", "plannedStopLossPrice"},
		{"trading_record_spot_trade", "plan"},
	}

	for _, testCase := range testCases {
		assert.Contains(t, assistant.ParameterDescription(t, testCase.toolName, testCase.parameterName), "低於第一筆買進價", testCase.toolName)
	}
}

func TestTools_ASpotTradeFollowsOnlyASpotStrategy(t *testing.T) {
	request := buildTradeJournalRequest(t, "trading_record_spot_trade", map[string]json.RawMessage{
		"symbol":            json.RawMessage(`"2330"`),
		"firstBuyFill":      json.RawMessage(`{"price":"1050","quantity":"1000"}`),
		"tradingStrategyId": json.RawMessage(`5`),
	})

	assert.Contains(t, string(request.Body), `"tradingStrategyId":5`)
}

func TestTools_ASpotStrategyParameterSaysOnlyASpotStrategyFits(t *testing.T) {
	assistant := newAssistant(t)
	for _, phrase := range []string{"須為使用者自己的、同一種行情", "不給即自行判斷"} {
		assert.Contains(t, assistant.ParameterDescription(t, "trading_record_spot_trade", "tradingStrategyId"), phrase)
	}
	assistant.AssertRefusalReaches(t, "trading_record_spot_trade", "只能指名 K 線（現貨）交易策略")
}

func TestTools_SpotDefaultsAreLeftToTheTradingService(t *testing.T) {
	testCases := []struct {
		name            string
		toolName        string
		givenParameters map[string]json.RawMessage
		expectedQuery   map[string]string
		absentFromBody  []string
	}{
		{"listing sends no query of its own", "trading_list_spot_trades", map[string]json.RawMessage{}, map[string]string{}, nil},
		{"listing forwards only what was given", "trading_list_spot_trades", map[string]json.RawMessage{
			"market": json.RawMessage(`"taiwanStock"`),
			"status": json.RawMessage(`"closed"`),
		}, map[string]string{"market": "taiwanStock", "status": "closed"}, nil},
		{"statistics leave the period to the service", "trading_get_spot_trade_statistics", map[string]json.RawMessage{}, map[string]string{}, nil},
		{"a sell without fee or time leaves both to the service", "trading_add_spot_trade_fill", map[string]json.RawMessage{
			"id":       json.RawMessage(`"41"`),
			"kind":     json.RawMessage(`"sell"`),
			"price":    json.RawMessage(`"1120"`),
			"quantity": json.RawMessage(`"600"`),
		}, map[string]string{}, []string{"fee", "filledAt"}},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			request := buildTradeJournalRequest(t, testCase.toolName, testCase.givenParameters)

			if len(testCase.expectedQuery) == 0 {
				assert.Empty(t, request.Query)
			} else {
				assert.Equal(t, testCase.expectedQuery, request.Query)
			}
			for _, absentKey := range testCase.absentFromBody {
				assert.NotContains(t, string(request.Body), absentKey)
			}
		})
	}
	assert.Contains(t, newAssistant(t).ParameterDescription(t, "trading_get_spot_trade_statistics", "period"), "省略即最近 30 天")
}

func TestTools_NoSpotToolLetsTheAssistantNameAnOwner(t *testing.T) {
	assistant := newAssistant(t)
	for _, toolName := range everySpotTradeJournalTool {
		for _, parameter := range assistant.Tool(t, toolName).Parameters {
			assert.NotContains(t, strings.ToLower(parameter.Name), "owner", toolName)
			assert.NotContains(t, strings.ToLower(parameter.Name), "user", toolName)
		}
	}
}

func TestTools_OnlyTheSpotBacktestComparisonWaitsLikeABacktest(t *testing.T) {
	assistant := newAssistant(t)
	for _, toolName := range everySpotTradeJournalTool {
		filledIn := assistant.EveryArgument()
		filledIn["id"] = json.RawMessage(`"7"`)
		filledIn["fillId"] = json.RawMessage(`"3"`)

		request := buildTradeJournalRequest(t, toolName, filledIn)

		if toolName == "trading_compare_spot_trades_with_backtest" {
			assert.Equal(t, 300*time.Second, request.ResponseWaitLimit)
			continue
		}
		assert.Zero(t, request.ResponseWaitLimit, toolName)
	}
}

func TestTools_AFeeTheUserGaveIsForwardedAsGiven(t *testing.T) {
	request := buildTradeJournalRequest(t, "trading_add_spot_trade_fill", map[string]json.RawMessage{
		"id":       json.RawMessage(`"41"`),
		"kind":     json.RawMessage(`"sell"`),
		"price":    json.RawMessage(`"1120"`),
		"quantity": json.RawMessage(`"600"`),
		"fee":      json.RawMessage(`"1983"`),
	})

	assert.JSONEq(t, `{"kind":"sell","price":"1120","quantity":"600","fee":"1983"}`, string(request.Body))
}
