package main

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/domains"
	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/vo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var everyAbilityThatAnswersWithAStrategyBot = []string{
	"trading_create_strategy_bot",
	"trading_list_strategy_bots",
	"trading_get_strategy_bot",
	"trading_update_strategy_bot",
	"trading_start_strategy_bot",
	"trading_stop_strategy_bot",
	"trading_run_strategy_bot_now",
}

func TestEveryAbilityThatAnswersWithAStrategyBotSaysAutoOrderReallyTrades(t *testing.T) {
	canonical := abilityNamed(t, "trading_get_strategy_bot").Description
	for _, phrase := range []string{
		"autoOrderEnabled",
		"會真的在使用者的幣安帳戶上開倉與平倉",
		"平倉立刻以市場價成交",
		"不要猜它是開還是關",
		"autoOrderEntrySlippageTolerancePercentage",
	} {
		assert.Contains(t, canonical, phrase)
	}

	for _, abilityName := range everyAbilityThatAnswersWithAStrategyBot {
		if abilityName == "trading_get_strategy_bot" {
			continue
		}
		t.Run(abilityName, func(t *testing.T) {
			description := abilityNamed(t, abilityName).Description

			assert.Contains(t, description, "autoOrderEnabled")
			assert.Contains(t, description, "autoOrderEntrySlippageTolerancePercentage")
			assert.Contains(t, description, "trading_get_strategy_bot")
		})
	}
}

func TestNoAbilitySaysAutoOrderDoesNotPlaceOrdersYet(t *testing.T) {
	for _, apiTool := range apiToolCatalog(10*time.Second, 210*time.Second, 300*time.Second) {
		definitionDto := apiTool.ToDefinitionDto()
		assert.NotContains(t, definitionDto.Description, "還不會下單", apiTool.Name())
		for _, parameter := range definitionDto.Parameters {
			assert.NotContains(t, parameter.Description, "還不會下單", apiTool.Name()+" "+parameter.Name)
		}
	}
}

func TestReadingTheBinanceTradingKeyStatusAsksTheStatusViewOnly(t *testing.T) {
	ability := apiToolNamed(t, "trading_get_binance_trading_key_status")

	request, buildError := ability.BuildRequest(domains.NewToolArgumentsDomain(nil))

	require.NoError(t, buildError)
	assert.Equal(t, vo.RequestVerbRead, request.Verb)
	assert.Equal(t, "/users/me/binance-trading-key/status", request.Path)
	assert.Empty(t, ability.ToDefinitionDto().Parameters)
}

func TestReadingTheBinanceTradingKeyStatusSaysHowToReportEachAnswer(t *testing.T) {
	description := abilityNamed(t, "trading_get_binance_trading_key_status").Description

	for _, phrase := range []string{
		"configured", "tradableMarkets", "spot 現貨", "contract 合約",
		"不含任何一段金鑰內容", "連 API Key 的結尾也沒有",
		"configured 為 false 時只說「尚未設定」", "網頁的設定頁",
		"不要把它說成日期",
	} {
		assert.Contains(t, description, phrase)
	}
}

func TestNoAbilityWritesABinanceTradingKeyOrSwitchesAutoOrder(t *testing.T) {
	for _, apiTool := range apiToolCatalog(10*time.Second, 210*time.Second, 300*time.Second) {
		everyBoxFilledIn := map[string]json.RawMessage{}
		for _, parameter := range apiTool.ToDefinitionDto().Parameters {
			everyBoxFilledIn[parameter.Name] = json.RawMessage(`"7"`)
		}
		request, buildError := apiTool.BuildRequest(domains.NewToolArgumentsDomain(everyBoxFilledIn))
		require.NoError(t, buildError, apiTool.Name())

		assert.NotContains(t, request.Path, "/auto-order", apiTool.Name())
		if strings.HasPrefix(request.Path, "/users/me/binance-trading-key") {
			assert.Equal(t, vo.RequestVerbRead, request.Verb, apiTool.Name())
			assert.Equal(t, "/users/me/binance-trading-key/status", request.Path, apiTool.Name())
		}
	}
}

func TestWritingAStrategyBotNeverForwardsAutoOrder(t *testing.T) {
	for _, abilityName := range []string{"trading_create_strategy_bot", "trading_update_strategy_bot"} {
		t.Run(abilityName, func(t *testing.T) {
			_, isDeclared := boxNamed(abilityNamed(t, abilityName), "autoOrderEnabled")
			assert.False(t, isDeclared)

			request, buildError := apiToolNamed(t, abilityName).BuildRequest(
				aBotWriteForm(map[string]json.RawMessage{"autoOrderEnabled": json.RawMessage(`true`)}))

			require.NoError(t, buildError)
			assert.NotContains(t, string(request.Body), "autoOrderEnabled")
			assert.Contains(t, string(request.Body), `"triggerIntervalMinutes":15`)
		})
	}
}

func TestWritingAStrategyBotSaysAutoOrderIsSwitchedOnlyOnTheWeb(t *testing.T) {
	instructions := serverInstructions(t)
	assert.Contains(t, instructions, "這個外掛都做不到")
	assert.Contains(t, instructions, "機器人的詳細頁")
	assert.Contains(t, instructions, "絕不要請使用者把 API Key 或 Secret Key 貼進對話")
	assert.Contains(t, instructions, "不要複述、不要轉送")

	create := abilityNamed(t, "trading_create_strategy_bot").Description
	assert.Contains(t, create, "新建的機器人自動下單一律是關的")
	assert.Contains(t, create, "開關與金鑰僅限網頁")
	assert.Contains(t, create, "絕不要請使用者把 API Key 或 Secret Key 貼進對話")

	update := abilityNamed(t, "trading_update_strategy_bot").Description
	assert.Contains(t, update, "改完維持原本的開或關")
	assert.Contains(t, update, "網頁上那台機器人的詳細頁")
	assert.Contains(t, update, "自動下單／金鑰網頁限定規則詳見 trading_create_strategy_bot 與系統說明")
}
