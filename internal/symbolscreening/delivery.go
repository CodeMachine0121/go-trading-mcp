package symbolscreening

import (
	"slices"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

var symbolScreeningProfileWriteParameters = []apitool.ToolParameterVo{
	apitool.NewRequiredBodyParameterVo("name", apitool.ToolParameterKindString, "設定名稱（同一管理員不可同名）"),
	apitool.NewRequiredBodyParameterVo("strategyScriptId", apitool.ToolParameterKindInteger,
		"自己的合約、signal、計算用策略腳本，不可宣告訂單流"),
	apitool.NewRequiredBodyParameterVo("aggregationInterval", apitool.ToolParameterKindString, "看盤間隔（僅 4h 或 1d）"),
	apitool.NewOptionalBodyParameterVo("parameterValues", apitool.ToolParameterKindArray, "旋鈕值"),
	apitool.NewOptionalBodyParameterVo("tradingMode", apitool.ToolParameterKindString, "longShort／longOnly／shortOnly（預設 longOnly）"),
	apitool.NewOptionalBodyParameterVo("leverage", apitool.ToolParameterKindString, "槓桿倍數（預設 1）"),
	apitool.NewOptionalBodyParameterVo("entryCostPercentage", apitool.ToolParameterKindString, "單邊手續費 %（預設 0.05）"),
	apitool.NewOptionalBodyParameterVo("slippagePercentage", apitool.ToolParameterKindString, "滑價 %（預設 0.05）"),
	apitool.NewOptionalBodyParameterVo("historyDays", apitool.ToolParameterKindInteger, "歷史天數（180～1825，預設 730）"),
	apitool.NewOptionalBodyParameterVo("segmentCount", apitool.ToolParameterKindInteger, "切分段數（2～6，預設 3）"),
	apitool.NewOptionalBodyParameterVo("minimumTradeCount", apitool.ToolParameterKindInteger, "最少平倉筆數（1～200，預設 6）"),
	apitool.NewOptionalBodyParameterVo("minimumAverageDailyQuoteVolume", apitool.ToolParameterKindString, "近 30 天日均成交額（預設 20000000）"),
	apitool.NewOptionalBodyParameterVo("baselineSymbols", apitool.ToolParameterKindArray, "現有組合標的（最多 10 個，算空窗縮短）"),
}

// symbolScreeningReadingHint arrives with a finished screening.
const symbolScreeningReadingHint = "candidates 依推薦序排列，recommendationRank 1 最值得考慮。status：passed、rejected（reason 照原話說；stage 是 basicCondition 或 portability）、unfinished（無法完成，不是標的不好）、cancelled、waiting、processing。contribution 只有設了現有組合才有：gapReductionDays 是加入後最長空窗縮短了幾天。**通過只代表經得起分段檢查，不是買賣建議**，回覆時務必帶到。"

var tools = []apitool.ApiToolVo{
	{
		Name:        "trading_list_symbol_screening_profiles",
		Description: "【管理員】列出自己的標的篩選設定。",
		Verb:        apitool.RequestVerbRead,
		Path:        "/symbol-screening-profiles",
	},
	{
		Name:        "trading_get_symbol_screening_profile",
		Description: "【管理員】看一份自己的篩選設定。",
		Verb:        apitool.RequestVerbRead,
		Path:        "/symbol-screening-profiles/{id}",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewPathParameterVo("id", "篩選設定 ID"),
		},
	},
	{
		Name:        "trading_create_symbol_screening_profile",
		Description: "【管理員】建立標的篩選設定。只送使用者說了的項目，其餘用預設。",
		Verb:        apitool.RequestVerbSubmit,
		Path:        "/symbol-screening-profiles",
		Parameters:  symbolScreeningProfileWriteParameters,
	},
	{
		Name:        "trading_update_symbol_screening_profile",
		Description: "【管理員】改寫篩選設定（整份改寫，未給的回預設值；不影響已送出的篩選）。",
		Verb:        apitool.RequestVerbReplace,
		Path:        "/symbol-screening-profiles/{id}",
		Parameters: slices.Concat(
			[]apitool.ToolParameterVo{
				apitool.NewPathParameterVo("id", "篩選設定 ID"),
			},
			symbolScreeningProfileWriteParameters,
		),
	},
	{
		Name:        "trading_delete_symbol_screening_profile",
		Description: "【管理員】刪除篩選設定；有篩選正在用時會被拒絕。",
		Verb:        apitool.RequestVerbRemove,
		Path:        "/symbol-screening-profiles/{id}",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewPathParameterVo("id", "篩選設定 ID"),
		},
	},
	{
		Name:        "trading_submit_symbol_screening_run",
		Description: "【管理員】送出標的篩選，立刻回編號：說給使用者，用 trading_get_symbol_screening_run 看結果；queued 會自動開始，不要重送。",
		Verb:        apitool.RequestVerbSubmit,
		Path:        "/symbol-screening-runs",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewRequiredBodyParameterVo("profileId", apitool.ToolParameterKindInteger, "篩選設定 ID"),
			apitool.NewRequiredBodyParameterVo("symbols", apitool.ToolParameterKindString, "逗號分隔合約標的，照使用者貼的原樣"),
		},
	},
	{
		Name:        "trading_list_symbol_screening_runs",
		Description: "【管理員】列出自己的標的篩選，新到舊；回覆時說出 totalCount。",
		Verb:        apitool.RequestVerbRead,
		Path:        "/symbol-screening-runs",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewOptionalQueryParameterVo("status", apitool.ToolParameterKindString, "queued／running／succeeded／failed／cancelled"),
			apitool.NewOptionalQueryParameterVo("limit", apitool.ToolParameterKindInteger, "最多幾筆（預設 20、上限 200）"),
		},
	},
	{
		Name:        "trading_get_symbol_screening_run",
		Description: "【管理員】看標的篩選的進度與結果；怎麼讀寫在回覆的 readingHint。failureReason 照原話說。",
		Verb:        apitool.RequestVerbRead,
		Path:        "/symbol-screening-runs/{id}",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewPathParameterVo("id", "標的篩選 ID"),
			apitool.NewOptionalQueryParameterVo("waitSeconds", apitool.ToolParameterKindInteger, "最多等幾秒（0 到 60，預設不等）"),
		},
		WaitTier: apitool.WaitTierBacktest,
		ReadingHint: apitool.ReadingHintVo{
			Text: symbolScreeningReadingHint, RecognisedByField: "candidates", NeedsFinishedRun: true,
		},
	},
	{
		Name:        "trading_cancel_symbol_screening_run",
		Description: "【管理員】取消排隊中或進行中的標的篩選；已處理完的標的保留結果。",
		Verb:        apitool.RequestVerbSubmit,
		Path:        "/symbol-screening-runs/{id}/cancel",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewPathParameterVo("id", "標的篩選 ID"),
		},
	},
}

// Deps is what the composition root hands over.
type Deps struct {
	ToolHandler *apitool.Handler
}

// Register offers the tools of the symbol screenings and their profiles on the server.
func Register(server *mcp.Server, deps Deps) {
	deps.ToolHandler.Register(server, tools...)
}
