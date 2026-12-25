package watchlist

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

var tools = []apitool.APIToolVo{
	{
		Name:        "trading_add_to_watchlist",
		Description: "把現貨標的加進觀察清單並補齊歷史。",
		Verb:        apitool.RequestVerbSubmit,
		Path:        "/watchlist",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewRequiredBodyParameterVo("symbol", apitool.ToolParameterKindString, "交易標的代號"),
			apitool.NewRequiredBodyParameterVo("market", apitool.ToolParameterKindString, "taiwanStock（台股）或 crypto（加密貨幣）"),
		},
		WaitTier: apitool.WaitTierLong,
	},
	{
		Name:        "trading_remove_from_watchlist",
		Description: "把現貨標的移出觀察清單（已存 K 線不刪）。",
		Verb:        apitool.RequestVerbRemove,
		Path:        "/watchlist/{symbol}",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewPathParameterVo("symbol", "交易標的"),
		},
	},
	{
		Name:        "trading_add_to_contract_watchlist",
		Description: "把永續合約標的加進合約追蹤名單，並當場補齊行情與交易規格（約二十秒）。",
		Verb:        apitool.RequestVerbSubmit,
		Path:        "/contract-watchlist",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewRequiredBodyParameterVo("symbol", apitool.ToolParameterKindString, "合約代號（可能與現貨不同，如 1000SHIBUSDT）"),
		},
		WaitTier: apitool.WaitTierLong,
	},
	{
		Name:        "trading_remove_from_contract_watchlist",
		Description: "把合約標的移出合約追蹤名單（歷史不刪）。監聽它的合約機器人會每一輪跳過它，移除前先用 trading_list_strategy_bots 確認。",
		Verb:        apitool.RequestVerbRemove,
		Path:        "/contract-watchlist/{symbol}",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewPathParameterVo("symbol", "合約標的"),
		},
	},
}

// Deps is what the composition root hands over.
type Deps struct {
	ToolHandler *apitool.Handler
}

// Register offers the tools of both watchlists, of spot and of contracts, on the server.
func Register(server *mcp.Server, deps Deps) {
	deps.ToolHandler.Register(server, tools...)
}
