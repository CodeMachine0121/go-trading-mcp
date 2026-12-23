package main

import (
	"time"

	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/domains"
	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/vo"
)

func strategyScriptApiTools() []domains.ApiToolDomain {
	return []domains.ApiToolDomain{
		domains.NewApiToolDomain(
			"trading_create_strategy_script",
			"建立一支策略腳本。marketDataKind 建立後不得更換。usage：要畫在圖上看的給 chart，要組策略、篩選或回測的給 calculation。\n\n"+
				"**合約行情（indicator.ContractKCandle）**：現貨 K 線有的每一項都有且同名（Symbol、OpenTimeUnixSeconds、Open、High、Low、Close、Volume、QuoteVolume、TakerBuyBaseVolume、TakerBuyQuoteVolume），另有 TradeCount；Mark、Index、PremiumIndex（各含 Open／High／Low／Close）；FundingRate（延續上次結算）與 FundingSettledInBar（為真那一格才真的收付）；OpenInterest、OpenInterestValue、AccountLongShare、AccountShortShare、AccountLongShortRatio、TopTraderPositionLongShare、TopTraderPositionShortShare、TopTraderPositionLongShortRatio；Footprint（PriceStep、由低到高的 Levels〔Price、BuyVolume、SellVolume、TradeCount〕、Delta、PointOfControl）。\n"+
				"**沒有值一律是零，分不出「沒錄到」與「真的是零」**；較早的持倉統計用 trading_sync_contract_k_candle_history 補。\n\n"+
				"**訂單流足跡**要宣告 kind 為 orderFlowPriceStep 的旋鈕才有，一次至多 31 個 UTC 日曆日（含回看與暖機），上限見 trading_backtest_contract_strategy_script。\n\n"+
				"使用者要的是合約腳本時，不要改寫成吃 K 線的去湊。",
			vo.RequestVerbSubmit, "/strategy-scripts",
			append(strategyScriptWriteParameters(),
				strategyScriptUsageParameter("（預設）", false))...,
		),
		domains.NewApiToolDomain(
			"trading_list_strategy_scripts",
			"列出你用得到的策略腳本：自己寫的（mine）與市集副本（adopted，看不到算式）。清單不含原始碼，要讀算式用 trading_get_strategy_script。",
			vo.RequestVerbRead, "/strategy-scripts",
		).CondensingStrategyScriptList(),
		domains.NewApiToolDomain(
			"trading_get_strategy_script",
			"讀一支策略腳本的完整內容，含算式與旋鈕；市集副本沒有算式。",
			vo.RequestVerbRead, "/strategy-scripts/{id}",
			pathParameter("id", "策略腳本識別碼"),
		),
		domains.NewApiToolDomain(
			"trading_update_strategy_script",
			"改一支**你自己的**策略腳本（整份改寫；只有 marketDataKind 不給時保留原本的，且不能更換）。市集副本改不動。改用途用 trading_switch_strategy_script_usage。合約行情的欄位見 trading_create_strategy_script。",
			vo.RequestVerbReplace, "/strategy-scripts/{id}",
			append([]vo.ToolParameterVo{pathParameter("id", "要改哪一支")},
				strategyScriptWriteParameters()...)...,
		),
		domains.NewApiToolDomain(
			"trading_delete_strategy_script",
			"刪掉一支你自己的策略腳本。",
			vo.RequestVerbRemove, "/strategy-scripts/{id}",
			pathParameter("id", "要刪哪一支"),
		),
		domains.NewApiToolDomain(
			"trading_publish_strategy_script",
			"把一支你自己寫的策略腳本上架到市集。從市集加入的副本不能再上架。",
			vo.RequestVerbSubmit, "/strategy-scripts/{id}/publication",
			pathParameter("id", "要上架哪一支"),
		),
		domains.NewApiToolDomain(
			"trading_withdraw_strategy_script",
			"把一支策略腳本從市集下架。已經加入的人手上的是自己的副本，不受影響。",
			vo.RequestVerbRemove, "/strategy-scripts/{id}/publication",
			pathParameter("id", "要下架哪一支"),
		),
		domains.NewApiToolDomain(
			"trading_browse_marketplace",
			"瀏覽市集上架中的策略腳本（只有名字與說明，看不到算式）。",
			vo.RequestVerbRead, "/marketplace/strategy-scripts",
		),
		domains.NewApiToolDomain(
			"trading_adopt_strategy_script",
			"把市集上的一支策略腳本**複製一份給你**，出現在 adopted 清單。副本看不到算式、改不動、不能再上架，作者之後的改動不會影響它。已有同名的會被拒絕。",
			vo.RequestVerbSubmit, "/marketplace/strategy-scripts/{id}/adoption",
			pathParameter("id", "要加入哪一支"),
		),
		domains.NewApiToolDomain(
			"trading_switch_strategy_script_usage",
			"切換一支你自己的策略腳本（含市集副本）的用途。**切成 chart 時，正被交易策略或篩選設定用著就會被拒絕**（strategyScriptUsageInUse，會說出是哪幾份）：照原話告訴使用者先把它換掉，不要重送。",
			vo.RequestVerbReplace, "/strategy-scripts/{id}/usage",
			pathParameter("id", "要切換哪一支"),
			strategyScriptUsageParameter("", true),
		),
	}
}

