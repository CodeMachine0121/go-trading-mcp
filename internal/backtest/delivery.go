package backtest

import (
	"slices"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

// backtestParameters are the account rules a backtest trades by. Shared by backtesting a
// strategy script and backtesting a trading strategy, spot and contract alike.
//
// The test for belonging here is one question: **does that endpoint actually use it?**
// The two exit distances do — both backtests read them, because a trading strategy has
// no opinion about what its owner can sit through — so they are here, and a box added
// once is a box both abilities get.
//
// **Which set of rules to trade by is not here, and neither is borrowing.** A spot
// backtest has one set of rules and lends nothing, so there is nothing to ask. The
// contract backtests extend this list with their own boxes (contractBacktestParameters),
// the way contract candles are their own line rather than a flag on spot ones — a box
// here would put a choice back on the two backtests that cannot honour it. The spot ones
// extend it too (spotBacktestParameters): only they accumulate or backtest a portfolio,
// which is also why the symbol and the starting capital are not here — a contract
// backtest always needs both, and a spot one does not.
var backtestParameters = []apitool.ToolParameterVo{
	apitool.NewRequiredBodyParameterVo("startTime", apitool.ToolParameterKindString, "起點"),
	apitool.NewRequiredBodyParameterVo("endTime", apitool.ToolParameterKindString, "終點"),
	apitool.NewOptionalBodyParameterVo("fillTiming", apitool.ToolParameterKindString,
		"close（預設，當根收盤價）或 nextOpen（下根開盤價，最後一根不成交）。研發短線策略請用 nextOpen"),
	apitool.NewOptionalBodyParameterVo("validationStartTime", apitool.ToolParameterKindString,
		"切成調參段（inSample）與驗證段（validation）的時刻，兩段各自空手重演；不給則只有整段"),
	apitool.NewOptionalBodyParameterVo("positionSizingMode", apitool.ToolParameterKindString,
		"allIn（預設）／percentage／fixedAmount"),
	apitool.NewOptionalBodyParameterVo("positionSizingValue", apitool.ToolParameterKindString,
		"搭配 positionSizingMode 的數字"),
	apitool.NewOptionalBodyParameterVo("stopLossPercentage", apitool.ToolParameterKindString,
		"止損距進場價。不給就是不模擬止損。與機器人 positionPlan 同名、不同事"),
	apitool.NewOptionalBodyParameterVo("takeProfitPercentage", apitool.ToolParameterKindString,
		"止盈距進場價，可單獨給。同一根同時碰到止損與止盈算止損"),
	apitool.NewOptionalBodyParameterVo("entryCostPercentage", apitool.ToolParameterKindString,
		"開倉手續費，佔押下去的金額（合約為名目）。不給就是不計，成績偏樂觀；比較不同交易頻率時務必填"),
	apitool.NewOptionalBodyParameterVo("exitCostPercentage", apitool.ToolParameterKindString,
		"平倉手續費與稅。不給時沿用 entryCostPercentage。參考（先向使用者確認）：台股買 0.0855、賣 0.3855；幣安吃單各 0.1"),
	apitool.NewOptionalBodyParameterVo("slippagePercentage", apitool.ToolParameterKindString,
		"每次成交的不利滑點（強平不算）。不給就是不計，成績偏樂觀"),
	apitool.NewOptionalBodyParameterVo("parameterSweep", apitool.ToolParameterKindObject, "參數掃描，寫法見 trading_get_backtest_run"),
	apitool.NewOptionalBodyParameterVo("walkForwardValidation", apitool.ToolParameterKindObject, "滾動驗證，寫法見 trading_get_backtest_run"),
}

// spotBacktestParameters are the shared ones and what only a spot backtest can do. Whether
// a symbol or starting capital is missing depends on the rest of the request, so neither
// is demanded here; the trading service says so.
var spotBacktestParameters = slices.Concat(
	[]apitool.ToolParameterVo{
		apitool.NewOptionalBodyParameterVo("symbol", apitool.ToolParameterKindString, "交易標的；給了 portfolio 就不用"),
		apitool.NewOptionalBodyParameterVo("initialCapital", apitool.ToolParameterKindString,
			"起始資金，必填；只有 dcaAccumulation 不能給"),
		apitool.NewOptionalBodyParameterVo("executionMode", apitool.ToolParameterKindString,
			"singlePosition（預設，單一倉位）或 dcaAccumulation（定期定額累積），寫法見 trading_get_backtest_run"),
		apitool.NewOptionalBodyParameterVo("recurringDeposit", apitool.ToolParameterKindObject, "每期入金，只限 dcaAccumulation"),
		apitool.NewOptionalBodyParameterVo("orderSizing", apitool.ToolParameterKindObject, "每次買進花多少，只限 dcaAccumulation"),
		apitool.NewOptionalBodyParameterVo("allowScaleIn", apitool.ToolParameterKindBoolean,
			"持有中再出現買入信號時加不加買，只限 dcaAccumulation（預設 true）"),
		apitool.NewOptionalBodyParameterVo("portfolio", apitool.ToolParameterKindObject,
			"投資組合的標的與權重，寫法見 trading_get_backtest_run"),
	},
	backtestParameters,
)

var contractBacktestParameters = slices.Concat(
	[]apitool.ToolParameterVo{
		apitool.NewRequiredBodyParameterVo("symbol", apitool.ToolParameterKindString, "交易標的"),
		apitool.NewRequiredBodyParameterVo("initialCapital", apitool.ToolParameterKindString, "起始資金"),
	},
	backtestParameters,
	[]apitool.ToolParameterVo{
		apitool.NewOptionalBodyParameterVo("tradingMode", apitool.ToolParameterKindString,
			"longShort（預設，多空反手）／longOnly／shortOnly"),
		apitool.NewOptionalBodyParameterVo("leverage", apitool.ToolParameterKindString,
			"槓桿倍數（預設 1，做空 1 倍仍可能強平）；超過標的上限會被拒絕"),
	},
)

var tools = []apitool.ApiToolVo{
	{
		Name: "trading_backtest_strategy_script",
		Description: "拿**一支策略腳本**重演一段**現貨**行情。\n\n" +
			"**立刻回輪次（id、status），不等算完**：把輪次編號說給使用者，用 trading_get_backtest_run 看結果；queued 會自動開始，不要重送。同時筆數滿了就等，或用 trading_cancel_backtest_run 取消一筆。\n\n" +
			"也能跑**定期定額累積**（executionMode）與**投資組合**（portfolio），寫法見 trading_get_backtest_run。\n\n" +
			"只買進與賣出平倉，沒有放空、槓桿或交易模式；要那些或吃合約行情時改用 trading_backtest_contract_strategy_script。每一格只看得到腳本宣告的最大回看根數，指標需要幾根就宣告多大。研發策略時給 validationStartTime：只拿調參段調參數，只拿驗證段判斷好壞。",
		Verb: apitool.RequestVerbSubmit,
		Path: "/backtests",
		Parameters: slices.Concat(
			[]apitool.ToolParameterVo{
				apitool.NewOptionalBodyParameterVo("strategyScriptId", apitool.ToolParameterKindInteger,
					"既有的計算用策略腳本（與 script 擇一）"),
			},
			spotBacktestParameters,
			[]apitool.ToolParameterVo{
				apitool.NewOptionalBodyParameterVo("aggregationInterval", apitool.ToolParameterKindString,
					"彙總刻度"),
				apitool.NewOptionalBodyParameterVo("script", apitool.ToolParameterKindString,
					"未存的算式（與 strategyScriptId 擇一）"),
				apitool.NewOptionalBodyParameterVo("parameters", apitool.ToolParameterKindArray,
					"自帶算式時宣告的旋鈕（見系統說明）"),
				apitool.NewOptionalBodyParameterVo("parameterValues", apitool.ToolParameterKindArray,
					"本次旋鈕值，不寫回腳本"),
			},
		),
	},
	{
		Name: "trading_backtest_trading_strategy",
		Description: "拿**一份現貨交易策略**重演一段行情。立刻回輪次，不等算完，看結果與排隊規則同 trading_backtest_strategy_script。只重演現貨，也能跑定期定額累積與投資組合；放空、槓桿或合約交易策略用 trading_backtest_contract_trading_strategy。\n\n" +
			"各來源刻度不同時，以最細的為步調，較粗的只聽已走完的最後一根。",
		Verb: apitool.RequestVerbSubmit,
		Path: "/trading-strategies/{id}/backtests",
		Parameters: slices.Concat(
			[]apitool.ToolParameterVo{
				apitool.NewPathParameterVo("id", "要重演哪一份交易策略"),
			},
			spotBacktestParameters,
		),
	},
	{
		Name: "trading_backtest_contract_strategy_script",
		Description: "拿**一支吃合約行情的策略腳本**在逐倉合約帳戶上重演永續合約行情（吃 K 線的用 trading_backtest_strategy_script）。立刻回輪次，不等算完，看結果與排隊規則同 trading_backtest_strategy_script。\n\n" +
			"每注押保證金，成本照名目（保證金 × 槓桿）收，資金費率一律計入，強平看標記價格。還沒有交易規格的標的會被拒絕，先加入合約追蹤名單。\n\n" +
			"**訂單流上限（宣告 orderFlowPriceStep）**：一次至多 31 個 UTC 日曆日，回看根數與暖機都算在內；單格至多 1,000 價位、一次至多 2,000,000 價位。暖機取宣告的最大回看根數，**沒宣告就用 200 根**；交易策略則把各來源換算成最細刻度後取最大。機器人沒有暖機，每個來源各算「自己的回看根數 × 刻度」，超過時那個標的停擺（orderFlowRefused）。超過時：縮短區間、宣告較小的回看根數、換細一點的刻度，或放寬 orderFlowPriceStep。",
		Verb: apitool.RequestVerbSubmit,
		Path: "/contract-backtests",
		Parameters: slices.Concat(
			[]apitool.ToolParameterVo{
				apitool.NewOptionalBodyParameterVo("strategyScriptId", apitool.ToolParameterKindInteger,
					"既有的計算用策略腳本（與 script 擇一）"),
			},
			contractBacktestParameters,
			[]apitool.ToolParameterVo{
				apitool.NewOptionalBodyParameterVo("aggregationInterval", apitool.ToolParameterKindString,
					"彙總刻度"),
				apitool.NewOptionalBodyParameterVo("script", apitool.ToolParameterKindString,
					"未存的算式（與 strategyScriptId 擇一）"),
				apitool.NewOptionalBodyParameterVo("parameters", apitool.ToolParameterKindArray,
					"自帶算式時宣告的旋鈕（見系統說明）"),
				apitool.NewOptionalBodyParameterVo("parameterValues", apitool.ToolParameterKindArray,
					"本次旋鈕值，不寫回腳本"),
			},
		),
	},
	{
		Name: "trading_backtest_contract_trading_strategy",
		Description: "拿**一份吃合約行情的交易策略**在逐倉合約帳戶上重演永續合約行情（吃 K 線的用 trading_backtest_trading_strategy）。立刻回輪次，不等算完；合約帳戶規則與訂單流上限見 trading_backtest_contract_strategy_script。\n\n" +
			"各來源刻度不同時，以最細的為步調，較粗的只聽已走完的最後一根。",
		Verb: apitool.RequestVerbSubmit,
		Path: "/trading-strategies/{id}/contract-backtests",
		Parameters: slices.Concat(
			[]apitool.ToolParameterVo{
				apitool.NewPathParameterVo("id", "要重演哪一份交易策略"),
			},
			contractBacktestParameters,
		),
	},
	{
		Name: "trading_get_backtest_run",
		Description: "看一筆回測輪次：status 為 queued（會自動開始）、running（看 progressPercent）、succeeded（result 是成績單）、failed 或 cancelled。給 waitSeconds 可以順便等。failureReason 照原話說：「超過時間上限」與「被重新啟動打斷」不是腳本壞了。\n\n" +
			"**怎麼讀成績單寫在 result.readingHint，回覆使用者前先讀它。**\n\n" +
			"**參數掃描 parameterSweep**（四件回測能力都收）：{\"axes\":[{\"field\":\"strategyScriptParameter\",\"strategyScriptParameterName\":\"emaPeriod\",\"from\":\"10\",\"to\":\"30\",\"step\":\"10\"},{\"field\":\"stopLossPercentage\",\"values\":[\"1\",\"2\"]}]}。field 可為 stopLossPercentage、takeProfitPercentage、entryCostPercentage、exitCostPercentage、strategyScriptParameter（交易策略另給 signalSourceLabel），leverage 與 slippagePercentage 只限合約。取值給 from／to／step 或 values。最多兩軸、預設 100 格，**送出前先算格數**。整次是一筆輪次，比單次久很多。\n\n" +
			"**滾動驗證 walkForwardValidation**（須搭 parameterSweep、不可給 validationStartTime）：{\"tuningStretchDays\":180,\"validationStretchDays\":30,\"selectionMetric\":\"totalReturnRate\"}（或 maximumDrawdown、winRate）。每窗格在調參段挑一格，再跑緊接的驗證段；最多 24 窗格，窗格數 × 格數也受掃描上限限制。**沒說兩段長度就先問**。\n\n" +
			"**定期定額累積**（只限現貨）：executionMode 給 dcaAccumulation。帳戶從零開始，每期第一個交易日入金，每個買入信號買一筆，**只買不賣**；當期沒花完的留作現金，不併入下期預算。必給 recurringDeposit：{\"amount\":\"10000\",\"interval\":\"monthly\",\"forceDeployDaysBeforeEnd\":2}（interval 也可 weekly；forceDeployDaysBeforeEnd 是在期末倒數第幾個交易日把剩餘預算買完，0 即不強制）與 orderSizing：{\"mode\":\"fixedAmount\",\"value\":\"5000\"} 或 {\"mode\":\"halfRemainingBudget\"}。fillTiming 這時預設 nextOpen。不收 initialCapital、positionSizingMode、止損與止盈。\n\n" +
			"**投資組合 portfolio**（只限現貨，可搭定期定額累積）：{\"symbols\":[\"0050\",\"2330\"],\"weights\":[\"0.6\",\"0.4\"]}。最多 10 個同市場標的，權重合計 1；錢照權重分，不再平衡，整次一筆輪次。\n\n" +
			"這兩種都不能搭 validationStartTime、parameterSweep 或 walkForwardValidation。**使用者沒說入金金額、每次買多少或權重時先問，不要自己填**。",
		Verb: apitool.RequestVerbRead,
		Path: "/backtest-runs/{id}",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewPathParameterVo("id", "四件重演能力回的那個輪次 id"),
			apitool.NewOptionalQueryParameterVo("waitSeconds", apitool.ToolParameterKindInteger,
				"最多等幾秒（0 到 60，預設不等）"),
		},
		WaitTier: apitool.WaitTierBacktest,
		Condense: func(content string) string {
			return NewBacktestResultDomain(content).ToCondensedContent()
		},
	},
	{
		Name:        "trading_list_backtest_runs",
		Description: "列出自己的回測輪次，新到舊；回覆時說出 totalCount。使用者問起過去的回測時用這一件找，不要憑記憶重跑。參數掃描與滾動驗證的列沒有單一報酬率，改看 parameterSweep 與 walkForwardValidation。executionMode 為 dcaAccumulation 的是定期定額累積，報酬率已扣掉入金影響；投資組合的 symbol 是各標的以逗號相連。",
		Verb:        apitool.RequestVerbRead,
		Path:        "/backtest-runs",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewOptionalQueryParameterVo("status", apitool.ToolParameterKindString,
				"queued／running／succeeded／failed／cancelled"),
			apitool.NewOptionalQueryParameterVo("strategyScriptId", apitool.ToolParameterKindInteger, "只看這支策略腳本"),
			apitool.NewOptionalQueryParameterVo("tradingStrategyId", apitool.ToolParameterKindInteger, "只看這份交易策略"),
			apitool.NewOptionalQueryParameterVo("limit", apitool.ToolParameterKindInteger, "最多回幾筆（預設 20、上限 200）"),
		},
	},
	{
		Name:        "trading_cancel_backtest_run",
		Description: "取消一筆排隊中或進行中的回測輪次；已經結束的會被拒絕。",
		Verb:        apitool.RequestVerbSubmit,
		Path:        "/backtest-runs/{id}/cancel",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewPathParameterVo("id", "要取消哪一筆回測輪次"),
		},
	},
}

// Deps is what the composition root hands over.
type Deps struct {
	ToolHandler *apitool.Handler
}

// Register offers the tools that backtest a stretch of the market and those that look after such a run on the server.
func Register(server *mcp.Server, deps Deps) {
	deps.ToolHandler.Register(server, tools...)
}
