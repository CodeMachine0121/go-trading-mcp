package main

import (
	"time"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/domains"
)

func strategyScriptApiTools() []apitool.ApiToolDomain {
	return []apitool.ApiToolDomain{
		apitool.NewApiToolDomain(
			"trading_create_strategy_script",
			"建立一支策略腳本。marketDataKind 建立後不得更換。usage：要畫在圖上看的給 chart，要組策略、篩選或回測的給 calculation。\n\n"+
				"**合約行情（indicator.ContractKCandle）**：現貨 K 線有的每一項都有且同名（Symbol、OpenTimeUnixSeconds、Open、High、Low、Close、Volume、QuoteVolume、TakerBuyBaseVolume、TakerBuyQuoteVolume），另有 TradeCount；Mark、Index、PremiumIndex（各含 Open／High／Low／Close）；FundingRate（延續上次結算）與 FundingSettledInBar（為真那一格才真的收付）；OpenInterest、OpenInterestValue、AccountLongShare、AccountShortShare、AccountLongShortRatio、TopTraderPositionLongShare、TopTraderPositionShortShare、TopTraderPositionLongShortRatio；Footprint（PriceStep、由低到高的 Levels〔Price、BuyVolume、SellVolume、TradeCount〕、Delta、PointOfControl）。\n"+
				"**沒有值一律是零，分不出「沒錄到」與「真的是零」**；較早的持倉統計用 trading_sync_contract_k_candle_history 補。\n\n"+
				"**訂單流足跡**要宣告 kind 為 orderFlowPriceStep 的旋鈕才有，一次至多 31 個 UTC 日曆日（含回看與暖機），上限見 trading_backtest_contract_strategy_script。\n\n"+
				"使用者要的是合約腳本時，不要改寫成吃 K 線的去湊。",
			apitool.RequestVerbSubmit, "/strategy-scripts",
			append(strategyScriptWriteParameters(),
				strategyScriptUsageParameter("（預設）", false))...,
		),
		apitool.NewApiToolDomain(
			"trading_list_strategy_scripts",
			"列出你用得到的策略腳本：自己寫的（mine）與市集副本（adopted，看不到算式）。清單不含原始碼，要讀算式用 trading_get_strategy_script。",
			apitool.RequestVerbRead, "/strategy-scripts",
		).CondensedBy(func(content string) string {
			return domains.NewStrategyScriptListResponseDomain(content).ToCondensedContent()
		}),
		apitool.NewApiToolDomain(
			"trading_get_strategy_script",
			"讀一支策略腳本的完整內容，含算式與旋鈕；市集副本沒有算式。",
			apitool.RequestVerbRead, "/strategy-scripts/{id}",
			pathParameter("id", "策略腳本識別碼"),
		),
		apitool.NewApiToolDomain(
			"trading_update_strategy_script",
			"改一支**你自己的**策略腳本（整份改寫；只有 marketDataKind 不給時保留原本的，且不能更換）。市集副本改不動。改用途用 trading_switch_strategy_script_usage。合約行情的欄位見 trading_create_strategy_script。",
			apitool.RequestVerbReplace, "/strategy-scripts/{id}",
			append([]apitool.ToolParameterVo{pathParameter("id", "要改哪一支")},
				strategyScriptWriteParameters()...)...,
		),
		apitool.NewApiToolDomain(
			"trading_delete_strategy_script",
			"刪掉一支你自己的策略腳本。",
			apitool.RequestVerbRemove, "/strategy-scripts/{id}",
			pathParameter("id", "要刪哪一支"),
		),
		apitool.NewApiToolDomain(
			"trading_publish_strategy_script",
			"把一支你自己寫的策略腳本上架到市集。從市集加入的副本不能再上架。",
			apitool.RequestVerbSubmit, "/strategy-scripts/{id}/publication",
			pathParameter("id", "要上架哪一支"),
		),
		apitool.NewApiToolDomain(
			"trading_withdraw_strategy_script",
			"把一支策略腳本從市集下架。已經加入的人手上的是自己的副本，不受影響。",
			apitool.RequestVerbRemove, "/strategy-scripts/{id}/publication",
			pathParameter("id", "要下架哪一支"),
		),
		apitool.NewApiToolDomain(
			"trading_browse_marketplace",
			"瀏覽市集上架中的策略腳本（只有名字與說明，看不到算式）。",
			apitool.RequestVerbRead, "/marketplace/strategy-scripts",
		),
		apitool.NewApiToolDomain(
			"trading_adopt_strategy_script",
			"把市集上的一支策略腳本**複製一份給你**，出現在 adopted 清單。副本看不到算式、改不動、不能再上架，作者之後的改動不會影響它。已有同名的會被拒絕。",
			apitool.RequestVerbSubmit, "/marketplace/strategy-scripts/{id}/adoption",
			pathParameter("id", "要加入哪一支"),
		),
		apitool.NewApiToolDomain(
			"trading_switch_strategy_script_usage",
			"切換一支你自己的策略腳本（含市集副本）的用途。**切成 chart 時，正被交易策略或篩選設定用著就會被拒絕**（strategyScriptUsageInUse，會說出是哪幾份）：照原話告訴使用者先把它換掉，不要重送。",
			apitool.RequestVerbReplace, "/strategy-scripts/{id}/usage",
			pathParameter("id", "要切換哪一支"),
			strategyScriptUsageParameter("", true),
		),
	}
}

