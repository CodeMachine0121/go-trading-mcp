package main

import (
	"time"

	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/domains"
	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/vo"
)

const contractTradeFilledPriceNote = "開倉價或平倉價（字串精確小數）。**須為使用者說的實際價格**，機器人參考價既不是開倉價也不是平倉價，沒說先問他"

const contractTradeOpeningPriceNote = "開倉價（字串精確小數）。**須為使用者說的實際開倉價**，機器人參考價不是開倉價，沒說先問他"

const contractTradePlanSideNote = "做多止損低於第一筆開倉價、止盈高於，做空相反（放錯邊拒絕）；無止損算不出 R 倍數"

func contractTradeFillParameters() []vo.ToolParameterVo {
	return []vo.ToolParameterVo{
		bodyParameter("kind", vo.ToolParameterKindString, "entry（開倉／加倉）或 exit（減倉／平倉）", true),
		bodyParameter("filledAt", vo.ToolParameterKindString, tradeJournalRecordedAtNote, false),
		bodyParameter("price", vo.ToolParameterKindString, contractTradeFilledPriceNote, true),
		bodyParameter("quantity", vo.ToolParameterKindString, "數量（字串精確小數，>0）", true),
		bodyParameter("liquidity", vo.ToolParameterKindString, "maker（掛單）或 taker（吃單）；**省略即吃單**", false),
		bodyParameter("fee", vo.ToolParameterKindString, "實際手續費（字串精確小數；省略依費率自動算，未設費率記 0）", false),
	}
}

func contractTradePlanParameters() []vo.ToolParameterVo {
	return []vo.ToolParameterVo{
		bodyParameter("plannedStopLossPrice", vo.ToolParameterKindString, "計畫止損價（字串精確小數）。"+contractTradePlanSideNote, false),
		bodyParameter("plannedTakeProfitPrice", vo.ToolParameterKindString, "計畫止盈價（字串精確小數）", false),
		bodyParameter("entryReason", vo.ToolParameterKindString, "進場理由", false),
		bodyParameter("confidence", vo.ToolParameterKindInteger, "信心（1～5）", false),
	}
}

func contractTradeIdentifierParameter() vo.ToolParameterVo {
	return pathParameter("id", "交易編號")
}

