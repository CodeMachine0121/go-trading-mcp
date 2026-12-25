package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/domains"
	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/dto"
	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/vo"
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
	for _, apiTool := range apiToolCatalog(10*time.Second, 210*time.Second, 300*time.Second) {
		offeredNames[apiTool.Name()] = true
	}

	assert.Equal(t, everyAbilityTheTradingServiceOffers, offeredNames)
}

func TestNoTwoAbilitiesShareAName(t *testing.T) {
	catalog := apiToolCatalog(10*time.Second, 210*time.Second, 300*time.Second)

	seenNames := map[string]bool{}
	for _, apiTool := range catalog {
		require.False(t, seenNames[apiTool.Name()],
			"兩件事同名時，後放的會安靜地蓋掉先放的：%s", apiTool.Name())
		seenNames[apiTool.Name()] = true
	}
}

func TestEveryAbilityTellsTheAssistantWhatItIsForAndWhatEachBoxMeans(t *testing.T) {
	for _, apiTool := range apiToolCatalog(10*time.Second, 210*time.Second, 300*time.Second) {
		definitionDto := apiTool.ToDefinitionDto()

		assert.NotEmpty(t, definitionDto.Description,
			"沒有說明的能力，助理只能靠名字猜：%s", definitionDto.Name)

		for _, parameter := range definitionDto.Parameters {
			assert.NotEmpty(t, parameter.Description,
				"沒有說明的欄位，助理會一直填錯：%s 的 %s", definitionDto.Name, parameter.Name)
			assert.NotEmpty(t, parameter.Kind,
				"沒有型別的欄位，助理送什麼都可能：%s 的 %s", definitionDto.Name, parameter.Name)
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
	for _, apiTool := range apiToolCatalog(10*time.Second, 210*time.Second, 300*time.Second) {
		parameters := apiTool.ToDefinitionDto().Parameters
		for _, parameter := range parameters {
			filledIn := map[string]json.RawMessage{}
			for _, other := range parameters {
				filledIn[other.Name] = json.RawMessage(`1`)
			}
			filledIn[parameter.Name] = json.RawMessage(`"` + marker + `"`)
			request, buildError := apiTool.BuildRequest(domains.NewToolArgumentsDomain(filledIn))
			require.NoError(t, buildError)
			if !strings.Contains(request.Path, marker) {
				continue
			}

			checkedParameterCount++
			for value, refusal := range refusalsPerValue {
				filledIn[parameter.Name] = json.RawMessage(value)
				_, buildError = apiTool.BuildRequest(domains.NewToolArgumentsDomain(filledIn))
				assert.EqualError(t, buildError, refusal+parameter.Name, "%s with %s", apiTool.Name(), value)
			}
		}
	}

	assert.NotZero(t, checkedParameterCount)
}

func TestOnlyWatchingAnAbilityStaysOnTheLine(t *testing.T) {
	for _, apiTool := range apiToolCatalog(10*time.Second, 210*time.Second, 300*time.Second) {
		request, buildError := apiTool.BuildRequest(noFilledInBoxes())
		if buildError != nil {
			continue
		}

		if apiTool.Name() == "trading_peek_live_k_candle" || apiTool.Name() == "trading_peek_live_contract_k_candle" {
			assert.Equal(t, 10*time.Second, request.LiveUpdateWaitLimit)
			continue
		}

		assert.Zero(t, request.LiveUpdateWaitLimit,
			"只有「看一眼即時更新」該停在線上：%s", apiTool.Name())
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
	for _, apiTool := range apiToolCatalog(10*time.Second, 210*time.Second, 300*time.Second) {
		assert.NotContains(t, apiTool.Name(), "assistant",
			"外掛不代 AI 去問另一個 AI：%s", apiTool.Name())
		assert.NotContains(t, apiTool.Name(), "chat",
			"外掛不代 AI 去問另一個 AI：%s", apiTool.Name())
	}
}

// abilityNamed digs one ability out of the catalogue, so a test about one box does not
// have to walk the whole list in front of the reader.
func abilityNamed(t *testing.T, name string) dto.ToolDefinitionDto {
	t.Helper()

	for _, apiTool := range apiToolCatalog(10*time.Second, 210*time.Second, 300*time.Second) {
		if apiTool.Name() == name {
			return apiTool.ToDefinitionDto()
		}
	}

	require.FailNowf(t, "清單裡沒有這件能力", "%s", name)

	return dto.ToolDefinitionDto{}
}

func filledInArguments(values map[string]string) domains.ToolArgumentsDomain {
	arguments := map[string]json.RawMessage{}
	for name, value := range values {
		arguments[name] = json.RawMessage(value)
	}

	return domains.NewToolArgumentsDomain(arguments)
}

// boxNamed is one declared box, and whether it was declared at all.
func boxNamed(definitionDto dto.ToolDefinitionDto, name string) (dto.ToolParameterDto, bool) {
	for _, parameter := range definitionDto.Parameters {
		if parameter.Name == name {
			return parameter, true
		}
	}

	return dto.ToolParameterDto{}, false
}

// A spot replay has one set of rules, so neither spot replay offers a box for choosing
// one. The trading mode lives with both contract replays (and a contract bot says its
// trading directions instead), which are asserted in their own tests.
//
// Asserted as an absence, because a box an assistant can see is a box
// it will fill in: it would pick a mode, watch the whole call be refused, and try
// another spelling. The refusal is the trading service's; the wasted round trip is
// this catalogue's.
func TestNoAbilityOffersATradingModeToChoose(t *testing.T) {
	for _, abilityName := range []string{
		"trading_backtest_strategy_script",
		"trading_backtest_trading_strategy",
	} {
		t.Run(abilityName, func(t *testing.T) {
			ability := abilityNamed(t, abilityName)

			_, isDeclared := boxNamed(ability, "tradingMode")
			assert.False(t, isDeclared, "這個服務只重演現貨，沒有模式可挑")

			// And the old advice is gone with the box. A description still naming
			// the spellings would have the assistant telling somebody to go and
			// change a setting that no longer exists — advice that reads perfectly
			// sensibly and cannot be carried out.
			//
			// **Every box's description is read as well as the ability's own**, because
			// that is where the spellings would live.
			for _, removedSpelling := range []string{
				"longShort", "leveragedLong", "shortOnly",
			} {
				assert.NotContains(t, ability.Description, removedSpelling)
				for _, box := range ability.Parameters {
					assert.NotContainsf(t, box.Description, removedSpelling,
						"那三個拼法還留在 %s 這一格的說明裡", box.Name)
				}
			}
		})
	}
}

// The two writing abilities still ask for everything they always asked for.
//
// It is the counterweight to the absence assertion above: that one alone stays green
// on an ability whose parameter list has been emptied altogether, and an assistant
// handed a tool with no boxes cannot build anything at all.
func TestWritingATradingStrategyStillAsksForEverythingItAlwaysDid(t *testing.T) {
	for _, abilityName := range []string{
		"trading_create_trading_strategy",
		"trading_update_trading_strategy",
	} {
		t.Run(abilityName, func(t *testing.T) {
			ability := abilityNamed(t, abilityName)

			for _, boxName := range []string{
				"name", "signalSources", "buyCondition", "sellCondition",
			} {
				box, isDeclared := boxNamed(ability, boxName)

				require.Truef(t, isDeclared, "少了這一格就拼不出一份交易策略：%s", boxName)
				assert.NotEmptyf(t, box.Description, "這一格沒有說明：%s", boxName)
			}
		})
	}
}

// Everything the two replays want is shared, so there is one list and not two copies
// of the replay conditions.
func TestBothReplaysReadTheSameConditionsOutOfOneList(t *testing.T) {
	scriptReplay := abilityNamed(t, "trading_backtest_strategy_script")
	strategyReplay := abilityNamed(t, "trading_backtest_trading_strategy")

	// Every condition the trading-strategy replay declares, apart from the identifier
	// in its address, the script replay declares too — and word for word, because both
	// read it out of the same shared list. Matching only the names would pass a second
	// copy of the list that had drifted a sentence.
	for _, strategyReplayBox := range strategyReplay.Parameters {
		if strategyReplayBox.Name == "id" {
			continue
		}

		scriptReplayBox, isDeclared := boxNamed(scriptReplay, strategyReplayBox.Name)

		require.True(t, isDeclared,
			"這一欄兩支回測都要，應該還是共用的那一份：%s", strategyReplayBox.Name)
		assert.Equal(t, strategyReplayBox, scriptReplayBox,
			"這一欄在兩支上不一樣，代表共用的那一份被抄成了兩份：%s", strategyReplayBox.Name)
	}
}

// This box is the only one in the catalogue whose contents the trading service does
// not police: the plan arrives as opaque JSON, so what the connector forwards is
// whatever the assistant put inside it. Figures with no capital read as no plan at
// all, and the cost lands on whoever reads the message — so its description is the
// only guard there is, and every sentence in it is asserted rather than trusted.
func TestWritingAStrategyBotSaysHowToSizeAPosition(t *testing.T) {
	for _, abilityName := range []string{
		"trading_create_strategy_bot",
		"trading_update_strategy_bot",
	} {
		t.Run(abilityName, func(t *testing.T) {
			positionPlan, isDeclared := boxNamed(abilityNamed(t, abilityName), "positionPlan")

			require.True(t, isDeclared, "沒有這個欄位，助理組不出一台會建議部位的機器人")
			// Nested, so that "all of it or none of it" is true of the shape.
			assert.Equal(t, string(vo.ToolParameterKindObject), positionPlan.Kind)
			// Not required: a bot that suggests nothing is an ordinary bot.
			assert.False(t, positionPlan.IsRequired)

			// The things that are accepted when wrong, and therefore have to be
			// said here.
			assert.Contains(t, positionPlan.Description, "可不給")
			assert.Contains(t, positionPlan.Description, "沒給它就沒有建議部位")
			// How figures are written is a rule of every ability.
			assert.Contains(t, serverInstructions(t), "字串精確小數；*Percentage 是百分點")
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

// Both replays take the two exit distances, so they live in the shared list rather
// than being added twice. The test for belonging there is one question: does that
// endpoint actually use it.
func TestBothReplaysTakeTheSameTwoExitDistances(t *testing.T) {
	for _, abilityName := range []string{
		"trading_backtest_strategy_script",
		"trading_backtest_trading_strategy",
	} {
		t.Run(abilityName, func(t *testing.T) {
			for _, boxName := range []string{"stopLossPercentage", "takeProfitPercentage"} {
				box, isDeclared := boxNamed(abilityNamed(t, abilityName), boxName)

				require.True(t, isDeclared,
					"沒有這一欄，助手算不出一組停損的代價：%s", boxName)
				// A replay that simulates no exits is the ordinary one, and was the
				// only one until now.
				assert.False(t, box.IsRequired)
				// Money and every other exact decimal in this catalogue travels as a
				// string.
				assert.Equal(t, string(vo.ToolParameterKindString), box.Kind)
			}
		})
	}
}

// Three things about these two boxes cannot be discovered before sending, and each
// one is wrong in its own way if guessed. Leaving them out simulates nothing, so an
// assistant guessing "a sensible default stop" believes it reconciled something it
// did not. The distances are measured from the entry fill, so the pair sitting on a
// bot — same names, measured from the latest price — is accepted here and answers a
// different question. And a candle reaching both levels counts as the stop, which is
// the only one of the three that moves the numbers the *worse* way: a surprise in the
// good direction gets read as good news, one in the bad direction gets read as a bug.
func TestTheExitDistancesSayWhatCannotBeDiscoveredBySending(t *testing.T) {
	replay := abilityNamed(t, "trading_backtest_strategy_script")

	stopLoss, isDeclared := boxNamed(replay, "stopLossPercentage")
	require.True(t, isDeclared)

	assert.Contains(t, stopLoss.Description, "不給就是不模擬止損")
	assert.Contains(t, stopLoss.Description, "進場價")
	assert.Contains(t, stopLoss.Description, "同名、不同事")
	// The range is the trading service's to say.
	assertRefusalReaches(t, "trading_backtest_strategy_script", "停損距離不得超過 100%——那會讓價格變成負數")

	takeProfit, isDeclared := boxNamed(replay, "takeProfitPercentage")
	require.True(t, isDeclared)

	assert.Contains(t, takeProfit.Description, "同一根同時碰到止損與止盈算止損")
}

// A report card with the exits simulated needs one more number read off it, and the
// guide that arrives with it is the only place an assistant learns that.
func TestReplayingAScriptSaysWhyTheStopCountMatters(t *testing.T) {
	hint := readingHintOf(t, "trading_get_backtest_run", aSpotReportReply)

	assert.Contains(t, hint, "stopLossExitCount")
	// The whole sentence, so the pointer to each trade's own reason cannot be lost.
	assert.Contains(t, hint, "每筆交易的 exitReason 說它怎麼出場")
}

// The cost rates live in the shared list for the same reason the exit distances do:
// both replays take them, because a set of rules has no opinion about what its
// owner's broker charges. Sharing the list is what makes "the same on both" a fact
// rather than a rule somebody has to remember.
func TestBothReplaysTakeTheSameTwoCostRates(t *testing.T) {
	for _, abilityName := range []string{
		"trading_backtest_strategy_script",
		"trading_backtest_trading_strategy",
	} {
		t.Run(abilityName, func(t *testing.T) {
			for _, boxName := range []string{"entryCostPercentage", "exitCostPercentage"} {
				box, isDeclared := boxNamed(abilityNamed(t, abilityName), boxName)

				require.True(t, isDeclared,
					"沒有這一欄，助手每一次重演都在比一個交易免費的世界：%s", boxName)
				// A replay that pays nothing is the ordinary one, and was the only
				// one until now.
				assert.False(t, box.IsRequired)
				assert.Equal(t, string(vo.ToolParameterKindString), box.Kind)
			}
		})
	}
}

// Guessing wrong about these two is not like guessing wrong about anything else in
// this catalogue. Every other bad guess comes back as a refusal or as numbers that
// look odd; a missing cost rate comes back as **a better report card**, and nothing
// anywhere says so.
//
// Worse, the bias grows with how often the strategy trades — which ruins the one job
// the assistant is asked to do most, putting two strategies side by side. So the
// description has to name that job, not merely describe the field.
func TestTheCostRatesSayWhatCannotBeDiscoveredBySending(t *testing.T) {
	replay := abilityNamed(t, "trading_backtest_strategy_script")

	entryCost, isDeclared := boxNamed(replay, "entryCostPercentage")
	require.True(t, isDeclared)

	assert.Contains(t, entryCost.Description, "不給就是不計")
	assert.Contains(t, entryCost.Description, "偏樂觀")
	assert.Contains(t, entryCost.Description, "比較不同交易頻率時務必填")
	// The range is the trading service's to say.
	assertRefusalReaches(t, "trading_backtest_strategy_script", "進場成本率不得超過 100%——成本不會超過成交金額本身")

	exitCost, isDeclared := boxNamed(replay, "exitCostPercentage")
	require.True(t, isDeclared)

	// The one rule these two break that the exit distances keep: a blank here is not
	// "no charge", it is "the same as the entry". An assistant carrying the exit
	// distances' rule across would believe it had set up a free exit.
	assert.Contains(t, exitCost.Description, "沿用 entryCostPercentage")
	// It cannot see the person's broker, so the usual numbers have to be here.
	assert.Contains(t, exitCost.Description, "台股買 0.0855")
	assert.Contains(t, exitCost.Description, "賣 0.3855")
	assert.Contains(t, exitCost.Description, "幣安吃單各 0.1")
}

// A costed report card carries one more number and quietly changes the meaning of two
// it already had. The last of those is the expensive one: an assistant still reading
// profit as the price move will call a round trip that earned less than its fees a
// winning trade — exactly the misreading this whole change exists to remove.
func TestBothReplaysSayHowToReadACostedReportCard(t *testing.T) {
	hint := readingHintOf(t, "trading_get_backtest_run", aSpotReportReply)
	assert.Contains(t, hint, "totalTransactionCost 是總成本")
	assert.Contains(t, hint, "profit 與勝率都是扣成本後的淨額")

	// Both replays send the assistant to that one report card.
	assert.Contains(t, abilityNamed(t, "trading_backtest_strategy_script").Description, "用 trading_get_backtest_run 看結果")
	assert.Contains(t, abilityNamed(t, "trading_backtest_trading_strategy").Description, "看結果與排隊規則同 trading_backtest_strategy_script")
}

// The assistant's whole loop is build, replay, read the report card, adjust, go live —
// so its most natural next step is to take rules that backtested well and hang a stop
// on them. The replay can now count those exits, but only when asked, so this warning
// stays and points at how to ask rather than saying it cannot be done.
func TestPuttingABotLiveSaysHowToReconcileTheExits(t *testing.T) {
	description := abilityNamed(t, "trading_create_strategy_bot").Description

	// What it must no longer claim: that a replay never counts them.
	assert.NotContains(t, description, "從頭到尾不把止損止盈算進去")
	// What it must still refuse to let the assistant do.
	assert.Contains(t, description, "止損止盈上線前先用回測對過")
	// And the way out, named, because "go and reconcile it" without the box names is
	// advice the assistant cannot act on.
	assert.Contains(t, description, "stopLossPercentage")
	assert.Contains(t, description, "takeProfitPercentage")
}

// Every other box on a bot is untouched: this slice adds one and changes none.
func TestWritingAStrategyBotStillAsksForEverythingItAlwaysDid(t *testing.T) {
	create := abilityNamed(t, "trading_create_strategy_bot")

	for _, boxName := range []string{
		"name", "symbols", "tradingStrategyId", "triggerIntervalMinutes",
	} {
		box, isDeclared := boxNamed(create, boxName)

		require.True(t, isDeclared, boxName)
		assert.True(t, box.IsRequired, "這一欄本來就是必填：%s", boxName)
	}
}

// apiToolNamed is the ability itself rather than the shape an assistant reads, for
// the one question that cannot be asked of the shape: does a filled-in box actually
// leave the connector.
func apiToolNamed(t *testing.T, name string) domains.ApiToolDomain {
	t.Helper()

	for _, apiTool := range apiToolCatalog(10*time.Second, 210*time.Second, 300*time.Second) {
		if apiTool.Name() == name {
			return apiTool
		}
	}

	require.FailNowf(t, "清單裡沒有這件能力", "%s", name)

	return domains.ApiToolDomain{}
}

// **This is the mechanical half of the slice.** The connector forwards only the names
// it declares, so taking the two boxes off the list is what actually stops a borrowed
// replay leaving here — a description that merely stopped mentioning them would leave
// an assistant able to send one and watch it work.
func TestNeitherReplayTakesALeverage(t *testing.T) {
	for _, abilityName := range []string{
		"trading_backtest_strategy_script",
		"trading_backtest_trading_strategy",
	} {
		t.Run(abilityName, func(t *testing.T) {
			for _, boxName := range []string{"leverage", "maintenanceMarginRate"} {
				_, isDeclared := boxNamed(abilityNamed(t, abilityName), boxName)

				assert.False(t, isDeclared,
					"這個服務借不到錢，這一欄只會讓助手送出一個必定被拒絕的值：%s", boxName)
			}
		})
	}
}

// A multiplier the assistant sends anyway never leaves here. The connector forwards
// only what it declares, so an undeclared box is dropped — and the trading service
// would have refused it in any case.
func TestAFilledInLeverageNeverLeavesTheConnector(t *testing.T) {
	request, buildError := apiToolNamed(t, "trading_backtest_strategy_script").
		BuildRequest(domains.NewToolArgumentsDomain(map[string]json.RawMessage{
			"symbol":                json.RawMessage(`"BTCUSDT"`),
			"startTime":             json.RawMessage(`"2026-09-01T00:00:00Z"`),
			"endTime":               json.RawMessage(`"2026-09-10T00:00:00Z"`),
			"initialCapital":        json.RawMessage(`"10000"`),
			"leverage":              json.RawMessage(`"5"`),
			"maintenanceMarginRate": json.RawMessage(`"0.5"`),
		}))

	require.NoError(t, buildError)
	assert.NotContains(t, string(request.Body), "leverage")
	assert.NotContains(t, string(request.Body), "maintenanceMarginRate")
	// The conditions that are still real go out untouched, so this is not passing
	// because the body came back empty.
	assert.Contains(t, string(request.Body), `"initialCapital":"10000"`)
}

// The entry charge is taken of what was put down, because that is the whole of what a
// spot position has in the market. It used to say "exposure", which was the stake
// multiplied by a loan — and the loan is gone.
func TestTheEntryCostIsTakenOfWhatWasPutDown(t *testing.T) {
	entryCost, isDeclared := boxNamed(
		abilityNamed(t, "trading_backtest_strategy_script"), "entryCostPercentage")
	require.True(t, isDeclared)

	assert.Contains(t, entryCost.Description, "佔押下去的金額（合約為名目）")
	assert.NotContains(t, entryCost.Description, "曝險金額")
	assert.NotContains(t, entryCost.Description, "槓桿")
}

// Both spot replays say what they replay — and, just as importantly, where the rest
// went.
//
// The second half is the part an assistant cannot work out from the boxes. A missing
// box reads as "not supported yet, try another way", and the way it tries is bending
// somebody's spot strategy into a shape that produces a report card for trades they
// did not mean. So each one names the contract replay to use instead.
func TestBothReplaysSayTheyOnlyEverTradeSpot(t *testing.T) {
	testCases := []struct {
		abilityName string
		mustSay     []string
	}{
		{"trading_backtest_strategy_script", []string{
			"**現貨**行情", "只買進與賣出平倉，沒有放空、槓桿或交易模式", "改用 trading_backtest_contract_strategy_script",
		}},
		{"trading_backtest_trading_strategy", []string{
			"只重演現貨", "放空、槓桿或合約交易策略用 trading_backtest_contract_trading_strategy",
		}},
	}

	for _, testCase := range testCases {
		t.Run(testCase.abilityName, func(t *testing.T) {
			ability := abilityNamed(t, testCase.abilityName)

			for _, phrase := range testCase.mustSay {
				assert.Contains(t, ability.Description, phrase)
			}
			for _, boxName := range []string{"tradingMode", "leverage"} {
				_, isDeclared := boxNamed(ability, boxName)
				assert.False(t, isDeclared, boxName)
			}
			assert.NotContains(t, ability.Description, "這個服務目前不做")
			assert.NotContains(t, ability.Description, "這個服務目前只重演現貨")
		})
	}
}

// The report card no longer carries a count of positions taken off because the money
// behind them ran out, so no description may promise one.
//
// Asserted as an absence, because this is how it would come back: a sentence about a
// figure the assistant then goes looking for, does not find, and answers around.
func TestNoReplayPromisesAWipeOutCount(t *testing.T) {
	for _, abilityName := range []string{
		"trading_backtest_strategy_script",
		"trading_backtest_trading_strategy",
	} {
		assert.NotContains(t, abilityNamed(t, abilityName).Description, "liquidationExitCount", abilityName)
	}

	hint := readingHintOf(t, "trading_get_backtest_run", aSpotReportReply)
	assert.NotContains(t, hint, "liquidationExitCount")
	// The figure that is still on the report card is still described, so this is not
	// passing because the guide lost its report-card paragraph altogether.
	assert.Contains(t, hint, "totalTransactionCost")
}

func TestAdoptingSaysItHandsOverACopyThatTheAuthorCanNoLongerChange(t *testing.T) {
	description := abilityNamed(t, "trading_adopt_strategy_script").Description

	assert.Contains(t, description, "複製一份給你")
	assert.Contains(t, description, "看不到算式、改不動、不能再上架")
	assert.Contains(t, description, "不會影響它")
	assert.Contains(t, description, "已有同名的會被拒絕")
}

func TestBothTradingStrategyWritesSayOnlyOnesOwnScriptsMayBeNamed(t *testing.T) {
	for _, abilityName := range []string{"trading_create_trading_strategy", "trading_update_trading_strategy"} {
		assert.Contains(t, boxDescription(t, abilityName, "signalSources"), "只能指名你自己的（含市集副本）", abilityName)
	}
	// How somebody else's script becomes one of those copies.
	assert.Contains(t, abilityNamed(t, "trading_adopt_strategy_script").Description, "複製一份給你")
}

func TestChangingThePasswordWarnsThatThisConnectorMustBeReconnected(t *testing.T) {
	description := abilityNamed(t, "trading_change_password").Description

	assert.Contains(t, description, "包含這個外掛的授權")
	assert.Contains(t, description, "/mcp 選單重新連線")
	assert.NotContains(t, description, "仍然有效")
}

func serverInstructions(t *testing.T) string {
	t.Helper()

	server := buildMcpServer(ApplicationConfig{
		LiveUpdateWaitLimit:              10 * time.Second,
		TradingServiceLongRequestTimeout: 210 * time.Second,
		TradingServiceReplayTimeout:      300 * time.Second,
	}, nil)

	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	serverSession, connectServerError := server.Connect(context.Background(), serverTransport, nil)
	require.NoError(t, connectServerError)
	t.Cleanup(func() { _ = serverSession.Close() })

	clientSession, connectClientError := mcp.NewClient(
		&mcp.Implementation{Name: "instructions-check", Version: "test"}, nil).
		Connect(context.Background(), clientTransport, nil)
	require.NoError(t, connectClientError)
	t.Cleanup(func() { _ = clientSession.Close() })

	return clientSession.InitializeResult().Instructions
}

func TestTheCatalogStaysWithinPayloadSizeBudgets(t *testing.T) {
	listed := listedTools(t)

	encodedList, marshalError := json.Marshal(listed)
	require.NoError(t, marshalError)

	gzipped := bytes.Buffer{}
	gzipWriter := gzip.NewWriter(&gzipped)
	_, writeError := gzipWriter.Write(encodedList)
	require.NoError(t, writeError)
	require.NoError(t, gzipWriter.Close())

	sizeByToolName := map[string]int{}
	toolNames := []string{}
	for _, tool := range listed.Tools {
		encodedTool, toolMarshalError := json.Marshal(tool)
		require.NoError(t, toolMarshalError)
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
	replayPayload := `{"summary":{},"equityCurve":[` + strings.Join(equityPoints, ",") + `]}`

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
		"trading_get_backtest_run":             {payload: replayPayload, marker: `"equityCurvePointTotalCount":250`},
		"trading_list_strategy_scripts":        {payload: scriptListPayload, marker: `"scriptOmitted":true`},
		"trading_list_strategy_bot_runs":       {payload: botRunsPayload, marker: `"totalCount":60`},
		"trading_get_k_candle_series":          {payload: kCandleSeriesPayload, marker: `"kCandleTotalCount":250`},
		"trading_get_contract_k_candle_series": {payload: kCandleSeriesPayload, marker: `"kCandleTotalCount":250`},
		"trading_get_chart_drawings":           {payload: drawingBoardPayload, marker: `"anchorTotalCount":30`},
	}

	allPayloads := []string{
		replayPayload, scriptListPayload, botRunsPayload, kCandleSeriesPayload, drawingBoardPayload,
	}

	foundDesignated := 0
	for _, apiTool := range apiToolCatalog(10*time.Second, 210*time.Second, 300*time.Second) {
		designated, isDesignated := expectedCondensers[apiTool.Name()]
		if isDesignated {
			foundDesignated++
			succeeded := apiTool.Relayed(vo.TradingServiceResponseVo{
				Outcome: vo.TradingServiceSucceeded, Content: designated.payload})
			assert.Contains(t, succeeded.Content, designated.marker, apiTool.Name())

			refused := apiTool.Relayed(vo.TradingServiceResponseVo{
				Outcome: vo.TradingServiceRefused, Content: designated.payload})
			assert.Equal(t, designated.payload, refused.Content, "拒絕回覆絕不可精簡：%s", apiTool.Name())
			continue
		}

		for _, payload := range allPayloads {
			relayed := apiTool.Relayed(vo.TradingServiceResponseVo{
				Outcome: vo.TradingServiceSucceeded, Content: payload})
			assert.Equal(t, payload, relayed.Content, "未宣告精簡的能力應原封回傳：%s", apiTool.Name())
		}
	}

	assert.Equal(t, len(expectedCondensers), foundDesignated)
}

// Both spot replays offer slippage, optional, as a string — the same box a contract replay has.
func TestBothSpotReplaysOfferSlippageWithoutDemandingIt(t *testing.T) {
	for _, abilityName := range []string{
		"trading_backtest_strategy_script",
		"trading_backtest_trading_strategy",
	} {
		t.Run(abilityName, func(t *testing.T) {
			box, isDeclared := boxNamed(abilityNamed(t, abilityName), "slippagePercentage")

			require.True(t, isDeclared)
			assert.False(t, box.IsRequired)
			assert.Equal(t, string(vo.ToolParameterKindString), box.Kind)
		})
	}
}

// Like a missing cost rate, a missing slippage comes back as a better report card, so the
// description has to say so, and say which fills move.
func TestTheSlippageBoxSaysWhatCannotBeDiscoveredBySending(t *testing.T) {
	box, isDeclared := boxNamed(abilityNamed(t, "trading_backtest_strategy_script"), "slippagePercentage")
	require.True(t, isDeclared)

	assert.Contains(t, box.Description, "每次成交的不利滑點（強平不算）")
	assert.Contains(t, box.Description, "不給就是不計，成績偏樂觀")
	// The range is the trading service's to say.
	assertRefusalReaches(t, "trading_backtest_strategy_script", "滑點不得為負——負的滑點等於每一筆都成交得比市價好")
	assertRefusalReaches(t, "trading_backtest_strategy_script", "滑點不得超過 100%——那會讓賣出的成交價變成負數")
}

// What the assistant gives is sent as it is; what it leaves blank is not sent at all.
func TestTheSpotReplaysForwardSlippageOnlyWhenGiven(t *testing.T) {
	for abilityName, path := range map[string]string{
		"trading_backtest_strategy_script":  "/backtests",
		"trading_backtest_trading_strategy": "/trading-strategies/11/backtests",
	} {
		t.Run(abilityName, func(t *testing.T) {
			arguments := map[string]json.RawMessage{
				"id":             json.RawMessage(`11`),
				"symbol":         json.RawMessage(`"BTCUSDT"`),
				"startTime":      json.RawMessage(`"2026-09-01T00:00:00Z"`),
				"endTime":        json.RawMessage(`"2026-09-10T00:00:00Z"`),
				"initialCapital": json.RawMessage(`"10000"`),
			}

			blank, buildError := apiToolNamed(t, abilityName).BuildRequest(domains.NewToolArgumentsDomain(arguments))
			require.NoError(t, buildError)
			assert.Equal(t, path, blank.Path)
			assert.NotContains(t, string(blank.Body), "slippagePercentage")
			assert.Contains(t, string(blank.Body), `"initialCapital":"10000"`)

			arguments["slippagePercentage"] = json.RawMessage(`"0.05"`)
			given, buildError := apiToolNamed(t, abilityName).BuildRequest(domains.NewToolArgumentsDomain(arguments))
			require.NoError(t, buildError)
			assert.Contains(t, string(given.Body), `"slippagePercentage":"0.05"`)
		})
	}
}
