package main

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var everyAbilityThatWritesOrReadsATradingStrategy = []string{
	"trading_create_trading_strategy", "trading_get_trading_strategy", "trading_update_trading_strategy",
}

// A trading strategy only says buy, sell or hold; every tool touching one says where
// the direction went, so an assistant asked for "only long" sets it on a bot or a backtest.
func TestEveryTradingStrategyAbilitySaysTheDirectionMovedToBotsAndBacktests(t *testing.T) {
	assistant := newAssistant(t)
	canonical := assistant.Tool(t, "trading_create_trading_strategy").Description
	for _, phrase := range []string{
		"**交易策略沒有交易方向，送 tradingMode 會整份被拒絕**",
		"合約機器人（tradingDirections）或合約回測（tradingMode）",
		"同一份可以同時養做多與做空的機器人",
	} {
		assert.Contains(t, canonical, phrase)
	}
	assert.Contains(t, assistant.Tool(t, "trading_update_trading_strategy").Description,
		"交易策略沒有交易方向，送 tradingMode 會整份被拒絕")
	assert.Contains(t, assistant.Tool(t, "trading_get_trading_strategy").Description,
		"它沒有交易方向，方向在機器人或合約回測上")

	for _, abilityName := range everyAbilityThatWritesOrReadsATradingStrategy {
		t.Run(abilityName, func(t *testing.T) {
			description := assistant.Tool(t, abilityName).Description

			assert.NotContains(t, description, "記著自己的交易模式")
			assert.NotContains(t, description, "另外帶著它的交易模式")
		})
	}
}

// A bot's direction and notifications are forwarded exactly as given.
func TestWritingAStrategyBotForwardsItsDirectionAndNotificationsAsGiven(t *testing.T) {
	assistant := newAssistant(t)
	for _, abilityName := range bothStrategyBotWrites {
		for _, given := range []struct{ box, value string }{
			{"tradingDirections", `["long"]`},
			{"tradingDirections", `["short"]`},
			{"tradingDirections", `["long","short"]`},
			{"tradingDirections", `[]`},
			{"notifications", `{"buy":false}`},
			{"notifications", `{"buy":true,"sell":true,"hold":true}`},
		} {
			t.Run(abilityName+" "+given.box+" "+given.value, func(t *testing.T) {
				request, err := assistant.RequestOf(t, abilityName, aBotWriteForm(map[string]json.RawMessage{
					"marketDataKind": json.RawMessage(`"contractKCandle"`),
					given.box:        json.RawMessage(given.value),
				}))

				require.NoError(t, err)
				assert.Contains(t, string(request.Body), `"`+given.box+`":`+given.value)
			})
		}
	}
}

// Left out, nothing is sent: the trading service picks both directions and the default
// notifications on a create, and keeps what is stored on a rewrite.
func TestWritingAStrategyBotWithoutDirectionOrNotificationsSendsNeither(t *testing.T) {
	assistant := newAssistant(t)
	for _, abilityName := range bothStrategyBotWrites {
		t.Run(abilityName, func(t *testing.T) {
			request, err := assistant.RequestOf(t, abilityName, aBotWriteForm(nil))

			require.NoError(t, err)
			assert.NotContains(t, string(request.Body), "tradingDirections")
			assert.NotContains(t, string(request.Body), "notifications")
		})
	}
}

func TestWritingAStrategyBotDeclaresItsDirectionAndNotifications(t *testing.T) {
	assistant := newAssistant(t)
	for _, abilityName := range bothStrategyBotWrites {
		t.Run(abilityName, func(t *testing.T) {
			ability := assistant.Tool(t, abilityName)

			tradingDirections, isDeclared := ability.Parameter("tradingDirections")
			require.True(t, isDeclared)
			assert.False(t, tradingDirections.IsRequired)
			for _, phrase := range []string{
				"只有合約機器人有", "long、short 或兩個都給",
				"多空反手，建立時的預設",
				"使用者說了方向才給",
			} {
				assert.Contains(t, tradingDirections.Description, phrase)
			}
			// No filled-in direction to copy: copied onto a create it makes a one-sided bot
			// nobody asked for, or gets a spot bot refused.
			assert.NotContains(t, tradingDirections.Description, `["long"]`)
			assert.NotContains(t, tradingDirections.Description, `["short"]`)

			notifications, isDeclared := ability.Parameter("notifications")
			require.True(t, isDeclared)
			assert.False(t, notifications.IsRequired)
			for _, phrase := range []string{
				"鍵為 buy／sell／hold", "只放使用者要改的",
				"建立時預設買賣開、持有關",
				"修改時沒給的維持原本", `{"buy":false}`,
			} {
				assert.Contains(t, notifications.Description, phrase)
			}
			// No complete filled-in object to copy: copied on a rewrite it would reset
			// switches the owner had changed.
			assert.NotContains(t, notifications.Description, `"sell":true`)
			assert.NotContains(t, notifications.Description, `"hold":false`)
		})
	}
}

