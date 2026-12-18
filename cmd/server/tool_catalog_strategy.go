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
			"建立一支屬於你的策略腳本：名字、算式、產出形狀與旋鈕。刻度、根數與截止時間屬每次執行，不記在腳本上；"+
				"**marketDataKind 建立即定、之後不得更換**；**usage** 畫在圖上看的建立成 chart、組策略／篩選／回測用 calculation（不給即是），之後要改用 trading_switch_strategy_script_usage。"+
				strategyScriptUsageNote+
				contractKCandleScriptNote,
			vo.RequestVerbSubmit, "/strategy-scripts",
			append(strategyScriptWriteParameters(),
				strategyScriptUsageParameter("**不給就是 calculation**；", false))...,
		),
		domains.NewApiToolDomain(
			"trading_list_strategy_scripts",
			"列出你用得到的每一支策略腳本：自己寫的（mine）與市集副本（adopted，看不到算式）。"+
				"每一支都帶著 marketDataKind 與 usage。"+
				"\n\n**精簡回覆**：外掛會省略每支非空的 script 原始碼，改補上 scriptOmitted、scriptByteLength 與 scriptSourceHint；閱讀或修改完整算式請用 trading_get_strategy_script 依 id 讀取。"+
				strategyScriptUsageNote,
			vo.RequestVerbRead, "/strategy-scripts",
		).CondensingStrategyScriptList(),
		domains.NewApiToolDomain(
			"trading_get_strategy_script",
			"讀一支策略腳本的完整內容，含算式本身、旋鈕、它吃哪一種行情（marketDataKind）與用途（usage）；市集副本讀回來沒有算式。"+
				strategyScriptUsageNote,
			vo.RequestVerbRead, "/strategy-scripts/{id}",
			pathParameter("id", "策略腳本識別碼"),
		),
		domains.NewApiToolDomain(
			"trading_update_strategy_script",
			"改一支**你自己的**策略腳本。這是整份改寫：沒帶到的欄位會變成空的。"+
				"\n\n**唯一的例外是 marketDataKind**：不給就是保留原本的行情種類（照抄也可）；行情種類建立後不得更換，要吃另一種請另建一支。市集副本改不動。"+
				"\n\n**改寫不動它的用途（usage），這裡也沒有那一格**：要改用途請用 trading_switch_strategy_script_usage。"+
				"\n\n吃合約行情（contractKCandle）的算式入口為 func Calculate(data []indicator.ContractKCandle)，完整欄位與 Footprint／訂單流 31 日上限詳見 trading_create_strategy_script 與 trading_backtest_contract_strategy_script。",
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
			"把一支你自己寫的策略腳本上架到市集，讓別人看得到、加入得了。從市集加入的副本不能再上架。",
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
			"瀏覽市集上每一支上架中的策略腳本（僅名字與說明，算式只有作者看得到）。"+
				"每一支都帶著 marketDataKind，也帶著 usage（chart 圖表用／calculation 計算用）。",
			vo.RequestVerbRead, "/marketplace/strategy-scripts",
		),
		domains.NewApiToolDomain(
			"trading_adopt_strategy_script",
			"加入市集上的一支策略腳本：交易服務**複製一份給你**，出現在 adopted 清單，可用於計算、回測、組策略與機器人。"+
				"副本看不到算式、改不動、不能再上架，作者後續改寫／下架／刪除都**不會影響它**；已有同名的策略腳本（包括再加入同一支）時會被拒絕；不要了用 trading_delete_strategy_script 刪。"+
				"**副本帶著加入當下那一支的用途（usage）**，之後作者切換用途不影響副本，可用 trading_switch_strategy_script_usage 切換。",
			vo.RequestVerbSubmit, "/marketplace/strategy-scripts/{id}/adoption",
			pathParameter("id", "要加入哪一支"),
		),
		domains.NewApiToolDomain(
			"trading_switch_strategy_script_usage",
			"切換一支**你自己的**策略腳本用途：chart（圖表用）或 calculation（計算用）。**從市集加入的副本也能切**（副本的算式仍然看不到、改不動）；回覆是切換後的那一支策略腳本。"+
				"\n\n**切成 chart 時，這一支正被任何一份交易策略或標的篩選設定用著就會被拒絕**（reason 為 strategyScriptUsageInUse，拒絕的話會說出是哪幾份在用——照原話告訴使用者，請他先把它從那些交易策略或篩選設定換掉，**不要重送同一個切換**）。"+
				"切成 calculation 沒有限制；切成它原本的用途不算失敗，什麼也不變；不是你的（或不存在的）回「找不到」。"+
				"trading_update_strategy_script 改寫內容時不能順便改用途。"+
				strategyScriptUsageNote,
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
			"信號來源陣列，每個為 {\"label\":\"短均線\",\"strategyScriptId\":1,\"aggregationInterval\":\"1h\",\"parameterValues\":[{\"name\":\"期數\",\"value\":20}]}。"+
				"**每個來源的 aggregationInterval 可以各不相同**：重演以最細的那一種為步調，較粗的那一路只聽已走完的最後一根", true),
		bodyParameter("buyCondition", vo.ToolParameterKindObject,
			"買入條件樹：比較節點 {\"sourceLabel\":\"短均線\",\"signal\":\"buy\"} 或群組節點 {\"operator\":\"and\",\"conditions\":[…]}（and／or）", true),
		bodyParameter("sellCondition", vo.ToolParameterKindObject,
			"賣出條件樹，形狀同 buyCondition", true),
		bodyParameter("marketDataKind", vo.ToolParameterKindString,
			"二選一：kCandle（現貨 K 線）或 contractKCandle（永續合約）。**建立時不給就是 kCandle**；**修改時不給就是保留原本的**；**建立後不得更換**。"+
				"**每一個信號來源指名的策略腳本都要吃同一種行情**，混進另一種整份拒絕", false),
	}
}

