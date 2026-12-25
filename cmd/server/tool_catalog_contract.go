package main

import (
	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

var contractRangeParameters = []apitool.ToolParameterVo{
	apitool.NewRequiredQueryParameterVo("symbol", apitool.ToolParameterKindString, "合約標的"),
	apitool.NewRequiredQueryParameterVo("startTime", apitool.ToolParameterKindString, "起（含）"),
	apitool.NewRequiredQueryParameterVo("endTime", apitool.ToolParameterKindString, "訖（含）"),
}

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
	{
		Name:        "trading_list_contract_funding_rate_settlements",
		Description: "查區間的資金費率結算。費率為正時做多的付給做空的；結算時間不要自行取整；markPrice 為 null 是沒記到，不是零。",
		Verb:        apitool.RequestVerbRead,
		Path:        "/contract-funding-rate-settlements",
		Parameters:  contractRangeParameters,
	},
	{
		Name:        "trading_list_contract_position_statistics",
		Description: "查區間的每 5 分鐘持倉統計。即時來源只留最近三十天，更早的用 trading_sync_contract_k_candle_history 補。",
		Verb:        apitool.RequestVerbRead,
		Path:        "/contract-position-statistics",
		Parameters:  contractRangeParameters,
	},
	{
		Name:        "trading_get_contract_maintenance_margin_tiers",
		Description: "查合約標的的完整維持保證金分級；空陣列表示交易服務沒設定金鑰或還沒抓到，不是錯誤。",
		Verb:        apitool.RequestVerbRead,
		Path:        "/contract-maintenance-margin-tiers",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewRequiredQueryParameterVo("symbol", apitool.ToolParameterKindString, "合約標的"),
		},
	},
}