// The direction decides what buy and sell mean, and three things refuse a change of it.
func TestWritingAStrategyBotSaysWhatItsDirectionMeansAndWhenItCannotChange(t *testing.T) {
	assistant := newAssistant(t)
	create := assistant.Tool(t, "trading_create_strategy_bot").Description
	for _, phrase := range []string{
		"只有 long → 買入開多、賣出平多", "只有 short → 賣出開空、買入平空", "兩個都選 → 多空反手",
	} {
		assert.Contains(t, create, phrase)
	}

	update := assistant.Tool(t, "trading_update_strategy_bot").Description
	for _, phrase := range []string{
		"tradingDirectionAutoOrderOn（請使用者到網頁關掉自動下單再改方向）", "**不要重送同一份**",
		"watchedSymbolHoldsPosition（先空手）", "watchedSymbolAutoOrderOutstanding（等下單做完）",
	} {
		assert.Contains(t, update, phrase)
	}
}

func TestWritingAStrategyBotSaysANotificationOnlySilencesTheMessage(t *testing.T) {
	assistant := newAssistant(t)
	assert.Contains(t, assistant.Tool(t, "trading_create_strategy_bot").Description,
		"**通知只管寄不寄訊息**，關掉照樣下單；連續持有只寄一次")
	assert.Contains(t, assistant.ReadingHintOf(t, "trading_update_strategy_bot", aStrategyBotReply),
		"notifications 只管寄不寄訊息，不影響下單")
}

func TestCreatingAContractBotSaysItReadsItsOwnDirection(t *testing.T) {
	description := newAssistant(t).Tool(t, "trading_create_strategy_bot").Description

	assert.Contains(t, description, "**交易方向（合約）**")
	assert.NotContains(t, description, "照那份交易策略的交易模式")
}

func TestRewritingAStrategyBotSaysTheDirectionAndNotificationsAreKept(t *testing.T) {
	kept := keptWhenLeftOutOf(t, newAssistant(t).Tool(t, "trading_update_strategy_bot").Description)

	assert.Contains(t, kept, "tradingDirections")
	assert.Contains(t, kept, "notifications")
}

func TestEveryAbilityAnsweringWithABotSaysHowToReadItsDirectionAndNotifications(t *testing.T) {
	assistant := newAssistant(t)
	for _, abilityName := range everyAbilityThatExplainsAStrategyBot {
		t.Run(abilityName, func(t *testing.T) {
			hint := assistant.ReadingHintOf(t, abilityName, aStrategyBotReply)

			assert.Contains(t, hint, "tradingDirections 是交易方向（只有合約有）")
			assert.Contains(t, hint, "notifications 只管寄不寄訊息")
		})
	}
}

// The instructions say it too, so an assistant asked to flip a live bot never promises it.
func TestTheInstructionsSayADirectionCannotChangeWhileAutoOrderIsOn(t *testing.T) {
	assert.Contains(t, newAssistant(t).Tool(t, "trading_update_strategy_bot").Description,
		"tradingDirectionAutoOrderOn（請使用者到網頁關掉自動下單再改方向）")
	assert.Contains(t, assistantSessionOn(t, assembledConnector(t)).InitializeResult().Instructions,
		"自動下單開關**只能由使用者自己在網頁上做**")
}

// Screening profiles say their own trading mode, unchanged by trading strategies losing theirs.
func TestAScreeningProfileStillSaysItsOwnTradingMode(t *testing.T) {
	assistant := newAssistant(t)
	for _, abilityName := range []string{
		"trading_create_symbol_screening_profile", "trading_update_symbol_screening_profile",
	} {
		t.Run(abilityName, func(t *testing.T) {
			tradingMode, isDeclared := assistant.Tool(t, abilityName).Parameter("tradingMode")

			require.True(t, isDeclared)
			assert.Contains(t, tradingMode.Description, "longShort／longOnly／shortOnly")
		})
	}
}
