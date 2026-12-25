package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

// everyAbilityTheTradingServiceOffers is this connector's promise written down.
//
// The trading service's own chat assistant is deliberately absent, and this list is
// where that decision is enforced: adding it back turns this test red, which is the
// point. One AI must not be able to spend another AI's budget on its own initiative.
//
// It is a literal list rather than something derived from the catalogue, which is the
// only way it can catch anything: a list read out of the thing it is checking agrees
// with it by construction. When the trading service gains an endpoint, this list gains
// a line and goes red until the catalogue gains one too — which is exactly the moment
// somebody should be told.
var everyAbilityTheTradingServiceOffers = map[string]bool{
	// 系統
	"trading_health": true,
	// 帳號（建立帳號與登入在交易服務的網站上做）
	"trading_get_current_user": true,
	"trading_change_password":  true,
	// 行情
	"trading_create_k_candle":           true,
	"trading_list_k_candles":            true,
	"trading_get_k_candle_series":       true,
	"trading_get_k_candle":              true,
	"trading_update_k_candle":           true,
	"trading_delete_k_candle":           true,
	"trading_backfill_k_candles":        true,
	"trading_sync_k_candle_history":     true,
	"trading_get_k_candle_history_sync": true,
	"trading_peek_live_k_candle":        true,
	// 交易標的
	"trading_list_trading_symbols":  true,
	"trading_add_to_watchlist":      true,
	"trading_remove_from_watchlist": true,
	// 永續合約（自成一條路，與現貨互不相干）
	"trading_create_contract_k_candle":               true,
	"trading_list_contract_k_candles":                true,
	"trading_get_contract_k_candle_series":           true,
	"trading_get_contract_k_candle":                  true,
	"trading_update_contract_k_candle":               true,
	"trading_delete_contract_k_candle":               true,
	"trading_backfill_contract_k_candles":            true,
	"trading_sync_contract_k_candle_history":         true,
	"trading_get_contract_k_candle_history_sync":     true,
	"trading_peek_live_contract_k_candle":            true,
	"trading_list_contract_trading_symbols":          true,
	"trading_add_to_contract_watchlist":              true,
	"trading_remove_from_contract_watchlist":         true,
	"trading_list_contract_funding_rate_settlements": true,
	"trading_list_contract_position_statistics":      true,
	"trading_get_contract_maintenance_margin_tiers":  true,
	// 指標
	"trading_calculate_indicator":          true,
	"trading_calculate_contract_indicator": true,
	// 策略腳本與市集
	"trading_create_strategy_script":       true,
	"trading_list_strategy_scripts":        true,
	"trading_get_strategy_script":          true,
	"trading_update_strategy_script":       true,
	"trading_delete_strategy_script":       true,
	"trading_publish_strategy_script":      true,
	"trading_withdraw_strategy_script":     true,
	"trading_browse_marketplace":           true,
	"trading_adopt_strategy_script":        true,
	"trading_switch_strategy_script_usage": true,
	// 交易策略
	"trading_create_trading_strategy": true,
	"trading_list_trading_strategies": true,
	"trading_get_trading_strategy":    true,
	"trading_update_trading_strategy": true,
	"trading_delete_trading_strategy": true,
	// 重演
	"trading_backtest_strategy_script":  true,
	"trading_backtest_trading_strategy": true,
	// 合約重演
	"trading_backtest_contract_strategy_script":  true,
	"trading_backtest_contract_trading_strategy": true,
	// 策略機器人
	"trading_create_strategy_bot":    true,
	"trading_list_strategy_bots":     true,
	"trading_get_strategy_bot":       true,
	"trading_update_strategy_bot":    true,
	"trading_delete_strategy_bot":    true,
	"trading_start_strategy_bot":     true,
	"trading_stop_strategy_bot":      true,
	"trading_list_strategy_bot_runs": true,
	"trading_run_strategy_bot_now":   true,
	// 通知
	"trading_get_telegram_delivery":      true,
	"trading_save_telegram_delivery":     true,
	"trading_remove_telegram_delivery":   true,
	"trading_send_telegram_test_message": true,
	// 幣安交易金鑰（只讀；存入、移除與自動下單開關只在網頁上做）
	"trading_get_binance_trading_key_status": true,
	// 合約交易日誌
	"trading_record_contract_trade":                 true,
	"trading_add_contract_trade_fill":               true,
	"trading_update_contract_trade_fill":            true,
	"trading_remove_contract_trade_fill":            true,
	"trading_update_contract_trade_plan":            true,
	"trading_add_contract_trade_note":               true,
	"trading_write_contract_trade_review":           true,
	"trading_set_contract_trade_setup_tags":         true,
	"trading_list_contract_trades":                  true,
	"trading_get_contract_trade":                    true,
	"trading_delete_contract_trade":                 true,
	"trading_get_contract_trade_statistics":         true,
	"trading_compare_contract_trades_with_backtest": true,
	"trading_get_trade_journal_settings":            true,
	"trading_save_trade_journal_settings":           true,
	"trading_list_trade_tags":                       true,
	"trading_create_trade_tag":                      true,
	"trading_rename_trade_tag":                      true,
	"trading_delete_trade_tag":                      true,
	// 現貨交易日誌（與合約那本各自一組）
	"trading_record_spot_trade":                 true,
	"trading_add_spot_trade_fill":               true,
	"trading_update_spot_trade_fill":            true,
	"trading_remove_spot_trade_fill":            true,
	"trading_update_spot_trade_plan":            true,
	"trading_add_spot_trade_note":               true,
	"trading_write_spot_trade_review":           true,
	"trading_set_spot_trade_setup_tags":         true,
	"trading_list_spot_trades":                  true,
	"trading_get_spot_trade":                    true,
	"trading_delete_spot_trade":                 true,
	"trading_get_spot_trade_statistics":         true,
	"trading_compare_spot_trades_with_backtest": true,
	// 回測輪次（四件重演送出後拿它看、列、取消）
	"trading_get_backtest_run":    true,
	"trading_list_backtest_runs":  true,
	"trading_cancel_backtest_run": true,
	// 標的篩選（只有管理員能用）
	"trading_list_symbol_screening_profiles":  true,
	"trading_get_symbol_screening_profile":    true,
	"trading_create_symbol_screening_profile": true,
	"trading_update_symbol_screening_profile": true,
	"trading_delete_symbol_screening_profile": true,
	"trading_submit_symbol_screening_run":     true,
	"trading_list_symbol_screening_runs":      true,
	"trading_get_symbol_screening_run":        true,
	"trading_cancel_symbol_screening_run":     true,
	// 看盤繪圖（只能動助手畫的；整份存回只限網頁）
	"trading_get_chart_drawings":    true,
	"trading_add_chart_drawings":    true,
	"trading_remove_chart_drawings": true,
}

