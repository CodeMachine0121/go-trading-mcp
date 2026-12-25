package contractkcandle

import (
	"slices"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

var contractKCandleFigureParameters = []apitool.ToolParameterVo{
	apitool.NewRequiredBodyParameterVo("open", apitool.ToolParameterKindString, "開盤價"),
	apitool.NewRequiredBodyParameterVo("high", apitool.ToolParameterKindString, "最高價"),
	apitool.NewRequiredBodyParameterVo("low", apitool.ToolParameterKindString, "最低價"),
	apitool.NewRequiredBodyParameterVo("close", apitool.ToolParameterKindString, "收盤價"),
	apitool.NewRequiredBodyParameterVo("volume", apitool.ToolParameterKindString, "成交量"),
	apitool.NewRequiredBodyParameterVo("quoteVolume", apitool.ToolParameterKindString, "成交額"),
	apitool.NewRequiredBodyParameterVo("takerBuyBaseVolume", apitool.ToolParameterKindString, "主動買入量"),
	apitool.NewRequiredBodyParameterVo("takerBuyQuoteVolume", apitool.ToolParameterKindString, "主動買入額"),
	apitool.NewRequiredBodyParameterVo("tradeCount", apitool.ToolParameterKindInteger, "成交筆數"),
	apitool.NewRequiredBodyParameterVo("markOpen", apitool.ToolParameterKindString, "標記開盤"),
	apitool.NewRequiredBodyParameterVo("markHigh", apitool.ToolParameterKindString, "標記最高"),
	apitool.NewRequiredBodyParameterVo("markLow", apitool.ToolParameterKindString, "標記最低"),
	apitool.NewRequiredBodyParameterVo("markClose", apitool.ToolParameterKindString, "標記收盤"),
	apitool.NewRequiredBodyParameterVo("indexOpen", apitool.ToolParameterKindString, "指數開盤"),
	apitool.NewRequiredBodyParameterVo("indexHigh", apitool.ToolParameterKindString, "指數最高"),
	apitool.NewRequiredBodyParameterVo("indexLow", apitool.ToolParameterKindString, "指數最低"),
	apitool.NewRequiredBodyParameterVo("indexClose", apitool.ToolParameterKindString, "指數收盤"),
	apitool.NewRequiredBodyParameterVo("premiumIndexOpen", apitool.ToolParameterKindString, "溢價開盤（可負）"),
	apitool.NewRequiredBodyParameterVo("premiumIndexHigh", apitool.ToolParameterKindString, "溢價最高"),
	apitool.NewRequiredBodyParameterVo("premiumIndexLow", apitool.ToolParameterKindString, "溢價最低"),
	apitool.NewRequiredBodyParameterVo("premiumIndexClose", apitool.ToolParameterKindString, "溢價收盤"),
}

var contractRangeParameters = []apitool.ToolParameterVo{
	apitool.NewRequiredQueryParameterVo("symbol", apitool.ToolParameterKindString, "合約標的"),
	apitool.NewRequiredQueryParameterVo("startTime", apitool.ToolParameterKindString, "起（含）"),
	apitool.NewRequiredQueryParameterVo("endTime", apitool.ToolParameterKindString, "訖（含）"),
}

var tools = []apitool.APIToolVo{
	{
		Name:        "trading_create_contract_k_candle",
		Description: "新增或覆蓋一根**永續合約** 1m K 線（一般由系統自抓）。",
		Verb:        apitool.RequestVerbSubmit,
		Path:        "/contract-k-candles",
		Parameters: slices.Concat(
			[]apitool.ToolParameterVo{
				apitool.NewRequiredBodyParameterVo("symbol", apitool.ToolParameterKindString, "合約標的"),
				apitool.NewRequiredBodyParameterVo("openTime", apitool.ToolParameterKindString, "起始時間"),
			},
			contractKCandleFigureParameters,
		),
	},
	{
		Name:        "trading_list_contract_k_candles",
		Description: "查區間的**永續合約** 1m K 線（null 是沒有資料，不是零，用 trading_sync_contract_k_candle_history 補）。長區間改用 trading_get_contract_k_candle_series。",
		Verb:        apitool.RequestVerbRead,
		Path:        "/contract-k-candles",
		Parameters:  contractRangeParameters,
	},
	{
		Name:        "trading_get_contract_k_candle",
		Description: "讀一根指定的永續合約 K 線。",
		Verb:        apitool.RequestVerbRead,
		Path:        "/contract-k-candles/{symbol}/{openTime}",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewPathParameterVo("symbol", "合約標的"),
			apitool.NewPathParameterVo("openTime", "起始時間"),
		},
	},
	{
		Name:        "trading_update_contract_k_candle",
		Description: "改一根永續合約 K 線的數字。",
		Verb:        apitool.RequestVerbReplace,
		Path:        "/contract-k-candles/{symbol}/{openTime}",
		Parameters: slices.Concat(
			[]apitool.ToolParameterVo{
				apitool.NewPathParameterVo("symbol", "合約標的"),
				apitool.NewPathParameterVo("openTime", "起始時間"),
			},
			contractKCandleFigureParameters,
		),
	},
	{
		Name:        "trading_delete_contract_k_candle",
		Description: "刪掉一根永續合約 K 線。",
		Verb:        apitool.RequestVerbRemove,
		Path:        "/contract-k-candles/{symbol}/{openTime}",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewPathParameterVo("symbol", "合約標的"),
			apitool.NewPathParameterVo("openTime", "起始時間"),
		},
	},
	{
		Name:        "trading_backfill_contract_k_candles",
		Description: "把合約 K 線從最後一根補到現在（只補 K 線；指定天數或持倉統計用 trading_sync_contract_k_candle_history）。",
		Verb:        apitool.RequestVerbSubmit,
		Path:        "/contract-k-candles/backfill",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewRequiredBodyParameterVo("symbol", apitool.ToolParameterKindString, "合約標的"),
		},
		WaitTier: apitool.WaitTierLong,
	},
	{
		Name:        "trading_sync_contract_k_candle_history",
		Description: "補齊永續合約的歷史 K 線與持倉統計（只補缺漏）。立刻回輪次 ID，用 trading_get_contract_k_candle_history_sync 看進度。",
		Verb:        apitool.RequestVerbSubmit,
		Path:        "/contract-k-candles/history",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewRequiredBodyParameterVo("symbol", apitool.ToolParameterKindString, "合約標的"),
			apitool.NewRequiredBodyParameterVo("lookbackDays", apitool.ToolParameterKindInteger, "回溯天數（無預設，超限拒絕）"),
		},
	},
	{
		Name:        "trading_get_contract_k_candle_history_sync",
		Description: "看合約歷史同步進度。外層是合約 K 線，positionStatistic 是持倉統計，兩組不加總。fetchFailureReason 是來源不答話（仍算 succeeded），failureReason 是服務故障。",
		Verb:        apitool.RequestVerbRead,
		Path:        "/contract-k-candles/history/{id}",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewPathParameterVo("id", "合約歷史同步輪次 ID"),
		},
	},
	{
		Name:        "trading_peek_live_contract_k_candle",
		Description: "看一眼**永續合約**標的的即時 1m K 線（最新價，不含標記價格）；只看得到合約追蹤名單上的。status：forming（還在走）、closed（走完了，一分鐘內存入）、stalled（重連中，等一下就好）。等滿沒有更新是正常結果。",
		Verb:        apitool.RequestVerbRead,
		Path:        "/contract-k-candles/live",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewRequiredQueryParameterVo("symbol", apitool.ToolParameterKindString, "合約標的"),
		},
		WaitTier: apitool.WaitTierLiveUpdate,
	},
}

