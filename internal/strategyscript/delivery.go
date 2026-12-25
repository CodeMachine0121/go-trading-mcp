package strategyscript

import (
	"slices"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

// strategyScriptWriteParameters are shared by creating a script and rewriting one. The usage is not among them: the
// trading service refuses a rewrite that carries one, so only creating and switching take it.
var strategyScriptWriteParameters = []apitool.ToolParameterVo{
	apitool.NewRequiredBodyParameterVo("name", apitool.ToolParameterKindString, "策略腳本名稱"),
	apitool.NewOptionalBodyParameterVo("description", apitool.ToolParameterKindString, "市集讀者唯一看得到的說明"),
	apitool.NewRequiredBodyParameterVo("script", apitool.ToolParameterKindString,
		"Go 純運算算式：package main／import \"indicator\"／func Calculate(data []indicator.KCandle) 回傳 resultType；吃合約行情的收 []indicator.ContractKCandle。可用 math／sort，禁 os／net／time／亂數"),
	apitool.NewOptionalBodyParameterVo("resultType", apitool.ToolParameterKindString,
		"float（預設）／floatList／bool／boolList／signal（回測必用）"),
	apitool.NewOptionalBodyParameterVo("marketDataKind", apitool.ToolParameterKindString,
		"行情種類，建立後不得更換"),
	apitool.NewOptionalBodyParameterVo("parameters", apitool.ToolParameterKindArray,
		"算式宣告的旋鈕（見系統說明）"),
}

var tools = []apitool.ApiToolVo{
	{
		Name: "trading_create_strategy_script",
		Description: "建立一支策略腳本。marketDataKind 建立後不得更換。usage：要畫在圖上看的給 chart，要組策略、篩選或回測的給 calculation。\n\n" +
			"**合約行情（indicator.ContractKCandle）**：現貨 K 線有的每一項都有且同名（Symbol、OpenTimeUnixSeconds、Open、High、Low、Close、Volume、QuoteVolume、TakerBuyBaseVolume、TakerBuyQuoteVolume），另有 TradeCount；Mark、Index、PremiumIndex（各含 Open／High／Low／Close）；FundingRate（延續上次結算）與 FundingSettledInBar（為真那一格才真的收付）；OpenInterest、OpenInterestValue、AccountLongShare、AccountShortShare、AccountLongShortRatio、TopTraderPositionLongShare、TopTraderPositionShortShare、TopTraderPositionLongShortRatio；Footprint（PriceStep、由低到高的 Levels〔Price、BuyVolume、SellVolume、TradeCount〕、Delta、PointOfControl）。\n" +
			"**沒有值一律是零，分不出「沒錄到」與「真的是零」**；較早的持倉統計用 trading_sync_contract_k_candle_history 補。\n\n" +
			"**訂單流足跡**要宣告 kind 為 orderFlowPriceStep 的旋鈕才有，一次至多 31 個 UTC 日曆日（含回看與暖機），上限見 trading_backtest_contract_strategy_script。\n\n" +
			"使用者要的是合約腳本時，不要改寫成吃 K 線的去湊。",
		Verb: apitool.RequestVerbSubmit,
		Path: "/strategy-scripts",
		Parameters: slices.Concat(
			strategyScriptWriteParameters,
			[]apitool.ToolParameterVo{
				apitool.NewOptionalBodyParameterVo("usage", apitool.ToolParameterKindString, "chart 或 calculation（預設）"),
			},
		),
	},
	{
		Name:        "trading_list_strategy_scripts",
		Description: "列出你用得到的策略腳本：自己寫的（mine）與市集副本（adopted，看不到算式）。清單不含原始碼，要讀算式用 trading_get_strategy_script。",
		Verb:        apitool.RequestVerbRead,
		Path:        "/strategy-scripts",
		Condense: func(content string) string {
			return NewStrategyScriptListResponseDomain(content).ToCondensedContent()
		},
	},
	{
		Name:        "trading_get_strategy_script",
		Description: "讀一支策略腳本的完整內容，含算式與旋鈕；市集副本沒有算式。",
		Verb:        apitool.RequestVerbRead,
		Path:        "/strategy-scripts/{id}",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewPathParameterVo("id", "策略腳本識別碼"),
		},
	},
	{
		Name:        "trading_update_strategy_script",
		Description: "改一支**你自己的**策略腳本（整份改寫；只有 marketDataKind 不給時保留原本的，且不能更換）。市集副本改不動。改用途用 trading_switch_strategy_script_usage。合約行情的欄位見 trading_create_strategy_script。",
		Verb:        apitool.RequestVerbReplace,
		Path:        "/strategy-scripts/{id}",
		Parameters: slices.Concat(
			[]apitool.ToolParameterVo{
				apitool.NewPathParameterVo("id", "要改哪一支"),
			},
			strategyScriptWriteParameters,
		),
	},
	{
		Name:        "trading_delete_strategy_script",
		Description: "刪掉一支你自己的策略腳本。",
		Verb:        apitool.RequestVerbRemove,
		Path:        "/strategy-scripts/{id}",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewPathParameterVo("id", "要刪哪一支"),
		},
	},
	{
		Name:        "trading_publish_strategy_script",
		Description: "把一支你自己寫的策略腳本上架到市集。從市集加入的副本不能再上架。",
		Verb:        apitool.RequestVerbSubmit,
		Path:        "/strategy-scripts/{id}/publication",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewPathParameterVo("id", "要上架哪一支"),
		},
	},
	{
		Name:        "trading_withdraw_strategy_script",
		Description: "把一支策略腳本從市集下架。已經加入的人手上的是自己的副本，不受影響。",
		Verb:        apitool.RequestVerbRemove,
		Path:        "/strategy-scripts/{id}/publication",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewPathParameterVo("id", "要下架哪一支"),
		},
	},
	{
		Name:        "trading_browse_marketplace",
		Description: "瀏覽市集上架中的策略腳本（只有名字與說明，看不到算式）。",
		Verb:        apitool.RequestVerbRead,
		Path:        "/marketplace/strategy-scripts",
	},
	{
		Name:        "trading_adopt_strategy_script",
		Description: "把市集上的一支策略腳本**複製一份給你**，出現在 adopted 清單。副本看不到算式、改不動、不能再上架，作者之後的改動不會影響它。已有同名的會被拒絕。",
		Verb:        apitool.RequestVerbSubmit,
		Path:        "/marketplace/strategy-scripts/{id}/adoption",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewPathParameterVo("id", "要加入哪一支"),
		},
	},
	{
		Name:        "trading_switch_strategy_script_usage",
		Description: "切換一支你自己的策略腳本（含市集副本）的用途。**切成 chart 時，正被交易策略或篩選設定用著就會被拒絕**（strategyScriptUsageInUse，會說出是哪幾份）：照原話告訴使用者先把它換掉，不要重送。",
		Verb:        apitool.RequestVerbReplace,
		Path:        "/strategy-scripts/{id}/usage",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewPathParameterVo("id", "要切換哪一支"),
			apitool.NewRequiredBodyParameterVo("usage", apitool.ToolParameterKindString, "chart 或 calculation"),
		},
	},
}

// Deps is what the composition root hands over.
type Deps struct {
	ToolHandler *apitool.Handler
}

// Register offers the tools of the strategy scripts and of the marketplace on the server.
func Register(server *mcp.Server, deps Deps) {
	deps.ToolHandler.Register(server, tools...)
}