func tradingStrategyWriteParameters() []vo.ToolParameterVo {
	return []vo.ToolParameterVo{
		bodyParameter("name", vo.ToolParameterKindString, "這份交易策略叫什麼", true),
		bodyParameter("signalSources", vo.ToolParameterKindArray,
			"[{\"label\":\"短均線\",\"strategyScriptId\":1,\"aggregationInterval\":\"1h\",\"parameterValues\":[{\"name\":\"期數\",\"value\":20}]}]。只能指名你自己的（含市集副本）、計算用的策略腳本；各來源刻度可以不同", true),
		bodyParameter("buyCondition", vo.ToolParameterKindObject,
			"條件樹：{\"sourceLabel\":\"短均線\",\"signal\":\"buy\"} 或 {\"operator\":\"and\",\"conditions\":[…]}（and／or）", true),
		bodyParameter("sellCondition", vo.ToolParameterKindObject,
			"形狀同 buyCondition", true),
		bodyParameter("marketDataKind", vo.ToolParameterKindString,
			"行情種類，建立後不得更換；每個來源的腳本都要吃同一種", false),
	}
}

func tradingStrategyApiTools() []domains.ApiToolDomain {
	return []domains.ApiToolDomain{
		domains.NewApiToolDomain(
			"trading_create_trading_strategy",
			"建立一份交易策略：用買賣條件組合幾支策略腳本的信號。吃 K 線的掛現貨機器人，吃合約行情的掛合約機器人。\n\n"+
				"**交易策略沒有交易方向，送 tradingMode 會整份被拒絕**：方向設在合約機器人（tradingDirections）或合約回測（tradingMode），所以同一份可以同時養做多與做空的機器人。",
			vo.RequestVerbSubmit, "/trading-strategies",
			tradingStrategyWriteParameters()...,
		),
		domains.NewApiToolDomain(
			"trading_list_trading_strategies",
			"列出你的每一份交易策略。",
			vo.RequestVerbRead, "/trading-strategies",
		),
		domains.NewApiToolDomain(
			"trading_get_trading_strategy",
			"讀一份交易策略的完整內容。它沒有交易方向，方向在機器人或合約回測上。",
			vo.RequestVerbRead, "/trading-strategies/{id}",
			pathParameter("id", "交易策略識別碼"),
		),
		domains.NewApiToolDomain(
			"trading_update_trading_strategy",
			"改一份你自己的交易策略（整份改寫；只有 marketDataKind 不給時保留原本的，且不能更換）。交易策略沒有交易方向，送 tradingMode 會整份被拒絕。",
			vo.RequestVerbReplace, "/trading-strategies/{id}",
			append([]vo.ToolParameterVo{pathParameter("id", "要改哪一份")},
				tradingStrategyWriteParameters()...)...,
		),
		domains.NewApiToolDomain(
			"trading_delete_trading_strategy",
			"刪掉一份你自己的交易策略。掛在它上面的策略機器人會受影響，刪之前先確認。",
			vo.RequestVerbRemove, "/trading-strategies/{id}",
			pathParameter("id", "要刪哪一份"),
		),
	}
}