func tradingStrategyWriteParameters() []apitool.ToolParameterVo {
	return []apitool.ToolParameterVo{
		bodyParameter("name", apitool.ToolParameterKindString, "這份交易策略叫什麼", true),
		bodyParameter("signalSources", apitool.ToolParameterKindArray,
			"[{\"label\":\"短均線\",\"strategyScriptId\":1,\"aggregationInterval\":\"1h\",\"parameterValues\":[{\"name\":\"期數\",\"value\":20}]}]。只能指名你自己的（含市集副本）、計算用的策略腳本；各來源刻度可以不同", true),
		bodyParameter("buyCondition", apitool.ToolParameterKindObject,
			"條件樹：{\"sourceLabel\":\"短均線\",\"signal\":\"buy\"} 或 {\"operator\":\"and\",\"conditions\":[…]}（and／or）", true),
		bodyParameter("sellCondition", apitool.ToolParameterKindObject,
			"形狀同 buyCondition", true),
		bodyParameter("marketDataKind", apitool.ToolParameterKindString,
			"行情種類，建立後不得更換；每個來源的腳本都要吃同一種", false),
	}
}

func tradingStrategyApiTools() []apitool.ApiToolDomain {
	return []apitool.ApiToolDomain{
		apitool.NewApiToolDomain(
			"trading_create_trading_strategy",
			"建立一份交易策略：用買賣條件組合幾支策略腳本的信號。吃 K 線的掛現貨機器人，吃合約行情的掛合約機器人。\n\n"+
				"**交易策略沒有交易方向，送 tradingMode 會整份被拒絕**：方向設在合約機器人（tradingDirections）或合約回測（tradingMode），所以同一份可以同時養做多與做空的機器人。",
			apitool.RequestVerbSubmit, "/trading-strategies",
			tradingStrategyWriteParameters()...,
		),
		apitool.NewApiToolDomain(
			"trading_list_trading_strategies",
			"列出你的每一份交易策略。",
			apitool.RequestVerbRead, "/trading-strategies",
		),
		apitool.NewApiToolDomain(
			"trading_get_trading_strategy",
			"讀一份交易策略的完整內容。它沒有交易方向，方向在機器人或合約回測上。",
			apitool.RequestVerbRead, "/trading-strategies/{id}",
			pathParameter("id", "交易策略識別碼"),
		),
		apitool.NewApiToolDomain(
			"trading_update_trading_strategy",
			"改一份你自己的交易策略（整份改寫；只有 marketDataKind 不給時保留原本的，且不能更換）。交易策略沒有交易方向，送 tradingMode 會整份被拒絕。",
			apitool.RequestVerbReplace, "/trading-strategies/{id}",
			append([]apitool.ToolParameterVo{pathParameter("id", "要改哪一份")},
				tradingStrategyWriteParameters()...)...,
		),
		apitool.NewApiToolDomain(
			"trading_delete_trading_strategy",
			"刪掉一份你自己的交易策略。掛在它上面的策略機器人會受影響，刪之前先確認。",
			apitool.RequestVerbRemove, "/trading-strategies/{id}",
			pathParameter("id", "要刪哪一份"),
		),
	}
}

