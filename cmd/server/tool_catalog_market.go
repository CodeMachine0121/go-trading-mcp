package main

import (
	"slices"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

var kCandleApiTools = []apitool.ApiToolVo{
	{
		Name:        "trading_create_k_candle",
		Description: "新增或覆蓋一根現貨 1m K 線（一般由系統自抓）。",
		Verb:        apitool.RequestVerbSubmit,
		Path:        "/k-candles",
		Parameters: slices.Concat(
			[]apitool.ToolParameterVo{
				apitool.NewRequiredBodyParameterVo("symbol", apitool.ToolParameterKindString, "交易標的"),
				apitool.NewRequiredBodyParameterVo("openTime", apitool.ToolParameterKindString, "起始時間"),
			},
			kCandlePriceParameters,
		),
	},
	{
		Name:        "trading_list_k_candles",
		Description: "查區間的現貨 1m K 線。長區間改用 trading_get_k_candle_series。",
		Verb:        apitool.RequestVerbRead,
		Path:        "/k-candles",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewRequiredQueryParameterVo("symbol", apitool.ToolParameterKindString, "交易標的"),
			apitool.NewRequiredQueryParameterVo("startTime", apitool.ToolParameterKindString, "起（含）"),
			apitool.NewRequiredQueryParameterVo("endTime", apitool.ToolParameterKindString, "訖（含）"),
		},
	},
	{
		Name:        "trading_get_k_candle_series",
		Description: "查區間的現貨彙總 K 線序列（UTC 零點切分）。都不給刻度時由系統挑，照抄回覆的實際刻度。超過 200 根只留最新 200 根。",
		Verb:        apitool.RequestVerbRead,
		Path:        "/k-candles/series",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewRequiredQueryParameterVo("symbol", apitool.ToolParameterKindString, "交易標的"),
			apitool.NewRequiredQueryParameterVo("startTime", apitool.ToolParameterKindString, "起（含）"),
			apitool.NewRequiredQueryParameterVo("endTime", apitool.ToolParameterKindString, "訖（含）"),
			apitool.NewOptionalQueryParameterVo("interval", apitool.ToolParameterKindString, "與 displayableCandleCount 擇一"),
			apitool.NewOptionalQueryParameterVo("displayableCandleCount", apitool.ToolParameterKindInteger, "可顯示根數，與 interval 擇一"),
		},
		Condense: condensedKCandleSeries,
	},
	{
		Name:        "trading_get_k_candle",
		Description: "讀一根指定的現貨 K 線。",
		Verb:        apitool.RequestVerbRead,
		Path:        "/k-candles/{symbol}/{openTime}",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewPathParameterVo("symbol", "交易標的"),
			apitool.NewPathParameterVo("openTime", "起始時間"),
		},
	},
	{
		Name:        "trading_update_k_candle",
		Description: "改一根現貨 K 線的價量。",
		Verb:        apitool.RequestVerbReplace,
		Path:        "/k-candles/{symbol}/{openTime}",
		Parameters: slices.Concat(
			[]apitool.ToolParameterVo{
				apitool.NewPathParameterVo("symbol", "交易標的"),
				apitool.NewPathParameterVo("openTime", "起始時間"),
			},
			kCandlePriceParameters,
		),
	},
	{
		Name:        "trading_delete_k_candle",
		Description: "刪掉一根現貨 K 線。",
		Verb:        apitool.RequestVerbRemove,
		Path:        "/k-candles/{symbol}/{openTime}",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewPathParameterVo("symbol", "交易標的"),
			apitool.NewPathParameterVo("openTime", "起始時間"),
		},
	},
	{
		Name:        "trading_backfill_k_candles",
		Description: "把現貨 K 線從最後一根補到現在（指定天數用 trading_sync_k_candle_history）。",
		Verb:        apitool.RequestVerbSubmit,
		Path:        "/k-candles/backfill",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewRequiredBodyParameterVo("symbol", apitool.ToolParameterKindString, "交易標的"),
		},
		WaitTier: apitool.WaitTierLong,
	},
	{
		Name:        "trading_sync_k_candle_history",
		Description: "補齊現貨歷史 K 線（只補缺漏）。立刻回輪次 ID，用 trading_get_k_candle_history_sync 看進度。",
		Verb:        apitool.RequestVerbSubmit,
		Path:        "/k-candles/history",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewRequiredBodyParameterVo("symbol", apitool.ToolParameterKindString, "交易標的"),
			apitool.NewRequiredBodyParameterVo("lookbackDays", apitool.ToolParameterKindInteger, "回溯天數（無預設）"),
		},
	},
	{
		Name:        "trading_get_k_candle_history_sync",
		Description: "看現貨歷史同步進度。fetchFailureReason 是來源不答話（仍算 succeeded；連續 15 個交易日沒資料多半是代號不對），failureReason 是服務故障。presumedClosedDayCount 是當成休市跳過的天數，skippedCount 是不合格的根數。",
		Verb:        apitool.RequestVerbRead,
		Path:        "/k-candles/history/{id}",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewPathParameterVo("id", "歷史同步輪次 ID"),
		},
	},
	{
		Name:        "trading_peek_live_k_candle",
		Description: "看一眼現貨標的的即時 1m K 線。status：forming（還在走）、closed（走完已存入）、stalled（重連中，等一下就好）、unavailable（分不到即時名額，**不會自己好**，要改觀察清單）、marketClosed（休市，什麼都別做）。等滿沒有更新是正常結果。",
		Verb:        apitool.RequestVerbRead,
		Path:        "/k-candles/live",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewRequiredQueryParameterVo("symbol", apitool.ToolParameterKindString, "交易標的"),
		},
		WaitTier: apitool.WaitTierLiveUpdate,
	},
}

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