func backtestRunApiTools(replayWaitLimit time.Duration) []domains.ApiToolDomain {
	return []domains.ApiToolDomain{
		domains.NewApiToolDomain(
			"trading_get_backtest_run",
			"看一筆回測輪次：status 為 queued（會自動開始）、running（看 progressPercent）、succeeded（result 是成績單）、failed 或 cancelled。給 waitSeconds 可以順便等。failureReason 照原話說：「超過時間上限」與「被重新啟動打斷」不是腳本壞了。\n\n"+
				"**怎麼讀成績單寫在 result.readingHint，回覆使用者前先讀它。**\n\n"+
				"**參數掃描 parameterSweep**（四件回測能力都收）：{\"axes\":[{\"field\":\"strategyScriptParameter\",\"strategyScriptParameterName\":\"emaPeriod\",\"from\":\"10\",\"to\":\"30\",\"step\":\"10\"},{\"field\":\"stopLossPercentage\",\"values\":[\"1\",\"2\"]}]}。field 可為 stopLossPercentage、takeProfitPercentage、entryCostPercentage、exitCostPercentage、strategyScriptParameter（交易策略另給 signalSourceLabel），leverage 與 slippagePercentage 只限合約。取值給 from／to／step 或 values。最多兩軸、預設 100 格，**送出前先算格數**。整次是一筆輪次，比單次久很多。\n\n"+
				"**滾動驗證 walkForwardValidation**（須搭 parameterSweep、不可給 validationStartTime）：{\"tuningStretchDays\":180,\"validationStretchDays\":30,\"selectionMetric\":\"totalReturnRate\"}（或 maximumDrawdown、winRate）。每窗格在調參段挑一格，再跑緊接的驗證段；最多 24 窗格，窗格數 × 格數也受掃描上限限制。**沒說兩段長度就先問**。",
			vo.RequestVerbRead, "/backtest-runs/{id}",
			pathParameter("id", "四件重演能力回的那個輪次 id"),
			queryParameter("waitSeconds", vo.ToolParameterKindInteger,
				"最多等幾秒（0 到 60，預設不等）", false),
		).Waiting(replayWaitLimit).CondensingReplayResults(),
		domains.NewApiToolDomain(
			"trading_list_backtest_runs",
			"列出自己的回測輪次，新到舊；回覆時說出 totalCount。使用者問起過去的回測時用這一件找，不要憑記憶重跑。參數掃描與滾動驗證的列沒有單一報酬率，改看 parameterSweep 與 walkForwardValidation。",
			vo.RequestVerbRead, "/backtest-runs",
			queryParameter("status", vo.ToolParameterKindString,
				"queued／running／succeeded／failed／cancelled", false),
			queryParameter("strategyScriptId", vo.ToolParameterKindInteger, "只看這支策略腳本", false),
			queryParameter("tradingStrategyId", vo.ToolParameterKindInteger, "只看這份交易策略", false),
			queryParameter("limit", vo.ToolParameterKindInteger, "最多回幾筆（預設 20、上限 200）", false),
		),
		domains.NewApiToolDomain(
			"trading_cancel_backtest_run",
			"取消一筆排隊中或進行中的回測輪次；已經結束的會被拒絕。",
			vo.RequestVerbSubmit, "/backtest-runs/{id}/cancel",
			pathParameter("id", "要取消哪一筆回測輪次"),
		),
	}
}

