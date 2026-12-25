package main

import (
	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

var contractApiTools = []apitool.ApiToolVo{
	{
		Name:        "trading_list_contract_trading_symbols",
		Description: "列出系統認得的**永續合約**標的，追蹤中的是 isWatched=true。tradingSpecification 只含最小一級維持保證金率。",
		Verb:        apitool.RequestVerbRead,
		Path:        "/contract-trading-symbols",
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
