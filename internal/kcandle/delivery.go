package kcandle

import (
	"slices"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

// kCandlePriceParameters are the price and volume figures of one K candle.
//
// They are shared by creating one and rewriting one, because they are the same eight
// figures and the trading service applies the same rules to both. Written twice, one
// copy would eventually be missing a figure that the other has.
var kCandlePriceParameters = []apitool.ToolParameterVo{
	apitool.NewRequiredBodyParameterVo("open", apitool.ToolParameterKindString, "開盤價"),
	apitool.NewRequiredBodyParameterVo("high", apitool.ToolParameterKindString, "最高價"),
	apitool.NewRequiredBodyParameterVo("low", apitool.ToolParameterKindString, "最低價"),
	apitool.NewRequiredBodyParameterVo("close", apitool.ToolParameterKindString, "收盤價"),
	apitool.NewRequiredBodyParameterVo("volume", apitool.ToolParameterKindString, "成交量"),
	apitool.NewOptionalBodyParameterVo("quoteVolume", apitool.ToolParameterKindString, "成交額（台股請省略）"),
	apitool.NewOptionalBodyParameterVo("takerBuyBaseVolume", apitool.ToolParameterKindString, "主動買入量（台股請省略）"),
	apitool.NewOptionalBodyParameterVo("takerBuyQuoteVolume", apitool.ToolParameterKindString, "主動買入額（台股請省略）"),
}

var tools = []apitool.ApiToolVo{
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
		Condense: func(content string) string {
			return NewKCandleSeriesResponseDomain(content).ToCondensedContent()
		},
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

// Deps is what the composition root hands over.
type Deps struct {
	ToolHandler *apitool.Handler
}

// Register offers the tools of the spot K candles on the server.
func Register(server *mcp.Server, deps Deps) {
	deps.ToolHandler.Register(server, tools...)
}
