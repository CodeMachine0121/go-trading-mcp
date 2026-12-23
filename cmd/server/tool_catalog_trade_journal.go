package main

import (
	"time"

	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/domains"
	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/vo"
)

func contractTradeFillParameters() []vo.ToolParameterVo {
	return []vo.ToolParameterVo{
		bodyParameter("kind", vo.ToolParameterKindString, "entry（開倉／加倉）或 exit（減倉／平倉）", true),
		bodyParameter("filledAt", vo.ToolParameterKindString, "省略即以現在記下；回覆後說出時間請他確認", false),
		bodyParameter("price", vo.ToolParameterKindString, "使用者說的實際開倉價或平倉價，不是機器人參考價；沒說先問他", true),
		bodyParameter("quantity", vo.ToolParameterKindString, "數量", true),
		bodyParameter("liquidity", vo.ToolParameterKindString, "maker（掛單）或 taker（吃單，預設）", false),
		bodyParameter("fee", vo.ToolParameterKindString, "實際手續費；省略依費率算", false),
	}
}

func contractTradePlanParameters() []vo.ToolParameterVo {
	return []vo.ToolParameterVo{
		bodyParameter("plannedStopLossPrice", vo.ToolParameterKindString, "計畫止損價：做多低於開倉價，做空相反", false),
		bodyParameter("plannedTakeProfitPrice", vo.ToolParameterKindString, "計畫止盈價，在止損的另一邊", false),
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
			"記一筆使用者手動下的永續合約交易（不下單）。回覆時說出編號、開倉均價、計畫風險與時間。同一標的同一方向已有持倉中會被拒絕，改用 trading_add_contract_trade_fill。多筆依序送，中途被拒就停下。",
			vo.RequestVerbSubmit, "/contract-trade-records",
			[]vo.ToolParameterVo{
				bodyParameter("symbol", vo.ToolParameterKindString, "合約標的", true),
				bodyParameter("direction", vo.ToolParameterKindString, "long（做多）或 short（做空）", true),
				bodyParameter("leverage", vo.ToolParameterKindString, "槓桿倍數（留白即 1 倍，<1 拒絕）", false),
				bodyParameter("firstEntryFill", vo.ToolParameterKindObject,
					"{\"kind\":\"entry\",\"filledAt\":\"2026-09-27T14:03:00+08:00\",\"price\":\"97905\",\"quantity\":\"0.03\",\"liquidity\":\"taker\",\"fee\":\"1.47\"}。price（使用者說的實際開倉價）與 quantity 必填；liquidity 省略即吃單；fee 省略依費率算", true),
				bodyParameter("tradingStrategyId", vo.ToolParameterKindInteger,
					"依循的交易策略 ID，須為使用者自己的、同一種行情；不給即自行判斷", false),
				bodyParameter("setupTagIds", vo.ToolParameterKindArray, "型態標籤 ID", false),
				bodyParameter("plan", vo.ToolParameterKindObject,
					"皆選填：{\"plannedStopLossPrice\":\"96380\",\"plannedTakeProfitPrice\":\"100785\",\"entryReason\":\"…\",\"confidence\":3}。做多止損低於開倉價、止盈高於，做空相反", false),
			}...,
		),
		domains.NewApiToolDomain(
			"trading_add_contract_trade_fill",
			"對持倉中的合約交易加倉、減倉或平倉。減倉超過持倉會被拒絕（反手請先平倉再開新單）。歸零即已平倉，提醒他寫檢討。",
			vo.RequestVerbSubmit, "/contract-trade-records/{id}/fills",
			append([]vo.ToolParameterVo{contractTradeIdentifierParameter()}, contractTradeFillParameters()...)...,
		),
		domains.NewApiToolDomain(
			"trading_update_contract_trade_fill",
			"修正一筆開倉／平倉紀錄（整筆取代）。平倉後已鎖定，只能加附註或刪除重記。",
			vo.RequestVerbReplace, "/contract-trade-records/{id}/fills/{fillId}",
			append([]vo.ToolParameterVo{
				contractTradeIdentifierParameter(),
				pathParameter("fillId", "開倉／平倉紀錄編號"),
			}, contractTradeFillParameters()...)...,
		),
		domains.NewApiToolDomain(
			"trading_remove_contract_trade_fill",
			"刪除持倉中交易的一筆開倉／平倉紀錄，不能刪到沒有開倉。",
			vo.RequestVerbRemove, "/contract-trade-records/{id}/fills/{fillId}",
			contractTradeIdentifierParameter(),
			pathParameter("fillId", "開倉／平倉紀錄編號"),
		),
		domains.NewApiToolDomain(
			"trading_update_contract_trade_plan",
			"修改進場計畫（整份取代）。平倉後已鎖定，改用 trading_add_contract_trade_note。",
			vo.RequestVerbReplace, "/contract-trade-records/{id}/plan",
			append([]vo.ToolParameterVo{contractTradeIdentifierParameter()}, contractTradePlanParameters()...)...,
		),
		domains.NewApiToolDomain(
			"trading_add_contract_trade_note",
			"在合約交易上加附註（任何狀態都能加）。",
			vo.RequestVerbSubmit, "/contract-trade-records/{id}/notes",
			contractTradeIdentifierParameter(),
			bodyParameter("content", vo.ToolParameterKindString, "附註內容", true),
		),
		domains.NewApiToolDomain(
			"trading_write_contract_trade_review",
			"寫或改合約交易檢討（整份取代）。平倉後才能寫。",
			vo.RequestVerbReplace, "/contract-trade-records/{id}/review",
			contractTradeIdentifierParameter(),
			bodyParameter("wentWell", vo.ToolParameterKindString, "哪裡做對", false),
			bodyParameter("wentWrong", vo.ToolParameterKindString, "哪裡做錯", false),
			bodyParameter("nextTime", vo.ToolParameterKindString, "下次怎麼做", false),
			bodyParameter("executionScore", vo.ToolParameterKindInteger, "執行評分（1～5）", true),
			bodyParameter("mistakeTagIds", vo.ToolParameterKindArray, "失誤標籤 ID", false),
		),
		domains.NewApiToolDomain(
			"trading_set_contract_trade_setup_tags",
			"設定合約交易型態標籤（**整組取代**；空陣列即全部拿掉）。",
			vo.RequestVerbReplace, "/contract-trade-records/{id}/setup-tags",
			contractTradeIdentifierParameter(),
			bodyParameter("setupTagIds", vo.ToolParameterKindArray, "型態標籤 ID", true),
		),
		domains.NewApiToolDomain(
			"trading_list_contract_trades",
			"列出合約交易，由新到舊，預設最近 20 筆；回覆時說出總數。待檢討的是 status=closed。",
			vo.RequestVerbRead, "/contract-trade-records",
			queryParameter("status", vo.ToolParameterKindString, "open／closed／reviewed", false),
			queryParameter("symbol", vo.ToolParameterKindString, "篩選合約標的", false),
			queryParameter("period", vo.ToolParameterKindString, "7d／30d／90d／all（省略不限）", false),
			queryParameter("limit", vo.ToolParameterKindInteger, "最多幾筆（上限 200）", false),
		),
		domains.NewApiToolDomain(
			"trading_get_contract_trade",
			"查看單筆合約交易。算不出來的項目照原話說，不要說成 0。",
			vo.RequestVerbRead, "/contract-trade-records/{id}",
			contractTradeIdentifierParameter(),
		),
		domains.NewApiToolDomain(
			"trading_delete_contract_trade",
			"刪除一筆合約交易與它的全部紀錄。**刪除前必須先向使用者確認是哪一筆**，不要猜。",
			vo.RequestVerbRemove, "/contract-trade-records/{id}",
			contractTradeIdentifierParameter(),
		),
		domains.NewApiToolDomain(
			"trading_get_contract_trade_statistics",
			"看合約績效統計（只計期間內平倉）。沒有已平倉時勝率不適用、不是 0%；沒設止損的不計入 R。",
			vo.RequestVerbRead, "/contract-trade-records/statistics",
			queryParameter("period", vo.ToolParameterKindString, "7d／30d／90d／all（**省略即最近 30 天**）", false),
		),
		domains.NewApiToolDomain(
			"trading_compare_contract_trades_with_backtest",
			"拿合約交易策略的已平倉實單對照同期間重演，需要時間，逾時不要立刻重送。單列重演失敗時實盤照常。期間由實單決定；用了訂單流而超過 31 天時那一列會說出原因，只能改那份交易策略。",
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
			"設定合約日誌的掛單／吃單手續費率（整組取代，不得為負；舊紀錄不變）。",
			vo.RequestVerbReplace, "/users/me/trade-journal-settings",
			bodyParameter("makerFeeRate", vo.ToolParameterKindString, "掛單費率百分比（字串精確小數）", false),
			bodyParameter("takerFeeRate", vo.ToolParameterKindString, "吃單費率百分比（字串精確小數）", false),
		),
		domains.NewApiToolDomain(
			"trading_list_trade_tags",
			"列出失誤標籤與型態標籤（兩本日誌共用）。",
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
			"刪除標籤；還貼在交易上的不能刪，會說出還有幾筆。",
			vo.RequestVerbRemove, "/users/me/trade-tags/{id}",
			pathParameter("id", "標籤編號"),
		),
	}
}