func TestTheCatalogueCoversEveryThingTheTradingServiceOffersAndNothingElse(t *testing.T) {
	offeredNames := map[string]bool{}
	for _, apiTool := range newAssistant(t).Tools() {
		offeredNames[apiTool.Name] = true
	}

	assert.Equal(t, everyAbilityTheTradingServiceOffers, offeredNames)
}

func TestNoTwoAbilitiesShareAName(t *testing.T) {
	catalog := newAssistant(t).Tools()

	seenNames := map[string]bool{}
	for _, apiTool := range catalog {
		require.False(t, seenNames[apiTool.Name],
			"兩件事同名時，後放的會安靜地蓋掉先放的：%s", apiTool.Name)
		seenNames[apiTool.Name] = true
	}
}

func TestEveryAbilityTellsTheAssistantWhatItIsForAndWhatEachBoxMeans(t *testing.T) {
	for _, apiTool := range newAssistant(t).Tools() {
		assert.NotEmpty(t, apiTool.Description,
			"沒有說明的能力，助理只能靠名字猜：%s", apiTool.Name)

		for _, parameter := range apiTool.Parameters {
			assert.NotEmpty(t, parameter.Description,
				"沒有說明的欄位，助理會一直填錯：%s 的 %s", apiTool.Name, parameter.Name)
			assert.NotEmpty(t, parameter.Kind,
				"沒有型別的欄位，助理送什麼都可能：%s 的 %s", apiTool.Name, parameter.Name)
		}
	}
}