func tradingStrategyApiTools() []domains.ApiToolDomain {
	return []domains.ApiToolDomain{
		domains.NewApiToolDomain(
			"trading_create_trading_strategy",
			"建立一份交易策略：把幾支策略腳本當信號來源，用買賣條件組合成決定。"+
				"\n\n**marketDataKind 建立即定**：吃 K 線的用 trading_backtest_trading_strategy 重演、掛現貨機器人；"+
				"吃合約行情的用 trading_backtest_contract_trading_strategy 重演、可以掛上**合約機器人**（marketDataKind 為 contractKCandle）。"+
				tradingStrategyHasNoDirectionNote+
				ownStrategyScriptsOnlyNote+
				calculationScriptsOnlyNote,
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
			"讀一份交易策略的完整內容（信號來源、條件樹與 marketDataKind）。"+
				tradingStrategyHasNoDirectionShortNote,
			vo.RequestVerbRead, "/trading-strategies/{id}",
			pathParameter("id", "交易策略識別碼"),
		),
		domains.NewApiToolDomain(
			"trading_update_trading_strategy",
			"改一份你自己的交易策略（整份改寫）。**例外是 marketDataKind**：不給就是保留原本的，換成另一種會被拒絕。"+
				tradingStrategyHasNoDirectionShortNote+
				ownStrategyScriptsOnlyNote+
				calculationScriptsOnlyNote,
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

// tradingStrategyHasNoDirectionNote lives canonically on trading_create_trading_strategy.
const tradingStrategyHasNoDirectionNote = "\n\n**交易策略沒有交易方向**（只答買入／賣出／持有，讀回來也沒有交易模式）。" +
	"**建立或修改時送 tradingMode 會整份被拒絕**——方向改設在合約機器人（tradingDirections）或合約回測（trading_backtest_contract_trading_strategy 的 tradingMode）；" +
	"**同一份交易策略可以同時養一台做多的機器人和一台做空的機器人**，使用者說「這份策略只做多」時，把方向設在機器人或回測上。"

const tradingStrategyHasNoDirectionShortNote = "\n\n**交易策略沒有交易方向**（讀回來也沒有交易模式，**建立或修改時送 tradingMode 會整份被拒絕**）；方向設在機器人 tradingDirections 或合約回測 tradingMode，詳見 trading_create_trading_strategy。"

// strategyScriptUsageNote is a concise reminder; full usage rules live in ServerOptions.Instructions.
const strategyScriptUsageNote = "\n\n**用途（usage）**：chart（圖表用，網頁指標選單只列此類）或 calculation（計算用；僅計算用可當交易策略信號來源、篩選腳本或直接回測指名，詳見系統說明）。"

const calculationScriptsOnlyNote = "\n\n**信號來源只能指名計算用（usage 為 calculation）的策略腳本**；圖表用的會整份被拒絕（先徵得同意用 trading_switch_strategy_script_usage 切成計算用）。"

const calculationScriptToReplayNote = "**指名的必須是計算用（usage 為 calculation）**，圖表用的會被拒絕；自帶一段還沒存的算式不受用途影響"

const ownStrategyScriptsOnlyNote = "\n\n**信號來源只能指名你自己的策略腳本**（含市集副本）；別人的要先用 trading_adopt_strategy_script 加入。"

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

// costedReportCardNote lives canonically on trading_backtest_strategy_script.
const costedReportCardNote = "\n\n**交易成本與淨額**：填了成本時成績單多 totalTransactionCost（辨別抓價差不行還是被手續費吃掉）；**每筆交易的 profit 與勝率皆以扣成本後的淨額計算**。"

// spotOnlyReplayNote lives canonically on trading_backtest_strategy_script.
const spotOnlyReplayNote = "\n\n**這兩件只重演現貨**（買入開倉、賣出平倉，空手時聽到賣出什麼都不做；**沒有交易模式可以指定，也開不了槓桿**，不會有強制平倉這種出場；吃合約行情的會被拒絕）。" +
	"使用者要放空、開槓桿或操作合約時，**改用合約重演**（trading_backtest_contract_strategy_script、trading_backtest_contract_trading_strategy），不要在現貨裡換設定去湊。"

// replayWindowNote lives canonically on trading_backtest_strategy_script.
const replayWindowNote = "\n\n**重演裡每一格只看得到它自己的回看根數**（至多宣告的最大回看根數，與機器人每一輪讀的一樣；沒宣告才看得到暖機起點以來全部），指標需要幾根就宣告多大。"

// multiIntervalReplayNote explains multi-interval sources on the two trading-strategy replays.
const multiIntervalReplayNote = "\n\n**信號來源可以各用不同的彙總刻度**：重演以最細的那一種為步調逐格往前走，回覆與回測輪次的 interval 就是它；" +
	"較粗的來源在自己刻度執行，每一格只聽它**已經走完的最後一根**（一根都還沒走完時算持平）。暖機照每個來源自己的刻度換算，超限會被拒絕。"

// shortTermReplayNote lives canonically on trading_backtest_strategy_script.
const shortTermReplayNote = "\n\n**短線與樣本外**：研發短線策略時 **fillTiming 用 nextOpen**（close 必然偏樂觀；nextOpen 最後一根不成交）。" +
	"給 validationStartTime 切分調參段（inSample）與驗證段（validation），各自空手重演；**只拿 inSample 調參數，只拿 validation 判斷這支策略好不好**。" +
	"成績單含五項短線指標：profitFactor（一筆都沒虧時是 null）、expectancy、averageHoldingSeconds、maximumConsecutiveLossCount、costToGrossProfitRatio（價差本身沒賺時是 null；不含合約資金費用）；期末未平倉不計入。" +
	"**筆數、勝率請讀成績單，不要數交易明細**（成績單已精簡，見 trading_get_backtest_run）。" +
	"\n\n**風險調整後報酬**：成績單含 sharpeRatio（夏普比率）、sortinoRatio（索提諾比率，只把下跌的日子當風險）、calmarRatio（卡瑪比率＝年化報酬率÷最大回撤），" +
	"以**日終權益的每日報酬**計算，**台股一年 252 天、加密貨幣 365 天**年化（合約一律 365），**無風險利率 0**；越高越好，負值是虧錢。" +
	"**null 是不適用、不是 0**，向使用者要說「不適用」、不要說 0：每日報酬少於兩個時三格都是 null；沒有起伏時夏普 null、一天都沒跌時索提諾 null、沒有回撤時卡瑪 null。" +
	"**期間很短時年化數字不可靠**；**比較策略請用 validation 的這三格**。" +
	"\n\n**買進持有對照**：buyAndHoldTotalReturnRate、buyAndHoldMaximumDrawdown 是同標的同期間在第一個成交時刻**全押做多、抱到最後**的總報酬率與最大回撤" +
	"（付同樣的進場成本與滑點、出場成本不預扣；不跟倉位大小模式與交易模式；**合約為一倍做多、不計資金費率、不會強平**）。" +
	"excessReturn＝totalReturnRate−buyAndHoldTotalReturnRate，以百分點表示（-0.05 即落後 5 個百分點）。" +
	"**判斷策略好不好先看 excessReturn（尤其 validation）**，並與兩邊的最大回撤一起讀。**看不到這三格＝當時還沒算、不是 0**，要比較就重跑。"

// parameterSweepNote is kept short because it rides on all four replays; the rules live once on trading_get_backtest_run.
const parameterSweepNote = "參數掃描（至多兩軸、100 格）見 trading_get_backtest_run"

// walkForwardValidationNote is kept shorter still, for the same reason: the rules live once on trading_get_backtest_run.
const walkForwardValidationNote = "滾動驗證見 trading_get_backtest_run"

// backgroundReplayNote lives canonically on trading_backtest_strategy_script.
const backgroundReplayNote = "\n\n**它不等算完**：合法即立刻回回測輪次（id、status），**把輪次編號說給使用者**並用 trading_get_backtest_run 查詢。" +
	"status 為 queued 時**會自動開始，不要重送**；被拒「你同時最多 N 筆」時等待或用 trading_cancel_backtest_run 取消一筆。" +
	"超過背景時間上限（預設 30 分鐘）會 failed（原因「超過時間上限」），請縮短期間或換粗刻度。"

const sharedReplayPointerNote = "\n\n**非同步輪次與成績單通則**：它不等算完（立刻回 id／status，把輪次編號說給使用者、queued 會自動開始不要重送、用 trading_get_backtest_run 看結果）；" +
	"填成本時成績單帶 totalTransactionCost 且 profit／勝率皆為淨額；短線請用 fillTiming=nextOpen 與 validationStartTime 樣本外，每一格只看得到它自己的回看根數（與機器人每一輪讀的一樣）；詳細規則、五項短線指標、" +
	"sharpeRatio／sortinoRatio／calmarRatio（null 是不適用、不是 0）、excessReturn 讀法見 trading_backtest_strategy_script。"

func backtestRunApiTools(replayWaitLimit time.Duration) []domains.ApiToolDomain {
	return []domains.ApiToolDomain{
		domains.NewApiToolDomain(
			"trading_get_backtest_run",
			"看一筆回測輪次走到哪：status 五選一——queued（排隊中，前面還有在跑的，會自動開始）、running（進行中，progressPercent 說走到幾成）、"+
				"succeeded（完成，result 是成績單）、failed（failureReason 說為什麼）、cancelled（已取消）。回覆也帶要跑什麼：kind、symbol、interval、startTime、endTime、subjectName。"+
				"\n\n**可以順便等一下**：給 waitSeconds（最多 60），輪次在那之前結束就立刻回，沒結束就回當時的狀態與進度——不必每隔幾秒戳一次。"+
				"\n\n**failureReason 照原話說**：「超過時間上限」是回測太長、「被重新啟動打斷」是交易服務換了一台，兩者都不是腳本壞了，不要猜成腳本有錯；腳本真的出錯時寫的是那一句錯誤。"+
				"\n\n**成績單（result）交到你手上之前會先精簡**：資金曲線超過兩百點時平均取兩百點（頭尾都在），並多一個 equityCurvePointTotalCount 說原本幾點；"+
				"交易明細超過一百筆時只列最近一百筆，並多一個 closedTradeTotalCount 說總共幾筆；inSample 與 validation 各自照做。**成績單的每一個數字都沒有動**——筆數、勝率請讀成績單，不要數交易明細。"+
				"sharpeRatio／sortinoRatio／calmarRatio 是交易服務用**完整、未精簡的資金曲線**算的——**不要用精簡後的 equityCurve 自己估**；舊的成績單沒有這三格時就是不適用，不要自己補算。"+
				"\n\n**參數掃描**（四件回測能力的 parameterSweep）：在一份要求上變動一到兩個參數，所有組合各重演一遍。形狀 {\"axes\":[{\"field\":\"strategyScriptParameter\",\"strategyScriptParameterName\":\"emaPeriod\",\"from\":\"10\",\"to\":\"30\",\"step\":\"10\"},{\"field\":\"stopLossPercentage\",\"values\":[\"1\",\"2\"]}]}；每軸 field 為 stopLossPercentage、takeProfitPercentage、entryCostPercentage、exitCostPercentage、"+
				"strategyScriptParameter（腳本已宣告的參數，給 strategyScriptParameterName；交易策略另給 signalSourceLabel 指明信號來源），leverage 與 slippagePercentage 只限合約。"+
				"取值擇一：from／to／step（不超過 to）或 values 列出（不得重複）；**最多兩軸**、兩軸不能同一參數。**格數上限預設 100（兩軸取值個數相乘），送出前先算格數**；任何一個值不合法或超過上限即整次拒絕、不留輪次，拒絕句照原話轉告。"+
				"整次只算一筆輪次，比單次久很多。"+
				"\n\n**矩陣怎麼讀**：完成的參數掃描 result 是精簡矩陣——axes（兩軸取值）、cellCount、segments 裡**每種數字一張表**（列＝第一軸取值、欄＝第二軸取值；只有一軸時就一列），null 是失敗格（參數值與原因見 failedCells）；"+
				"有驗證起點時只有 inSample 與 validation 兩組表——**只拿調參段挑參數、只拿驗證段判斷好壞**，否則是 whole。"+
				"系統**只交矩陣，不挑最佳一組、不標高原**：請描述哪一片附近的數字都還好、哪裡只有單一格突出；**矩陣沒有交易明細**，要看完整成績單就用那組值單獨回測。"+
				"買進持有對照 buyAndHoldTotalReturnRate／buyAndHoldMaximumDrawdown／excessReturn 也原樣；**舊成績單沒有這三格＝當時還沒算、不是 0**，要比較就重跑。"+
				"\n\n**滾動驗證**（walkForwardValidation，須搭 parameterSweep、不可給 validationStartTime）：{\"tuningStretchDays\":180,\"validationStretchDays\":30,\"selectionMetric\":\"totalReturnRate\"}（或 maximumDrawdown、winRate）。"+
				"每窗格在調參段挑一格、再跑緊接的驗證段；最多 24 窗格、窗格數 × 格數不超過掃描上限；**沒說兩段長度就先問**。"+
				"完成時 result 每窗格一列，**回覆先講** walkForwardEfficiency 與 combinedValidationReturnRate，「無法計算」照實說。"+
				"\n\n不是自己的輪次回 404。",
			vo.RequestVerbRead, "/backtest-runs/{id}",
			pathParameter("id", "四件重演能力回的那個輪次 id"),
			queryParameter("waitSeconds", vo.ToolParameterKindInteger,
				"最多等幾秒再回（0 到 60）。輪次在那之前結束就提前回；不給即不等", false),
		).Waiting(replayWaitLimit).CondensingReplayResults(),
		domains.NewApiToolDomain(
			"trading_list_backtest_runs",
			"列出使用者自己的回測輪次，新到舊，回覆帶 totalCount。**回覆時說出總數。**"+
				"每一筆帶 status、要跑什麼（kind、symbol、interval、startTime、endTime、subjectName）、submittedAt，以及完成後才有的 totalReturnRate、maximumDrawdown、tradeCount；失敗的帶 failureReason。"+
				"參數掃描那一列帶 parameterSweep（掃了哪些軸、共幾格），**沒有** totalReturnRate、maximumDrawdown、tradeCount 三個數字。"+
				"滾動驗證列另帶 walkForwardValidation（窗格數與效率），先看它。"+
				"\n\n使用者問「昨天那幾次回測」「上次跑的結果」時用這一件找，**不要憑記憶重跑**。要看完整成績單再拿 id 用 trading_get_backtest_run。"+
				"\n\n可以只看某一種 status、只看某一支策略腳本（strategyScriptId）或某一份交易策略（tradingStrategyId）的；limit 不給即預設 20、最多 200。",
			vo.RequestVerbRead, "/backtest-runs",
			queryParameter("status", vo.ToolParameterKindString,
				"只看這一種狀態：queued／running／succeeded／failed／cancelled。不給即全部", false),
			queryParameter("strategyScriptId", vo.ToolParameterKindInteger, "只看重演這一支策略腳本的輪次", false),
			queryParameter("tradingStrategyId", vo.ToolParameterKindInteger, "只看重演這一份交易策略的輪次", false),
			queryParameter("limit", vo.ToolParameterKindInteger, "最多回幾筆，預設 20、最多 200", false),
		),
		domains.NewApiToolDomain(
			"trading_cancel_backtest_run",
			"取消一筆還沒跑完的回測輪次：排隊中的直接變成 cancelled、永遠不會開始；進行中的盡快停下、也變成 cancelled，沒有成績單。"+
				"\n\n已經結束（succeeded／failed／cancelled）的不能取消，會被拒絕並說它已經結束；不是自己的回 404。",
			vo.RequestVerbSubmit, "/backtest-runs/{id}/cancel",
			pathParameter("id", "要取消哪一筆回測輪次"),
		),
	}
}

func backtestApiTools() []domains.ApiToolDomain {
	return []domains.ApiToolDomain{
		domains.NewApiToolDomain(
			"trading_backtest_strategy_script",
			"拿**一支策略腳本**重演一段已經發生過的現貨行情（strategyScriptId 與 script 二擇一；一律以 signal 執行，無須 resultType）。"+
				"\n\n讀成績單務必看交易筆數（避免幾乎沒交易被誤認很穩）與 **stopLossExitCount**（每一筆交易自己也帶著 exitReason）。"+
				costedReportCardNote+
				spotOnlyReplayNote+
				shortTermReplayNote+
				replayWindowNote+
				backgroundReplayNote,
			vo.RequestVerbSubmit, "/backtests",
			append(append([]vo.ToolParameterVo{
				bodyParameter("strategyScriptId", vo.ToolParameterKindInteger,
					"要重演哪一支既有的策略腳本。與 script 擇一。"+calculationScriptToReplayNote, false),
			}, backtestParameters()...),
				bodyParameter("aggregationInterval", vo.ToolParameterKindString,
					"彙總刻度，六選一：1m／5m／15m／1h／4h／1d", false),
				bodyParameter("script", vo.ToolParameterKindString,
					"一段還沒存起來的算式。與 strategyScriptId 擇一", false),
				bodyParameter("parameters", vo.ToolParameterKindArray,
					"自帶算式時它宣告的旋鈕。"+parameterKindsNote+parameterValuesCheckedNote, false),
				bodyParameter("parameterValues", vo.ToolParameterKindArray,
					"這一次要把旋鈕調成多少，每個為 {\"name\":…, \"value\":…}。只用於這次重演，不寫回腳本", false),
			)...,
		),
		domains.NewApiToolDomain(
			"trading_backtest_trading_strategy",
			"拿**一份現貨交易策略**重演一段行情（信號來源與買賣條件取自策略本身）。"+
				"\n\n**只重演現貨**（空手時聽到賣出什麼都不做，沒有交易模式可以指定、也開不了槓桿、不會有強制平倉這種出場）；放空或開槓桿請**改用合約重演**（trading_backtest_contract_strategy_script、trading_backtest_contract_trading_strategy）。"+
				multiIntervalReplayNote+
				sharedReplayPointerNote,
			vo.RequestVerbSubmit, "/trading-strategies/{id}/backtests",
			append([]vo.ToolParameterVo{pathParameter("id", "要重演哪一份交易策略")},
				backtestParameters()...)...,
		),
	}
}

func contractBacktestParameters() []vo.ToolParameterVo {
	return append(backtestParameters(),
		bodyParameter("tradingMode", vo.ToolParameterKindString,
			"longShort（預設，多空反手）、longOnly（只做多）、shortOnly（只做空）；其他值（含 spot）拒絕", false),
		bodyParameter("leverage", vo.ToolParameterKindString,
			"槓桿倍數（字串精確小數；不給或 0 即 1 倍，做空 1 倍仍可能強平）；<1 或超標的最高槓桿拒絕；開倉超該級上限記 blockedOpeningCount", false),
	)
}

// contractAccountReplayNote lives canonically on trading_backtest_contract_strategy_script.
const contractAccountReplayNote = "\n\n**逐倉合約帳戶重演規則**：每注押保證金、承擔名目（保證金×槓桿），最多賠光單注保證金；**交易成本在這裡照名目收**。" +
	"**強制平倉看標記價格**，維持保證金依開倉名目分級（無分級退回交易規格最小級；成績單 maintenanceMarginBasis 註明來源與時間）。" +
	"**資金費率一律計入**（正費率多付空收，直接進出保證金，**強平價會往進場價靠近**；當格收盤開倉不付當格結算）。" +
	"單格順序：資金費率 → 止損與強平（**離進場價近的先到**，同格雙碰算不利側）→ 止盈 → 收盤信號；數量與價位依交易規格取整，不足最小量／名目擋下。" +
	"成績單必看：liquidationExitCount、totalFundingFee（負為淨收入）、longTradeCount／longWinRate、shortTradeCount／shortWinRate、blockedOpeningCount。" +
	"會被拒絕：還沒有交易規格（先加入合約追蹤名單）、另帶 maintenanceMarginRate、湊不出兩格。**多空反手一旦進場就一直在場內**（僅止損／止盈／強平回到空手）。"

const contractTradingModeNote = "\n\n**交易模式（tradingMode）由這一次說**：longShort（不給即是，多空反手）等三種；成績單記著這一次用的交易模式；**沒有 spot 這一種**。"

func contractBacktestApiTools() []domains.ApiToolDomain {
	return []domains.ApiToolDomain{
		domains.NewApiToolDomain(
			"trading_backtest_contract_strategy_script",
			"拿**一支吃合約行情的策略腳本**在**合約帳戶**上重演永續合約行情（吃 K 線的會被拒絕，那一支要用 trading_backtest_strategy_script；算式收 []indicator.ContractKCandle、回 indicator.Signal）。"+
				contractTradingModeNote+
				contractAccountReplayNote+
				orderFlowReachNote+
				sharedReplayPointerNote,
			vo.RequestVerbSubmit, "/contract-backtests",
			append(append([]vo.ToolParameterVo{
				bodyParameter("strategyScriptId", vo.ToolParameterKindInteger,
					"要重演哪一支既有的、吃合約行情的策略腳本。與 script 擇一。"+calculationScriptToReplayNote, false),
			}, contractBacktestParameters()...),
				bodyParameter("aggregationInterval", vo.ToolParameterKindString,
					"彙總刻度，六選一：1m／5m／15m／1h／4h／1d", false),
				bodyParameter("script", vo.ToolParameterKindString,
					"一段還沒存起來、吃合約行情的算式。與 strategyScriptId 擇一", false),
				bodyParameter("parameters", vo.ToolParameterKindArray,
					"自帶算式時它宣告的旋鈕。"+parameterKindsNote+parameterValuesCheckedNote, false),
				bodyParameter("parameterValues", vo.ToolParameterKindArray,
					"這一次要把旋鈕調成多少，每個為 {\"name\":…, \"value\":…}。只用於這次重演，不寫回腳本", false),
			)...,
		),
		domains.NewApiToolDomain(
			"trading_backtest_contract_trading_strategy",
			"拿**一份吃合約行情的交易策略**在**合約帳戶**上重演永續合約行情（交易方向不在交易策略身上，由這一次說；吃 K 線的交易策略會被拒絕，那一份要用 trading_backtest_trading_strategy）。"+
				contractTradingModeNote+
				"成績單多 conflictedCandleCount（買賣條件同時成立的格數）。"+
				"\n\n逐倉合約帳戶規則（成本照名目、標記價強平、資金費率、maintenanceMarginBasis、liquidationExitCount／blockedOpeningCount）與訂單流 31 日／多來源暖機上限詳見 trading_backtest_contract_strategy_script。"+
				multiIntervalReplayNote+
				sharedReplayPointerNote,
			vo.RequestVerbSubmit, "/trading-strategies/{id}/contract-backtests",
			append([]vo.ToolParameterVo{pathParameter("id", "要重演哪一份交易策略")},
				contractBacktestParameters()...)...,
		),
	}
}

// orderFlowReachNote lives canonically on trading_backtest_contract_strategy_script.
const orderFlowReachNote = "\n\n**訂單流上限（宣告 orderFlowPriceStep）**：一次至多拿 31 個世界標準時間日曆日的訂單流（**回看根數與重演的暖機都算在內**，跨過午夜就多算一天；單格至多 1,000 價位、一次至多 2,000,000 價位）。" +
	"重演在**送出時**就照整段判：重演單支腳本時，它宣告了回看根數就以最大的那個當暖機、**一個都沒宣告時先讀預設的 200 根**（宣告一個小的 lookbackCount 就會取代那 200 根）；" +
	"重演交易策略時，暖機是**每個信號來源的回看根數換成重演步調（最細的那個刻度）的根數後取最大**，讀取起點還會往前對齊到最粗那一種的格子起點。" +
	"**機器人沒有暖機，而且每個信號來源各算各的**（用了訂單流的那一支要的是「它自己的回看根數 × 彙總刻度」那麼長，被停下時要改的是那一支；**要的超過上述任何一個上限，那個監聽標的會被停下**，原因 orderFlowRefused，其他標的照常；只盯一個標的或全部標的都停擺時整台停擺；來不及備齊會跳過）。" +
	"超過時：縮短區間、減少回看根數（重演時沒宣告的就宣告一個小的）、換細一點的彙總刻度，或放寬 orderFlowPriceStep。"
