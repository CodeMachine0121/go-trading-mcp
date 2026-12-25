package main

import (
	"time"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/domains"
)

// strategyBotWriteParameters are what a strategy bot is made of. Shared by creating
// one and rewriting one.
//
// Neither tradingDirections nor notifications shows a complete copyable example, and
// positionPlan leaves leverage out of its shape example, so assistants do not copy
// contract-only or default-overwriting fields onto unrelated bots.
func strategyBotWriteParameters() []apitool.ToolParameterVo {
	return []apitool.ToolParameterVo{
		bodyParameter("name", apitool.ToolParameterKindString, "機器人名稱", true),
		bodyParameter("marketDataKind", apitool.ToolParameterKindString,
			"行情種類，建立後不得更換", false),
		bodyParameter("symbols", apitool.ToolParameterKindArray,
			"監聽標的，1 到 10 個、不得重複。合約標的須已在合約追蹤名單上，槓桿不得超過任何一個標的的上限。修改時給完整清單：漏列一個就是移除它", true),
		bodyParameter("tradingStrategyId", apitool.ToolParameterKindInteger,
			"交易策略 ID，行情種類須與機器人相同", true),
		bodyParameter("triggerIntervalMinutes", apitool.ToolParameterKindInteger, "觸發間隔（分鐘）", true),
		bodyParameter("positionPlan", apitool.ToolParameterKindObject,
			"建議部位（可不給）。{\"capital\":\"50000\",\"sizingMode\":\"percentage\",\"sizingValue\":\"10\",\"stopLossPercentage\":\"3\",\"takeProfitPercentage\":\"5\"}。capital 是整台機器人的總金額（合約為保證金、非名目），沒給它就沒有建議部位。sizingMode：allIn（預設）／percentage／fixedAmount，從各標的分到的資金算。capitalAllocations 選填：[{\"symbol\":\"BTCUSDT\",\"allocationPercentage\":\"60\"}]，不給即平均分配；要給就每個監聽標的都給、各大於 0、至多兩位小數、合計不超過 100。leverage 只有合約機器人收（預設 1）", false),
		bodyParameter("autoOrderEntrySlippageTolerancePercentage", apitool.ToolParameterKindString,
			"進場滑價容忍度，0 到 5（建立時預設 0.1）。合約開倉限價＝參考價 ×（1 ± 容忍度 ÷ 100），最多等一個觸發間隔，沒成交就撤單，部分成交的那一份在進場單收尾前還沒有止損；0 可能常常不成交。平倉一律市價，現貨無作用", false),
		bodyParameter("tradingDirections", apitool.ToolParameterKindArray,
			"只有合約機器人有：long、short 或兩個都給（多空反手，建立時的預設）。使用者說了方向才給", false),
		bodyParameter("notifications", apitool.ToolParameterKindObject,
			"輪次訊息開關，鍵為 buy／sell／hold，只放使用者要改的，如 {\"buy\":false}；建立時預設買賣開、持有關，修改時沒給的維持原本", false),
	}
}

// strategyBotReadingHint arrives with every reply that is one strategy bot. Starting and
// stopping one go without it, so that a switch does not repeat the whole guide.
const strategyBotReadingHint = "各標的狀態在 watchedSymbols：lastSentSignal（沒送過就沒有）、conflicting、haltReason、allocationPercentage，合約另有 autoOrderPosition。分到的資金要自己算：capital × allocationPercentage ÷ 100，少於 100 的部分是沒動用的錢。\n" +
	"**停擺看寫在哪裡**：機器人上的 haltReason 是整台停擺；標的上的只停那個標的，其他照常。scriptFailed 是腳本出錯，orderFlowRefused 是訂單流超過上限。停止再啟動會清掉停擺，持倉不動。\n" +
	"**合約機器人的 autoOrderEnabled 為真時，會真的在使用者的幣安帳戶上開倉與平倉**：開倉掛限價（參考價 ± autoOrderEntrySlippageTolerancePercentage），平倉以市價，並掛止損止盈。沒有這一欄時不要猜是開還是關。\n" +
	"tradingDirections 是交易方向（只有合約有）；notifications 只管寄不寄訊息，不影響下單。\n" +
	"合約訊息裡的建議照交易所規則取整，預估強平價與資金費率成本是估算；交易所不收時只寫原因，請調整 capital、倉位大小或槓桿。"

