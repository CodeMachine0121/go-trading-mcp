package strategybot

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

const entrySlippageToleranceParameter = "autoOrderEntrySlippageTolerancePercentage"

var bothStrategyBotWrites = []string{"trading_create_strategy_bot", "trading_update_strategy_bot"}

func TestTools_WritingAStrategyBotOffersAnOptionalEntrySlippageTolerance(t *testing.T) {
	assistant := newAssistant(t)
	for _, toolName := range bothStrategyBotWrites {
		t.Run(toolName, func(t *testing.T) {
			parameter, isDeclared := assistant.Tool(t, toolName).Parameter(entrySlippageToleranceParameter)

			require.True(t, isDeclared)
			assert.False(t, parameter.IsRequired)
			assert.Equal(t, string(apitool.ToolParameterKindString), parameter.Kind)
		})
	}
}

// aBotWriteForm is the least a bot can be written with, plus whatever this case adds.
func aBotWriteForm(extraParameters map[string]json.RawMessage) map[string]json.RawMessage {
	parameters := map[string]json.RawMessage{
		"id":                     json.RawMessage(`"7"`),
		"name":                   json.RawMessage(`"BTC 永續五倍"`),
		"symbols":                json.RawMessage(`["BTCUSDT"]`),
		"tradingStrategyId":      json.RawMessage(`3`),
		"triggerIntervalMinutes": json.RawMessage(`15`),
	}
	for name, value := range extraParameters {
		parameters[name] = value
	}

	return parameters
}

func TestTools_AGivenEntrySlippageToleranceTravelsAsGiven(t *testing.T) {
	assistant := newAssistant(t)
	for _, toolName := range bothStrategyBotWrites {
		for _, givenTolerance := range []string{`"0.05"`, `"0"`} {
			t.Run(toolName+" "+givenTolerance, func(t *testing.T) {
				request, err := assistant.RequestOf(t, toolName, aBotWriteForm(map[string]json.RawMessage{entrySlippageToleranceParameter: json.RawMessage(givenTolerance)}))

				require.NoError(t, err)
				assert.Contains(t, string(request.Body), `"`+entrySlippageToleranceParameter+`":`+givenTolerance)
			})
		}
	}
}

func TestTools_AnUngivenEntrySlippageToleranceIsNotSentSoTheTradingServiceDefaultsOrKeepsIt(t *testing.T) {
	assistant := newAssistant(t)
	for _, toolName := range bothStrategyBotWrites {
		t.Run(toolName, func(t *testing.T) {
			request, err := assistant.RequestOf(t, toolName, aBotWriteForm(nil))

			require.NoError(t, err)
			assert.NotContains(t, string(request.Body), entrySlippageToleranceParameter)
		})
	}
}

func TestTools_TheEntrySlippageToleranceSaysWhatItMeansBeforeAnythingIsSent(t *testing.T) {
	parameter, _ := newAssistant(t).Tool(t, "trading_create_strategy_bot").Parameter(entrySlippageToleranceParameter)

	for _, phrase := range []string{
		"進場滑價容忍度", "0 到 5", "建立時預設 0.1",
		"參考價 ×（1 ± 容忍度 ÷ 100）",
		"最多等一個觸發間隔", "沒成交就撤單",
		"0 可能常常不成交",
		"平倉一律市價",
		"現貨無作用",
		"部分成交的那一份在進場單收尾前還沒有止損",
	} {
		assert.Contains(t, parameter.Description, phrase)
	}
}

// keptWhenLeftOutOf is the one sentence naming what a rewrite keeps when it is not given.
func keptWhenLeftOutOf(t *testing.T, description string) string {
	t.Helper()

	_, afterwards, isSaid := strings.Cut(description, "**不給就保留原本的**：")
	require.True(t, isSaid)
	sentence, _, _ := strings.Cut(afterwards, "。")

	return sentence
}

func TestTools_RewritingAStrategyBotSaysTheEntrySlippageToleranceIsKeptWhenNotGiven(t *testing.T) {
	description := newAssistant(t).Tool(t, "trading_update_strategy_bot").Description

	assert.Contains(t, description, "整份改寫")
	assert.Contains(t, description, "**已停止的**策略機器人")
	assert.Contains(t, description, "在跑的先用 trading_stop_strategy_bot 停掉")
	assert.Contains(t, keptWhenLeftOutOf(t, description), "autoOrderEntrySlippageTolerancePercentage")
}

