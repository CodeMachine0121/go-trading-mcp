package main

import (
	"time"

	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/domains"
	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/vo"
)

// strategyBotWriteParameters are what a strategy bot is made of. Shared by creating
// one and rewriting one.
//
// Neither tradingDirections nor notifications shows a complete copyable example, and
// positionPlan leaves leverage out of its shape example, so assistants do not copy
// contract-only or default-overwriting fields onto unrelated bots.
func strategyBotWriteParameters() []vo.ToolParameterVo {
	return []vo.ToolParameterVo{
		bodyParameter("name", vo.ToolParameterKindString, "機器人名稱", true),
		bodyParameter("marketDataKind", vo.ToolParameterKindString,
			"二選一：kCandle（現貨機器人）或 contractKCandle（合約機器人）。建立時不給就是 kCandle；修改時不給就是保留原本的；建立後不得更換", false),
		bodyParameter("symbols", vo.ToolParameterKindArray,
			"監聽標的陣列（1 到 10 個、不得重複，大小寫不同視為同一個；空或超過 10 個都會被拒絕）。"+
				"合約機器人每一個標的都必須已經在合約追蹤名單上（trading_add_to_contract_watchlist），槓桿不得超過**任何一個**標的的上限。"+
				"修改時給的是修改後的完整清單：留下的保留狀態、新加的從空白開始、沒列進去的就是要移除（過去的執行紀錄仍保留），漏列一個就是把它移除", true),
		bodyParameter("tradingStrategyId", vo.ToolParameterKindInteger,
			"交易策略 ID。現貨機器人只能引用吃 K 線的交易策略，合約機器人只能引用吃合約行情的交易策略", true),
		bodyParameter("triggerIntervalMinutes", vo.ToolParameterKindInteger, "觸發間隔（分鐘）", true),
		bodyParameter("positionPlan", vo.ToolParameterKindObject,
			"建議部位（整組可以不給）。形狀：{\"capital\":\"50000\",\"sizingMode\":\"percentage\",\"sizingValue\":\"10\",\"stopLossPercentage\":\"3\",\"takeProfitPercentage\":\"5\"}。"+
				"capital 是這一組的開關（字串給精確小數），**capital 是整台機器人的總金額**（合約機器人的 capital 是**保證金**，不是名目）。"+
				"sizingMode：allIn（不給即 allIn）／percentage／fixedAmount（從那個標的分到的資金算出來，超過那個標的分到的資金就押不下）；止損止盈為百分點。"+
				"**capitalAllocations（資金分配）選填**，如 \"capitalAllocations\":[{\"symbol\":\"BTCUSDT\",\"allocationPercentage\":\"60\"}]：**不給就是平均分配**；"+
				"**每一個監聽標的都要給**（只給一部分會被拒絕）、只能指名這台的監聽標的、同一個標的不得給兩次、**大於 0、不超過 100**、**最多到小數點後兩位**、**加起來不得超過 100**（可以少於 100，剩下的不動用）；被拒照原話告訴使用者。"+
				"**槓桿倍數只有合約機器人收**，加 \"leverage\":\"5\"（不給或零即一倍，小於一會被拒絕，超過那個合約標的最高那一級允許的槓桿會被拒絕；**現貨機器人給大於一倍的槓桿會被拒絕**）；合約取整與強平規則見 trading_create_strategy_bot", false),
		bodyParameter("autoOrderEntrySlippageTolerancePercentage", vo.ToolParameterKindString,
			"進場滑價容忍度（百分點，介於 0 到 5（含）；建立時不給就是 0.1；修改時不給就是保留原本的值；只有已停止的機器人改得動）。"+
				"合約開倉限價：多 參考價 ×（1 ＋ 容忍度 ÷ 100）、空 參考價 ×（1 − 容忍度 ÷ 100），最多等一個觸發間隔，一點都沒成交就撤單，下一輪說出新結論、使用者關掉自動下單或停止機器人，進場單就立刻撤掉（部分成交的那一份在進場單收尾前還沒有止損）；"+
				"0 代表只肯在參考價成交，快速行情裡可能常常不成交；平倉一律立刻以市場價成交，不受它影響；現貨機器人目前不下單，所以沒有作用", false),
		bodyParameter("tradingDirections", vo.ToolParameterKindArray,
			"**只有合約機器人有**：long（做多）或 short（做空），可以兩個都給；**使用者說了方向才給**。**至少要一個**，給空陣列會被拒絕；**現貨機器人給了會被拒絕**。**建立時不給就是兩個都選（多空反手）**；**修改時不給就是保留原本的**", false),
		bodyParameter("notifications", vo.ToolParameterKindObject,
			"Telegram 通知開關，鍵是 buy（買入）、sell（賣出）、hold（持有），**只放使用者要改的那幾個**。**建立時沒給的是買入開、賣出開、持有關**；**修改時沒給的維持原本的**（只想關買入通知就只送 {\"buy\":false}）", false),
	}
}