// kCandleSeriesTool lacks how a long series is shortened. That rule belongs to the spot K candles and comes in with
// Deps.
var kCandleSeriesTool = apitool.APIToolVo{
	Name:        "trading_get_contract_k_candle_series",
	Description: "查區間的**永續合約**彙總 K 線序列（含標記／指數／溢價；null 是沒有資料，不是零）。都不給刻度時由系統挑，照抄回覆的實際刻度。超過 200 根只留最新 200 根。",
	Verb:        apitool.RequestVerbRead,
	Path:        "/contract-k-candles/series",
	Parameters: slices.Concat(
		contractRangeParameters,
		[]apitool.ToolParameterVo{
			apitool.NewOptionalQueryParameterVo("interval", apitool.ToolParameterKindString, "與 displayableCandleCount 擇一"),
			apitool.NewOptionalQueryParameterVo("displayableCandleCount", apitool.ToolParameterKindInteger, "可顯示根數，與 interval 擇一"),
		},
	),
}

// Deps is what the composition root hands over.
type Deps struct {
	ToolHandler *apitool.Handler
	// CondenseKCandleSeries is the one rule for a long series, of spot and contract candles alike.
	CondenseKCandleSeries func(content string) string
}

// Register offers the tools of the K candles of perpetual contracts on the server. It panics without the rule for a
// long series: the tool would hand on every candle, and nobody would be told.
func Register(server *mcp.Server, deps Deps) {
	if deps.CondenseKCandleSeries == nil {
		panic("contractkcandle: Deps.CondenseKCandleSeries is missing")
	}
	seriesTool := kCandleSeriesTool
	seriesTool.Condense = deps.CondenseKCandleSeries

	deps.ToolHandler.Register(server, slices.Concat(tools, []apitool.APIToolVo{seriesTool})...)
}