func TestTools_ReadingABotsRoundsSaysHowEachAutoOrderEntryWent(t *testing.T) {
	assistant := newAssistant(t)
	canonical := assistant.Tool(t, "trading_list_strategy_bot_runs").Description
	for _, phrase := range []string{
		"autoOrder（下單結果）",
		"pending", "partiallyDone（平倉已成、新倉沒開成）",
		"unfilled（進場單沒成交已撤單，不是失敗）", "notPlaced", "abandoned（送出前放棄）",
		"entryStatus：working、filled、partiallyFilled（其餘已撤單）、unfilled",
		"entrySlippagePercentage 正數表示對使用者不利",
		"protectionMissing 表示部位沒有掛上該有的止損或止盈",
	} {
		assert.Contains(t, canonical, phrase)
	}

	assert.Contains(t, assistant.Tool(t, "trading_run_strategy_bot_now").Description, "trading_list_strategy_bot_runs")
}

func TestTools_DeletingABotSaysWhatToDoWhileItsEntryOrderStillRests(t *testing.T) {
	description := newAssistant(t).Tool(t, "trading_delete_strategy_bot").Description

	for _, phrase := range []string{
		"autoOrderEntryOutstanding",
		"使用者自己到網頁關掉自動下單",
		"等進場單撤掉",
		"不要重送",
	} {
		assert.Contains(t, description, phrase)
	}
}

const aStrategyBotReply = `{"id":7,"watchedSymbols":[{"symbol":"BTCUSDT","allocationPercentage":"100","conflicting":false,"haltReason":"scriptFailed"}],"runState":"running","autoOrderEnabled":true}`

// everyToolThatExplainsAStrategyBot answers with one bot and says how to read it.
var everyToolThatExplainsAStrategyBot = []string{
	"trading_create_strategy_bot",
	"trading_get_strategy_bot",
	"trading_update_strategy_bot",
	"trading_run_strategy_bot_now",
}

func TestTools_EveryToolThatAnswersWithAStrategyBotSaysAutoOrderReallyTrades(t *testing.T) {
	assistant := newAssistant(t)
	for _, toolName := range everyToolThatExplainsAStrategyBot {
		t.Run(toolName, func(t *testing.T) {
			hint := assistant.ReadingHintOf(t, toolName, aStrategyBotReply)
			for _, phrase := range []string{
				"autoOrderEnabled",
				"會真的在使用者的幣安帳戶上開倉與平倉",
				"平倉以市價",
				"不要猜是開還是關",
				"autoOrderEntrySlippageTolerancePercentage",
			} {
				assert.Contains(t, hint, phrase)
			}
		})
	}
	assert.Contains(t, assistant.Tool(t, "trading_list_strategy_bots").Description, "trading_get_strategy_bot 回覆的 readingHint")
}

func TestTools_WritingAStrategyBotNeverForwardsAutoOrder(t *testing.T) {
	assistant := newAssistant(t)
	for _, toolName := range []string{"trading_create_strategy_bot", "trading_update_strategy_bot"} {
		t.Run(toolName, func(t *testing.T) {
			_, isDeclared := assistant.Tool(t, toolName).Parameter("autoOrderEnabled")
			assert.False(t, isDeclared)

			request, err := assistant.RequestOf(t, toolName, aBotWriteForm(map[string]json.RawMessage{"autoOrderEnabled": json.RawMessage(`true`)}))

			require.NoError(t, err)
			assert.NotContains(t, string(request.Body), "autoOrderEnabled")
			assert.Contains(t, string(request.Body), `"triggerIntervalMinutes":15`)
		})
	}
}

func TestTools_WritingAStrategyBotSaysAutoOrderIsSwitchedOnlyOnTheWeb(t *testing.T) {
	assistant := newAssistant(t)
	create := assistant.Tool(t, "trading_create_strategy_bot").Description
	assert.Contains(t, create, "**新建的自動下單一律是關的**，只能由使用者在網頁打開，打開後會真的下單")

	update := assistant.Tool(t, "trading_update_strategy_bot").Description
	assert.Contains(t, keptWhenLeftOutOf(t, update), "自動下單")
	assert.Contains(t, update, "請使用者到網頁關掉自動下單")
}
