package strategybot

import (
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool/apitooltest"
)

// newAssistant is offered the tools of this feature.
func newAssistant(t *testing.T) *apitooltest.Assistant {
	t.Helper()

	return apitooltest.NewAssistant(t, apitooltest.WaitLimits, func(server *mcp.Server, toolHandler *apitool.Handler) {
		Register(server, Deps{ToolHandler: toolHandler})
	})
}

// A bot is not a run that finishes: whatever state it is in, what stopped a symbol and
// whether real money is at stake have to reach the assistant.
func TestTools_AStrategyBotIsExplainedWhateverStateItIsIn(t *testing.T) {
	assistant := newAssistant(t)
	for _, state := range []string{
		`"runState":"running"`, `"runState":"stopped"`, `"status":"running"`, `"status":"queued"`,
	} {
		for _, toolName := range everyToolThatExplainsAStrategyBot {
			t.Run(toolName+" "+state, func(t *testing.T) {
				hint := assistant.ReadingHintOf(t, toolName,
					`{"id":7,`+state+`,"watchedSymbols":[{"symbol":"BTCUSDT","haltReason":"scriptFailed"}],"autoOrderEnabled":true}`)

				assert.Contains(t, hint, "haltReason")
				assert.Contains(t, hint, "autoOrderEnabled")
			})
		}
	}
}

// This parameter is the only one in the catalogue whose contents the trading service does
// not police: the plan arrives as opaque JSON, so what the connector forwards is
// whatever the assistant put inside it. Figures with no capital read as no plan at
// all, and the cost lands on whoever reads the message — so its description is the
// only guard there is, and every sentence in it is asserted rather than trusted.
func TestTools_WritingAStrategyBotSaysHowToSizeAPosition(t *testing.T) {
	assistant := newAssistant(t)
	for _, toolName := range []string{
		"trading_create_strategy_bot",
		"trading_update_strategy_bot",
	} {
		t.Run(toolName, func(t *testing.T) {
			positionPlan, isDeclared := assistant.Tool(t, toolName).Parameter("positionPlan")

			require.True(t, isDeclared, "沒有這個欄位，助理組不出一台會建議部位的機器人")
			// Nested, so that "all of it or none of it" is true of the shape.
			assert.Equal(t, string(apitool.ToolParameterKindObject), positionPlan.Kind)
			// Not required: a bot that suggests nothing is an ordinary bot.
			assert.False(t, positionPlan.IsRequired)

			// The things that are accepted when wrong, and therefore have to be
			// said here.
			assert.Contains(t, positionPlan.Description, "可不給")
			assert.Contains(t, positionPlan.Description, "沒給它就沒有建議部位")
			assert.Contains(t, positionPlan.Description, "allIn（預設）")

			// Borrowing belongs to contract bots only.
			assert.Contains(t, positionPlan.Description, "leverage 只有合約機器人收（預設 1）")
			assert.NotContains(t, positionPlan.Description, "沒有槓桿這一項")
			assert.NotContains(t, positionPlan.Description, "leveragedLong")

			// **And the key is absent from the shape the assistant copies**: this plan
			// travels as opaque JSON, so the example is copied verbatim for spot bots
			// too, and a spot bot sent a multiplier is refused. The key is only shown
			// in the sentence addressed to contract bots.
			shapeExample, _, hasMarker := strings.Cut(positionPlan.Description, "capital 是整台機器人")
			require.True(t, hasMarker)
			assert.NotContains(t, shapeExample, `"leverage"`)

			// And the four figures named, so the assistant knows what to put in it.
			for _, figure := range []string{
				"capital", "sizingMode", "sizingValue",
				"stopLossPercentage", "takeProfitPercentage",
			} {
				assert.Contains(t, positionPlan.Description, figure)
			}
		})
	}
}

// The assistant's whole loop is build, backtest, read the report card, adjust, go live —
// so its most natural next step is to take rules that backtested well and hang a stop
// on them. The backtest can now count those exits, but only when asked, so this warning
// stays and points at how to ask rather than saying it cannot be done.
func TestTools_PuttingABotLiveSaysHowToReconcileTheExits(t *testing.T) {
	description := newAssistant(t).Tool(t, "trading_create_strategy_bot").Description

	// What it must no longer claim: that a backtest never counts them.
	assert.NotContains(t, description, "從頭到尾不把止損止盈算進去")
	// What it must still refuse to let the assistant do.
	assert.Contains(t, description, "止損止盈上線前先用回測對過")
	// And the way out, named, because "go and reconcile it" without the parameter names is
	// advice the assistant cannot act on.
	assert.Contains(t, description, "stopLossPercentage")
	assert.Contains(t, description, "takeProfitPercentage")
}

// Every other parameter on a bot is untouched: this slice adds one and changes none.
func TestTools_WritingAStrategyBotStillAsksForEverythingItAlwaysDid(t *testing.T) {
	create := newAssistant(t).Tool(t, "trading_create_strategy_bot")

	for _, parameterName := range []string{
		"name", "symbols", "tradingStrategyId", "triggerIntervalMinutes",
	} {
		parameter, isDeclared := create.Parameter(parameterName)

		require.True(t, isDeclared, parameterName)
		assert.True(t, parameter.IsRequired, "這一欄本來就是必填：%s", parameterName)
	}
}
