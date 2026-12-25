package tradejournal

import (
	"slices"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

// sharedTools are the fee rates of the contract journal, and the tags both journals use.
var sharedTools = []apitool.APIToolVo{
	{
		Name:        "trading_get_trade_journal_settings",
		Description: "查看合約日誌的掛單／吃單手續費率（沒設則說未設定）。",
		Verb:        apitool.RequestVerbRead,
		Path:        "/users/me/trade-journal-settings",
	},
	{
		Name:        "trading_save_trade_journal_settings",
		Description: "設定合約日誌的掛單／吃單手續費率（整組取代，不得為負；舊紀錄不變）。",
		Verb:        apitool.RequestVerbReplace,
		Path:        "/users/me/trade-journal-settings",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewOptionalBodyParameterVo("makerFeeRate", apitool.ToolParameterKindString, "掛單費率百分比（字串精確小數）"),
			apitool.NewOptionalBodyParameterVo("takerFeeRate", apitool.ToolParameterKindString, "吃單費率百分比（字串精確小數）"),
		},
	},
	{
		Name:        "trading_list_trade_tags",
		Description: "列出失誤標籤與型態標籤（兩本日誌共用）。",
		Verb:        apitool.RequestVerbRead,
		Path:        "/users/me/trade-tags",
	},
	{
		Name:        "trading_create_trade_tag",
		Description: "新增標籤（**同一類不能重名**，不同類可以）。",
		Verb:        apitool.RequestVerbSubmit,
		Path:        "/users/me/trade-tags",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewRequiredBodyParameterVo("kind", apitool.ToolParameterKindString, "mistake（失誤）或 setup（型態）"),
			apitool.NewRequiredBodyParameterVo("name", apitool.ToolParameterKindString, "標籤名稱"),
		},
	},
	{
		Name:        "trading_rename_trade_tag",
		Description: "標籤改名（貼著它的交易跟著改名）。",
		Verb:        apitool.RequestVerbReplace,
		Path:        "/users/me/trade-tags/{id}",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewPathParameterVo("id", "標籤編號"),
			apitool.NewRequiredBodyParameterVo("name", apitool.ToolParameterKindString, "新名稱"),
		},
	},
	{
		Name:        "trading_delete_trade_tag",
		Description: "刪除標籤；還貼在交易上的不能刪，會說出還有幾筆。",
		Verb:        apitool.RequestVerbRemove,
		Path:        "/users/me/trade-tags/{id}",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewPathParameterVo("id", "標籤編號"),
		},
	},
}

// Deps is what the composition root hands over.
type Deps struct {
	ToolHandler *apitool.Handler
}

// Register offers the tools of the trade journal, for contracts and for spot, on the server.
func Register(server *mcp.Server, deps Deps) {
	deps.ToolHandler.Register(server, slices.Concat(contractTradeTools, spotTradeTools, sharedTools)...)
}