func TestEveryAbilityRefusesAValueThatWouldNameSomethingElseInItsAddress(t *testing.T) {
	const marker = "in-the-address"
	const missing = "必填欄位沒有填："
	const unfit = "放進網址的欄位不能是「.」或「..」，也不能含有「/」："
	refusalsPerValue := map[string]string{
		`null`: missing, `""`: missing,
		`"."`: unfit, `".."`: unfit, `"/"`: unfit, `"a/b"`: unfit, `"../watchlist"`: unfit, `"\u002e\u002e"`: unfit,
	}
	checkedParameterCount := 0
	for _, apiTool := range newAssistant(t).Tools() {
		parameters := apiTool.Parameters
		for _, parameter := range parameters {
			filledIn := map[string]json.RawMessage{}
			for _, other := range parameters {
				filledIn[other.Name] = json.RawMessage(`1`)
			}
			filledIn[parameter.Name] = json.RawMessage(`"` + marker + `"`)
			request, err := apiTool.RequestFrom(t, filledIn)
			require.NoError(t, err)
			if !strings.Contains(request.Path, marker) {
				continue
			}

			checkedParameterCount++
			for value, refusal := range refusalsPerValue {
				filledIn[parameter.Name] = json.RawMessage(value)
				_, err = apiTool.RequestFrom(t, filledIn)
				assert.EqualError(t, err, refusal+parameter.Name, "%s with %s", apiTool.Name, value)
			}
		}
	}

	assert.NotZero(t, checkedParameterCount)
}

func TestOnlyWatchingAnAbilityStaysOnTheLine(t *testing.T) {
	for _, apiTool := range newAssistant(t).Tools() {
		request, err := apiTool.RequestFrom(t, nil)
		if err != nil {
			continue
		}

		if apiTool.Name == "trading_peek_live_k_candle" || apiTool.Name == "trading_peek_live_contract_k_candle" {
			assert.Equal(t, 10*time.Second, request.LiveUpdateWaitLimit)
			continue
		}

		assert.Zero(t, request.LiveUpdateWaitLimit,
			"只有「看一眼即時更新」該停在線上：%s", apiTool.Name)
	}
}

// TestNoAbilityLetsOneAssistantSpendAnothersBudget is a guard on a boundary, not a
// spelling check.
//
// The trading service has its own chat assistant, and relaying it would be trivial —
// three more entries in the catalogue. It is left out because an assistant that can
// call an assistant can run up a token bill with nobody in between deciding it was
// worth it, and each of those calls is minutes long and costs real money.
//
// The person can still use that assistant directly. What must not exist is a model's
// ability to reach for it unprompted, so this checks that no such entry has quietly
// come back.
func TestNoAbilityLetsOneAssistantSpendAnothersBudget(t *testing.T) {
	for _, apiTool := range newAssistant(t).Tools() {
		assert.NotContains(t, apiTool.Name, "assistant",
			"外掛不代 AI 去問另一個 AI：%s", apiTool.Name)
		assert.NotContains(t, apiTool.Name, "chat",
			"外掛不代 AI 去問另一個 AI：%s", apiTool.Name)
	}
}

// This parameter is the only one in the catalogue whose contents the trading service does
// not police: the plan arrives as opaque JSON, so what the connector forwards is
// whatever the assistant put inside it. Figures with no capital read as no plan at
// all, and the cost lands on whoever reads the message — so its description is the
// only guard there is, and every sentence in it is asserted rather than trusted.
func TestWritingAStrategyBotSaysHowToSizeAPosition(t *testing.T) {
	assistant := newAssistant(t)
	for _, abilityName := range []string{
		"trading_create_strategy_bot",
		"trading_update_strategy_bot",
	} {
		t.Run(abilityName, func(t *testing.T) {
			positionPlan, isDeclared := assistant.Tool(t, abilityName).Parameter("positionPlan")

			require.True(t, isDeclared, "沒有這個欄位，助理組不出一台會建議部位的機器人")
			// Nested, so that "all of it or none of it" is true of the shape.
			assert.Equal(t, string(apitool.ToolParameterKindObject), positionPlan.Kind)
			// Not required: a bot that suggests nothing is an ordinary bot.
			assert.False(t, positionPlan.IsRequired)

			// The things that are accepted when wrong, and therefore have to be
			// said here.
			assert.Contains(t, positionPlan.Description, "可不給")
			assert.Contains(t, positionPlan.Description, "沒給它就沒有建議部位")
			assert.Contains(t, positionPlan.Description, "allIn（預設）")

			// Borrowing belongs to contract bots only.
			assert.Contains(t, positionPlan.Description, "leverage 只有合約機器人收（預設 1）")
			assert.NotContains(t, positionPlan.Description, "沒有槓桿這一項")
			assert.NotContains(t, positionPlan.Description, "leveragedLong")

			// **And the key is absent from the shape the assistant copies**: this plan
			// travels as opaque JSON, so the example is copied verbatim for spot bots
			// too, and a spot bot sent a multiplier is refused. The key is only shown
			// in the sentence addressed to contract bots.
			shapeExample, _, hasMarker := strings.Cut(positionPlan.Description, "capital 是整台機器人")
			require.True(t, hasMarker)
			assert.NotContains(t, shapeExample, `"leverage"`)

			// And the four figures named, so the assistant knows what to put in it.
			for _, figure := range []string{
				"capital", "sizingMode", "sizingValue",
				"stopLossPercentage", "takeProfitPercentage",
			} {
				assert.Contains(t, positionPlan.Description, figure)
			}
		})
	}
}

