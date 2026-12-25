package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// positionPlanDescriptionOf is what a bot-writing tool says about the position plan.
func positionPlanDescriptionOf(t *testing.T, abilityName string) string {
	t.Helper()

	positionPlan, isDeclared := newAssistant(t).Tool(t, abilityName).Parameter("positionPlan")
	require.True(t, isDeclared)

	return positionPlan.Description
}

// How a contract bot's suggestion was worked out is said with the bot, not before one is
// written: the message itself carries the figures, the rounding and the venue's reason.
func TestWritingABotSaysAContractSuggestionFollowsTheVenuesRules(t *testing.T) {
	hint := newAssistant(t).ReadingHintOf(t, "trading_create_strategy_bot", aStrategyBotReply)

	assert.Contains(t, hint, "合約訊息裡的建議照交易所規則取整")
	assert.Contains(t, hint, "預估強平價與資金費率成本是估算")
}

func TestWritingABotNamesWhenTheVenueRefusesAContractSuggestion(t *testing.T) {
	assert.Contains(t, newAssistant(t).ReadingHintOf(t, "trading_create_strategy_bot", aStrategyBotReply),
		"交易所不收時只寫原因，請調整 capital、倉位大小或槓桿")
}

func TestReadingABotsRoundsNamesTheContractRunDetails(t *testing.T) {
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
func TestRunningABotNowPointsToTheRoundsRecord(t *testing.T) {
	description := newAssistant(t).Tool(t, "trading_run_strategy_bot_now").Description

	assert.Contains(t, description, "這一輪的紀錄用 trading_list_strategy_bot_runs 讀")
	assert.NotContains(t, description, "suggestedDirection")
}

// Leverage stays out of what a spot bot is told it may send.
func TestWritingABotKeepsTheSpotSentences(t *testing.T) {
	description := positionPlanDescriptionOf(t, "trading_create_strategy_bot")

	assert.Contains(t, description, "leverage 只有合約機器人收")
	assert.Contains(t, description, "sizingMode：allIn（預設）／percentage／fixedAmount")
}
