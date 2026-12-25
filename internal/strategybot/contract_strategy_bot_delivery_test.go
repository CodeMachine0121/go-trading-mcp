package strategybot

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// How a contract bot's suggestion was worked out is said with the bot, not before one is
// written: the message itself carries the figures, the rounding and the venue's reason.
func TestTools_WritingABotSaysAContractSuggestionFollowsTheVenuesRules(t *testing.T) {
	hint := newAssistant(t).ReadingHintOf(t, "trading_create_strategy_bot", aStrategyBotReply)

	assert.Contains(t, hint, "合約訊息裡的建議照交易所規則取整")
	assert.Contains(t, hint, "預估強平價與資金費率成本是估算")
}

func TestTools_WritingABotNamesWhenTheVenueRefusesAContractSuggestion(t *testing.T) {
	assert.Contains(t, newAssistant(t).ReadingHintOf(t, "trading_create_strategy_bot", aStrategyBotReply),
		"交易所不收時只寫原因，請調整 capital、倉位大小或槓桿")
}

func TestTools_ReadingABotsRoundsNamesTheContractRunDetails(t *testing.T) {
	description := newAssistant(t).Tool(t, "trading_list_strategy_bot_runs").Description

	for _, phrase := range []string{
		"**合約輪次**另帶",
		"suggestedDirection", "suggestedLeverage", "suggestedNotional（名目）",
		"交易所不收的那一輪與舊紀錄沒有這三樣",
		"suggestedStake 是保證金",
	} {
		assert.Contains(t, description, phrase)
	}
}

// Running a round now answers with the bot, not the round, so it points to the round's
// record instead of describing fields its own answer does not carry.
func TestTools_RunningABotNowPointsToTheRoundsRecord(t *testing.T) {
	description := newAssistant(t).Tool(t, "trading_run_strategy_bot_now").Description

	assert.Contains(t, description, "這一輪的紀錄用 trading_list_strategy_bot_runs 讀")
	assert.NotContains(t, description, "suggestedDirection")
}

// Leverage stays out of what a spot bot is told it may send.
func TestTools_WritingABotKeepsTheSpotSentences(t *testing.T) {
	description := positionPlanDescriptionOf(t, "trading_create_strategy_bot")

	assert.Contains(t, description, "leverage 只有合約機器人收")
	assert.Contains(t, description, "sizingMode：allIn（預設）／percentage／fixedAmount")
}

// Writing a bot says which kind it is — and which trading strategies and symbols each
// kind takes — before the assistant is refused for mixing them.
func TestTools_WritingAStrategyBotSaysWhichKindItIs(t *testing.T) {
	assistant := newAssistant(t)
	for _, toolName := range []string{"trading_create_strategy_bot", "trading_update_strategy_bot"} {
		t.Run(toolName, func(t *testing.T) {
			tool := assistant.Tool(t, toolName)

			marketDataKind, isDeclared := tool.Parameter("marketDataKind")
			require.True(t, isDeclared, "沒有這一格，助理建不出合約機器人")
			// Optional: leaving it out is a spot bot, exactly as before.
			assert.False(t, marketDataKind.IsRequired)
			assert.Contains(t, marketDataKind.Description, "建立後不得更換")

			tradingStrategyID, _ := tool.Parameter("tradingStrategyId")
			assert.Contains(t, tradingStrategyID.Description, "行情種類須與機器人相同")
			// The spot-only sentence would send the assistant away from a bot that works.
			assert.NotContains(t, tradingStrategyID.Description, "只能是吃 K 線的交易策略")
			assert.NotContains(t, tradingStrategyID.Description, "目前只跑 K 線")

			symbols, _ := tool.Parameter("symbols")
			assert.Contains(t, symbols.Description, "須已在合約追蹤名單上")
		})
	}
}

// What the assistant says about the kind is forwarded; what it leaves out is not
// filled in for it — a contract bot's rename must not arrive as a request to be spot.
func TestTools_WritingAStrategyBotForwardsTheKindOnlyWhenGiven(t *testing.T) {
	assistant := newAssistant(t)
	for _, toolName := range []string{"trading_create_strategy_bot", "trading_update_strategy_bot"} {
		t.Run(toolName+" given", func(t *testing.T) {
			request, err := assistant.RequestOf(t, toolName, aBotWriteForm(map[string]json.RawMessage{
				"marketDataKind": json.RawMessage(`"contractKCandle"`),
			}))

			require.NoError(t, err)
			assert.Contains(t, string(request.Body), `"marketDataKind":"contractKCandle"`)
		})

		t.Run(toolName+" left out", func(t *testing.T) {
			request, err := assistant.RequestOf(t, toolName, aBotWriteForm(nil))

			require.NoError(t, err)
			assert.NotContains(t, string(request.Body), "marketDataKind")
		})
	}
}

func TestTools_RewritingAStrategyBotSaysTheKindIsKept(t *testing.T) {
	assert.Contains(t, keptWhenLeftOutOf(t, newAssistant(t).Tool(t, "trading_update_strategy_bot").Description), "marketDataKind")
}

// A contract bot's leverage travels inside the plan exactly as given, and a plan that
// gives none sends none.
func TestTools_AContractBotsLeverageTravelsInsideItsPlan(t *testing.T) {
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
func TestTools_ListingStrategyBotsCanAskForOneKind(t *testing.T) {
	assistant := newAssistant(t)
	tool := assistant.Tool(t, "trading_list_strategy_bots")

	marketDataKind, isDeclared := tool.Parameter("marketDataKind")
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
func TestTools_ReadingAStrategyBotSaysItCarriesItsKind(t *testing.T) {
	assistant := newAssistant(t)
	assert.Contains(t, assistant.Tool(t, "trading_get_strategy_bot").Description, "怎麼讀寫在回覆的 readingHint")
	// A contract bot is told apart in the guide by what only it carries.
	hint := assistant.ReadingHintOf(t, "trading_get_strategy_bot", aStrategyBotReply)
	assert.Contains(t, hint, "合約另有 autoOrderPosition")
	assert.Contains(t, hint, "只有合約有")
}

// Reading a bot's rounds says that a contract bot's run of holds may be rounds it skipped
// because its contract's candles stopped arriving — not a bot with no signal yet.
func TestTools_ReadingABotsRoundsSaysAContractBotsHoldsMayBeSkippedRounds(t *testing.T) {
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
