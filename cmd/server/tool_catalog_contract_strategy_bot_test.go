package main

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// aBotWriteForm is the least a bot can be written with, plus whatever this case adds.
func aBotWriteForm(extraBoxes map[string]json.RawMessage) map[string]json.RawMessage {
	boxes := map[string]json.RawMessage{
		"id":                     json.RawMessage(`"7"`),
		"name":                   json.RawMessage(`"BTC 永續五倍"`),
		"symbols":                json.RawMessage(`["BTCUSDT"]`),
		"tradingStrategyId":      json.RawMessage(`3`),
		"triggerIntervalMinutes": json.RawMessage(`15`),
	}
	for name, value := range extraBoxes {
		boxes[name] = value
	}

	return boxes
}

// Writing a bot says which kind it is — and which trading strategies and symbols each
// kind takes — before the assistant is refused for mixing them.
func TestWritingAStrategyBotSaysWhichKindItIs(t *testing.T) {
	assistant := newAssistant(t)
	for _, abilityName := range []string{"trading_create_strategy_bot", "trading_update_strategy_bot"} {
		t.Run(abilityName, func(t *testing.T) {
			ability := assistant.Tool(t, abilityName)

			marketDataKind, isDeclared := ability.Parameter("marketDataKind")
			require.True(t, isDeclared, "沒有這一格，助理建不出合約機器人")
			// Optional: leaving it out is a spot bot, exactly as before.
			assert.False(t, marketDataKind.IsRequired)
			assert.Contains(t, marketDataKind.Description, "建立後不得更換")

			tradingStrategyID, _ := ability.Parameter("tradingStrategyId")
			assert.Contains(t, tradingStrategyID.Description, "行情種類須與機器人相同")
			// The spot-only sentence would send the assistant away from a bot that works.
			assert.NotContains(t, tradingStrategyID.Description, "只能是吃 K 線的交易策略")
			assert.NotContains(t, tradingStrategyID.Description, "目前只跑 K 線")

			symbols, _ := ability.Parameter("symbols")
			assert.Contains(t, symbols.Description, "須已在合約追蹤名單上")
		})
	}
	assert.Contains(t, serverInstructions(t), "marketDataKind：kCandle（現貨 K 線，建立時的預設）或 contractKCandle（永續合約）")
}

// What the assistant says about the kind is forwarded; what it leaves out is not
// filled in for it — a contract bot's rename must not arrive as a request to be spot.
func TestWritingAStrategyBotForwardsTheKindOnlyWhenGiven(t *testing.T) {
	assistant := newAssistant(t)
	for _, abilityName := range []string{"trading_create_strategy_bot", "trading_update_strategy_bot"} {
		t.Run(abilityName+" given", func(t *testing.T) {
			request, err := assistant.RequestOf(t, abilityName, aBotWriteForm(map[string]json.RawMessage{
				"marketDataKind": json.RawMessage(`"contractKCandle"`),
			}))

			require.NoError(t, err)
			assert.Contains(t, string(request.Body), `"marketDataKind":"contractKCandle"`)
		})

		t.Run(abilityName+" left out", func(t *testing.T) {
			request, err := assistant.RequestOf(t, abilityName, aBotWriteForm(nil))

			require.NoError(t, err)
			assert.NotContains(t, string(request.Body), "marketDataKind")
		})
	}
}

func TestRewritingAStrategyBotSaysTheKindIsKept(t *testing.T) {
	assert.Contains(t, keptWhenLeftOutOf(t, newAssistant(t).Tool(t, "trading_update_strategy_bot").Description), "marketDataKind")
}

// A contract bot's leverage travels inside the plan exactly as given, and a plan that
// gives none sends none.
func TestAContractBotsLeverageTravelsInsideItsPlan(t *testing.T) {
	assistant := newAssistant(t)
	givenRequest, err := assistant.RequestOf(t, "trading_create_strategy_bot", aBotWriteForm(map[string]json.RawMessage{
		"marketDataKind": json.RawMessage(`"contractKCandle"`),
		"positionPlan":   json.RawMessage(`{"capital":"1000","leverage":"5"}`),
	}))
	require.NoError(t, err)
	assert.Contains(t, string(givenRequest.Body), `"positionPlan":{"capital":"1000","leverage":"5"}`)

	leftOutRequest, err := assistant.RequestOf(t, "trading_create_strategy_bot", aBotWriteForm(map[string]json.RawMessage{
		"positionPlan": json.RawMessage(`{"capital":"1000"}`),
	}))
	require.NoError(t, err)
	assert.NotContains(t, string(leftOutRequest.Body), "leverage")
}