func backtestApiTools() []domains.ApiToolDomain {
	return []domains.ApiToolDomain{
		domains.NewApiToolDomain(
			"trading_backtest_strategy_script",
			"拿**一支策略腳本**重演一段**現貨**行情。\n\n"+
				"**立刻回輪次（id、status），不等算完**：把輪次編號說給使用者，用 trading_get_backtest_run 看結果；queued 會自動開始，不要重送。同時筆數滿了就等，或用 trading_cancel_backtest_run 取消一筆。\n\n"+
				"只買進與賣出平倉，沒有放空、槓桿或交易模式；要那些或吃合約行情時改用 trading_backtest_contract_strategy_script。每一格只看得到腳本宣告的最大回看根數，指標需要幾根就宣告多大。研發策略時給 validationStartTime：只拿調參段調參數，只拿驗證段判斷好壞。",
			vo.RequestVerbSubmit, "/backtests",
			append(append([]vo.ToolParameterVo{
				bodyParameter("strategyScriptId", vo.ToolParameterKindInteger,
					"既有的計算用策略腳本（與 script 擇一）", false),
			}, backtestParameters()...),
				bodyParameter("aggregationInterval", vo.ToolParameterKindString,
					"彙總刻度", false),
				bodyParameter("script", vo.ToolParameterKindString,
					"未存的算式（與 strategyScriptId 擇一）", false),
				bodyParameter("parameters", vo.ToolParameterKindArray,
					"自帶算式時宣告的旋鈕（見系統說明）", false),
				bodyParameter("parameterValues", vo.ToolParameterKindArray,
					"本次旋鈕值，不寫回腳本", false),
			)...,
		),
		domains.NewApiToolDomain(
			"trading_backtest_trading_strategy",
			"拿**一份現貨交易策略**重演一段行情。立刻回輪次，不等算完，看結果與排隊規則同 trading_backtest_strategy_script。只重演現貨；放空、槓桿或合約交易策略用 trading_backtest_contract_trading_strategy。\n\n"+
				"各來源刻度不同時，以最細的為步調，較粗的只聽已走完的最後一根。",
			vo.RequestVerbSubmit, "/trading-strategies/{id}/backtests",
			append([]vo.ToolParameterVo{pathParameter("id", "要重演哪一份交易策略")},
				backtestParameters()...)...,
		),
	}
}

func contractBacktestParameters() []vo.ToolParameterVo {
	return append(backtestParameters(),
		bodyParameter("tradingMode", vo.ToolParameterKindString,
			"longShort（預設，多空反手）／longOnly／shortOnly", false),
		bodyParameter("leverage", vo.ToolParameterKindString,
			"槓桿倍數（預設 1，做空 1 倍仍可能強平）；超過標的上限會被拒絕", false),
	)
}

func contractBacktestApiTools() []domains.ApiToolDomain {
	return []domains.ApiToolDomain{
		domains.NewApiToolDomain(
			"trading_backtest_contract_strategy_script",
			"拿**一支吃合約行情的策略腳本**在逐倉合約帳戶上重演永續合約行情（吃 K 線的用 trading_backtest_strategy_script）。立刻回輪次，不等算完，看結果與排隊規則同 trading_backtest_strategy_script。\n\n"+
				"每注押保證金，成本照名目（保證金 × 槓桿）收，資金費率一律計入，強平看標記價格。還沒有交易規格的標的會被拒絕，先加入合約追蹤名單。\n\n"+
				"**訂單流上限（宣告 orderFlowPriceStep）**：一次至多 31 個 UTC 日曆日，回看根數與暖機都算在內；單格至多 1,000 價位、一次至多 2,000,000 價位。暖機取宣告的最大回看根數，**沒宣告就用 200 根**；交易策略則把各來源換算成最細刻度後取最大。機器人沒有暖機，每個來源各算「自己的回看根數 × 刻度」，超過時那個標的停擺（orderFlowRefused）。超過時：縮短區間、宣告較小的回看根數、換細一點的刻度，或放寬 orderFlowPriceStep。",
			vo.RequestVerbSubmit, "/contract-backtests",
			append(append([]vo.ToolParameterVo{
				bodyParameter("strategyScriptId", vo.ToolParameterKindInteger,
					"既有的計算用策略腳本（與 script 擇一）", false),
			}, contractBacktestParameters()...),
				bodyParameter("aggregationInterval", vo.ToolParameterKindString,
					"彙總刻度", false),
				bodyParameter("script", vo.ToolParameterKindString,
					"未存的算式（與 strategyScriptId 擇一）", false),
				bodyParameter("parameters", vo.ToolParameterKindArray,
					"自帶算式時宣告的旋鈕（見系統說明）", false),
				bodyParameter("parameterValues", vo.ToolParameterKindArray,
					"本次旋鈕值，不寫回腳本", false),
			)...,
		),
		domains.NewApiToolDomain(
			"trading_backtest_contract_trading_strategy",
			"拿**一份吃合約行情的交易策略**在逐倉合約帳戶上重演永續合約行情（吃 K 線的用 trading_backtest_trading_strategy）。立刻回輪次，不等算完；合約帳戶規則與訂單流上限見 trading_backtest_contract_strategy_script。\n\n"+
				"各來源刻度不同時，以最細的為步調，較粗的只聽已走完的最後一根。",
			vo.RequestVerbSubmit, "/trading-strategies/{id}/contract-backtests",
			append([]vo.ToolParameterVo{pathParameter("id", "要重演哪一份交易策略")},
				contractBacktestParameters()...)...,
		),
	}
}

