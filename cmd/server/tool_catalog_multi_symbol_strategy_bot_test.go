package main

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/domains"
	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/vo"
)

func TestWritingAStrategyBotAsksForARequiredListOfSymbols(t *testing.T) {
	for _, abilityName := range bothStrategyBotWrites {
		t.Run(abilityName, func(t *testing.T) {
			ability := abilityNamed(t, abilityName)

			symbols, isDeclared := boxNamed(ability, "symbols")
			require.True(t, isDeclared)
			assert.True(t, symbols.IsRequired)
			assert.Equal(t, string(vo.ToolParameterKindArray), symbols.Kind)
			for _, phrase := range []string{
				"1 到 10 個、不得重複",
				"須已在合約追蹤名單上", "不得超過任何一個標的的上限",
				"修改時給完整清單",
				"漏列一個就是移除它",
			} {
				assert.Contains(t, symbols.Description, phrase)
			}

			_, isSingleSymbolDeclared := boxNamed(ability, "symbol")
			assert.False(t, isSingleSymbolDeclared)
		})
	}
}

func TestWritingAStrategyBotForwardsTheSymbolListAsGiven(t *testing.T) {
	for _, abilityName := range bothStrategyBotWrites {
		for _, givenSymbols := range []string{
			`["BTCUSDT","ETHUSDT"]`,
			`["BTCUSDT"]`,
			`["A1USDT","A2USDT","A3USDT","A4USDT","A5USDT","A6USDT","A7USDT","A8USDT","A9USDT","A10USDT"]`,
			`["A1USDT","A2USDT","A3USDT","A4USDT","A5USDT","A6USDT","A7USDT","A8USDT","A9USDT","A10USDT","A11USDT"]`,
			`["BTCUSDT","btcusdt"]`,
		} {
			t.Run(abilityName+" "+givenSymbols, func(t *testing.T) {
				request, buildError := apiToolNamed(t, abilityName).BuildRequest(
					aBotWriteForm(map[string]json.RawMessage{"symbols": json.RawMessage(givenSymbols)}))

				require.NoError(t, buildError)
				assert.Contains(t, string(request.Body), `"symbols":`+givenSymbols)
			})
		}
	}
}

// The single-symbol box is gone, so an assistant still filling it in sends nothing the trading service would refuse.
func TestWritingAStrategyBotNeverForwardsASingleSymbol(t *testing.T) {
	for _, abilityName := range bothStrategyBotWrites {
		t.Run(abilityName, func(t *testing.T) {
			request, buildError := apiToolNamed(t, abilityName).BuildRequest(
				aBotWriteForm(map[string]json.RawMessage{"symbol": json.RawMessage(`"SOLUSDT"`)}))

			require.NoError(t, buildError)
			assert.NotContains(t, string(request.Body), `"symbol"`)
			assert.NotContains(t, string(request.Body), "SOLUSDT")
		})
	}
}

func TestWritingAStrategyBotWithoutSymbolsIsNotSent(t *testing.T) {
	for _, abilityName := range bothStrategyBotWrites {
		t.Run(abilityName, func(t *testing.T) {
			_, buildError := apiToolNamed(t, abilityName).BuildRequest(
				domains.NewToolArgumentsDomain(map[string]json.RawMessage{
					"id":                     json.RawMessage(`"7"`),
					"name":                   json.RawMessage(`"BTC 永續五倍"`),
					"tradingStrategyId":      json.RawMessage(`3`),
					"triggerIntervalMinutes": json.RawMessage(`15`),
				}))

			assert.Error(t, buildError)
		})
	}
}

func TestCreatingAStrategyBotSaysItWatchesUpToTenSymbols(t *testing.T) {
	description := abilityNamed(t, "trading_create_strategy_bot").Description

	assert.Contains(t, description, "在 1 到 10 個監聽標的上定時自己跑")
	assert.NotContains(t, description, "在一個交易標的上")
}