// Listing can ask for one kind only, and asks for nothing when no kind is given.
func TestListingStrategyBotsCanAskForOneKind(t *testing.T) {
	assistant := newAssistant(t)
	ability := assistant.Tool(t, "trading_list_strategy_bots")

	marketDataKind, isDeclared := ability.Parameter("marketDataKind")
	require.True(t, isDeclared)
	assert.False(t, marketDataKind.IsRequired)
	assert.Contains(t, marketDataKind.Description, "只列其中一種")

	narrowedRequest, err := assistant.RequestOf(t, "trading_list_strategy_bots", map[string]json.RawMessage{
		"marketDataKind": json.RawMessage(`"contractKCandle"`),
	})
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"marketDataKind": "contractKCandle"}, narrowedRequest.Query)
	assert.Empty(t, narrowedRequest.Body)

	everyRequest, err := assistant.RequestOf(t, "trading_list_strategy_bots", nil)
	require.NoError(t, err)
	assert.Empty(t, everyRequest.Query)
}

// Reading one bot says where a contract bot differs from a spot one.
func TestReadingAStrategyBotSaysItCarriesItsKind(t *testing.T) {
	assistant := newAssistant(t)
	assert.Contains(t, assistant.Tool(t, "trading_get_strategy_bot").Description, "怎麼讀寫在回覆的 readingHint")
	// A contract bot is told apart in the guide by what only it carries.
	hint := assistant.ReadingHintOf(t, "trading_get_strategy_bot", aStrategyBotReply)
	assert.Contains(t, hint, "合約另有 autoOrderPosition")
	assert.Contains(t, hint, "只有合約有")
}

// A contract trading strategy is no longer described as something no bot can follow.
func TestCreatingATradingStrategySaysAContractOneFitsAContractBot(t *testing.T) {
	description := newAssistant(t).Tool(t, "trading_create_trading_strategy").Description

	assert.Contains(t, description, "吃合約行情的掛合約機器人")
	assert.NotContains(t, description, "策略機器人目前掛不上它")
}

// Reading a bot's rounds says that a contract bot's run of holds may be rounds it skipped
// because its contract's candles stopped arriving — not a bot with no signal yet.
func TestReadingABotsRoundsSaysAContractBotsHoldsMayBeSkippedRounds(t *testing.T) {
	assistant := newAssistant(t)
	canonical := assistant.Tool(t, "trading_list_strategy_bot_runs").Description
	for _, phrase := range []string{
		"連續 hold 不一定是沒有信號", "早超過 5 分鐘",
		"trading_list_contract_k_candles", "多半是不在追蹤名單",
	} {
		assert.Contains(t, canonical, phrase)
	}

	runNow := assistant.Tool(t, "trading_run_strategy_bot_now").Description
	assert.Contains(t, runNow, "trading_list_strategy_bot_runs")
}

// Taking a contract off the watchlist blinds every contract bot watching it, so the
// tool says so before the assistant tidies a watchlist a live bot depends on.
func TestRemovingAContractFromTheWatchlistWarnsOfTheBotsWatchingIt(t *testing.T) {
	description := newAssistant(t).Tool(t, "trading_remove_from_contract_watchlist").Description

	for _, phrase := range []string{"監聽它的合約機器人", "每一輪跳過它", "trading_list_strategy_bots"} {
		assert.Contains(t, description, phrase)
	}
}

// Reconciling a contract bot's stops points to the backtest that takes contract rules.
func TestCreatingABotNamesTheBacktestEachKindReconcilesWith(t *testing.T) {
	assistant := newAssistant(t)
	description := assistant.Tool(t, "trading_create_strategy_bot").Description

	assert.Contains(t, description, "止損止盈上線前先用回測對過（帶 stopLossPercentage／takeProfitPercentage）")
	assert.Contains(t, assistant.Tool(t, "trading_backtest_trading_strategy").Description,
		"合約交易策略用 trading_backtest_contract_trading_strategy")
}