// contractStrategyBotRunDetailsNote lives canonically on trading_list_strategy_bot_runs.
const contractStrategyBotRunDetailsNote = "\n\n**合約機器人的執行紀錄可能多帶三樣**：這個功能上線之後、那一輪有建議部位時，suggestedDirection（long 做多／short 做空）、suggestedLeverage、suggestedNotional（名目）；現貨機器人的紀錄沒有這三樣，交易所不收那一筆的那一輪也沒有，**更早以前的紀錄也沒有**。suggestedStake 是**保證金**，在那個合約標的有交易規格時是照交易所規則**取整後**的數字，無交易規格與更早紀錄為**未取整**。"

// contractStrategyBotSkippedRoundNote lives canonically on trading_list_strategy_bot_runs.
const contractStrategyBotSkippedRoundNote = "\n\n**合約機器人一連串的 hold 不一定是沒有信號**：某標的最新 1m 合約 K 線早超過 5 分鐘（或無資料）時，**只有那個標的**那一輪會直接跳過記 hold、其他標的照常；先用 trading_list_contract_k_candles 確認（停了多半不在追蹤名單，用 trading_add_to_contract_watchlist 加回）。"

// strategyBotReplyNote lives canonically on trading_get_strategy_bot; sibling bot tools point to it.
const strategyBotReplyNote = "\n\n**各標的狀態在 watchedSymbols**：symbol、lastSentSignal 上一次送出的信號（沒送過就沒有）、conflicting、haltReason、合約另帶 autoOrderPosition（direction／quantity），與 **allocationPercentage 分配比例**（分到的資金＝positionPlan 的 capital × allocationPercentage ÷ 100，回覆裡沒有這個數字，要自己算；少於 100 的部分是沒動用的錢；非 100% 時訊息多一行如「資金分配 33.33%：總金額 1000 中的 333.3」，100% 時訊息不多這一行）。機器人本身**不再**有單一的 symbol／lastSentSignal／conflicting／autoOrderPosition。" +
	"\n\n**兩種停擺看它寫在哪裡分，不看它的值**：機器人上的 haltReason 是**整台停擺**（也可能是 scriptFailed 或 orderFlowRefused）；標的上的 haltReason（scriptFailed／orderFlowRefused）是**標的停擺**，**其他標的照常、機器人仍在跑**（只盯一個標的時，它停擺就是整台停擺）。**停止再啟動**會清掉每個標的的停擺、上一次送出的信號與衝突記號，機器人持倉不動；已停止時 trading_run_strategy_bot_now 每一個標的都跑（含停擺中的），跑出結論的標的就不再停擺。" +
	"\n\n**autoOrderEnabled 與 autoOrderEntrySlippageTolerancePercentage**：" + autoOrderReallyTradesNote + "無 autoOrderEnabled 時不要猜它是開還是關。" +
	"\n\n**合約機器人帶著 tradingDirections（交易方向）**（[\"long\"] 只做多、[\"short\"] 只做空、[\"long\",\"short\"] 多空反手；現貨機器人沒有這一格）；**每一台機器人都帶著 notifications**（buy 買入通知、sell 賣出通知、hold 持有通知）。"

const strategyBotReplyPointerNote = "\n\n回覆含 watchedSymbols、停擺位置、autoOrderEnabled（合約真下單、無此欄勿猜）、autoOrderEntrySlippageTolerancePercentage、tradingDirections、notifications，見 trading_get_strategy_bot。"

