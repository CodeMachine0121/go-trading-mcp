package main

import (
	"time"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

func contractKCandleFigureParameters() []apitool.ToolParameterVo {
	return []apitool.ToolParameterVo{
		bodyParameter("open", apitool.ToolParameterKindString, "開盤價", true),
		bodyParameter("high", apitool.ToolParameterKindString, "最高價", true),
		bodyParameter("low", apitool.ToolParameterKindString, "最低價", true),
		bodyParameter("close", apitool.ToolParameterKindString, "收盤價", true),
		bodyParameter("volume", apitool.ToolParameterKindString, "成交量", true),
		bodyParameter("quoteVolume", apitool.ToolParameterKindString, "成交額", true),
		bodyParameter("takerBuyBaseVolume", apitool.ToolParameterKindString, "主動買入量", true),
		bodyParameter("takerBuyQuoteVolume", apitool.ToolParameterKindString, "主動買入額", true),
		bodyParameter("tradeCount", apitool.ToolParameterKindInteger, "成交筆數", true),
		bodyParameter("markOpen", apitool.ToolParameterKindString, "標記開盤", true),
		bodyParameter("markHigh", apitool.ToolParameterKindString, "標記最高", true),
		bodyParameter("markLow", apitool.ToolParameterKindString, "標記最低", true),
		bodyParameter("markClose", apitool.ToolParameterKindString, "標記收盤", true),
		bodyParameter("indexOpen", apitool.ToolParameterKindString, "指數開盤", true),
		bodyParameter("indexHigh", apitool.ToolParameterKindString, "指數最高", true),
		bodyParameter("indexLow", apitool.ToolParameterKindString, "指數最低", true),
		bodyParameter("indexClose", apitool.ToolParameterKindString, "指數收盤", true),
		bodyParameter("premiumIndexOpen", apitool.ToolParameterKindString, "溢價開盤（可負）", true),
		bodyParameter("premiumIndexHigh", apitool.ToolParameterKindString, "溢價最高", true),
		bodyParameter("premiumIndexLow", apitool.ToolParameterKindString, "溢價最低", true),
		bodyParameter("premiumIndexClose", apitool.ToolParameterKindString, "溢價收盤", true),
	}
}

func contractRangeParameters() []apitool.ToolParameterVo {
	return []apitool.ToolParameterVo{
		queryParameter("symbol", apitool.ToolParameterKindString, "合約標的", true),
		queryParameter("startTime", apitool.ToolParameterKindString, "起（含）", true),
		queryParameter("endTime", apitool.ToolParameterKindString, "訖（含）", true),
	}
}

func contractApiTools(liveUpdateWaitLimit time.Duration, longRequestWaitLimit time.Duration) []apitool.ApiToolDomain {
	return []apitool.ApiToolDomain{
		apitool.NewApiToolDomain(
			"trading_create_contract_k_candle",
			"新增或覆蓋一根**永續合約** 1m K 線（一般由系統自抓）。",
			apitool.RequestVerbSubmit, "/contract-k-candles",
			append([]apitool.ToolParameterVo{
				bodyParameter("symbol", apitool.ToolParameterKindString, "合約標的", true),
				bodyParameter("openTime", apitool.ToolParameterKindString, "起始時間", true),
			}, contractKCandleFigureParameters()...)...,
		),
		apitool.NewApiToolDomain(
			"trading_list_contract_k_candles",
			"查區間的**永續合約** 1m K 線（null 是沒有資料，不是零，用 trading_sync_contract_k_candle_history 補）。長區間改用 trading_get_contract_k_candle_series。",
			apitool.RequestVerbRead, "/contract-k-candles",
			contractRangeParameters()...,
		),
		apitool.NewApiToolDomain(
			"trading_get_contract_k_candle_series",
			"查區間的**永續合約**彙總 K 線序列（含標記／指數／溢價；null 是沒有資料，不是零）。都不給刻度時由系統挑，照抄回覆的實際刻度。超過 200 根只留最新 200 根。",
			apitool.RequestVerbRead, "/contract-k-candles/series",
			append(contractRangeParameters(),
				queryParameter("interval", apitool.ToolParameterKindString, "與 displayableCandleCount 擇一", false),
				queryParameter("displayableCandleCount", apitool.ToolParameterKindInteger, "可顯示根數，與 interval 擇一", false),
			)...,
		).CondensedBy(condensedKCandleSeries),
		apitool.NewApiToolDomain(
			"trading_get_contract_k_candle",
			"讀一根指定的永續合約 K 線。",
			apitool.RequestVerbRead, "/contract-k-candles/{symbol}/{openTime}",
			pathParameter("symbol", "合約標的"),
			pathParameter("openTime", "起始時間"),
		),
		apitool.NewApiToolDomain(
			"trading_update_contract_k_candle",
			"改一根永續合約 K 線的數字。",
			apitool.RequestVerbReplace, "/contract-k-candles/{symbol}/{openTime}",
			append([]apitool.ToolParameterVo{
				pathParameter("symbol", "合約標的"),
				pathParameter("openTime", "起始時間"),
			}, contractKCandleFigureParameters()...)...,
		),
		apitool.NewApiToolDomain(
			"trading_delete_contract_k_candle",
			"刪掉一根永續合約 K 線。",
			apitool.RequestVerbRemove, "/contract-k-candles/{symbol}/{openTime}",
			pathParameter("symbol", "合約標的"),
			pathParameter("openTime", "起始時間"),
		),
		apitool.NewApiToolDomain(
			"trading_backfill_contract_k_candles",
			"把合約 K 線從最後一根補到現在（只補 K 線；指定天數或持倉統計用 trading_sync_contract_k_candle_history）。",
			apitool.RequestVerbSubmit, "/contract-k-candles/backfill",
			bodyParameter("symbol", apitool.ToolParameterKindString, "合約標的", true),
		).Waiting(longRequestWaitLimit),
		apitool.NewApiToolDomain(
			"trading_sync_contract_k_candle_history",
			"補齊永續合約的歷史 K 線與持倉統計（只補缺漏）。立刻回輪次 ID，用 trading_get_contract_k_candle_history_sync 看進度。",
			apitool.RequestVerbSubmit, "/contract-k-candles/history",
			bodyParameter("symbol", apitool.ToolParameterKindString, "合約標的", true),
			bodyParameter("lookbackDays", apitool.ToolParameterKindInteger, "回溯天數（無預設，超限拒絕）", true),
		),
		apitool.NewApiToolDomain(
			"trading_get_contract_k_candle_history_sync",
			"看合約歷史同步進度。外層是合約 K 線，positionStatistic 是持倉統計，兩組不加總。fetchFailureReason 是來源不答話（仍算 succeeded），failureReason 是服務故障。",
			apitool.RequestVerbRead, "/contract-k-candles/history/{id}",
			pathParameter("id", "合約歷史同步輪次 ID"),
		),
		apitool.NewApiToolDomain(
			"trading_peek_live_contract_k_candle",
			"看一眼**永續合約**標的的即時 1m K 線（最新價，不含標記價格）；只看得到合約追蹤名單上的。status：forming（還在走）、closed（走完了，一分鐘內存入）、stalled（重連中，等一下就好）。等滿沒有更新是正常結果。",
			apitool.RequestVerbRead, "/contract-k-candles/live",
			queryParameter("symbol", apitool.ToolParameterKindString, "合約標的", true),
		).Watching(liveUpdateWaitLimit),
		apitool.NewApiToolDomain(
			"trading_list_contract_trading_symbols",
			"列出系統認得的**永續合約**標的，追蹤中的是 isWatched=true。tradingSpecification 只含最小一級維持保證金率。",
			apitool.RequestVerbRead, "/contract-trading-symbols",
		),
		apitool.NewApiToolDomain(
			"trading_add_to_contract_watchlist",
			"把永續合約標的加進合約追蹤名單，並當場補齊行情與交易規格（約二十秒）。",
			apitool.RequestVerbSubmit, "/contract-watchlist",
			bodyParameter("symbol", apitool.ToolParameterKindString, "合約代號（可能與現貨不同，如 1000SHIBUSDT）", true),
		).Waiting(longRequestWaitLimit),
		apitool.NewApiToolDomain(
			"trading_remove_from_contract_watchlist",
			"把合約標的移出合約追蹤名單（歷史不刪）。監聽它的合約機器人會每一輪跳過它，移除前先用 trading_list_strategy_bots 確認。",
			apitool.RequestVerbRemove, "/contract-watchlist/{symbol}",
			pathParameter("symbol", "合約標的"),
		),
		apitool.NewApiToolDomain(
			"trading_list_contract_funding_rate_settlements",
			"查區間的資金費率結算。費率為正時做多的付給做空的；結算時間不要自行取整；markPrice 為 null 是沒記到，不是零。",
			apitool.RequestVerbRead, "/contract-funding-rate-settlements",
			contractRangeParameters()...,
		),
		apitool.NewApiToolDomain(
			"trading_list_contract_position_statistics",
			"查區間的每 5 分鐘持倉統計。即時來源只留最近三十天，更早的用 trading_sync_contract_k_candle_history 補。",
			apitool.RequestVerbRead, "/contract-position-statistics",
			contractRangeParameters()...,
		),
		apitool.NewApiToolDomain(
			"trading_get_contract_maintenance_margin_tiers",
			"查合約標的的完整維持保證金分級；空陣列表示交易服務沒設定金鑰或還沒抓到，不是錯誤。",
			apitool.RequestVerbRead, "/contract-maintenance-margin-tiers",
			queryParameter("symbol", apitool.ToolParameterKindString, "合約標的", true),
		),
	}
}
