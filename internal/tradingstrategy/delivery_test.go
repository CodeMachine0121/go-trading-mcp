package tradingstrategy

import (
	"encoding/json"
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

var everyToolThatWritesOrReadsATradingStrategy = []string{
	"trading_create_trading_strategy", "trading_get_trading_strategy", "trading_update_trading_strategy",
}

// A trading strategy only says buy, sell or hold; every tool touching one says where
// the direction went, so an assistant asked for "only long" sets it on a bot or a backtest.
func TestTools_EveryTradingStrategyToolSaysTheDirectionMovedToBotsAndBacktests(t *testing.T) {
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

	for _, toolName := range everyToolThatWritesOrReadsATradingStrategy {
		t.Run(toolName, func(t *testing.T) {
			description := assistant.Tool(t, toolName).Description

			assert.NotContains(t, description, "記著自己的交易模式")
			assert.NotContains(t, description, "另外帶著它的交易模式")
		})
	}
}

// Writing a trading strategy says which market it eats and offers no trading mode: the
// trading service refuses a whole write that carries one, so a mode the assistant sends
// anyway is dropped rather than forwarded to be refused.
func TestTools_WritingATradingStrategySaysItsKindAndOffersNoTradingMode(t *testing.T) {
	assistant := newAssistant(t)
	for _, toolName := range []string{
		"trading_create_trading_strategy",
		"trading_update_trading_strategy",
	} {
		t.Run(toolName, func(t *testing.T) {
			tool := assistant.Tool(t, toolName)

			marketDataKind, isDeclared := tool.Parameter("marketDataKind")
			require.True(t, isDeclared)
			for _, phrase := range []string{"建立後不得更換", "每個來源的腳本都要吃同一種"} {
				assert.Contains(t, marketDataKind.Description, phrase)
			}

			_, isDeclared = tool.Parameter("tradingMode")
			assert.False(t, isDeclared, "交易策略不再有交易模式，這一格在助理就會填")
		})
	}

	assert.Contains(t, assistant.Tool(t, "trading_update_trading_strategy").Description, "marketDataKind 不給時保留原本的")

	request, err := assistant.RequestOf(t, "trading_update_trading_strategy", map[string]json.RawMessage{
		"id":            json.RawMessage(`"11"`),
		"name":          json.RawMessage(`"合約黃金交叉"`),
		"signalSources": json.RawMessage(`[]`),
		"buyCondition":  json.RawMessage(`{}`),
		"sellCondition": json.RawMessage(`{}`),
		"tradingMode":   json.RawMessage(`"longOnly"`),
	})
	require.NoError(t, err)
	assert.NotContains(t, string(request.Body), "tradingMode")
	assert.NotContains(t, string(request.Body), "marketDataKind")
}

// A rewrite keeps only the market kind when it is left out; the trading mode is no longer
// one of the exceptions, because it is no longer there at all.
func TestTools_RewritingATradingStrategySaysOnlyTheKindIsKept(t *testing.T) {
	description := newAssistant(t).Tool(t, "trading_update_trading_strategy").Description

	assert.Contains(t, description, "只有 marketDataKind 不給時保留原本的")
	assert.NotContains(t, description, "與 tradingMode")
	assert.NotContains(t, description, "可以換交易模式")
}

// A contract trading strategy is no longer described as something no bot can follow.
func TestTools_CreatingATradingStrategySaysAContractOneFitsAContractBot(t *testing.T) {
	description := newAssistant(t).Tool(t, "trading_create_trading_strategy").Description

	assert.Contains(t, description, "吃合約行情的掛合約機器人")
	assert.NotContains(t, description, "策略機器人目前掛不上它")
}

func TestTools_BothTradingStrategyWritesSayOnlyCalculationScriptsMayBeSignalSources(t *testing.T) {
	assistant := newAssistant(t)
	for _, toolName := range []string{"trading_create_trading_strategy", "trading_update_trading_strategy"} {
		t.Run(toolName, func(t *testing.T) {
			signalSources, isDeclared := assistant.Tool(t, toolName).Parameter("signalSources")

			require.True(t, isDeclared)
			assert.Contains(t, signalSources.Description, "只能指名你自己的（含市集副本）、計算用的策略腳本")
		})
	}
}

// The two writing tools still ask for everything they always asked for.
//
// It is the counterweight to the absence assertion above: that one alone stays green
// on a tool whose parameter list has been emptied altogether, and an assistant
// handed a tool with no parameters cannot build anything at all.
func TestTools_WritingATradingStrategyStillAsksForEverythingItAlwaysDid(t *testing.T) {
	assistant := newAssistant(t)
	for _, toolName := range []string{
		"trading_create_trading_strategy",
		"trading_update_trading_strategy",
	} {
		t.Run(toolName, func(t *testing.T) {
			tool := assistant.Tool(t, toolName)

			for _, parameterName := range []string{
				"name", "signalSources", "buyCondition", "sellCondition",
			} {
				parameter, isDeclared := tool.Parameter(parameterName)

				require.Truef(t, isDeclared, "少了這一格就拼不出一份交易策略：%s", parameterName)
				assert.NotEmptyf(t, parameter.Description, "這一格沒有說明：%s", parameterName)
			}
		})
	}
}
