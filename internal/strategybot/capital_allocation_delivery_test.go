package strategybot

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWritingAStrategyBotForwardsTheCapitalAllocationsAsGiven(t *testing.T) {
	assistant := newAssistant(t)
	for _, abilityName := range bothStrategyBotWrites {
		for _, givenPositionPlan := range []string{
			`{"capital":"1000","capitalAllocations":[{"symbol":"BTCUSDT","allocationPercentage":"60"},{"symbol":"ETHUSDT","allocationPercentage":"40"}]}`,
			`{"capital":"1000","capitalAllocations":[{"symbol":"BTCUSDT","allocationPercentage":"30"},{"symbol":"ETHUSDT","allocationPercentage":"30"}]}`,
			`{"capital":"1000","capitalAllocations":[{"symbol":"BTCUSDT","allocationPercentage":50},{"symbol":"ETHUSDT","allocationPercentage":50}]}`,
			`{"capital":"1000","capitalAllocations":[{"symbol":"BTCUSDT","allocationPercentage":"70"},{"symbol":"ETHUSDT","allocationPercentage":"40"}]}`,
			`{"capital":"1000","capitalAllocations":[{"symbol":"BTCUSDT","allocationPercentage":"33.333"}]}`,
			`{"capital":"1000","capitalAllocations":[{"symbol":"SOLUSDT","allocationPercentage":"10"}]}`,
		} {
			t.Run(abilityName+" "+givenPositionPlan, func(t *testing.T) {
				request, err := assistant.RequestOf(t, abilityName, aBotWriteForm(map[string]json.RawMessage{
					"symbols":      json.RawMessage(`["BTCUSDT","ETHUSDT"]`),
					"positionPlan": json.RawMessage(givenPositionPlan),
				}))

				require.NoError(t, err)
				assert.Contains(t, string(request.Body), `"positionPlan":`+givenPositionPlan)
			})
		}
	}
}

func TestWritingAStrategyBotWithoutCapitalAllocationsSendsNone(t *testing.T) {
	assistant := newAssistant(t)
	for _, abilityName := range bothStrategyBotWrites {
		t.Run(abilityName, func(t *testing.T) {
			request, err := assistant.RequestOf(t, abilityName, aBotWriteForm(map[string]json.RawMessage{
				"symbols":      json.RawMessage(`["BTCUSDT","ETHUSDT","SOLUSDT"]`),
				"positionPlan": json.RawMessage(`{"capital":"1000"}`),
			}))

			require.NoError(t, err)
			assert.NotContains(t, string(request.Body), "capitalAllocations")
			assert.NotContains(t, string(request.Body), "allocationPercentage")
		})
	}
}

// positionPlanDescriptionOf is what a bot-writing tool says about the position plan.
func positionPlanDescriptionOf(t *testing.T, abilityName string) string {
	t.Helper()

	positionPlan, isDeclared := newAssistant(t).Tool(t, abilityName).Parameter("positionPlan")
	require.True(t, isDeclared)

	return positionPlan.Description
}

func TestWritingAStrategyBotSaysHowToGiveCapitalAllocations(t *testing.T) {
	for _, abilityName := range bothStrategyBotWrites {
		t.Run(abilityName, func(t *testing.T) {
			description := positionPlanDescriptionOf(t, abilityName)

			for _, phrase := range []string{
				"capital 是整台機器人的總金額", "合約為保證金、非名目",
				"從各標的分到的資金算",
				"capitalAllocations 選填", `[{"symbol":"BTCUSDT","allocationPercentage":"60"}]`,
				"不給即平均分配", "每個監聽標的都給",
				"各大於 0", "至多兩位小數", "合計不超過 100",
			} {
				assert.Contains(t, description, phrase)
			}
		})
	}
}

func TestWritingAStrategyBotSaysTheCapitalIsTheBotsTotalSplitAcrossItsSymbols(t *testing.T) {
	assistant := newAssistant(t)
	create := assistant.Tool(t, "trading_create_strategy_bot").Description
	assert.Contains(t, create, "分到的資金＝capital × 分配比例 ÷ 100，沒用到的不借給別的標的")

	for _, abilityName := range bothStrategyBotWrites {
		described := assistant.Tool(t, abilityName).Description + positionPlanDescriptionOf(t, abilityName)
		assert.Contains(t, described, "capital 是整台機器人的總金額（合約為保證金、非名目）", abilityName)
		assert.NotContains(t, described, "各自照整份算", abilityName)
		assert.NotContains(t, described, "N 倍", abilityName)
	}
}

func TestRewritingAStrategyBotSaysWhenTheAllocationIsKeptOrSplitAgain(t *testing.T) {
	description := newAssistant(t).Tool(t, "trading_update_strategy_bot").Description

	for _, phrase := range []string{
		"positionPlan 整組改寫",
		"capitalAllocations 不給時：標的沒變就保留原本的比例",
		"**多了或少了標的就重新平均分配**",
		"先跟使用者說清楚",
	} {
		assert.Contains(t, description, phrase)
	}
}

func TestEveryAbilityAnsweringWithABotSaysHowToReadEachSymbolsAllocation(t *testing.T) {
	assistant := newAssistant(t)
	for _, abilityName := range everyAbilityThatExplainsAStrategyBot {
		t.Run(abilityName, func(t *testing.T) {
			assert.Contains(t, assistant.ReadingHintOf(t, abilityName, aStrategyBotReply),
				"分到的資金要自己算：capital × allocationPercentage ÷ 100，少於 100 的部分是沒動用的錢")
		})
	}
}
