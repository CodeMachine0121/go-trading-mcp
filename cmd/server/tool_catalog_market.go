package main

import (
	"time"

	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/domains"
	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/vo"
)

func kCandleApiTools(liveUpdateWaitLimit time.Duration, longRequestWaitLimit time.Duration) []domains.ApiToolDomain {
	return []domains.ApiToolDomain{
		domains.NewApiToolDomain(
			"trading_create_k_candle",
			"新增或覆蓋一根現貨 1m K 線（整分鐘起始、不得指向未來；一般由系統自抓，手動補資料／測試用）。",
			vo.RequestVerbSubmit, "/k-candles",
			append([]vo.ToolParameterVo{
				bodyParameter("symbol", vo.ToolParameterKindString, "交易標的（如 BTCUSDT、2330）", true),
				bodyParameter("openTime", vo.ToolParameterKindString, "起始時間（RFC3339 UTC）", true),
			}, kCandlePriceParameters()...)...,
		),
		domains.NewApiToolDomain(
			"trading_list_k_candles",
			"查區間的現貨 1m K 線（含起訖、由早到晚）；超過單次上限拒絕（長區間改用 trading_get_k_candle_series）；無資料回空陣列。",
			vo.RequestVerbRead, "/k-candles",
			queryParameter("symbol", vo.ToolParameterKindString, "交易標的", true),
			queryParameter("startTime", vo.ToolParameterKindString, "起（RFC3339 UTC，含）", true),
			queryParameter("endTime", vo.ToolParameterKindString, "訖（RFC3339 UTC，含）", true),
		),
		domains.NewApiToolDomain(
			"trading_get_k_candle_series",
			"查區間的現貨彙總 K 線序列（UTC 零點切分，無資料區間不產出）。**interval 與 displayableCandleCount 兩者只能給一個**（都不給由系統挑，請照抄回覆的實際刻度）。"+
				"超過 200 根時外掛僅保留最新 200 根並補上 kCandleTotalCount、kCandleReturnedCount、kCandlesTruncated 與 hint。",
			vo.RequestVerbRead, "/k-candles/series",
			queryParameter("symbol", vo.ToolParameterKindString, "交易標的", true),
			queryParameter("startTime", vo.ToolParameterKindString, "起（RFC3339 UTC，含）", true),
			queryParameter("endTime", vo.ToolParameterKindString, "訖（RFC3339 UTC，含）", true),
			queryParameter("interval", vo.ToolParameterKindString, "彙總刻度：1m／5m／15m／1h／4h／1d（與 displayableCandleCount 互斥）", false),
			queryParameter("displayableCandleCount", vo.ToolParameterKindInteger, "可顯示根數（>0，與 interval 互斥）", false),
		).CondensingKCandleSeries(),
		domains.NewApiToolDomain(
			"trading_get_k_candle",
			"讀一根指定的現貨 K 線（不存在回 404）。",
			vo.RequestVerbRead, "/k-candles/{symbol}/{openTime}",
			pathParameter("symbol", "交易標的"),
			pathParameter("openTime", "起始時間（RFC3339 UTC）"),
		),
		domains.NewApiToolDomain(
			"trading_update_k_candle",
			"改一根現貨 K 線的價量（由路徑 symbol 與 openTime 指定，內文勿重帶）。",
			vo.RequestVerbReplace, "/k-candles/{symbol}/{openTime}",
			append([]vo.ToolParameterVo{
				pathParameter("symbol", "交易標的"),
				pathParameter("openTime", "起始時間（RFC3339 UTC）"),
			}, kCandlePriceParameters()...)...,
		),
		domains.NewApiToolDomain(
			"trading_delete_k_candle",
			"刪掉一根現貨 K 線。",
			vo.RequestVerbRemove, "/k-candles/{symbol}/{openTime}",
			pathParameter("symbol", "交易標的"),
			pathParameter("openTime", "起始時間（RFC3339 UTC）"),
		),
		domains.NewApiToolDomain(
			"trading_backfill_k_candles",
			"手動從最後一根補齊現貨 K 線到現在（範圍依系統設定；指定天數改用 trading_sync_k_candle_history；未登錄回 404）。",
			vo.RequestVerbSubmit, "/k-candles/backfill",
			bodyParameter("symbol", vo.ToolParameterKindString, "交易標的", true),
		).Waiting(longRequestWaitLimit),
		domains.NewApiToolDomain(
			"trading_sync_k_candle_history",
			"非同步同步現貨歷史 K 線（立即回輪次 ID，用 trading_get_k_candle_history_sync 看進度；只寫缺漏，已齊全時 storedCount 為 0）。"+
				"落在平日的國定假日會被跳過、記在 presumedClosedDayCount，不會讓同步停下；例外是連續 15 個交易日都沒資料：那比任何休市都長，多半是來源不認得這個代號，同步會停下、原因寫在 fetchFailureReason。"+
				"天數須在 1 到上限間；未登錄回 404；同標的進行中回 409。",
			vo.RequestVerbSubmit, "/k-candles/history",
			bodyParameter("symbol", vo.ToolParameterKindString, "交易標的", true),
			bodyParameter("lookbackDays", vo.ToolParameterKindInteger, "回溯天數（無預設）", true),
		),
		domains.NewApiToolDomain(
			"trading_get_k_candle_history_sync",
			"看現貨歷史同步進度：status、completedChunks／totalChunks、storedCount、skippedCount、presumedClosedDayCount。"+
				"fetchFailureReason 是來源不答話（仍算 succeeded），failureReason 是服務故障；presumedClosedDayCount 是被跳過的平日數：來源說那一天沒有這個標的的資料，那一天跳過、繼續問下一天，不算來源不答話。它與 skippedCount 是兩件事：skippedCount 是來源答了、但某幾根不合格。",
			vo.RequestVerbRead, "/k-candles/history/{id}",
			pathParameter("id", "歷史同步輪次 ID"),
		),
		domains.NewApiToolDomain(
			"trading_peek_live_k_candle",
			"看一眼現貨標的即時 1m K 線（收到第一則即回，最多等幾秒；等滿無更新屬正常）。status 五選一："+
				"forming（走動中不存入）、closed（走完已存入）、stalled（重連中等一下就好）、"+
				"unavailable（這一檔分不到這個市場的即時名額，**不會自己好**，要改觀察清單）、"+
				"marketClosed（這個市場現在休市，**什麼都別做**）。",
			vo.RequestVerbRead, "/k-candles/live",
			queryParameter("symbol", vo.ToolParameterKindString, "交易標的", true),
		).Watching(liveUpdateWaitLimit),
	}
}

