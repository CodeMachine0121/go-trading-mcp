package tradingstrategy

import (
	"slices"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

var tradingStrategyWriteParameters = []apitool.ToolParameterVo{
	apitool.NewRequiredBodyParameterVo("name", apitool.ToolParameterKindString, "這份交易策略叫什麼"),
	apitool.NewRequiredBodyParameterVo("signalSources", apitool.ToolParameterKindArray,
		"[{\"label\":\"短均線\",\"strategyScriptId\":1,\"aggregationInterval\":\"1h\",\"parameterValues\":[{\"name\":\"期數\",\"value\":20}]}]。只能指名你自己的（含市集副本）、計算用的策略腳本；各來源刻度可以不同"),
	apitool.NewRequiredBodyParameterVo("buyCondition", apitool.ToolParameterKindObject,
		"條件樹：{\"sourceLabel\":\"短均線\",\"signal\":\"buy\"} 或 {\"operator\":\"and\",\"conditions\":[…]}（and／or）"),
	apitool.NewRequiredBodyParameterVo("sellCondition", apitool.ToolParameterKindObject,
		"形狀同 buyCondition"),
	apitool.NewOptionalBodyParameterVo("marketDataKind", apitool.ToolParameterKindString,
		"行情種類，建立後不得更換；每個來源的腳本都要吃同一種"),
}

var tools = []apitool.APIToolVo{
	{
		Name: "trading_create_trading_strategy",
		Description: "建立一份交易策略：用買賣條件組合幾支策略腳本的信號。吃 K 線的掛現貨機器人，吃合約行情的掛合約機器人。\n\n" +
			"**交易策略沒有交易方向，送 tradingMode 會整份被拒絕**：方向設在合約機器人（tradingDirections）或合約回測（tradingMode），所以同一份可以同時養做多與做空的機器人。",
		Verb:       apitool.RequestVerbSubmit,
		Path:       "/trading-strategies",
		Parameters: tradingStrategyWriteParameters,
	},
	{
		Name:        "trading_list_trading_strategies",
		Description: "列出你的每一份交易策略。",
		Verb:        apitool.RequestVerbRead,
		Path:        "/trading-strategies",
	},
	{
		Name:        "trading_get_trading_strategy",
		Description: "讀一份交易策略的完整內容。它沒有交易方向，方向在機器人或合約回測上。",
		Verb:        apitool.RequestVerbRead,
		Path:        "/trading-strategies/{id}",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewPathParameterVo("id", "交易策略識別碼"),
		},
	},
	{
		Name:        "trading_update_trading_strategy",
		Description: "改一份你自己的交易策略（整份改寫；只有 marketDataKind 不給時保留原本的，且不能更換）。交易策略沒有交易方向，送 tradingMode 會整份被拒絕。",
		Verb:        apitool.RequestVerbReplace,
		Path:        "/trading-strategies/{id}",
		Parameters: slices.Concat(
			[]apitool.ToolParameterVo{
				apitool.NewPathParameterVo("id", "要改哪一份"),
			},
			tradingStrategyWriteParameters,
		),
	},
	{
		Name:        "trading_delete_trading_strategy",
		Description: "刪掉一份你自己的交易策略。掛在它上面的策略機器人會受影響，刪之前先確認。",
		Verb:        apitool.RequestVerbRemove,
		Path:        "/trading-strategies/{id}",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewPathParameterVo("id", "要刪哪一份"),
		},
	},
}

// Deps is what the composition root hands over.
type Deps struct {
	ToolHandler *apitool.Handler
}

// Register offers the tools of the trading strategies on the server.
func Register(server *mcp.Server, deps Deps) {
	deps.ToolHandler.Register(server, tools...)
}