func strategyBotApiTools(longRequestWaitLimit time.Duration) []apitool.ApiToolDomain {
	return []apitool.ApiToolDomain{
		apitool.NewApiToolDomain(
			"trading_create_strategy_bot",
			"建立策略機器人，在 1 到 10 個監聽標的上定時自己跑。建立不等於啟動，用 trading_start_strategy_bot 啟動；**新建的自動下單一律是關的**，只能由使用者在網頁打開，打開後會真的下單。\n\n"+
				"**交易方向（合約）**：只有 long → 買入開多、賣出平多；只有 short → 賣出開空、買入平空；兩個都選 → 多空反手。\n\n"+
				"**通知只管寄不寄訊息**，關掉照樣下單；連續持有只寄一次。\n\n"+
				"**資金分配**：分到的資金＝capital × 分配比例 ÷ 100，沒用到的不借給別的標的。\n\n"+
				"止損止盈上線前先用回測對過（帶 stopLossPercentage／takeProfitPercentage）。訂單流超過上限的標的會停擺，見 trading_backtest_contract_strategy_script。回覆怎麼讀見 readingHint。",
			apitool.RequestVerbSubmit, "/strategy-bots",
			strategyBotWriteParameters()...,
		).ExplainedBy(strategyBotReadingHint, "watchedSymbols"),
		apitool.NewApiToolDomain(
			"trading_list_strategy_bots",
			"列出你的每一台策略機器人，含是否在跑。欄位讀法見 trading_get_strategy_bot 回覆的 readingHint。",
			apitool.RequestVerbRead, "/strategy-bots",
			queryParameter("marketDataKind", apitool.ToolParameterKindString,
				"只列其中一種", false),
		),
		apitool.NewApiToolDomain(
			"trading_get_strategy_bot",
			"讀一台策略機器人的設定與狀態。怎麼讀寫在回覆的 readingHint。",
			apitool.RequestVerbRead, "/strategy-bots/{id}",
			pathParameter("id", "策略機器人識別碼"),
		).ExplainedBy(strategyBotReadingHint, "watchedSymbols"),
		apitool.NewApiToolDomain(
			"trading_update_strategy_bot",
			"改一台**已停止的**策略機器人（整份改寫；在跑的先用 trading_stop_strategy_bot 停掉）。\n\n"+
				"**不給就保留原本的**：marketDataKind、autoOrderEntrySlippageTolerancePercentage、tradingDirections、notifications、自動下單。positionPlan 整組改寫（沒帶 leverage 回 1 倍），但 capitalAllocations 不給時：標的沒變就保留原本的比例，**多了或少了標的就重新平均分配**，先跟使用者說清楚。\n\n"+
				"**symbols 是修改後的完整清單**，只改別的也要照抄。\n\n"+
				"被拒時整次都不改，**不要重送同一份**：watchedSymbolHoldsPosition（先空手）、watchedSymbolAutoOrderOutstanding（等下單做完）、tradingDirectionAutoOrderOn（請使用者到網頁關掉自動下單再改方向）。",
			apitool.RequestVerbReplace, "/strategy-bots/{id}",
			append([]apitool.ToolParameterVo{pathParameter("id", "要改哪一台")},
				strategyBotWriteParameters()...)...,
		).ExplainedBy(strategyBotReadingHint, "watchedSymbols"),
		apitool.NewApiToolDomain(
			"trading_delete_strategy_bot",
			"刪掉一台策略機器人。還有進場單掛在幣安上時會被拒絕（autoOrderEntryOutstanding）：請使用者自己到網頁關掉自動下單、等進場單撤掉再刪，不要重送。",
			apitool.RequestVerbRemove, "/strategy-bots/{id}",
			pathParameter("id", "要刪哪一台"),
		),
		apitool.NewApiToolDomain(
			"trading_start_strategy_bot",
			"啟動策略機器人；會清掉各標的的停擺與上一次信號，持倉不動。",
			apitool.RequestVerbSubmit, "/strategy-bots/{id}/power",
			pathParameter("id", "要啟動哪一台"),
		),
		apitool.NewApiToolDomain(
			"trading_stop_strategy_bot",
			"停掉策略機器人；不刪紀錄、不關自動下單。",
			apitool.RequestVerbRemove, "/strategy-bots/{id}/power",
			pathParameter("id", "要停哪一台"),
		),
		apitool.NewApiToolDomain(
			"trading_list_strategy_bot_runs",
			"看策略機器人的執行紀錄，新到舊，每個標的各留最近 50 輪；超過 50 筆只回最新 50 筆並附 totalCount。\n\n"+
				"**合約輪次**另帶 suggestedDirection、suggestedLeverage、suggestedNotional（名目）；suggestedStake 是保證金。交易所不收的那一輪與舊紀錄沒有這三樣。連續 hold 不一定是沒有信號：最新合約 K 線早超過 5 分鐘時那個標的會跳過，先用 trading_list_contract_k_candles 確認，多半是不在追蹤名單。\n\n"+
				"**autoOrder（下單結果）**status：pending、filled、partiallyDone（平倉已成、新倉沒開成）、unfilled（進場單沒成交已撤單，不是失敗）、notPlaced、abandoned（送出前放棄）。entryStatus：working、filled、partiallyFilled（其餘已撤單）、unfilled。entrySlippagePercentage 正數表示對使用者不利。protectionMissing 表示部位沒有掛上該有的止損或止盈。",
			apitool.RequestVerbRead, "/strategy-bots/{id}/runs",
			pathParameter("id", "要看哪一台"),
			queryParameter("symbol", apitool.ToolParameterKindString,
				"只看這個監聽標的", false),
		).CondensedBy(func(content string) string {
			return domains.NewStrategyBotRunsResponseDomain(content).ToCondensedContent()
		}),
		apitool.NewApiToolDomain(
			"trading_run_strategy_bot_now",
			"叫策略機器人立刻跑一輪（已停止時，停擺的標的也會跑）。回覆是機器人最新狀態；這一輪的紀錄用 trading_list_strategy_bot_runs 讀。",
			apitool.RequestVerbSubmit, "/strategy-bots/{id}/runs",
			pathParameter("id", "要叫哪一台立刻跑"),
		).ExplainedBy(strategyBotReadingHint, "watchedSymbols").Waiting(longRequestWaitLimit),
	}
}

