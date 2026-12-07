package main

import (
	"time"

	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/domains"
	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/vo"
)

func contractKCandleFigureParameters() []vo.ToolParameterVo {
	return []vo.ToolParameterVo{
		bodyParameter("open", vo.ToolParameterKindString, "開盤價（字串精確小數）", true),
		bodyParameter("high", vo.ToolParameterKindString, "最高價（≥low）", true),
		bodyParameter("low", vo.ToolParameterKindString, "最低價", true),
		bodyParameter("close", vo.ToolParameterKindString, "收盤價", true),
		bodyParameter("volume", vo.ToolParameterKindString, "成交量", true),
		bodyParameter("quoteVolume", vo.ToolParameterKindString, "成交額（必填）", true),
		bodyParameter("takerBuyBaseVolume", vo.ToolParameterKindString, "主動買入量", true),
		bodyParameter("takerBuyQuoteVolume", vo.ToolParameterKindString, "主動買入額", true),
		bodyParameter("tradeCount", vo.ToolParameterKindInteger, "成交筆數（0 合法，不得省略）", true),
		bodyParameter("markOpen", vo.ToolParameterKindString, "標記開盤（強平參考價，四項必填）", true),
		bodyParameter("markHigh", vo.ToolParameterKindString, "標記最高（≥markLow）", true),
		bodyParameter("markLow", vo.ToolParameterKindString, "標記最低", true),
		bodyParameter("markClose", vo.ToolParameterKindString, "標記收盤", true),
		bodyParameter("indexOpen", vo.ToolParameterKindString, "指數開盤（四項必填，≥0）", true),
		bodyParameter("indexHigh", vo.ToolParameterKindString, "指數最高（≥indexLow）", true),
		bodyParameter("indexLow", vo.ToolParameterKindString, "指數最低", true),
		bodyParameter("indexClose", vo.ToolParameterKindString, "指數收盤", true),
		bodyParameter("premiumIndexOpen", vo.ToolParameterKindString, "溢價開盤（可負，四項必填）", true),
		bodyParameter("premiumIndexHigh", vo.ToolParameterKindString, "溢價最高（≥premiumIndexLow）", true),
		bodyParameter("premiumIndexLow", vo.ToolParameterKindString, "溢價最低", true),
		bodyParameter("premiumIndexClose", vo.ToolParameterKindString, "溢價收盤", true),
	}
}

func contractRangeParameters() []vo.ToolParameterVo {
	return []vo.ToolParameterVo{
		queryParameter("symbol", vo.ToolParameterKindString, "永續合約標的（如 BTCUSDT）", true),
		queryParameter("startTime", vo.ToolParameterKindString, "起（RFC3339 UTC，含）", true),
		queryParameter("endTime", vo.ToolParameterKindString, "訖（RFC3339 UTC，含）", true),
	}
}