// The assistant's whole loop is build, backtest, read the report card, adjust, go live —
// so its most natural next step is to take rules that backtested well and hang a stop
// on them. The backtest can now count those exits, but only when asked, so this warning
// stays and points at how to ask rather than saying it cannot be done.
func TestPuttingABotLiveSaysHowToReconcileTheExits(t *testing.T) {
	description := newAssistant(t).Tool(t, "trading_create_strategy_bot").Description

	// What it must no longer claim: that a backtest never counts them.
	assert.NotContains(t, description, "從頭到尾不把止損止盈算進去")
	// What it must still refuse to let the assistant do.
	assert.Contains(t, description, "止損止盈上線前先用回測對過")
	// And the way out, named, because "go and reconcile it" without the parameter names is
	// advice the assistant cannot act on.
	assert.Contains(t, description, "stopLossPercentage")
	assert.Contains(t, description, "takeProfitPercentage")
}

// Every other parameter on a bot is untouched: this slice adds one and changes none.
func TestWritingAStrategyBotStillAsksForEverythingItAlwaysDid(t *testing.T) {
	create := newAssistant(t).Tool(t, "trading_create_strategy_bot")

	for _, boxName := range []string{
		"name", "symbols", "tradingStrategyId", "triggerIntervalMinutes",
	} {
		box, isDeclared := create.Parameter(boxName)

		require.True(t, isDeclared, boxName)
		assert.True(t, box.IsRequired, "這一欄本來就是必填：%s", boxName)
	}
}

func TestBothTradingStrategyWritesSayOnlyOnesOwnScriptsMayBeNamed(t *testing.T) {
	assistant := newAssistant(t)
	for _, abilityName := range []string{"trading_create_trading_strategy", "trading_update_trading_strategy"} {
		assert.Contains(t, assistant.ParameterDescription(t, abilityName, "signalSources"), "只能指名你自己的（含市集副本）", abilityName)
	}
	// How somebody else's script becomes one of those copies.
	assert.Contains(t, assistant.Tool(t, "trading_adopt_strategy_script").Description, "複製一份給你")
}

func TestTheCatalogStaysWithinPayloadSizeBudgets(t *testing.T) {
	listed := newAssistant(t).List(t)

	encodedList, err := json.Marshal(listed)
	require.NoError(t, err)

	gzipped := bytes.Buffer{}
	gzipWriter := gzip.NewWriter(&gzipped)
	_, err = gzipWriter.Write(encodedList)
	require.NoError(t, err)
	require.NoError(t, gzipWriter.Close())

	sizeByToolName := map[string]int{}
	toolNames := []string{}
	for _, tool := range listed.Tools {
		encodedTool, err := json.Marshal(tool)
		require.NoError(t, err)
		sizeByToolName[tool.Name] = len(encodedTool)
		toolNames = append(toolNames, tool.Name)
		assert.LessOrEqualf(t, len(encodedTool), maximumSingleToolBytes,
			"單一能力超過上限：%s 是 %d bytes，上限 %d", tool.Name, len(encodedTool), maximumSingleToolBytes)
	}
	sort.Slice(toolNames, func(left, right int) bool {
		return sizeByToolName[toolNames[left]] > sizeByToolName[toolNames[right]]
	})

	instructionCharacters := utf8.RuneCountInString(serverInstructions(t))

	t.Logf("tools=%d raw=%d bytes, gzip=%d bytes, approximate tokens=%d, instructions=%d characters",
		len(listed.Tools), len(encodedList), gzipped.Len(), approximateTokensOf(string(encodedList)), instructionCharacters)
	for _, toolName := range toolNames[:10] {
		t.Logf("%5d bytes  %s", sizeByToolName[toolName], toolName)
	}

	assert.LessOrEqualf(t, len(encodedList), maximumRawToolsListBytes,
		"整份清單超過上限：%d bytes，上限 %d", len(encodedList), maximumRawToolsListBytes)
	assert.LessOrEqualf(t, gzipped.Len(), maximumGzipToolsListBytes,
		"整份清單 gzip 後超過上限：%d bytes，上限 %d", gzipped.Len(), maximumGzipToolsListBytes)
	assert.LessOrEqualf(t, instructionCharacters, maximumInstructionCharacters,
		"系統說明超過上限：%d 字，上限 %d", instructionCharacters, maximumInstructionCharacters)
}