// contractBotSuggestionRulesNote lives canonically on trading_create_strategy_bot.
const contractBotSuggestionRulesNote = "\n\n**合約機器人的建議照交易所規則算**：照數量步進往下取整、保證金與名目照取整後的數量重算、照價格跳動單位取最接近的一檔；附**預估強平價**（名目所在那一級，沒有分級時用最小那一級估算；顯示的強平價照價格跳動單位取整；**做多的預估強平價在零以下時**不給價格，改寫「這個槓桿下不會被強制平倉」、無強平警告）與**資金費率成本估算**（最近一次結算的費率 × 名目，標明是估算，還沒有結算紀錄就不估）。**止損比預估強平價還遠時**警告（比的是**未取整**的預估強平價，止損正好落在強平價上算止損先到、不警告）。**交易所不收的那一筆**：保證金那一行（保證金、槓桿、名目，未取整）照樣寫，接著只有一行不收的原因與它的數字（低於最小下單量／名目低於最小名目／那一級最高槓桿低於這台機器人的槓桿），不給數量、止損止盈、強平價與資金費率（調整 capital、sizingMode／sizingValue 或 leverage）。**合約標的還沒有交易規格時**照舊建議，但不取整、不估強平價（退回粗略判斷：止損距離 × 槓桿達到 100%）。"

// strategyBotTradingDirectionNote lives canonically on trading_create_strategy_bot.
const strategyBotTradingDirectionNote = "\n\n**交易方向**：只有做多 → 買入＝做多、賣出＝平多；只有做空 → 賣出＝做空、買入＝平空；兩個都選 → 多空反手（同一個賣出結論在做多那台是平多、在做空那台是做空）。改方向須已停止且不可開自動下單（tradingDirectionAutoOrderOn，網頁上那台機器人的詳細頁關，**不要重送同一份**）或有持倉／未完下單（watchedSymbolHoldsPosition／watchedSymbolAutoOrderOutstanding，先空手或等做完）；**交易方向沒變時不受這兩道限制**。"

// strategyBotNotificationNote lives canonically on trading_create_strategy_bot.
const strategyBotNotificationNote = "\n\n**結論通知只管寄不寄那一則輪次訊息**：關買賣通知時照樣擋掉之後重複的結論、**開著自動下單時照樣下單**。非持有轉持有（或剛啟動首輪為持有）寄一次「回到持有」，連續持有不再寄（衝突不算持有、也不打斷連續持有；「回到持有」**沒有建議部位、不觸發自動下單**）；三關照跑（啟停動靜照寄）；改通知須已停止。"

// strategyBotCapitalAllocationNote lives canonically on trading_create_strategy_bot.
const strategyBotCapitalAllocationNote = "\n\n**資金分配**：capital 為總金額（合約為保證金、非名目），各標的分到的資金＝capital × 分配比例 ÷ 100，沒用到的份額**不借給**別的標的（總 1000、60/40 即各分 600/400，所有標的開滿不超總金額）。不給 capitalAllocations 即平均分配（無條件捨去至兩位小數，如 3 標的各 33.33%、7 標的各 14.28%）；標的越多各分越少，不足會提示「這個標的分到的資金不足」（調大總金額或改倉位大小）。合約開自動下單時**每一個監聽標的都會真的在使用者的幣安帳戶上開倉平倉**，按分得額度執行。"

// contractAutoOrderResultNote lives canonically on trading_list_strategy_bot_runs.
const contractAutoOrderResultNote = "\n\n**合約機器人排了自動下單的那一輪帶 autoOrder（下單結果）**：status 為 pending 等待下單、filled 全部完成、partiallyDone 部分完成、unfilled **沒有成交**（進場單送出了卻一點都沒成交、已撤單，沒有開倉也沒有平倉——不是失敗）、notPlaced 沒有下單、abandoned 送出前就放棄；含 reason、action、平倉／開倉價量、stopLossPrice／takeProfitPrice、protectionMissing。開倉輪另帶 referencePrice 參考價、entryLimitPrice 進場限價、entrySlippageTolerancePercentage 當時用的容忍度、requestedQuantity 要求數量、entryExecutedQuantity 已成交數量、entrySlippagePercentage 相對參考價的滑價百分比——**正數表示對使用者不利**；entryStatus 為 working 等待成交（最多等一個觸發間隔）、filled、partiallyFilled 部分成交（其餘已撤單）、unfilled 沒有成交（已撤單）。**這個功能上線前的紀錄也沒有**。"

const botOrderFlowPointerNote = "\n\n**訂單流**：無暖機、各來源獨立算；超 31 日或價位上限時該標的停擺（orderFlowRefused，單標的或全停則整台停擺），見 trading_backtest_contract_strategy_script。"

