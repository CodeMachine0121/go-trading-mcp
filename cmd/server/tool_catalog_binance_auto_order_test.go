package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

func TestEveryAbilityThatAnswersWithAStrategyBotSaysAutoOrderReallyTrades(t *testing.T) {
	assert.Contains(t, serverInstructions(t), "**會真的在使用者的幣安帳戶上開倉與平倉**；現貨機器人不下單")

	for _, abilityName := range everyAbilityThatExplainsAStrategyBot {
		t.Run(abilityName, func(t *testing.T) {
			hint := readingHintOf(t, abilityName, aStrategyBotReply)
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
	assert.Contains(t, toolNamed(t, "trading_list_strategy_bots").Description, "trading_get_strategy_bot 回覆的 readingHint")
}

func TestNoAbilitySaysAutoOrderDoesNotPlaceOrdersYet(t *testing.T) {
	for _, apiTool := range everyTool(t) {
		assert.NotContains(t, apiTool.Description, "還不會下單", apiTool.Name)
		for _, parameter := range apiTool.Parameters {
			assert.NotContains(t, parameter.Description, "還不會下單", apiTool.Name+" "+parameter.Name)
		}
	}
}

func TestReadingTheBinanceTradingKeyStatusAsksTheStatusViewOnly(t *testing.T) {
	ability := toolNamed(t, "trading_get_binance_trading_key_status")

	request, buildError := ability.RequestFrom(t, nil)

	require.NoError(t, buildError)
	assert.Equal(t, apitool.RequestVerbRead, request.Verb)
	assert.Equal(t, "/users/me/binance-trading-key/status", request.Path)
	assert.Empty(t, ability.Parameters)
}

func TestReadingTheBinanceTradingKeyStatusSaysHowToReportEachAnswer(t *testing.T) {
	description := toolNamed(t, "trading_get_binance_trading_key_status").Description

	for _, phrase := range []string{
		"configured", "可交易哪些市場",
		"絕不要請他把金鑰貼進對話",
		"configured 為 false 時只說「尚未設定」", "使用者自己到網頁的設定頁設定",
	} {
		assert.Contains(t, description, phrase)
	}
}

func TestNoAbilityWritesABinanceTradingKeyOrSwitchesAutoOrder(t *testing.T) {
	for _, apiTool := range everyTool(t) {
		everyBoxFilledIn := map[string]json.RawMessage{}
		for _, parameter := range apiTool.Parameters {
			everyBoxFilledIn[parameter.Name] = json.RawMessage(`"7"`)
		}
		request, buildError := apiTool.RequestFrom(t, everyBoxFilledIn)
		require.NoError(t, buildError, apiTool.Name)

		assert.NotContains(t, request.Path, "/auto-order", apiTool.Name)
		if strings.HasPrefix(request.Path, "/users/me/binance-trading-key") {
			assert.Equal(t, apitool.RequestVerbRead, request.Verb, apiTool.Name)
			assert.Equal(t, "/users/me/binance-trading-key/status", request.Path, apiTool.Name)
		}
	}
}

func TestWritingAStrategyBotNeverForwardsAutoOrder(t *testing.T) {
	for _, abilityName := range []string{"trading_create_strategy_bot", "trading_update_strategy_bot"} {
		t.Run(abilityName, func(t *testing.T) {
			_, isDeclared := boxNamed(toolNamed(t, abilityName), "autoOrderEnabled")
			assert.False(t, isDeclared)

			request, buildError := requestOf(t, abilityName, aBotWriteForm(map[string]json.RawMessage{"autoOrderEnabled": json.RawMessage(`true`)}))

			require.NoError(t, buildError)
			assert.NotContains(t, string(request.Body), "autoOrderEnabled")
			assert.Contains(t, string(request.Body), `"triggerIntervalMinutes":15`)
		})
	}
}

func TestWritingAStrategyBotSaysAutoOrderIsSwitchedOnlyOnTheWeb(t *testing.T) {
	instructions := serverInstructions(t)
	assert.Contains(t, instructions, "幣安金鑰與自動下單開關**只能由使用者自己在網頁上做**")
	assert.Contains(t, instructions, "絕不要請使用者把 API Key 或 Secret Key 貼進對話")
	assert.Contains(t, instructions, "不要複述、不要轉送")

	create := toolNamed(t, "trading_create_strategy_bot").Description
	assert.Contains(t, create, "**新建的自動下單一律是關的**，只能由使用者在網頁打開，打開後會真的下單")

	update := toolNamed(t, "trading_update_strategy_bot").Description
	assert.Contains(t, keptWhenLeftOutOf(t, update), "自動下單")
	assert.Contains(t, update, "請使用者到網頁關掉自動下單")
}