func TestOnlyTheSixDesignatedAbilitiesCondenseTheirOwnShapesAndNeverRefusals(t *testing.T) {
	equityPoints := make([]string, 0, 250)
	for index := range 250 {
		equityPoints = append(equityPoints, fmt.Sprintf(`{"equity":"%d"}`, index))
	}
	backtestPayload := `{"summary":{},"equityCurve":[` + strings.Join(equityPoints, ",") + `]}`

	scriptListPayload := `{"mine":[{"id":1,"name":"MA","script":"package main"}],"adopted":[]}`

	botRuns := make([]string, 0, 60)
	for index := range 60 {
		botRuns = append(botRuns, fmt.Sprintf(`{"runNumber":%d}`, 60-index))
	}
	botRunsPayload := `[` + strings.Join(botRuns, ",") + `]`

	candles := make([]string, 0, 250)
	for index := range 250 {
		candles = append(candles, fmt.Sprintf(`{"openTime":"t%d","close":"%d"}`, index, index))
	}
	kCandleSeriesPayload := `{"symbol":"BTCUSDT","interval":"1h","kCandles":[` + strings.Join(candles, ",") + `]}`

	brushAnchors := make([]string, 0, 30)
	for index := range 30 {
		brushAnchors = append(brushAnchors, fmt.Sprintf(`{"openTime":"t%d","price":"%d"}`, index, index))
	}
	drawingBoardPayload := `{"market":"spot","symbol":"BTCUSDT","revision":1,"drawings":[{"id":1,"kind":"brush","anchors":[` + strings.Join(brushAnchors, ",") + `]}]}`

	expectedCondensers := map[string]struct {
		payload string
		marker  string
	}{
		"trading_get_backtest_run":             {payload: backtestPayload, marker: `"equityCurvePointTotalCount":250`},
		"trading_list_strategy_scripts":        {payload: scriptListPayload, marker: `"scriptOmitted":true`},
		"trading_list_strategy_bot_runs":       {payload: botRunsPayload, marker: `"totalCount":60`},
		"trading_get_k_candle_series":          {payload: kCandleSeriesPayload, marker: `"kCandleTotalCount":250`},
		"trading_get_contract_k_candle_series": {payload: kCandleSeriesPayload, marker: `"kCandleTotalCount":250`},
		"trading_get_chart_drawings":           {payload: drawingBoardPayload, marker: `"anchorTotalCount":30`},
	}

	allPayloads := []string{
		backtestPayload, scriptListPayload, botRunsPayload, kCandleSeriesPayload, drawingBoardPayload,
	}

	foundDesignated := 0
	for _, apiTool := range newAssistant(t).Tools() {
		designated, isDesignated := expectedCondensers[apiTool.Name]
		if isDesignated {
			foundDesignated++
			succeeded := apiTool.ReplyTo(t, apitool.TradingServiceResponseVo{
				Outcome: apitool.TradingServiceSucceeded, Content: designated.payload})
			assert.Contains(t, succeeded.Content, designated.marker, apiTool.Name)

			refused := apiTool.ReplyTo(t, apitool.TradingServiceResponseVo{
				Outcome: apitool.TradingServiceRefused, Content: designated.payload})
			assert.Equal(t, designated.payload, refused.Content, "拒絕回覆絕不可精簡：%s", apiTool.Name)
			continue
		}

		for _, payload := range allPayloads {
			relayed := apiTool.ReplyTo(t, apitool.TradingServiceResponseVo{
				Outcome: apitool.TradingServiceSucceeded, Content: payload})
			assert.Equal(t, payload, relayed.Content, "未宣告精簡的能力應原封回傳：%s", apiTool.Name)
		}
	}

	assert.Equal(t, len(expectedCondensers), foundDesignated)
}
