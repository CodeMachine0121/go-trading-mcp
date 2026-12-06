package main

import (
	"time"

	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/domains"
	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/vo"
)

// administratorOnlyNote is a concise reminder on every screening ability; the full admin-only policy lives in ServerOptions.Instructions.
const administratorOnlyNote = "\n\n**只有管理員能用**：非管理員被拒（「這是管理員功能」）照原話轉達、不要重試（見系統說明）。"

const symbolScreeningVerdictNote = "\n\n**結果讀法**：candidates 依推薦序排列（recommendationRank 1 是最值得考慮的）。status：passed（通過）、rejected（淘汰，stage 為 basicCondition 或 portability，reason 照原話說）、unfinished（無法完成，非標的不好）、cancelled、waiting／processing。" +
	"findings 含 historyDays、averageDailyQuoteVolume、segments、returnWithoutBestSegment；有現有組合時通過標的另有 contribution（**gapReductionDays 是加入後現有組合最長空窗縮短了幾天**、inMarketShare、overlapShare）。**通過只代表經得起分段檢查，不是買賣建議**（回覆時務必帶到）。"

func symbolScreeningProfileWriteParameters() []vo.ToolParameterVo {
	return []vo.ToolParameterVo{
		bodyParameter("name", vo.ToolParameterKindString, "設定名稱（同一管理員不可同名）", true),
		bodyParameter("strategyScriptId", vo.ToolParameterKindInteger,
			"自己的合約（contractKCandle）signal 策略腳本，不可宣告訂單流且**是計算用（usage 為 calculation）**——圖表用的會被拒絕", true),
		bodyParameter("aggregationInterval", vo.ToolParameterKindString, "看盤間隔（僅 4h 或 1d）", true),
		bodyParameter("parameterValues", vo.ToolParameterKindArray, "旋鈕值 [{\"name\":…,\"value\":…}]", false),
		bodyParameter("tradingMode", vo.ToolParameterKindString, "longShort／longOnly／shortOnly（預設 longOnly）", false),
		bodyParameter("leverage", vo.ToolParameterKindString, "槓桿倍數（預設 1）", false),
		bodyParameter("entryCostPercentage", vo.ToolParameterKindString, "單邊手續費 %（預設 0.05）", false),
		bodyParameter("slippagePercentage", vo.ToolParameterKindString, "滑價 %（預設 0.05）", false),
		bodyParameter("historyDays", vo.ToolParameterKindInteger, "歷史天數（180～1825，預設 730）", false),
		bodyParameter("segmentCount", vo.ToolParameterKindInteger, "切分段數（2～6，預設 3）", false),
		bodyParameter("minimumTradeCount", vo.ToolParameterKindInteger, "全段合計最少平倉筆數（1～200，預設 6）", false),
		bodyParameter("minimumAverageDailyQuoteVolume", vo.ToolParameterKindString, "近 30 天日均成交額 USDT（預設 20000000）", false),
		bodyParameter("baselineSymbols", vo.ToolParameterKindArray, "現有組合標的（最多 10 個，算空窗縮短）", false),
	}
}

func symbolScreeningApiTools(replayWaitLimit time.Duration) []domains.ApiToolDomain {
	return []domains.ApiToolDomain{
		domains.NewApiToolDomain(
			"trading_list_symbol_screening_profiles",
			"列出自己的標的篩選設定。"+administratorOnlyNote,
			vo.RequestVerbRead, "/symbol-screening-profiles",
		),
		domains.NewApiToolDomain(
			"trading_get_symbol_screening_profile",
			"看一份自己的篩選設定（別人的或不存在回「找不到」）。"+administratorOnlyNote,
			vo.RequestVerbRead, "/symbol-screening-profiles/{id}",
			pathParameter("id", "篩選設定 ID"),
		),
		domains.NewApiToolDomain(
			"trading_create_symbol_screening_profile",
			"建立標的篩選設定。**只送使用者說了的項目**，其餘交由交易服務套預設（730 天／3 段／6 筆／20M USDT／1x／0.05% 費與滑價／longOnly）。"+administratorOnlyNote,
			vo.RequestVerbSubmit, "/symbol-screening-profiles",
			symbolScreeningProfileWriteParameters()...,
		),
		domains.NewApiToolDomain(
			"trading_update_symbol_screening_profile",
			"改寫篩選設定（**整份改寫**，未給項目回預設值，不影響已送出的篩選）。"+administratorOnlyNote,
			vo.RequestVerbReplace, "/symbol-screening-profiles/{id}",
			append([]vo.ToolParameterVo{pathParameter("id", "篩選設定 ID")},
				symbolScreeningProfileWriteParameters()...)...,
		),
		domains.NewApiToolDomain(
			"trading_delete_symbol_screening_profile",
			"刪除篩選設定（有排隊或進行中篩選使用時拒絕）。"+administratorOnlyNote,
			vo.RequestVerbRemove, "/symbol-screening-profiles/{id}",
			pathParameter("id", "篩選設定 ID"),
		),
		domains.NewApiToolDomain(
			"trading_submit_symbol_screening_run",
			"非同步送出標的篩選（立即回 id／status，**把篩選編號說給使用者**，用 trading_get_symbol_screening_run 看進度；queued 會自動開始**不要重送**，已有排隊／進行中會被拒）。"+
				"**symbols 照使用者貼的原樣放進去**（逗號／大小寫／去重由交易服務整理，上限預設 20）。"+administratorOnlyNote,
			vo.RequestVerbSubmit, "/symbol-screening-runs",
			bodyParameter("profileId", vo.ToolParameterKindInteger, "篩選設定 ID", true),
			bodyParameter("symbols", vo.ToolParameterKindString, "逗號分隔合約標的，照使用者貼的原樣", true),
		),
		domains.NewApiToolDomain(
			"trading_list_symbol_screening_runs",
			"列出自己的標的篩選（新到舊，帶 totalCount；**回覆時說出總數**）。"+administratorOnlyNote,
			vo.RequestVerbRead, "/symbol-screening-runs",
			queryParameter("status", vo.ToolParameterKindString, "queued／running／succeeded／failed／cancelled", false),
			queryParameter("limit", vo.ToolParameterKindInteger, "最多幾筆（預設 20、上限 200）", false),
		),
		domains.NewApiToolDomain(
			"trading_get_symbol_screening_run",
			"看標的篩選進度與結果（queued／running／succeeded／failed／cancelled；failureReason 照原話說，超過時間上限或重啟打斷非策略壞了）。可帶 waitSeconds（最多 60）順便等；不是自己的回「找不到」。"+
				symbolScreeningVerdictNote+administratorOnlyNote,
			vo.RequestVerbRead, "/symbol-screening-runs/{id}",
			pathParameter("id", "標的篩選 ID"),
			queryParameter("waitSeconds", vo.ToolParameterKindInteger, "最多等幾秒（0～60，省略不等）", false),
		).Waiting(replayWaitLimit),
		domains.NewApiToolDomain(
			"trading_cancel_symbol_screening_run",
			"取消排隊中或進行中的標的篩選（已處理完的標的保留結果；已結束的不能取消）。"+administratorOnlyNote,
			vo.RequestVerbSubmit, "/symbol-screening-runs/{id}/cancel",
			pathParameter("id", "標的篩選 ID"),
		),
	}
}