func strategyBotApiTools(longRequestWaitLimit time.Duration) []domains.ApiToolDomain {
	return []domains.ApiToolDomain{
		domains.NewApiToolDomain(
			"trading_create_strategy_bot",
			"建立策略機器人，在 1 到 10 個交易標的（監聽標的）上定時自己跑（建立不等於啟動，用 trading_start_strategy_bot 啟動）。"+
				"現貨（kCandle）吃 K 線策略；合約（contractKCandle）吃合約策略、每一輪照**這台機器人自己的交易方向**（tradingDirections）判動作並可設槓桿。"+
				"**新建的機器人自動下單一律是關的**（開關與金鑰僅限網頁，絕不要請使用者把 API Key 或 Secret Key 貼進對話，見系統說明）。"+
				"填 positionPlan 的止損止盈與未填參數的回測**還沒有對過帳**，對帳帶 stopLossPercentage／takeProfitPercentage 用 trading_backtest_trading_strategy（合約機器人用 trading_backtest_contract_trading_strategy）。"+
				contractBotSuggestionRulesNote+
				strategyBotTradingDirectionNote+
				strategyBotNotificationNote+
				strategyBotCapitalAllocationNote+
				botOrderFlowPointerNote+
				strategyBotReplyPointerNote,
			vo.RequestVerbSubmit, "/strategy-bots",
			strategyBotWriteParameters()...,
		),
		domains.NewApiToolDomain(
			"trading_list_strategy_bots",
			"列出你的每一台策略機器人，含是否在跑；每一台都帶著 marketDataKind（kCandle／contractKCandle）。"+
				strategyBotReplyPointerNote,
			vo.RequestVerbRead, "/strategy-bots",
			queryParameter("marketDataKind", vo.ToolParameterKindString,
				"只列其中一種：kCandle 或 contractKCandle；不給就全部列出", false),
		),
		domains.NewApiToolDomain(
			"trading_get_strategy_bot",
			"讀一台策略機器人的設定與狀態，含 marketDataKind；合約機器人的 positionPlan 另帶著它的槓桿倍數（leverage）。"+
				strategyBotReplyNote,
			vo.RequestVerbRead, "/strategy-bots/{id}",
			pathParameter("id", "策略機器人識別碼"),
		),
		domains.NewApiToolDomain(
			"trading_update_strategy_bot",
			"改一台你自己的策略機器人。**這是整份改寫**（沒帶到的會變空）；**只有已停止的機器人改得動**：在跑的會被拒絕，先用 trading_stop_strategy_bot 停掉再改。"+
				"\n\n**例外有五樣，不給就是保留原本的**：marketDataKind（換成另一種會被拒絕）、autoOrderEntrySlippageTolerancePercentage（進場滑價容忍度，不給不會變成 0，也不會回到 0.1）、tradingDirections（交易方向，不給不會回到多空反手）、notifications（結論通知，沒給的那幾個維持原本的）、自動下單（無此欄，改完維持原本的開或關；**自動下單開著的合約機器人，這個外掛改不了它的交易方向**，reason 為 tradingDirectionAutoOrderOn，請到網頁上那台機器人的詳細頁關閉，**不要重送同一份**）。"+
				"合約 positionPlan 為整組改寫（沒帶 leverage 回 1 倍），**positionPlan 整組改寫的唯一例外是 capitalAllocations——不給時不會變成空的**：監聽標的與原本完全相同（順序不論）就**保留原本的分配比例**（只改名字、間隔或其他部位規劃時不必重帶）；**只要多了或少了任何一個標的，就重新平均分配**（使用者自己調過的分配會不見，加減標的前先跟使用者說清楚，或把新的分配比例一起送）。"+
				"\n\n**symbols 是修改後的完整清單**（只改他項也要把原本的標的照抄回去，漏列即移除）；移除被拒時整次修改什麼都不改：watchedSymbolHoldsPosition（還有機器人持倉，要先讓它空手才能移除）或 watchedSymbolAutoOrderOutstanding（還有沒做完的自動下單，要等它做完才能移除），**不要重送同一份**。"+
				"\n\n合約部位計算、交易方向語意、結論通知、資金分配與自動下單／金鑰網頁限定規則詳見 trading_create_strategy_bot 與系統說明。"+
				botOrderFlowPointerNote+
				strategyBotReplyPointerNote,
			vo.RequestVerbReplace, "/strategy-bots/{id}",
			append([]vo.ToolParameterVo{pathParameter("id", "要改哪一台")},
				strategyBotWriteParameters()...)...,
		),
		domains.NewApiToolDomain(
			"trading_delete_strategy_bot",
			"刪掉一台策略機器人。還有自動下單進場單掛在幣安上時拒絕（reason 為 autoOrderEntryOutstanding），請使用者**自己到網頁上這台機器人的詳細頁關掉自動下單**、等進場單撤掉後再刪；這個外掛不能替他關，不要重送同一個刪除。"+
				binanceAutoOrderWebOnlyNote,
			vo.RequestVerbRemove, "/strategy-bots/{id}",
			pathParameter("id", "要刪哪一台"),
		),
		domains.NewApiToolDomain(
			"trading_start_strategy_bot",
			"啟動策略機器人（停止再啟動清掉各標的停擺與上一次信號，持倉不動）。"+
				strategyBotReplyPointerNote,
			vo.RequestVerbSubmit, "/strategy-bots/{id}/power",
			pathParameter("id", "要啟動哪一台"),
		),
		domains.NewApiToolDomain(
			"trading_stop_strategy_bot",
			"停掉策略機器人（不刪輪次紀錄、不關自動下單）。"+
				strategyBotReplyPointerNote,
			vo.RequestVerbRemove, "/strategy-bots/{id}/power",
			pathParameter("id", "要停哪一台"),
		),
		domains.NewApiToolDomain(
			"trading_list_strategy_bot_runs",
			"看策略機器人的執行紀錄。**每一筆紀錄帶著 symbol**；輪次編號（runNumber）在同一台機器人的各標的之間不重複；每個標的各記得最近 50 輪，被移除的標的過去的紀錄仍在。"+
				"超過 50 筆時外掛僅回傳最新 50 筆並包成 {\"runs\":[...],\"totalCount\":N,\"returnedCount\":50,\"truncated\":true,\"hint\":...}；看特定標的請給 symbol。"+
				contractStrategyBotRunDetailsNote+contractAutoOrderResultNote+contractStrategyBotSkippedRoundNote,
			vo.RequestVerbRead, "/strategy-bots/{id}/runs",
			pathParameter("id", "要看哪一台"),
			queryParameter("symbol", vo.ToolParameterKindString,
				"只看這一個監聽標的（大小寫不拘，由新到舊）；不給就是全部標的，格式不對會被拒絕", false),
		).CondensingStrategyBotRuns(),
		domains.NewApiToolDomain(
			"trading_run_strategy_bot_now",
			"叫策略機器人立刻跑一輪（已停止時含停擺標的都會跑）。回應為機器人最新狀態——跑完用 trading_list_strategy_bot_runs 讀這一輪的紀錄（含 autoOrder 與合約 5 分鐘無新 K 線跳過記 hold 規則）。"+
				strategyBotReplyPointerNote,
			vo.RequestVerbSubmit, "/strategy-bots/{id}/runs",
			pathParameter("id", "要叫哪一台立刻跑"),
		).Waiting(longRequestWaitLimit),
	}
}

