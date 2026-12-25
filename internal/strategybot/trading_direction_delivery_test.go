package strategybot

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A bot's direction and notifications are forwarded exactly as given.
func TestTools_WritingAStrategyBotForwardsItsDirectionAndNotificationsAsGiven(t *testing.T) {
	assistant := newAssistant(t)
	for _, toolName := range bothStrategyBotWrites {
		for _, given := range []struct{ parameter, value string }{
			{"tradingDirections", `["long"]`},
			{"tradingDirections", `["short"]`},
			{"tradingDirections", `["long","short"]`},
			{"tradingDirections", `[]`},
			{"notifications", `{"buy":false}`},
			{"notifications", `{"buy":true,"sell":true,"hold":true}`},
		} {
			t.Run(toolName+" "+given.parameter+" "+given.value, func(t *testing.T) {
				request, err := assistant.RequestOf(t, toolName, aBotWriteForm(map[string]json.RawMessage{
					"marketDataKind": json.RawMessage(`"contractKCandle"`),
					given.parameter:  json.RawMessage(given.value),
				}))

				require.NoError(t, err)
				assert.Contains(t, string(request.Body), `"`+given.parameter+`":`+given.value)
			})
		}
	}
}

// Left out, nothing is sent: the trading service picks both directions and the default
// notifications on a create, and keeps what is stored on a rewrite.
func TestTools_WritingAStrategyBotWithoutDirectionOrNotificationsSendsNeither(t *testing.T) {
	assistant := newAssistant(t)
	for _, toolName := range bothStrategyBotWrites {
		t.Run(toolName, func(t *testing.T) {
			request, err := assistant.RequestOf(t, toolName, aBotWriteForm(nil))

			require.NoError(t, err)
			assert.NotContains(t, string(request.Body), "tradingDirections")
			assert.NotContains(t, string(request.Body), "notifications")
		})
	}
}

func TestTools_WritingAStrategyBotDeclaresItsDirectionAndNotifications(t *testing.T) {
	assistant := newAssistant(t)
	for _, toolName := range bothStrategyBotWrites {
		t.Run(toolName, func(t *testing.T) {
			tool := assistant.Tool(t, toolName)

			tradingDirections, isDeclared := tool.Parameter("tradingDirections")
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

			notifications, isDeclared := tool.Parameter("notifications")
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
func TestTools_WritingAStrategyBotSaysWhatItsDirectionMeansAndWhenItCannotChange(t *testing.T) {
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

func TestTools_WritingAStrategyBotSaysANotificationOnlySilencesTheMessage(t *testing.T) {
	assistant := newAssistant(t)
	assert.Contains(t, assistant.Tool(t, "trading_create_strategy_bot").Description,
		"**通知只管寄不寄訊息**，關掉照樣下單；連續持有只寄一次")
	assert.Contains(t, assistant.ReadingHintOf(t, "trading_update_strategy_bot", aStrategyBotReply),
		"notifications 只管寄不寄訊息，不影響下單")
}

func TestTools_CreatingAContractBotSaysItReadsItsOwnDirection(t *testing.T) {
	description := newAssistant(t).Tool(t, "trading_create_strategy_bot").Description

	assert.Contains(t, description, "**交易方向（合約）**")
	assert.NotContains(t, description, "照那份交易策略的交易模式")
}

func TestTools_RewritingAStrategyBotSaysTheDirectionAndNotificationsAreKept(t *testing.T) {
	kept := keptWhenLeftOutOf(t, newAssistant(t).Tool(t, "trading_update_strategy_bot").Description)

	assert.Contains(t, kept, "tradingDirections")
	assert.Contains(t, kept, "notifications")
}

func TestTools_EveryToolAnsweringWithABotSaysHowToReadItsDirectionAndNotifications(t *testing.T) {
	assistant := newAssistant(t)
	for _, toolName := range everyToolThatExplainsAStrategyBot {
		t.Run(toolName, func(t *testing.T) {
			hint := assistant.ReadingHintOf(t, toolName, aStrategyBotReply)

			assert.Contains(t, hint, "tradingDirections 是交易方向（只有合約有）")
			assert.Contains(t, hint, "notifications 只管寄不寄訊息")
		})
	}
}

// An assistant asked to flip a live bot reads that first the bot has to stop ordering.
func TestTools_RewritingAStrategyBotSaysTheDirectionCannotChangeWhileAutoOrderIsOn(t *testing.T) {
	assert.Contains(t, newAssistant(t).Tool(t, "trading_update_strategy_bot").Description,
		"tradingDirectionAutoOrderOn（請使用者到網頁關掉自動下單再改方向）")
}
