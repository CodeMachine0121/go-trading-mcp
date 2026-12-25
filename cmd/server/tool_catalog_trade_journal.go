package main

import (
	"time"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

func contractTradeFillParameters() []apitool.ToolParameterVo {
	return []apitool.ToolParameterVo{
		bodyParameter("kind", apitool.ToolParameterKindString, "entry（開倉／加倉）或 exit（減倉／平倉）", true),
		bodyParameter("filledAt", apitool.ToolParameterKindString, "省略即以現在記下；回覆後說出時間請他確認", false),
		bodyParameter("price", apitool.ToolParameterKindString, "使用者說的實際開倉價或平倉價，不是機器人參考價；沒說先問他", true),
		bodyParameter("quantity", apitool.ToolParameterKindString, "數量", true),
		bodyParameter("liquidity", apitool.ToolParameterKindString, "maker（掛單）或 taker（吃單，預設）", false),
		bodyParameter("fee", apitool.ToolParameterKindString, "實際手續費；省略依費率算", false),
	}
}

func contractTradePlanParameters() []apitool.ToolParameterVo {
	return []apitool.ToolParameterVo{
		bodyParameter("plannedStopLossPrice", apitool.ToolParameterKindString, "計畫止損價：做多低於開倉價，做空相反", false),
		bodyParameter("plannedTakeProfitPrice", apitool.ToolParameterKindString, "計畫止盈價，在止損的另一邊", false),
		bodyParameter("entryReason", apitool.ToolParameterKindString, "進場理由", false),
		bodyParameter("confidence", apitool.ToolParameterKindInteger, "信心（1～5）", false),
	}
}

func contractTradeIdentifierParameter() apitool.ToolParameterVo {
	return pathParameter("id", "交易編號")
}

func tradeJournalApiTools(replayWaitLimit time.Duration) []apitool.ApiToolDomain {
	return []apitool.ApiToolDomain{
		apitool.NewApiToolDomain(
			"trading_record_contract_trade",
			"記一筆使用者手動下的永續合約交易（不下單）。回覆時說出編號、開倉均價、計畫風險與時間。同一標的同一方向已有持倉中會被拒絕，改用 trading_add_contract_trade_fill。多筆依序送，中途被拒就停下。",
			apitool.RequestVerbSubmit, "/contract-trade-records",
			[]apitool.ToolParameterVo{
				bodyParameter("symbol", apitool.ToolParameterKindString, "合約標的", true),
				bodyParameter("direction", apitool.ToolParameterKindString, "long（做多）或 short（做空）", true),
				bodyParameter("leverage", apitool.ToolParameterKindString, "槓桿倍數（留白即 1 倍，<1 拒絕）", false),
				bodyParameter("firstEntryFill", apitool.ToolParameterKindObject,
					"{\"kind\":\"entry\",\"filledAt\":\"2026-09-27T14:03:00+08:00\",\"price\":\"97905\",\"quantity\":\"0.03\",\"liquidity\":\"taker\",\"fee\":\"1.47\"}。price（使用者說的實際開倉價）與 quantity 必填；liquidity 省略即吃單；fee 省略依費率算", true),
				bodyParameter("tradingStrategyId", apitool.ToolParameterKindInteger,
					"依循的交易策略 ID，須為使用者自己的、同一種行情；不給即自行判斷", false),
				bodyParameter("setupTagIds", apitool.ToolParameterKindArray, "型態標籤 ID", false),
				bodyParameter("plan", apitool.ToolParameterKindObject,
					"皆選填：{\"plannedStopLossPrice\":\"96380\",\"plannedTakeProfitPrice\":\"100785\",\"entryReason\":\"…\",\"confidence\":3}。做多止損低於開倉價、止盈高於，做空相反", false),
			}...,
		),
		apitool.NewApiToolDomain(
			"trading_add_contract_trade_fill",
			"對持倉中的合約交易加倉、減倉或平倉。減倉超過持倉會被拒絕（反手請先平倉再開新單）。歸零即已平倉，提醒他寫檢討。",
			apitool.RequestVerbSubmit, "/contract-trade-records/{id}/fills",
			append([]apitool.ToolParameterVo{contractTradeIdentifierParameter()}, contractTradeFillParameters()...)...,
		),
		apitool.NewApiToolDomain(
			"trading_update_contract_trade_fill",
			"修正一筆開倉／平倉紀錄（整筆取代）。平倉後已鎖定，只能加附註或刪除重記。",
			apitool.RequestVerbReplace, "/contract-trade-records/{id}/fills/{fillId}",
			append([]apitool.ToolParameterVo{
				contractTradeIdentifierParameter(),
				pathParameter("fillId", "開倉／平倉紀錄編號"),
			}, contractTradeFillParameters()...)...,
		),
		apitool.NewApiToolDomain(
			"trading_remove_contract_trade_fill",
			"刪除持倉中交易的一筆開倉／平倉紀錄，不能刪到沒有開倉。",
			apitool.RequestVerbRemove, "/contract-trade-records/{id}/fills/{fillId}",
			contractTradeIdentifierParameter(),
			pathParameter("fillId", "開倉／平倉紀錄編號"),
		),
		apitool.NewApiToolDomain(
			"trading_update_contract_trade_plan",
			"修改進場計畫（整份取代）。平倉後已鎖定，改用 trading_add_contract_trade_note。",
			apitool.RequestVerbReplace, "/contract-trade-records/{id}/plan",
			append([]apitool.ToolParameterVo{contractTradeIdentifierParameter()}, contractTradePlanParameters()...)...,
		),
		apitool.NewApiToolDomain(
			"trading_add_contract_trade_note",
			"在合約交易上加附註（任何狀態都能加）。",
			apitool.RequestVerbSubmit, "/contract-trade-records/{id}/notes",
			contractTradeIdentifierParameter(),
			bodyParameter("content", apitool.ToolParameterKindString, "附註內容", true),
		),
		apitool.NewApiToolDomain(
			"trading_write_contract_trade_review",
			"寫或改合約交易檢討（整份取代）。平倉後才能寫。",
			apitool.RequestVerbReplace, "/contract-trade-records/{id}/review",
			contractTradeIdentifierParameter(),
			bodyParameter("wentWell", apitool.ToolParameterKindString, "哪裡做對", false),
			bodyParameter("wentWrong", apitool.ToolParameterKindString, "哪裡做錯", false),
			bodyParameter("nextTime", apitool.ToolParameterKindString, "下次怎麼做", false),
			bodyParameter("executionScore", apitool.ToolParameterKindInteger, "執行評分（1～5）", true),
			bodyParameter("mistakeTagIds", apitool.ToolParameterKindArray, "失誤標籤 ID", false),
		),
		apitool.NewApiToolDomain(
			"trading_set_contract_trade_setup_tags",
			"設定合約交易型態標籤（**整組取代**；空陣列即全部拿掉）。",
			apitool.RequestVerbReplace, "/contract-trade-records/{id}/setup-tags",
			contractTradeIdentifierParameter(),
			bodyParameter("setupTagIds", apitool.ToolParameterKindArray, "型態標籤 ID", true),
		),
		apitool.NewApiToolDomain(
			"trading_list_contract_trades",
			"列出合約交易，由新到舊，預設最近 20 筆；回覆時說出總數。待檢討的是 status=closed。",
			apitool.RequestVerbRead, "/contract-trade-records",
			queryParameter("status", apitool.ToolParameterKindString, "open／closed／reviewed", false),
			queryParameter("symbol", apitool.ToolParameterKindString, "篩選合約標的", false),
			queryParameter("period", apitool.ToolParameterKindString, "7d／30d／90d／all（省略不限）", false),
			queryParameter("limit", apitool.ToolParameterKindInteger, "最多幾筆（上限 200）", false),
		),
		apitool.NewApiToolDomain(
			"trading_get_contract_trade",
			"查看單筆合約交易。算不出來的項目照原話說，不要說成 0。",
			apitool.RequestVerbRead, "/contract-trade-records/{id}",
			contractTradeIdentifierParameter(),
		),
		apitool.NewApiToolDomain(
			"trading_delete_contract_trade",
			"刪除一筆合約交易與它的全部紀錄。**刪除前必須先向使用者確認是哪一筆**，不要猜。",
			apitool.RequestVerbRemove, "/contract-trade-records/{id}",
			contractTradeIdentifierParameter(),
		),
		apitool.NewApiToolDomain(
			"trading_get_contract_trade_statistics",
			"看合約績效統計（只計期間內平倉）。沒有已平倉時勝率不適用、不是 0%；沒設止損的不計入 R。",
			apitool.RequestVerbRead, "/contract-trade-records/statistics",
			queryParameter("period", apitool.ToolParameterKindString, "7d／30d／90d／all（**省略即最近 30 天**）", false),
		),
		apitool.NewApiToolDomain(
			"trading_compare_contract_trades_with_backtest",
			"拿合約交易策略的已平倉實單對照同期間重演，需要時間，逾時不要立刻重送。單列重演失敗時實盤照常。期間由實單決定；用了訂單流而超過 31 天時那一列會說出原因，只能改那份交易策略。",
			apitool.RequestVerbRead, "/trading-strategies/{id}/contract-trade-comparison",
			pathParameter("id", "合約交易策略 ID"),
		).Waiting(replayWaitLimit),
		apitool.NewApiToolDomain(
			"trading_get_trade_journal_settings",
			"查看合約日誌的掛單／吃單手續費率（沒設則說未設定）。",
			apitool.RequestVerbRead, "/users/me/trade-journal-settings",
		),
		apitool.NewApiToolDomain(
			"trading_save_trade_journal_settings",
			"設定合約日誌的掛單／吃單手續費率（整組取代，不得為負；舊紀錄不變）。",
			apitool.RequestVerbReplace, "/users/me/trade-journal-settings",
			bodyParameter("makerFeeRate", apitool.ToolParameterKindString, "掛單費率百分比（字串精確小數）", false),
			bodyParameter("takerFeeRate", apitool.ToolParameterKindString, "吃單費率百分比（字串精確小數）", false),
		),
		apitool.NewApiToolDomain(
			"trading_list_trade_tags",
			"列出失誤標籤與型態標籤（兩本日誌共用）。",
			apitool.RequestVerbRead, "/users/me/trade-tags",
		),
		apitool.NewApiToolDomain(
			"trading_create_trade_tag",
			"新增標籤（**同一類不能重名**，不同類可以）。",
			apitool.RequestVerbSubmit, "/users/me/trade-tags",
			bodyParameter("kind", apitool.ToolParameterKindString, "mistake（失誤）或 setup（型態）", true),
			bodyParameter("name", apitool.ToolParameterKindString, "標籤名稱", true),
		),
		apitool.NewApiToolDomain(
			"trading_rename_trade_tag",
			"標籤改名（貼著它的交易跟著改名）。",
			apitool.RequestVerbReplace, "/users/me/trade-tags/{id}",
			pathParameter("id", "標籤編號"),
			bodyParameter("name", apitool.ToolParameterKindString, "新名稱", true),
		),
		apitool.NewApiToolDomain(
			"trading_delete_trade_tag",
			"刪除標籤；還貼在交易上的不能刪，會說出還有幾筆。",
			apitool.RequestVerbRemove, "/users/me/trade-tags/{id}",
			pathParameter("id", "標籤編號"),
		),
	}
}