func backtestRunApiTools(replayWaitLimit time.Duration) []apitool.ApiToolDomain {
	return []apitool.ApiToolDomain{
		apitool.NewApiToolDomain(
			"trading_get_backtest_run",
			"看一筆回測輪次：status 為 queued（會自動開始）、running（看 progressPercent）、succeeded（result 是成績單）、failed 或 cancelled。給 waitSeconds 可以順便等。failureReason 照原話說：「超過時間上限」與「被重新啟動打斷」不是腳本壞了。\n\n"+
				"**怎麼讀成績單寫在 result.readingHint，回覆使用者前先讀它。**\n\n"+
				"**參數掃描 parameterSweep**（四件回測能力都收）：{\"axes\":[{\"field\":\"strategyScriptParameter\",\"strategyScriptParameterName\":\"emaPeriod\",\"from\":\"10\",\"to\":\"30\",\"step\":\"10\"},{\"field\":\"stopLossPercentage\",\"values\":[\"1\",\"2\"]}]}。field 可為 stopLossPercentage、takeProfitPercentage、entryCostPercentage、exitCostPercentage、strategyScriptParameter（交易策略另給 signalSourceLabel），leverage 與 slippagePercentage 只限合約。取值給 from／to／step 或 values。最多兩軸、預設 100 格，**送出前先算格數**。整次是一筆輪次，比單次久很多。\n\n"+
				"**滾動驗證 walkForwardValidation**（須搭 parameterSweep、不可給 validationStartTime）：{\"tuningStretchDays\":180,\"validationStretchDays\":30,\"selectionMetric\":\"totalReturnRate\"}（或 maximumDrawdown、winRate）。每窗格在調參段挑一格，再跑緊接的驗證段；最多 24 窗格，窗格數 × 格數也受掃描上限限制。**沒說兩段長度就先問**。\n\n"+
				"**定期定額累積**（只限現貨）：executionMode 給 dcaAccumulation。帳戶從零開始，每期第一個交易日入金，每個買入信號買一筆，**只買不賣**；當期沒花完的留作現金，不併入下期預算。必給 recurringDeposit：{\"amount\":\"10000\",\"interval\":\"monthly\",\"forceDeployDaysBeforeEnd\":2}（interval 也可 weekly；forceDeployDaysBeforeEnd 是在期末倒數第幾個交易日把剩餘預算買完，0 即不強制）與 orderSizing：{\"mode\":\"fixedAmount\",\"value\":\"5000\"} 或 {\"mode\":\"halfRemainingBudget\"}。fillTiming 這時預設 nextOpen。不收 initialCapital、positionSizingMode、止損與止盈。\n\n"+
				"**投資組合 portfolio**（只限現貨，可搭定期定額累積）：{\"symbols\":[\"0050\",\"2330\"],\"weights\":[\"0.6\",\"0.4\"]}。最多 10 個同市場標的，權重合計 1；錢照權重分，不再平衡，整次一筆輪次。\n\n"+
				"這兩種都不能搭 validationStartTime、parameterSweep 或 walkForwardValidation。**使用者沒說入金金額、每次買多少或權重時先問，不要自己填**。",
			apitool.RequestVerbRead, "/backtest-runs/{id}",
			pathParameter("id", "四件重演能力回的那個輪次 id"),
			queryParameter("waitSeconds", apitool.ToolParameterKindInteger,
				"最多等幾秒（0 到 60，預設不等）", false),
		).Waiting(replayWaitLimit).CondensedBy(func(content string) string {
			return domains.NewReplayResultDomain(content).ToCondensedContent()
		}),
		apitool.NewApiToolDomain(
			"trading_list_backtest_runs",
			"列出自己的回測輪次，新到舊；回覆時說出 totalCount。使用者問起過去的回測時用這一件找，不要憑記憶重跑。參數掃描與滾動驗證的列沒有單一報酬率，改看 parameterSweep 與 walkForwardValidation。executionMode 為 dcaAccumulation 的是定期定額累積，報酬率已扣掉入金影響；投資組合的 symbol 是各標的以逗號相連。",
			apitool.RequestVerbRead, "/backtest-runs",
			queryParameter("status", apitool.ToolParameterKindString,
				"queued／running／succeeded／failed／cancelled", false),
			queryParameter("strategyScriptId", apitool.ToolParameterKindInteger, "只看這支策略腳本", false),
			queryParameter("tradingStrategyId", apitool.ToolParameterKindInteger, "只看這份交易策略", false),
			queryParameter("limit", apitool.ToolParameterKindInteger, "最多回幾筆（預設 20、上限 200）", false),
		),
		apitool.NewApiToolDomain(
			"trading_cancel_backtest_run",
			"取消一筆排隊中或進行中的回測輪次；已經結束的會被拒絕。",
			apitool.RequestVerbSubmit, "/backtest-runs/{id}/cancel",
			pathParameter("id", "要取消哪一筆回測輪次"),
		),
	}
}