func tradeJournalApiTools(replayWaitLimit time.Duration) []domains.ApiToolDomain {
	return []domains.ApiToolDomain{
		domains.NewApiToolDomain(
			"trading_record_contract_trade",
			"記一筆使用者手動下的永續合約交易（不下單）；回覆帶編號、開倉均價、計畫風險與記下的時間。"+
				"開倉價須為使用者說的實際價（機器人參考價不是開倉價，沒說先問）；"+
				"**同一標的、同一方向已有持倉中會被拒絕**（改用 trading_add_contract_trade_fill 加倉）；多筆請依序一筆一筆送，中途被拒就停下。"+
				tradeJournalAmbiguousSymbolNote+"一律歸屬目前授權使用者，沒有欄位可以指定擁有者。",
			vo.RequestVerbSubmit, "/contract-trade-records",
			[]vo.ToolParameterVo{
				bodyParameter("symbol", vo.ToolParameterKindString, "合約標的（如 BTCUSDT）", true),
				bodyParameter("direction", vo.ToolParameterKindString, "long（做多）或 short（做空）", true),
				bodyParameter("leverage", vo.ToolParameterKindString, "槓桿倍數（留白即 1 倍，<1 拒絕）", false),
				bodyParameter("firstEntryFill", vo.ToolParameterKindObject,
					"首筆開倉：{\"kind\":\"entry\",\"filledAt\":\"2026-09-27T14:03:00+08:00\",\"price\":\"97905\",\"quantity\":\"0.03\",\"liquidity\":\"taker\",\"fee\":\"1.47\"}。"+
						"price／quantity 必填（kind 省略即開倉）；price："+contractTradeOpeningPriceNote+"；filledAt：省略即交易服務以現在記下；liquidity 省略即吃單；fee 省略依費率算", true),
				bodyParameter("tradingStrategyId", vo.ToolParameterKindInteger,
					"關聯交易策略 ID（**只能是使用者自己的合約交易策略**，K 線交易策略會被拒絕；不給即自行判斷）", false),
				bodyParameter("setupTagIds", vo.ToolParameterKindArray, "型態標籤 ID 陣列（先用 trading_list_trade_tags 查）", false),
				bodyParameter("plan", vo.ToolParameterKindObject,
					"進場計畫（皆選填）：{\"plannedStopLossPrice\":\"96380\",\"plannedTakeProfitPrice\":\"100785\",\"entryReason\":\"…\",\"confidence\":3}。"+contractTradePlanSideNote, false),
			}...,
		),
		domains.NewApiToolDomain(
			"trading_add_contract_trade_fill",
			"對持倉中的合約交易加倉（entry）、減倉或平倉（exit）。**減倉超過目前持倉會被拒絕**（反手請先平倉再開新單）；持倉歸零即已平倉，提醒可以寫檢討；**已平倉的交易不能再加倉或減倉**。",
			vo.RequestVerbSubmit, "/contract-trade-records/{id}/fills",
			append([]vo.ToolParameterVo{contractTradeIdentifierParameter()}, contractTradeFillParameters()...)...,
		),
		domains.NewApiToolDomain(
			"trading_update_contract_trade_fill",
			"修正一筆開倉／平倉紀錄（**整筆取代，沒給的項目不會保留**，只改一項先用 trading_get_contract_trade 讀出並原樣帶回）。**只有持倉中的交易可以修正**；平倉後紀錄已鎖定，只能加附註或刪除整筆重記。",
			vo.RequestVerbReplace, "/contract-trade-records/{id}/fills/{fillId}",
			append([]vo.ToolParameterVo{
				contractTradeIdentifierParameter(),
				pathParameter("fillId", "開倉／平倉紀錄編號"),
			}, contractTradeFillParameters()...)...,
		),
		domains.NewApiToolDomain(
			"trading_remove_contract_trade_fill",
			"刪除一筆開倉／平倉紀錄（**持倉中才可刪**，不能刪到沒有開倉紀錄；整筆放棄用 trading_delete_contract_trade）。",
			vo.RequestVerbRemove, "/contract-trade-records/{id}/fills/{fillId}",
			contractTradeIdentifierParameter(),
			pathParameter("fillId", "開倉／平倉紀錄編號"),
		),
		domains.NewApiToolDomain(
			"trading_update_contract_trade_plan",
			"修改進場計畫（**整份取代，沒給的項目會被清空**，先用 trading_get_contract_trade 讀出原樣帶回）。**平倉後計畫已鎖定**，改用 trading_add_contract_trade_note 加附註。",
			vo.RequestVerbReplace, "/contract-trade-records/{id}/plan",
			append([]vo.ToolParameterVo{contractTradeIdentifierParameter()}, contractTradePlanParameters()...)...,
		),
		domains.NewApiToolDomain(
			"trading_add_contract_trade_note",
			"在合約交易上加附註（任何狀態都能加；**附註不會改動原本的計畫**）。",
			vo.RequestVerbSubmit, "/contract-trade-records/{id}/notes",
			contractTradeIdentifierParameter(),
			bodyParameter("content", vo.ToolParameterKindString, "附註內容", true),
		),
		domains.NewApiToolDomain(
			"trading_write_contract_trade_review",
			"寫或改合約交易檢討（**只能在平倉後寫**，持倉中會被拒絕，之後還能改；**整份取代，沒給的項目會被清空**，先用 trading_get_contract_trade 讀出再改）。",
			vo.RequestVerbReplace, "/contract-trade-records/{id}/review",
			contractTradeIdentifierParameter(),
			bodyParameter("wentWell", vo.ToolParameterKindString, "哪裡做對", false),
			bodyParameter("wentWrong", vo.ToolParameterKindString, "哪裡做錯", false),
			bodyParameter("nextTime", vo.ToolParameterKindString, "下次怎麼做", false),
			bodyParameter("executionScore", vo.ToolParameterKindInteger, "執行評分（1～5）", true),
			bodyParameter("mistakeTagIds", vo.ToolParameterKindArray, "失誤標籤 ID 陣列（先用 trading_list_trade_tags 查）", false),
		),
		domains.NewApiToolDomain(
			"trading_set_contract_trade_setup_tags",
			"設定合約交易型態標籤（**整組取代**；空陣列即全部拿掉）。",
			vo.RequestVerbReplace, "/contract-trade-records/{id}/setup-tags",
			contractTradeIdentifierParameter(),
			bodyParameter("setupTagIds", vo.ToolParameterKindArray, "型態標籤 ID 陣列", true),
		),
		domains.NewApiToolDomain(
			"trading_list_contract_trades",
			"列出合約交易（由新到舊，**省略 limit 即最近 20 筆**；回覆時說出總數；待檢討為 status=closed）。"+tradeJournalAmbiguousSymbolNote,
			vo.RequestVerbRead, "/contract-trade-records",
			queryParameter("status", vo.ToolParameterKindString, "open／closed／reviewed", false),
			queryParameter("symbol", vo.ToolParameterKindString, "篩選合約標的", false),
			queryParameter("period", vo.ToolParameterKindString, "7d／30d／90d／all（省略不限）", false),
			queryParameter("limit", vo.ToolParameterKindInteger, "最多幾筆（上限 200）", false),
		),
		domains.NewApiToolDomain(
			"trading_get_contract_trade",
			"查看單筆合約交易（開平倉、均價、計畫、附註、檢討、損益、R 倍數、資金費用、最大不利／有利、滑點）。無法計算／估算項目照原話帶回、**不要說成 0**；別人的回找不到。",
			vo.RequestVerbRead, "/contract-trade-records/{id}",
			contractTradeIdentifierParameter(),
		),
		domains.NewApiToolDomain(
			"trading_delete_contract_trade",
			"刪除一筆合約交易（含開平倉、附註、檢討一併刪除）。**刪除前必須先向使用者確認是哪一筆**（說出標的、方向、編號），多筆時先列出請他指定、不要猜。",
			vo.RequestVerbRemove, "/contract-trade-records/{id}",
			contractTradeIdentifierParameter(),
		),
		domains.NewApiToolDomain(
			"trading_get_contract_trade_statistics",
			"看合約績效統計（只計期間內平倉；無已平倉時勝率不適用、**不是 0%**；沒設止損的交易不計入 R）。",
			vo.RequestVerbRead, "/contract-trade-records/statistics",
			queryParameter("period", vo.ToolParameterKindString, "7d／30d／90d／all（**省略即最近 30 天**）", false),
		),
		domains.NewApiToolDomain(
			"trading_compare_contract_trades_with_backtest",
			"拿合約交易策略的已平倉實單對照同期間重演（**需要時間**；單列失敗時實盤照常、策略已刪除時說無法重演；逾時**不要立刻重送**）。"+
				"用了 orderFlowPriceStep 的策略：每個標的的重演區間由那個標的實單涵蓋的期間決定（再加上暖機），這裡沒有區間可以選；超過訂單流一次能拿的 31 天時，整個對照照樣回來，只是那一列的回測欄說出原因，要讓它算得出來只能改那份交易策略——減少回看根數、換細一點的彙總刻度（詳見 trading_backtest_contract_strategy_script）。",
			vo.RequestVerbRead, "/trading-strategies/{id}/contract-trade-comparison",
			pathParameter("id", "合約交易策略 ID"),
		).Waiting(replayWaitLimit),
		domains.NewApiToolDomain(
			"trading_get_trade_journal_settings",
			"查看合約日誌的掛單／吃單手續費率（沒設則說未設定）。",
			vo.RequestVerbRead, "/users/me/trade-journal-settings",
		),
		domains.NewApiToolDomain(
			"trading_save_trade_journal_settings",
			"設定掛單／吃單手續費率（**不得為負**，**只用於合約日誌**，舊紀錄的手續費不變；**整組取代，沒給的那一個會被清空**，先用 trading_get_trade_journal_settings 讀出另一項）。",
			vo.RequestVerbReplace, "/users/me/trade-journal-settings",
			bodyParameter("makerFeeRate", vo.ToolParameterKindString, "掛單費率百分比（字串精確小數）", false),
			bodyParameter("takerFeeRate", vo.ToolParameterKindString, "吃單費率百分比（字串精確小數）", false),
		),
		domains.NewApiToolDomain(
			"trading_list_trade_tags",
			"列出失誤標籤與型態標籤（**兩本日誌共用同一組**，含五個預設失誤標籤）。",
			vo.RequestVerbRead, "/users/me/trade-tags",
		),
		domains.NewApiToolDomain(
			"trading_create_trade_tag",
			"新增標籤（**同一類不能重名**，不同類可以）。",
			vo.RequestVerbSubmit, "/users/me/trade-tags",
			bodyParameter("kind", vo.ToolParameterKindString, "mistake（失誤）或 setup（型態）", true),
			bodyParameter("name", vo.ToolParameterKindString, "標籤名稱", true),
		),
		domains.NewApiToolDomain(
			"trading_rename_trade_tag",
			"標籤改名（貼著它的交易跟著改名）。",
			vo.RequestVerbReplace, "/users/me/trade-tags/{id}",
			pathParameter("id", "標籤編號"),
			bodyParameter("name", vo.ToolParameterKindString, "新名稱", true),
		),
		domains.NewApiToolDomain(
			"trading_delete_trade_tag",
			"刪除標籤（**還貼在交易上的標籤不能刪**，現貨與合約的交易一起算；被拒時說出還有幾筆）。",
			vo.RequestVerbRemove, "/users/me/trade-tags/{id}",
			pathParameter("id", "標籤編號"),
		),
	}
}
