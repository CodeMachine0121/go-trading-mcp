package main

import (
	"slices"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

var contractTradeFillParameters = []apitool.ToolParameterVo{
	apitool.NewRequiredBodyParameterVo("kind", apitool.ToolParameterKindString, "entry（開倉／加倉）或 exit（減倉／平倉）"),
	apitool.NewOptionalBodyParameterVo("filledAt", apitool.ToolParameterKindString, "省略即以現在記下；回覆後說出時間請他確認"),
	apitool.NewRequiredBodyParameterVo("price", apitool.ToolParameterKindString, "使用者說的實際開倉價或平倉價，不是機器人參考價；沒說先問他"),
	apitool.NewRequiredBodyParameterVo("quantity", apitool.ToolParameterKindString, "數量"),
	apitool.NewOptionalBodyParameterVo("liquidity", apitool.ToolParameterKindString, "maker（掛單）或 taker（吃單，預設）"),
	apitool.NewOptionalBodyParameterVo("fee", apitool.ToolParameterKindString, "實際手續費；省略依費率算"),
}

var contractTradePlanParameters = []apitool.ToolParameterVo{
	apitool.NewOptionalBodyParameterVo("plannedStopLossPrice", apitool.ToolParameterKindString, "計畫止損價：做多低於開倉價，做空相反"),
	apitool.NewOptionalBodyParameterVo("plannedTakeProfitPrice", apitool.ToolParameterKindString, "計畫止盈價，在止損的另一邊"),
	apitool.NewOptionalBodyParameterVo("entryReason", apitool.ToolParameterKindString, "進場理由"),
	apitool.NewOptionalBodyParameterVo("confidence", apitool.ToolParameterKindInteger, "信心（1～5）"),
}

var contractTradeIdentifierParameter = apitool.NewPathParameterVo("id", "交易編號")

var tradeJournalApiTools = []apitool.ApiToolVo{
	{
		Name:        "trading_record_contract_trade",
		Description: "記一筆使用者手動下的永續合約交易（不下單）。回覆時說出編號、開倉均價、計畫風險與時間。同一標的同一方向已有持倉中會被拒絕，改用 trading_add_contract_trade_fill。多筆依序送，中途被拒就停下。",
		Verb:        apitool.RequestVerbSubmit,
		Path:        "/contract-trade-records",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewRequiredBodyParameterVo("symbol", apitool.ToolParameterKindString, "合約標的"),
			apitool.NewRequiredBodyParameterVo("direction", apitool.ToolParameterKindString, "long（做多）或 short（做空）"),
			apitool.NewOptionalBodyParameterVo("leverage", apitool.ToolParameterKindString, "槓桿倍數（留白即 1 倍，<1 拒絕）"),
			apitool.NewRequiredBodyParameterVo("firstEntryFill", apitool.ToolParameterKindObject,
				"{\"kind\":\"entry\",\"filledAt\":\"2026-09-27T14:03:00+08:00\",\"price\":\"97905\",\"quantity\":\"0.03\",\"liquidity\":\"taker\",\"fee\":\"1.47\"}。price（使用者說的實際開倉價）與 quantity 必填；liquidity 省略即吃單；fee 省略依費率算"),
			apitool.NewOptionalBodyParameterVo("tradingStrategyId", apitool.ToolParameterKindInteger,
				"依循的交易策略 ID，須為使用者自己的、同一種行情；不給即自行判斷"),
			apitool.NewOptionalBodyParameterVo("setupTagIds", apitool.ToolParameterKindArray, "型態標籤 ID"),
			apitool.NewOptionalBodyParameterVo("plan", apitool.ToolParameterKindObject,
				"皆選填：{\"plannedStopLossPrice\":\"96380\",\"plannedTakeProfitPrice\":\"100785\",\"entryReason\":\"…\",\"confidence\":3}。做多止損低於開倉價、止盈高於，做空相反"),
		},
	},
	{
		Name:        "trading_add_contract_trade_fill",
		Description: "對持倉中的合約交易加倉、減倉或平倉。減倉超過持倉會被拒絕（反手請先平倉再開新單）。歸零即已平倉，提醒他寫檢討。",
		Verb:        apitool.RequestVerbSubmit,
		Path:        "/contract-trade-records/{id}/fills",
		Parameters: slices.Concat(
			[]apitool.ToolParameterVo{
				contractTradeIdentifierParameter,
			},
			contractTradeFillParameters,
		),
	},
	{
		Name:        "trading_update_contract_trade_fill",
		Description: "修正一筆開倉／平倉紀錄（整筆取代）。平倉後已鎖定，只能加附註或刪除重記。",
		Verb:        apitool.RequestVerbReplace,
		Path:        "/contract-trade-records/{id}/fills/{fillId}",
		Parameters: slices.Concat(
			[]apitool.ToolParameterVo{
				contractTradeIdentifierParameter,
				apitool.NewPathParameterVo("fillId", "開倉／平倉紀錄編號"),
			},
			contractTradeFillParameters,
		),
	},
	{
		Name:        "trading_remove_contract_trade_fill",
		Description: "刪除持倉中交易的一筆開倉／平倉紀錄，不能刪到沒有開倉。",
		Verb:        apitool.RequestVerbRemove,
		Path:        "/contract-trade-records/{id}/fills/{fillId}",
		Parameters: []apitool.ToolParameterVo{
			contractTradeIdentifierParameter,
			apitool.NewPathParameterVo("fillId", "開倉／平倉紀錄編號"),
		},
	},
	{
		Name:        "trading_update_contract_trade_plan",
		Description: "修改進場計畫（整份取代）。平倉後已鎖定，改用 trading_add_contract_trade_note。",
		Verb:        apitool.RequestVerbReplace,
		Path:        "/contract-trade-records/{id}/plan",
		Parameters: slices.Concat(
			[]apitool.ToolParameterVo{
				contractTradeIdentifierParameter,
			},
			contractTradePlanParameters,
		),
	},
	{
		Name:        "trading_add_contract_trade_note",
		Description: "在合約交易上加附註（任何狀態都能加）。",
		Verb:        apitool.RequestVerbSubmit,
		Path:        "/contract-trade-records/{id}/notes",
		Parameters: []apitool.ToolParameterVo{
			contractTradeIdentifierParameter,
			apitool.NewRequiredBodyParameterVo("content", apitool.ToolParameterKindString, "附註內容"),
		},
	},
	{
		Name:        "trading_write_contract_trade_review",
		Description: "寫或改合約交易檢討（整份取代）。平倉後才能寫。",
		Verb:        apitool.RequestVerbReplace,
		Path:        "/contract-trade-records/{id}/review",
		Parameters: []apitool.ToolParameterVo{
			contractTradeIdentifierParameter,
			apitool.NewOptionalBodyParameterVo("wentWell", apitool.ToolParameterKindString, "哪裡做對"),
			apitool.NewOptionalBodyParameterVo("wentWrong", apitool.ToolParameterKindString, "哪裡做錯"),
			apitool.NewOptionalBodyParameterVo("nextTime", apitool.ToolParameterKindString, "下次怎麼做"),
			apitool.NewRequiredBodyParameterVo("executionScore", apitool.ToolParameterKindInteger, "執行評分（1～5）"),
			apitool.NewOptionalBodyParameterVo("mistakeTagIds", apitool.ToolParameterKindArray, "失誤標籤 ID"),
		},
	},
	{
		Name:        "trading_set_contract_trade_setup_tags",
		Description: "設定合約交易型態標籤（**整組取代**；空陣列即全部拿掉）。",
		Verb:        apitool.RequestVerbReplace,
		Path:        "/contract-trade-records/{id}/setup-tags",
		Parameters: []apitool.ToolParameterVo{
			contractTradeIdentifierParameter,
			apitool.NewRequiredBodyParameterVo("setupTagIds", apitool.ToolParameterKindArray, "型態標籤 ID"),
		},
	},
	{
		Name:        "trading_list_contract_trades",
		Description: "列出合約交易，由新到舊，預設最近 20 筆；回覆時說出總數。待檢討的是 status=closed。",
		Verb:        apitool.RequestVerbRead,
		Path:        "/contract-trade-records",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewOptionalQueryParameterVo("status", apitool.ToolParameterKindString, "open／closed／reviewed"),
			apitool.NewOptionalQueryParameterVo("symbol", apitool.ToolParameterKindString, "篩選合約標的"),
			apitool.NewOptionalQueryParameterVo("period", apitool.ToolParameterKindString, "7d／30d／90d／all（省略不限）"),
			apitool.NewOptionalQueryParameterVo("limit", apitool.ToolParameterKindInteger, "最多幾筆（上限 200）"),
		},
	},
	{
		Name:        "trading_get_contract_trade",
		Description: "查看單筆合約交易。算不出來的項目照原話說，不要說成 0。",
		Verb:        apitool.RequestVerbRead,
		Path:        "/contract-trade-records/{id}",
		Parameters: []apitool.ToolParameterVo{
			contractTradeIdentifierParameter,
		},
	},
	{
		Name:        "trading_delete_contract_trade",
		Description: "刪除一筆合約交易與它的全部紀錄。**刪除前必須先向使用者確認是哪一筆**，不要猜。",
		Verb:        apitool.RequestVerbRemove,
		Path:        "/contract-trade-records/{id}",
		Parameters: []apitool.ToolParameterVo{
			contractTradeIdentifierParameter,
		},
	},
	{
		Name:        "trading_get_contract_trade_statistics",
		Description: "看合約績效統計（只計期間內平倉）。沒有已平倉時勝率不適用、不是 0%；沒設止損的不計入 R。",
		Verb:        apitool.RequestVerbRead,
		Path:        "/contract-trade-records/statistics",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewOptionalQueryParameterVo("period", apitool.ToolParameterKindString, "7d／30d／90d／all（**省略即最近 30 天**）"),
		},
	},
	{
		Name:        "trading_compare_contract_trades_with_backtest",
		Description: "拿合約交易策略的已平倉實單對照同期間重演，需要時間，逾時不要立刻重送。單列重演失敗時實盤照常。期間由實單決定；用了訂單流而超過 31 天時那一列會說出原因，只能改那份交易策略。",
		Verb:        apitool.RequestVerbRead,
		Path:        "/trading-strategies/{id}/contract-trade-comparison",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewPathParameterVo("id", "合約交易策略 ID"),
		},
		WaitTier: apitool.WaitTierBacktest,
	},
	{
		Name:        "trading_get_trade_journal_settings",
		Description: "查看合約日誌的掛單／吃單手續費率（沒設則說未設定）。",
		Verb:        apitool.RequestVerbRead,
		Path:        "/users/me/trade-journal-settings",
	},
	{
		Name:        "trading_save_trade_journal_settings",
		Description: "設定合約日誌的掛單／吃單手續費率（整組取代，不得為負；舊紀錄不變）。",
		Verb:        apitool.RequestVerbReplace,
		Path:        "/users/me/trade-journal-settings",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewOptionalBodyParameterVo("makerFeeRate", apitool.ToolParameterKindString, "掛單費率百分比（字串精確小數）"),
			apitool.NewOptionalBodyParameterVo("takerFeeRate", apitool.ToolParameterKindString, "吃單費率百分比（字串精確小數）"),
		},
	},
	{
		Name:        "trading_list_trade_tags",
		Description: "列出失誤標籤與型態標籤（兩本日誌共用）。",
		Verb:        apitool.RequestVerbRead,
		Path:        "/users/me/trade-tags",
	},
	{
		Name:        "trading_create_trade_tag",
		Description: "新增標籤（**同一類不能重名**，不同類可以）。",
		Verb:        apitool.RequestVerbSubmit,
		Path:        "/users/me/trade-tags",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewRequiredBodyParameterVo("kind", apitool.ToolParameterKindString, "mistake（失誤）或 setup（型態）"),
			apitool.NewRequiredBodyParameterVo("name", apitool.ToolParameterKindString, "標籤名稱"),
		},
	},
	{
		Name:        "trading_rename_trade_tag",
		Description: "標籤改名（貼著它的交易跟著改名）。",
		Verb:        apitool.RequestVerbReplace,
		Path:        "/users/me/trade-tags/{id}",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewPathParameterVo("id", "標籤編號"),
			apitool.NewRequiredBodyParameterVo("name", apitool.ToolParameterKindString, "新名稱"),
		},
	},
	{
		Name:        "trading_delete_trade_tag",
		Description: "刪除標籤；還貼在交易上的不能刪，會說出還有幾筆。",
		Verb:        apitool.RequestVerbRemove,
		Path:        "/users/me/trade-tags/{id}",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewPathParameterVo("id", "標籤編號"),
		},
	},
}