// contractKCandleScriptNote lives canonically on trading_create_strategy_script.
const contractKCandleScriptNote = "\n\n**吃合約行情（contractKCandle）的算式**：入口 func Calculate(data []indicator.ContractKCandle) <依 resultType>（收 []indicator.KCandle 算不動）。" +
	"**現貨 K 線有的每一項這裡都有、而且同名**（Symbol、OpenTimeUnixSeconds、Open、High、Low、Close、Volume、QuoteVolume、TakerBuyBaseVolume、TakerBuyQuoteVolume），另多：" +
	"TradeCount（int64）；Mark、Index、PremiumIndex（各為 indicator.PriceLine，含 Open／High／Low／Close，溢價指數可負）；" +
	"FundingRate 與 FundingSettledInBar（**資金費率每一格都延續上一次結算的費率，只有 FundingSettledInBar 為真的那一格才是真的收付**）；" +
	"OpenInterest、OpenInterestValue、AccountLongShare、AccountShortShare、AccountLongShortRatio、TopTraderPositionLongShare、TopTraderPositionShortShare、TopTraderPositionLongShortRatio；" +
	"Footprint（**訂單流足跡**，indicator.Footprint：PriceStep 價位寬度、Levels 一串 indicator.PriceLevel 含 Price、BuyVolume（買方主動吃單）、SellVolume（賣方主動吃單）、TradeCount，價位由低到高、Delta 買賣差、PointOfControl 成交最多的價位，平手取低）。" +
	"\n\n**訂單流足跡要先宣告一個 kind 為 orderFlowPriceStep 的參數才有**，沒宣告時整份是空的；訂單流**不存進資料庫**（過往讀交易所每日檔、近兩日即時查，僅記憶體暫存，重啟、或請求落在另一台分身上時會重拿）；一次至多 31 個 UTC 日曆日（含回看與暖機），上限規則詳見 trading_backtest_contract_strategy_script。" +
	"\n\n**沒有值一律是零，分不出「沒錄到」與「真的是零」**：舊資料沒有指數價格與溢價指數、第一次結算之前沒有費率、持倉統計**只有錄到或同步過的那段才有值**（更早的用 trading_sync_contract_k_candle_history 補）。" +
	"\n\n合約腳本用於 trading_calculate_contract_indicator、trading_backtest_contract_strategy_script、當吃合約行情的交易策略的信號來源與掛上一台合約機器人（marketDataKind 給 contractKCandle）；不要替使用者改寫成一支吃 K 線的去湊現貨機器人。"

// spotOnlyReplayNote lives canonically on trading_backtest_strategy_script.
const spotOnlyReplayNote = "\n\n**這兩件只重演現貨**（買入開倉、賣出平倉，空手時聽到賣出什麼都不做；**沒有交易模式可以指定，也開不了槓桿**，不會有強制平倉這種出場；吃合約行情的會被拒絕）。" +
	"使用者要放空、開槓桿或操作合約時，**改用合約重演**（trading_backtest_contract_strategy_script、trading_backtest_contract_trading_strategy），不要在現貨裡換設定去湊。"