func backtestApiTools() []apitool.ApiToolDomain {
	return []apitool.ApiToolDomain{
		apitool.NewApiToolDomain(
			"trading_backtest_strategy_script",
			"拿**一支策略腳本**重演一段**現貨**行情。\n\n"+
				"**立刻回輪次（id、status），不等算完**：把輪次編號說給使用者，用 trading_get_backtest_run 看結果；queued 會自動開始，不要重送。同時筆數滿了就等，或用 trading_cancel_backtest_run 取消一筆。\n\n"+
				"也能跑**定期定額累積**（executionMode）與**投資組合**（portfolio），寫法見 trading_get_backtest_run。\n\n"+
				"只買進與賣出平倉，沒有放空、槓桿或交易模式；要那些或吃合約行情時改用 trading_backtest_contract_strategy_script。每一格只看得到腳本宣告的最大回看根數，指標需要幾根就宣告多大。研發策略時給 validationStartTime：只拿調參段調參數，只拿驗證段判斷好壞。",
			apitool.RequestVerbSubmit, "/backtests",
			append(append([]apitool.ToolParameterVo{
				bodyParameter("strategyScriptId", apitool.ToolParameterKindInteger,
					"既有的計算用策略腳本（與 script 擇一）", false),
			}, spotBacktestParameters()...),
				bodyParameter("aggregationInterval", apitool.ToolParameterKindString,
					"彙總刻度", false),
				bodyParameter("script", apitool.ToolParameterKindString,
					"未存的算式（與 strategyScriptId 擇一）", false),
				bodyParameter("parameters", apitool.ToolParameterKindArray,
					"自帶算式時宣告的旋鈕（見系統說明）", false),
				bodyParameter("parameterValues", apitool.ToolParameterKindArray,
					"本次旋鈕值，不寫回腳本", false),
			)...,
		),
		apitool.NewApiToolDomain(
			"trading_backtest_trading_strategy",
			"拿**一份現貨交易策略**重演一段行情。立刻回輪次，不等算完，看結果與排隊規則同 trading_backtest_strategy_script。只重演現貨，也能跑定期定額累積與投資組合；放空、槓桿或合約交易策略用 trading_backtest_contract_trading_strategy。\n\n"+
				"各來源刻度不同時，以最細的為步調，較粗的只聽已走完的最後一根。",
			apitool.RequestVerbSubmit, "/trading-strategies/{id}/backtests",
			append([]apitool.ToolParameterVo{pathParameter("id", "要重演哪一份交易策略")},
				spotBacktestParameters()...)...,
		),
	}
}

// spotBacktestParameters are the shared ones and what only a spot replay can do. Whether
// a symbol or starting capital is missing depends on the rest of the request, so neither
// is demanded here; the trading service says so.
func spotBacktestParameters() []apitool.ToolParameterVo {
	return append([]apitool.ToolParameterVo{
		bodyParameter("symbol", apitool.ToolParameterKindString, "交易標的；給了 portfolio 就不用", false),
		bodyParameter("initialCapital", apitool.ToolParameterKindString,
			"起始資金，必填；只有 dcaAccumulation 不能給", false),
		bodyParameter("executionMode", apitool.ToolParameterKindString,
			"singlePosition（預設，單一倉位）或 dcaAccumulation（定期定額累積），寫法見 trading_get_backtest_run", false),
		bodyParameter("recurringDeposit", apitool.ToolParameterKindObject, "每期入金，只限 dcaAccumulation", false),
		bodyParameter("orderSizing", apitool.ToolParameterKindObject, "每次買進花多少，只限 dcaAccumulation", false),
		bodyParameter("allowScaleIn", apitool.ToolParameterKindBoolean,
			"持有中再出現買入信號時加不加買，只限 dcaAccumulation（預設 true）", false),
		bodyParameter("portfolio", apitool.ToolParameterKindObject,
			"投資組合的標的與權重，寫法見 trading_get_backtest_run", false),
	}, backtestParameters()...)
}

