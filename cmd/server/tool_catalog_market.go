package main

import (
	"slices"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

var tradingSymbolApiTools = []apitool.ApiToolVo{
	{
		Name:        "trading_list_trading_symbols",
		Description: "列出系統認得的現貨標的，觀察清單上的是 isWatched=true。交易時段與即時更新照欄位說，不要自行推算。",
		Verb:        apitool.RequestVerbRead,
		Path:        "/trading-symbols",
	},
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
}

var indicatorCalculationParameters = []apitool.ToolParameterVo{
	apitool.NewOptionalBodyParameterVo("strategyScriptId", apitool.ToolParameterKindInteger,
		"既有策略腳本（與 script 擇一，兩種用途都能算）"),
	apitool.NewRequiredBodyParameterVo("startTime", apitool.ToolParameterKindString, "觀察區間起點"),
	apitool.NewOptionalBodyParameterVo("endTime", apitool.ToolParameterKindString, "截止時間（省略即現在）"),
	apitool.NewOptionalBodyParameterVo("aggregationInterval", apitool.ToolParameterKindString, "彙總刻度"),
	apitool.NewOptionalBodyParameterVo("script", apitool.ToolParameterKindString, "未存的算式（與 strategyScriptId 擇一）"),
	apitool.NewOptionalBodyParameterVo("resultType", apitool.ToolParameterKindString, "float（預設）／floatList／bool／boolList／signal（回測必用）"),
	apitool.NewOptionalBodyParameterVo("parameters", apitool.ToolParameterKindArray,
		"自帶算式時宣告的旋鈕（見系統說明）"),
	apitool.NewOptionalBodyParameterVo("parameterValues", apitool.ToolParameterKindArray,
		"本次旋鈕值"),
}

var indicatorApiTools = []apitool.ApiToolVo{
	{
		Name:        "trading_calculate_indicator",
		Description: "用算式算一次**現貨**指標（strategyScriptId 與 script 擇一）；合約的用 trading_calculate_contract_indicator。只採用走完的刻度區間、不補洞；與交易時段沒有重疊會被拒絕。",
		Verb:        apitool.RequestVerbSubmit,
		Path:        "/indicator-calculations",
		Parameters: slices.Concat(
			[]apitool.ToolParameterVo{
				apitool.NewRequiredBodyParameterVo("symbol", apitool.ToolParameterKindString, "交易標的"),
			},
			indicatorCalculationParameters,
		),
		WaitTier: apitool.WaitTierLong,
	},
	{
		Name:        "trading_calculate_contract_indicator",
		Description: "用算式算一次**永續合約**指標（strategyScriptId 與 script 擇一，算式須收 []indicator.ContractKCandle）；現貨的用 trading_calculate_indicator。走完的格子不夠算時會被拒絕並說出可用根數，先用 trading_backfill_contract_k_candles 補。訂單流上限見 trading_backtest_contract_strategy_script。",
		Verb:        apitool.RequestVerbSubmit,
		Path:        "/contract-indicator-calculations",
		Parameters: slices.Concat(
			[]apitool.ToolParameterVo{
				apitool.NewRequiredBodyParameterVo("symbol", apitool.ToolParameterKindString, "合約標的"),
			},
			indicatorCalculationParameters,
		),
		WaitTier: apitool.WaitTierLong,
	},
}
