package main

import (
	"time"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

func symbolScreeningProfileWriteParameters() []apitool.ToolParameterVo {
	return []apitool.ToolParameterVo{
		bodyParameter("name", apitool.ToolParameterKindString, "設定名稱（同一管理員不可同名）", true),
		bodyParameter("strategyScriptId", apitool.ToolParameterKindInteger,
			"自己的合約、signal、計算用策略腳本，不可宣告訂單流", true),
		bodyParameter("aggregationInterval", apitool.ToolParameterKindString, "看盤間隔（僅 4h 或 1d）", true),
		bodyParameter("parameterValues", apitool.ToolParameterKindArray, "旋鈕值", false),
		bodyParameter("tradingMode", apitool.ToolParameterKindString, "longShort／longOnly／shortOnly（預設 longOnly）", false),
		bodyParameter("leverage", apitool.ToolParameterKindString, "槓桿倍數（預設 1）", false),
		bodyParameter("entryCostPercentage", apitool.ToolParameterKindString, "單邊手續費 %（預設 0.05）", false),
		bodyParameter("slippagePercentage", apitool.ToolParameterKindString, "滑價 %（預設 0.05）", false),
		bodyParameter("historyDays", apitool.ToolParameterKindInteger, "歷史天數（180～1825，預設 730）", false),
		bodyParameter("segmentCount", apitool.ToolParameterKindInteger, "切分段數（2～6，預設 3）", false),
		bodyParameter("minimumTradeCount", apitool.ToolParameterKindInteger, "最少平倉筆數（1～200，預設 6）", false),
		bodyParameter("minimumAverageDailyQuoteVolume", apitool.ToolParameterKindString, "近 30 天日均成交額（預設 20000000）", false),
		bodyParameter("baselineSymbols", apitool.ToolParameterKindArray, "現有組合標的（最多 10 個，算空窗縮短）", false),
	}
}

// symbolScreeningReadingHint arrives with a finished screening.
const symbolScreeningReadingHint = "candidates 依推薦序排列，recommendationRank 1 最值得考慮。status：passed、rejected（reason 照原話說；stage 是 basicCondition 或 portability）、unfinished（無法完成，不是標的不好）、cancelled、waiting、processing。contribution 只有設了現有組合才有：gapReductionDays 是加入後最長空窗縮短了幾天。**通過只代表經得起分段檢查，不是買賣建議**，回覆時務必帶到。"

func symbolScreeningApiTools(replayWaitLimit time.Duration) []apitool.ApiToolDomain {
	return []apitool.ApiToolDomain{
		apitool.NewApiToolDomain(
			"trading_list_symbol_screening_profiles",
			"【管理員】列出自己的標的篩選設定。",
			apitool.RequestVerbRead, "/symbol-screening-profiles",
		),
		apitool.NewApiToolDomain(
			"trading_get_symbol_screening_profile",
			"【管理員】看一份自己的篩選設定。",
			apitool.RequestVerbRead, "/symbol-screening-profiles/{id}",
			pathParameter("id", "篩選設定 ID"),
		),
		apitool.NewApiToolDomain(
			"trading_create_symbol_screening_profile",
			"【管理員】建立標的篩選設定。只送使用者說了的項目，其餘用預設。",
			apitool.RequestVerbSubmit, "/symbol-screening-profiles",
			symbolScreeningProfileWriteParameters()...,
		),
		apitool.NewApiToolDomain(
			"trading_update_symbol_screening_profile",
			"【管理員】改寫篩選設定（整份改寫，未給的回預設值；不影響已送出的篩選）。",
			apitool.RequestVerbReplace, "/symbol-screening-profiles/{id}",
			append([]apitool.ToolParameterVo{pathParameter("id", "篩選設定 ID")},
				symbolScreeningProfileWriteParameters()...)...,
		),
		apitool.NewApiToolDomain(
			"trading_delete_symbol_screening_profile",
			"【管理員】刪除篩選設定；有篩選正在用時會被拒絕。",
			apitool.RequestVerbRemove, "/symbol-screening-profiles/{id}",
			pathParameter("id", "篩選設定 ID"),
		),
		apitool.NewApiToolDomain(
			"trading_submit_symbol_screening_run",
			"【管理員】送出標的篩選，立刻回編號：說給使用者，用 trading_get_symbol_screening_run 看結果；queued 會自動開始，不要重送。",
			apitool.RequestVerbSubmit, "/symbol-screening-runs",
			bodyParameter("profileId", apitool.ToolParameterKindInteger, "篩選設定 ID", true),
			bodyParameter("symbols", apitool.ToolParameterKindString, "逗號分隔合約標的，照使用者貼的原樣", true),
		),
		apitool.NewApiToolDomain(
			"trading_list_symbol_screening_runs",
			"【管理員】列出自己的標的篩選，新到舊；回覆時說出 totalCount。",
			apitool.RequestVerbRead, "/symbol-screening-runs",
			queryParameter("status", apitool.ToolParameterKindString, "queued／running／succeeded／failed／cancelled", false),
			queryParameter("limit", apitool.ToolParameterKindInteger, "最多幾筆（預設 20、上限 200）", false),
		),
		apitool.NewApiToolDomain(
			"trading_get_symbol_screening_run",
			"【管理員】看標的篩選的進度與結果；怎麼讀寫在回覆的 readingHint。failureReason 照原話說。",
			apitool.RequestVerbRead, "/symbol-screening-runs/{id}",
			pathParameter("id", "標的篩選 ID"),
			queryParameter("waitSeconds", apitool.ToolParameterKindInteger, "最多等幾秒（0 到 60，預設不等）", false),
		).ExplainedOnceFinishedBy(symbolScreeningReadingHint, "candidates").Waiting(replayWaitLimit),
		apitool.NewApiToolDomain(
			"trading_cancel_symbol_screening_run",
			"【管理員】取消排隊中或進行中的標的篩選；已處理完的標的保留結果。",
			apitool.RequestVerbSubmit, "/symbol-screening-runs/{id}/cancel",
			pathParameter("id", "標的篩選 ID"),
		),
	}
}