func tradingSymbolApiTools(longRequestWaitLimit time.Duration) []domains.ApiToolDomain {
	return []domains.ApiToolDomain{
		domains.NewApiToolDomain(
			"trading_list_trading_symbols",
			"列出系統認得的現貨標的（不等於觀察清單，觀察清單為 isWatched=true），帶 symbol、displayName、market、isWatched、isWithinTradingSession、hasTradingSession、hasLiveUpdates（後三項勿自行推算）。",
			vo.RequestVerbRead, "/trading-symbols",
		),
		domains.NewApiToolDomain(
			"trading_add_to_watchlist",
			"把現貨標的加進觀察清單並立刻補齊歷史（market 必填，系統不從代號猜）。",
			vo.RequestVerbSubmit, "/watchlist",
			bodyParameter("symbol", vo.ToolParameterKindString, "交易標的代號", true),
			bodyParameter("market", vo.ToolParameterKindString, "taiwanStock（台股）或 crypto（加密貨幣）", true),
		).Waiting(longRequestWaitLimit),
		domains.NewApiToolDomain(
			"trading_remove_from_watchlist",
			"把現貨標的移出觀察清單（只停止自動抓取，不刪已存 K 線）。",
			vo.RequestVerbRemove, "/watchlist/{symbol}",
			pathParameter("symbol", "交易標的"),
		),
	}
}