func TestRewritingAStrategyBotSaysTheListIsCompleteAndWhyARemovalIsRefused(t *testing.T) {
	description := abilityNamed(t, "trading_update_strategy_bot").Description

	for _, phrase := range []string{
		"**symbols 是修改後的完整清單**", "只改別的也要照抄",
		"被拒時整次都不改",
		"watchedSymbolHoldsPosition（先空手）",
		"watchedSymbolAutoOrderOutstanding（等下單做完）",
		"**不要重送同一份**",
	} {
		assert.Contains(t, description, phrase)
	}
}

func TestEveryAbilityAnsweringWithABotSaysHowToReadEachWatchedSymbol(t *testing.T) {
	for _, abilityName := range everyAbilityThatExplainsAStrategyBot {
		t.Run(abilityName, func(t *testing.T) {
			hint := readingHintOf(t, abilityName, aStrategyBotReply)
			for _, phrase := range []string{
				"各標的狀態在 watchedSymbols", "lastSentSignal（沒送過就沒有）", "conflicting", "autoOrderPosition",
				"機器人上的 haltReason 是整台停擺；標的上的只停那個標的，其他照常",
				"scriptFailed 是腳本出錯", "orderFlowRefused 是訂單流超過上限",
				"停止再啟動會清掉停擺，持倉不動",
			} {
				assert.Contains(t, hint, phrase)
			}
		})
	}
	assert.Contains(t, abilityNamed(t, "trading_run_strategy_bot_now").Description, "停擺的標的也會跑")
}

func TestReadingABotsRoundsCanAskForOneSymbol(t *testing.T) {
	ability := abilityNamed(t, "trading_list_strategy_bot_runs")

	symbol, isDeclared := boxNamed(ability, "symbol")
	require.True(t, isDeclared)
	assert.False(t, symbol.IsRequired)
	for _, phrase := range []string{"只看這個監聽標的"} {
		assert.Contains(t, symbol.Description, phrase)
	}

	narrowedRequest, narrowedError := apiToolNamed(t, "trading_list_strategy_bot_runs").BuildRequest(
		domains.NewToolArgumentsDomain(map[string]json.RawMessage{
			"id":     json.RawMessage(`"3"`),
			"symbol": json.RawMessage(`"ETHUSDT"`),
		}))
	require.NoError(t, narrowedError)
	assert.Equal(t, map[string]string{"symbol": "ETHUSDT"}, narrowedRequest.Query)

	everyRequest, everyError := apiToolNamed(t, "trading_list_strategy_bot_runs").BuildRequest(
		domains.NewToolArgumentsDomain(map[string]json.RawMessage{"id": json.RawMessage(`"3"`)}))
	require.NoError(t, everyError)
	assert.Empty(t, everyRequest.Query)
}

func TestReadingABotsRoundsSaysTheirOrderAndHowManyAreKept(t *testing.T) {
	description := abilityNamed(t, "trading_list_strategy_bot_runs").Description

	for _, phrase := range []string{
		"新到舊",
		"每個標的各留最近 50 輪", "只回最新 50 筆並附 totalCount",
	} {
		assert.Contains(t, description, phrase)
	}
}

func TestASkippedContractRoundIsOnlyThatSymbols(t *testing.T) {
	assert.Contains(t, abilityNamed(t, "trading_list_strategy_bot_runs").Description,
		"最新合約 K 線早超過 5 分鐘時那個標的會跳過")
	assert.Contains(t, abilityNamed(t, "trading_run_strategy_bot_now").Description, "trading_list_strategy_bot_runs")
}

func TestRemovingAContractFromTheWatchlistBlindsOnlyThatWatchedSymbol(t *testing.T) {
	description := abilityNamed(t, "trading_remove_from_contract_watchlist").Description

	assert.Contains(t, description, "監聽它的合約機器人會每一輪跳過它")
	assert.Contains(t, description, "移除前先用 trading_list_strategy_bots 確認")
}
