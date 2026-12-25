package main

import (
	"time"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

func kCandleApiTools(liveUpdateWaitLimit time.Duration, longRequestWaitLimit time.Duration) []apitool.ApiToolDomain {
	return []apitool.ApiToolDomain{
		apitool.NewApiToolDomain(
			"trading_create_k_candle",
			"新增或覆蓋一根現貨 1m K 線（一般由系統自抓）。",
			apitool.RequestVerbSubmit, "/k-candles",
			append([]apitool.ToolParameterVo{
				bodyParameter("symbol", apitool.ToolParameterKindString, "交易標的", true),
				bodyParameter("openTime", apitool.ToolParameterKindString, "起始時間", true),
			}, kCandlePriceParameters()...)...,
		),
		apitool.NewApiToolDomain(
			"trading_list_k_candles",
			"查區間的現貨 1m K 線。長區間改用 trading_get_k_candle_series。",
			apitool.RequestVerbRead, "/k-candles",
			queryParameter("symbol", apitool.ToolParameterKindString, "交易標的", true),
			queryParameter("startTime", apitool.ToolParameterKindString, "起（含）", true),
			queryParameter("endTime", apitool.ToolParameterKindString, "訖（含）", true),
		),
		apitool.NewApiToolDomain(
			"trading_get_k_candle_series",
			"查區間的現貨彙總 K 線序列（UTC 零點切分）。都不給刻度時由系統挑，照抄回覆的實際刻度。超過 200 根只留最新 200 根。",
			apitool.RequestVerbRead, "/k-candles/series",
			queryParameter("symbol", apitool.ToolParameterKindString, "交易標的", true),
			queryParameter("startTime", apitool.ToolParameterKindString, "起（含）", true),
			queryParameter("endTime", apitool.ToolParameterKindString, "訖（含）", true),
			queryParameter("interval", apitool.ToolParameterKindString, "與 displayableCandleCount 擇一", false),
			queryParameter("displayableCandleCount", apitool.ToolParameterKindInteger, "可顯示根數，與 interval 擇一", false),
		).CondensedBy(condensedKCandleSeries),
		apitool.NewApiToolDomain(
			"trading_get_k_candle",
			"讀一根指定的現貨 K 線。",
			apitool.RequestVerbRead, "/k-candles/{symbol}/{openTime}",
			pathParameter("symbol", "交易標的"),
			pathParameter("openTime", "起始時間"),
		),
		apitool.NewApiToolDomain(
			"trading_update_k_candle",
			"改一根現貨 K 線的價量。",
			apitool.RequestVerbReplace, "/k-candles/{symbol}/{openTime}",
			append([]apitool.ToolParameterVo{
				pathParameter("symbol", "交易標的"),
				pathParameter("openTime", "起始時間"),
			}, kCandlePriceParameters()...)...,
		),
		apitool.NewApiToolDomain(
			"trading_delete_k_candle",
			"刪掉一根現貨 K 線。",
			apitool.RequestVerbRemove, "/k-candles/{symbol}/{openTime}",
			pathParameter("symbol", "交易標的"),
			pathParameter("openTime", "起始時間"),
		),
		apitool.NewApiToolDomain(
			"trading_backfill_k_candles",
			"把現貨 K 線從最後一根補到現在（指定天數用 trading_sync_k_candle_history）。",
			apitool.RequestVerbSubmit, "/k-candles/backfill",
			bodyParameter("symbol", apitool.ToolParameterKindString, "交易標的", true),
		).Waiting(longRequestWaitLimit),
		apitool.NewApiToolDomain(
			"trading_sync_k_candle_history",
			"補齊現貨歷史 K 線（只補缺漏）。立刻回輪次 ID，用 trading_get_k_candle_history_sync 看進度。",
			apitool.RequestVerbSubmit, "/k-candles/history",
			bodyParameter("symbol", apitool.ToolParameterKindString, "交易標的", true),
			bodyParameter("lookbackDays", apitool.ToolParameterKindInteger, "回溯天數（無預設）", true),
		),
		apitool.NewApiToolDomain(
			"trading_get_k_candle_history_sync",
			"看現貨歷史同步進度。fetchFailureReason 是來源不答話（仍算 succeeded；連續 15 個交易日沒資料多半是代號不對），failureReason 是服務故障。presumedClosedDayCount 是當成休市跳過的天數，skippedCount 是不合格的根數。",
			apitool.RequestVerbRead, "/k-candles/history/{id}",
			pathParameter("id", "歷史同步輪次 ID"),
		),
		apitool.NewApiToolDomain(
			"trading_peek_live_k_candle",
			"看一眼現貨標的的即時 1m K 線。status：forming（還在走）、closed（走完已存入）、stalled（重連中，等一下就好）、unavailable（分不到即時名額，**不會自己好**，要改觀察清單）、marketClosed（休市，什麼都別做）。等滿沒有更新是正常結果。",
			apitool.RequestVerbRead, "/k-candles/live",
			queryParameter("symbol", apitool.ToolParameterKindString, "交易標的", true),
		).Watching(liveUpdateWaitLimit),
	}
}

func tradingSymbolApiTools(longRequestWaitLimit time.Duration) []apitool.ApiToolDomain {
	return []apitool.ApiToolDomain{
		apitool.NewApiToolDomain(
			"trading_list_trading_symbols",
			"列出系統認得的現貨標的，觀察清單上的是 isWatched=true。交易時段與即時更新照欄位說，不要自行推算。",
			apitool.RequestVerbRead, "/trading-symbols",
		),
		apitool.NewApiToolDomain(
			"trading_add_to_watchlist",
			"把現貨標的加進觀察清單並補齊歷史。",
			apitool.RequestVerbSubmit, "/watchlist",
			bodyParameter("symbol", apitool.ToolParameterKindString, "交易標的代號", true),
			bodyParameter("market", apitool.ToolParameterKindString, "taiwanStock（台股）或 crypto（加密貨幣）", true),
		).Waiting(longRequestWaitLimit),
		apitool.NewApiToolDomain(
			"trading_remove_from_watchlist",
			"把現貨標的移出觀察清單（已存 K 線不刪）。",
			apitool.RequestVerbRemove, "/watchlist/{symbol}",
			pathParameter("symbol", "交易標的"),
		),
	}
}

func indicatorCalculationParameters() []apitool.ToolParameterVo {
	return []apitool.ToolParameterVo{
		bodyParameter("strategyScriptId", apitool.ToolParameterKindInteger,
			"既有策略腳本（與 script 擇一，兩種用途都能算）", false),
		bodyParameter("startTime", apitool.ToolParameterKindString, "觀察區間起點", true),
		bodyParameter("endTime", apitool.ToolParameterKindString, "截止時間（省略即現在）", false),
		bodyParameter("aggregationInterval", apitool.ToolParameterKindString, "彙總刻度", false),
		bodyParameter("script", apitool.ToolParameterKindString, "未存的算式（與 strategyScriptId 擇一）", false),
		bodyParameter("resultType", apitool.ToolParameterKindString, "float（預設）／floatList／bool／boolList／signal（回測必用）", false),
		bodyParameter("parameters", apitool.ToolParameterKindArray,
			"自帶算式時宣告的旋鈕（見系統說明）", false),
		bodyParameter("parameterValues", apitool.ToolParameterKindArray,
			"本次旋鈕值", false),
	}
}

func indicatorApiTools(longRequestWaitLimit time.Duration) []apitool.ApiToolDomain {
	return []apitool.ApiToolDomain{
		apitool.NewApiToolDomain(
			"trading_calculate_indicator",
			"用算式算一次**現貨**指標（strategyScriptId 與 script 擇一）；合約的用 trading_calculate_contract_indicator。只採用走完的刻度區間、不補洞；與交易時段沒有重疊會被拒絕。",
			apitool.RequestVerbSubmit, "/indicator-calculations",
			append([]apitool.ToolParameterVo{
				bodyParameter("symbol", apitool.ToolParameterKindString, "交易標的", true),
			}, indicatorCalculationParameters()...)...,
		).Waiting(longRequestWaitLimit),
		apitool.NewApiToolDomain(
			"trading_calculate_contract_indicator",
			"用算式算一次**永續合約**指標（strategyScriptId 與 script 擇一，算式須收 []indicator.ContractKCandle）；現貨的用 trading_calculate_indicator。走完的格子不夠算時會被拒絕並說出可用根數，先用 trading_backfill_contract_k_candles 補。訂單流上限見 trading_backtest_contract_strategy_script。",
			apitool.RequestVerbSubmit, "/contract-indicator-calculations",
			append([]apitool.ToolParameterVo{
				bodyParameter("symbol", apitool.ToolParameterKindString, "合約標的", true),
			}, indicatorCalculationParameters()...)...,
		).Waiting(longRequestWaitLimit),
	}
}