func indicatorCalculationParameters() []vo.ToolParameterVo {
	return []vo.ToolParameterVo{
		bodyParameter("strategyScriptId", vo.ToolParameterKindInteger,
			"既有策略腳本 ID（與 script 擇一）。**圖表用、計算用的都能算**——單純算一次指標不看用途", false),
		bodyParameter("startTime", vo.ToolParameterKindString, "觀察區間起點（RFC3339 UTC，必填）", true),
		bodyParameter("endTime", vo.ToolParameterKindString, "截止時間（省略或未來皆視同現在）", false),
		bodyParameter("aggregationInterval", vo.ToolParameterKindString, "彙總刻度：1m／5m／15m／1h／4h／1d（省略即 1m）", false),
		bodyParameter("script", vo.ToolParameterKindString, "未存算式（與 strategyScriptId 擇一）", false),
		bodyParameter("resultType", vo.ToolParameterKindString, "float（預設）／floatList／bool／boolList／signal（指名腳本時忽略）", false),
		bodyParameter("parameters", vo.ToolParameterKindArray,
			"自帶算式旋鈕（指名腳本時忽略）。"+parameterKindsNote+parameterValuesCheckedNote, false),
		bodyParameter("parameterValues", vo.ToolParameterKindArray,
			"本次旋鈕值 [{\"name\":…,\"value\":…}]（未宣告名字整次拒絕）", false),
	}
}

func indicatorApiTools(longRequestWaitLimit time.Duration) []domains.ApiToolDomain {
	return []domains.ApiToolDomain{
		domains.NewApiToolDomain(
			"trading_calculate_indicator",
			"用算式算一次現貨指標（strategyScriptId 與 script 二擇一）。**這一支只算現貨 K 線**；指名一支吃合約行情（marketDataKind 為 contractKCandle）的策略腳本會被拒絕——那一支要用 trading_calculate_contract_indicator 算。"+
				"只採用走完的刻度區間、不補洞；區間與交易時段無重疊拒絕；回應含 interval、usedCandleCount 與 openTimes；算式失敗回 422。",
			vo.RequestVerbSubmit, "/indicator-calculations",
			append([]vo.ToolParameterVo{
				bodyParameter("symbol", vo.ToolParameterKindString, "要算哪一個交易標的", true),
			}, indicatorCalculationParameters()...)...,
		).Waiting(longRequestWaitLimit),
		domains.NewApiToolDomain(
			"trading_calculate_contract_indicator",
			"在永續合約標的上算一次指標（規則與參數與 trading_calculate_indicator 一模一樣，只查合約且無交易時段限制；strategyScriptId 與 script 二擇一）。"+
				"會被拒絕的情況：指名的那一支**吃的是 K 線**（那一支要用 trading_calculate_indicator 算）、不存在／無權限（404）、走完格子湊不出最少可算根數時整次拒絕並說出**可用根數**與**最少可算根數**（先用 trading_backfill_contract_k_candles 補）、未宣告的 parameterValues；算式跑不動（含入口照現貨收 K 線）回 422。"+
				"\n\n合約算式入口 func Calculate(data []indicator.ContractKCandle) <依 resultType>（完整欄位與 Footprint 詳見 trading_create_strategy_script）；宣告 orderFlowPriceStep 時一次至多拿 31 個 UTC 日曆日（含回看根數）與價位上限，詳見 trading_backtest_contract_strategy_script。",
			vo.RequestVerbSubmit, "/contract-indicator-calculations",
			append([]vo.ToolParameterVo{
				bodyParameter("symbol", vo.ToolParameterKindString, "永續合約標的（如 BTCUSDT）", true),
			}, indicatorCalculationParameters()...)...,
		).Waiting(longRequestWaitLimit),
	}
}