func telegramDeliveryApiTools() []domains.ApiToolDomain {
	return []domains.ApiToolDomain{
		domains.NewApiToolDomain(
			"trading_get_telegram_delivery",
			"讀目前的電報通知設定。",
			vo.RequestVerbRead, "/users/me/telegram-delivery",
		),
		domains.NewApiToolDomain(
			"trading_save_telegram_delivery",
			"設定或覆蓋電報機器人與目標對話；設完建議用 trading_send_telegram_test_message 測試（填錯 chatId 不報錯只會收不到）。",
			vo.RequestVerbReplace, "/users/me/telegram-delivery",
			bodyParameter("botToken", vo.ToolParameterKindString, "電報機器人憑證", true),
			bodyParameter("chatId", vo.ToolParameterKindString, "目標對話 ID", true),
		),
		domains.NewApiToolDomain(
			"trading_remove_telegram_delivery",
			"移除電報通知設定，之後不再送通知。",
			vo.RequestVerbRemove, "/users/me/telegram-delivery",
		),
		domains.NewApiToolDomain(
			"trading_send_telegram_test_message",
			"用目前設定送一則電報測試訊息。",
			vo.RequestVerbSubmit, "/users/me/telegram-delivery/test-message",
			bodyParameter("message", vo.ToolParameterKindString, "測試內容", true),
		),
	}
}