func contractBacktestParameters() []apitool.ToolParameterVo {
	return append(append([]apitool.ToolParameterVo{
		bodyParameter("symbol", apitool.ToolParameterKindString, "交易標的", true),
		bodyParameter("initialCapital", apitool.ToolParameterKindString, "起始資金", true),
	}, backtestParameters()...),
		bodyParameter("tradingMode", apitool.ToolParameterKindString,
			"longShort（預設，多空反手）／longOnly／shortOnly", false),
		bodyParameter("leverage", apitool.ToolParameterKindString,
			"槓桿倍數（預設 1，做空 1 倍仍可能強平）；超過標的上限會被拒絕", false),
	)
}

func contractBacktestApiTools() []apitool.ApiToolDomain {
	return []apitool.ApiToolDomain{
		apitool.NewApiToolDomain(
			"trading_backtest_contract_strategy_script",
			"拿**一支吃合約行情的策略腳本**在逐倉合約帳戶上重演永續合約行情（吃 K 線的用 trading_backtest_strategy_script）。立刻回輪次，不等算完，看結果與排隊規則同 trading_backtest_strategy_script。\n\n"+
				"每注押保證金，成本照名目（保證金 × 槓桿）收，資金費率一律計入，強平看標記價格。還沒有交易規格的標的會被拒絕，先加入合約追蹤名單。\n\n"+
				"**訂單流上限（宣告 orderFlowPriceStep）**：一次至多 31 個 UTC 日曆日，回看根數與暖機都算在內；單格至多 1,000 價位、一次至多 2,000,000 價位。暖機取宣告的最大回看根數，**沒宣告就用 200 根**；交易策略則把各來源換算成最細刻度後取最大。機器人沒有暖機，每個來源各算「自己的回看根數 × 刻度」，超過時那個標的停擺（orderFlowRefused）。超過時：縮短區間、宣告較小的回看根數、換細一點的刻度，或放寬 orderFlowPriceStep。",
			apitool.RequestVerbSubmit, "/contract-backtests",
			append(append([]apitool.ToolParameterVo{
				bodyParameter("strategyScriptId", apitool.ToolParameterKindInteger,
					"既有的計算用策略腳本（與 script 擇一）", false),
			}, contractBacktestParameters()...),
				bodyParameter("aggregationInterval", apitool.ToolParameterKindString,
					"彙總刻度", false),
				bodyParameter("script", apitool.ToolParameterKindString,
					"未存的算式（與 strategyScriptId 擇一）", false),
				bodyParameter("parameters", apitool.ToolParameterKindArray,
					"自帶算式時宣告的旋鈕（見系統說明）", false),
				bodyParameter("parameterValues", apitool.ToolParameterKindArray,
					"本次旋鈕值，不寫回腳本", false),
			)...,
		),
		apitool.NewApiToolDomain(
			"trading_backtest_contract_trading_strategy",
			"拿**一份吃合約行情的交易策略**在逐倉合約帳戶上重演永續合約行情（吃 K 線的用 trading_backtest_trading_strategy）。立刻回輪次，不等算完；合約帳戶規則與訂單流上限見 trading_backtest_contract_strategy_script。\n\n"+
				"各來源刻度不同時，以最細的為步調，較粗的只聽已走完的最後一根。",
			apitool.RequestVerbSubmit, "/trading-strategies/{id}/contract-backtests",
			append([]apitool.ToolParameterVo{pathParameter("id", "要重演哪一份交易策略")},
				contractBacktestParameters()...)...,
		),
	}
}