func telegramDeliveryApiTools() []apitool.ApiToolDomain {
	return []apitool.ApiToolDomain{
		apitool.NewApiToolDomain(
			"trading_get_telegram_delivery",
			"讀目前的電報通知設定。",
			apitool.RequestVerbRead, "/users/me/telegram-delivery",
		),
		apitool.NewApiToolDomain(
			"trading_save_telegram_delivery",
			"設定或覆蓋電報通知；設完用 trading_send_telegram_test_message 測試（chatId 填錯不會報錯，只會收不到）。",
			apitool.RequestVerbReplace, "/users/me/telegram-delivery",
			bodyParameter("botToken", apitool.ToolParameterKindString, "電報機器人憑證", true),
			bodyParameter("chatId", apitool.ToolParameterKindString, "目標對話 ID", true),
		),
		apitool.NewApiToolDomain(
			"trading_remove_telegram_delivery",
			"移除電報通知設定，之後不再送通知。",
			apitool.RequestVerbRemove, "/users/me/telegram-delivery",
		),
		apitool.NewApiToolDomain(
			"trading_send_telegram_test_message",
			"用目前設定送一則電報測試訊息。",
			apitool.RequestVerbSubmit, "/users/me/telegram-delivery/test-message",
			bodyParameter("message", apitool.ToolParameterKindString, "測試內容", true),
		),
	}
}