func contractApiTools(liveUpdateWaitLimit time.Duration, longRequestWaitLimit time.Duration) []domains.ApiToolDomain {
	return []domains.ApiToolDomain{
		domains.NewApiToolDomain(
			"trading_create_contract_k_candle",
			"新增或覆蓋一根**永續合約** 1m K 線（與現貨互不覆蓋，價量、成交筆數、標記／指數／溢價全部必填；一般由系統自抓）。",
			vo.RequestVerbSubmit, "/contract-k-candles",
			append([]vo.ToolParameterVo{
				bodyParameter("symbol", vo.ToolParameterKindString, "合約標的（如 BTCUSDT）", true),
				bodyParameter("openTime", vo.ToolParameterKindString, "起始時間（RFC3339 UTC，整分鐘、不指向未來）", true),
			}, contractKCandleFigureParameters()...)...,
		),
		domains.NewApiToolDomain(
			"trading_list_contract_k_candles",
			"查區間的**永續合約** 1m K 線（含起訖、由早到晚，帶標記／指數／溢價與成交筆數）。指數／溢價為 null 是舊資料非零（用 trading_sync_contract_k_candle_history 補）。單次有上限（長區間改用 trading_get_contract_k_candle_series）；結束早於開始會被拒絕。",
			vo.RequestVerbRead, "/contract-k-candles",
			contractRangeParameters()...,
		),
		domains.NewApiToolDomain(
			"trading_get_contract_k_candle_series",
			"查區間的**永續合約**彙總 K 線序列（含標記／指數／溢價與成交筆數；任一根舊資料缺指數或溢價則該格該線為 null）。"+
				"**interval 與 displayableCandleCount 兩者只能給一個**（都不給由系統挑，請照抄回覆的實際刻度）；超過單次上限會被拒絕。"+
				"超過 200 根時外掛僅保留最新 200 根並補上 kCandleTotalCount、kCandleReturnedCount、kCandlesTruncated 與 hint。",
			vo.RequestVerbRead, "/contract-k-candles/series",
			append(contractRangeParameters(),
				queryParameter("interval", vo.ToolParameterKindString, "彙總刻度：1m／5m／15m／1h／4h／1d（與 displayableCandleCount 互斥）", false),
				queryParameter("displayableCandleCount", vo.ToolParameterKindInteger, "可顯示根數（>0，與 interval 互斥）", false),
			)...,
		).CondensingKCandleSeries(),
		domains.NewApiToolDomain(
			"trading_get_contract_k_candle",
			"讀一根指定的永續合約 K 線（不存在回 404）。",
			vo.RequestVerbRead, "/contract-k-candles/{symbol}/{openTime}",
			pathParameter("symbol", "合約標的"),
			pathParameter("openTime", "起始時間（RFC3339 UTC）"),
		),
		domains.NewApiToolDomain(
			"trading_update_contract_k_candle",
			"改一根永續合約 K 線的數字（由路徑 symbol 與 openTime 指定，全部數字必填）。",
			vo.RequestVerbReplace, "/contract-k-candles/{symbol}/{openTime}",
			append([]vo.ToolParameterVo{
				pathParameter("symbol", "合約標的"),
				pathParameter("openTime", "起始時間（RFC3339 UTC）"),
			}, contractKCandleFigureParameters()...)...,
		),
		domains.NewApiToolDomain(
			"trading_delete_contract_k_candle",
			"刪掉一根永續合約 K 線（不影響現貨，不存在回 404）。",
			vo.RequestVerbRemove, "/contract-k-candles/{symbol}/{openTime}",
			pathParameter("symbol", "合約標的"),
			pathParameter("openTime", "起始時間（RFC3339 UTC）"),
		),
		domains.NewApiToolDomain(
			"trading_backfill_contract_k_candles",
			"手動從最後一根補齊合約 K 線到現在（範圍依系統設定；**它只補 K 線**，要補**三十天以前**的持倉統計，用 trading_sync_contract_k_candle_history；未登錄回 404）。",
			vo.RequestVerbSubmit, "/contract-k-candles/backfill",
			bodyParameter("symbol", vo.ToolParameterKindString, "合約標的", true),
		).Waiting(longRequestWaitLimit),
		domains.NewApiToolDomain(
			"trading_sync_contract_k_candle_history",
			"非同步同步永續合約歷史（立即回輪次 ID，與現貨無關，用 trading_get_contract_k_candle_history_sync 看進度）。只補缺漏與舊 K 線缺失的指數／溢價；"+
				"**同一趟也補持倉統計**：先補完合約 K 線，再用同一個回溯天數從歷史資料庫補持倉統計（只存沒有的；沒有那一天的檔案不算失敗；來源不答話只停下持倉統計那一份，整趟仍 succeeded）。未登錄回 404；同標的進行中回 409。",
			vo.RequestVerbSubmit, "/contract-k-candles/history",
			bodyParameter("symbol", vo.ToolParameterKindString, "合約標的", true),
			bodyParameter("lookbackDays", vo.ToolParameterKindInteger, "回溯天數（無預設，超限拒絕）", true),
		),
		domains.NewApiToolDomain(
			"trading_get_contract_k_candle_history_sync",
			"看合約歷史同步進度（ID 為合約自己那一串）。fetchFailureReason（來源不答話，這趟仍算 succeeded）與 failureReason（服務故障）不同；外層為合約 K 線，持倉統計在 positionStatistic（totalDays、completedDays、storedCount、skippedCount、fetchFailureReason），兩組分開、不加總。",
			vo.RequestVerbRead, "/contract-k-candles/history/{id}",
			pathParameter("id", "合約歷史同步輪次 ID"),
		),
		domains.NewApiToolDomain(
			"trading_peek_live_contract_k_candle",
			"看一眼**永續合約**標的即時 1m K 線（與 trading_peek_live_k_candle 是兩件事，這一件只看合約那一邊）。內容為**最新價** OHLCV、**不含標記價格**（標記／指數用 trading_list_contract_k_candles 讀）。"+
				"status 三選一：forming（這一根還在走，數字還會變，系統不存它）、closed（這一根走完了，但**不是由即時更新存下**——每分鐘那一輪會在一分鐘內把完整的那一根存進來）、stalled（即時更新斷了，系統自己在重連，**等一下就好**）；**不會**出現 unavailable 或 marketClosed。"+
				"**只看得到合約追蹤名單上的合約標的**（先用 trading_add_to_contract_watchlist 加；系統不認得的代號回找不到）；等滿沒有收到東西是正常結果，不是錯誤。",
			vo.RequestVerbRead, "/contract-k-candles/live",
			queryParameter("symbol", vo.ToolParameterKindString, "合約標的", true),
		).Watching(liveUpdateWaitLimit),
		domains.NewApiToolDomain(
			"trading_list_contract_trading_symbols",
			"列出系統認得的**永續合約**標的（與現貨清單獨立），帶 isWatched 與 tradingSpecification（為 null 表未記下；其中維持保證金率只是最小那一級，完整分級用 trading_get_contract_maintenance_margin_tiers）。",
			vo.RequestVerbRead, "/contract-trading-symbols",
		),
		domains.NewApiToolDomain(
			"trading_add_to_contract_watchlist",
			"把永續合約標的加進合約追蹤名單（獨立於現貨）；會驗證存在且為永續（來源不可用回 503），加完當場補齊合約 K 線、資金費率、近 30 天持倉統計與交易規格（約需二十秒屬正常）。",
			vo.RequestVerbSubmit, "/contract-watchlist",
			bodyParameter("symbol", vo.ToolParameterKindString, "合約代號（與現貨未必相同，如現貨 SHIBUSDT 在合約為 1000SHIBUSDT）", true),
		).Waiting(longRequestWaitLimit),
		domains.NewApiToolDomain(
			"trading_remove_from_contract_watchlist",
			"把合約標的移出合約追蹤名單：**只停止追蹤**，歷史資料一筆都不刪，現貨那邊完全不受影響。"+
				"但監聽標的裡有它的合約機器人會**在這個標的上失明**（每一輪都會跳過記 hold，同一台機器人的其他監聽標的照常）；移除前先用 trading_list_strategy_bots（contractKCandle）確認 watchedSymbols 裡有它。",
			vo.RequestVerbRemove, "/contract-watchlist/{symbol}",
			pathParameter("symbol", "合約標的"),
		),
		domains.NewApiToolDomain(
			"trading_list_contract_funding_rate_settlements",
			"查區間的資金費率結算（由早到晚：settlementTime、fundingRate、markPrice）。**費率為正時做多的人付給做空的人**、為負相反；結算時間可能帶毫秒尾數，**不要自行取整**；markPrice 為 null 是早年未記非零。會被拒絕的情況：結束早於開始、超過單次筆數上限。",
			vo.RequestVerbRead, "/contract-funding-rate-settlements",
			contractRangeParameters()...,
		),
		domains.NewApiToolDomain(
			"trading_list_contract_position_statistics",
			"查區間的每 5 分鐘持倉統計（openInterest／openInterestValue、account 多空人數比、topTraderPosition 大戶持倉比）。**即時來源只留最近三十天**，更早的可以用 trading_sync_contract_k_candle_history 補。會被拒絕的情況：結束早於開始、超過單次筆數上限（請分段查）。",
			vo.RequestVerbRead, "/contract-position-statistics",
			contractRangeParameters()...,
		),
		domains.NewApiToolDomain(
			"trading_get_contract_maintenance_margin_tiers",
			"查合約標的完整維持保證金分級（notionalFloor～Cap、maintenanceMarginRate、maintenanceAmount、maximumLeverage、confirmedAt）。需交易服務設定幣安帳戶金鑰才會有，未設或未抓回空陣列、不是錯誤；代號留白會被拒絕。",
			vo.RequestVerbRead, "/contract-maintenance-margin-tiers",
			queryParameter("symbol", vo.ToolParameterKindString, "合約標的", true),
		),
	}
}
