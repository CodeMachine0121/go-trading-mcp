package main

import (
	"slices"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

var spotTradeFillParameters = []apitool.ToolParameterVo{
	apitool.NewRequiredBodyParameterVo("kind", apitool.ToolParameterKindString, "buy（買進）或 sell（賣出）"),
	apitool.NewOptionalBodyParameterVo("filledAt", apitool.ToolParameterKindString, "省略即以現在記下；回覆後說出時間請他確認"),
	apitool.NewRequiredBodyParameterVo("price", apitool.ToolParameterKindString, "使用者說的實際買進或賣出價，不是機器人參考價；沒說先問他"),
	apitool.NewRequiredBodyParameterVo("quantity", apitool.ToolParameterKindString, "數量。台股以股計、須為整數（一張 1,000 股，換算後請他確認）"),
	apitool.NewOptionalBodyParameterVo("fee", apitool.ToolParameterKindString, "手續費，沒說即 0；台股賣出併入證交稅"),
}

var spotTradeIdentifierParameter = apitool.NewPathParameterVo("id", "現貨交易編號")

var spotTradeJournalApiTools = []apitool.ApiToolVo{
	{
		Name:        "trading_record_spot_trade",
		Description: "記一筆使用者手動買進的現貨交易（不下單；只有先買後賣，沒有做空與槓桿）。回覆時說出編號與時間。同一標的已有持有中會被拒絕，改用 trading_add_spot_trade_fill。多筆依序送，中途被拒就停下。",
		Verb:        apitool.RequestVerbSubmit,
		Path:        "/spot-trade-records",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewRequiredBodyParameterVo("symbol", apitool.ToolParameterKindString, "現貨標的（如 2330 或 BTCUSDT）"),
			apitool.NewRequiredBodyParameterVo("firstBuyFill", apitool.ToolParameterKindObject,
				"{\"kind\":\"buy\",\"filledAt\":\"2026-09-27T10:15:00+08:00\",\"price\":\"1050\",\"quantity\":\"1000\",\"fee\":\"1496\"}。price（使用者說的實際買進價）與 quantity 必填；台股以股計、須為整數；fee 沒說即 0"),
			apitool.NewOptionalBodyParameterVo("tradingStrategyId", apitool.ToolParameterKindInteger,
				"依循的交易策略 ID，須為使用者自己的、同一種行情；不給即自行判斷"),
			apitool.NewOptionalBodyParameterVo("setupTagIds", apitool.ToolParameterKindArray, "型態標籤 ID"),
			apitool.NewOptionalBodyParameterVo("plan", apitool.ToolParameterKindObject,
				"皆選填：{\"plannedStopLossPrice\":\"1000\",\"plannedTakeProfitPrice\":\"1150\",\"entryReason\":\"…\",\"confidence\":3}。止損低於第一筆買進價、止盈高於"),
		},
	},
	{
		Name:        "trading_add_spot_trade_fill",
		Description: "對持有中的現貨交易加買進或賣出。賣出超過持有會被拒絕。全部賣出即已平倉，說出淨損益並提醒他寫檢討。",
		Verb:        apitool.RequestVerbSubmit,
		Path:        "/spot-trade-records/{id}/fills",
		Parameters: slices.Concat(
			[]apitool.ToolParameterVo{
				spotTradeIdentifierParameter,
			},
			spotTradeFillParameters,
		),
	},
	{
		Name:        "trading_update_spot_trade_fill",
		Description: "修正一筆買賣（整筆取代）。平倉後已鎖定，只能加附註或刪除重記。",
		Verb:        apitool.RequestVerbReplace,
		Path:        "/spot-trade-records/{id}/fills/{fillId}",
		Parameters: slices.Concat(
			[]apitool.ToolParameterVo{
				spotTradeIdentifierParameter,
				apitool.NewPathParameterVo("fillId", "買賣編號"),
			},
			spotTradeFillParameters,
		),
	},
	{
		Name:        "trading_remove_spot_trade_fill",
		Description: "刪除持有中交易的一筆買賣，不能刪到沒有買進。",
		Verb:        apitool.RequestVerbRemove,
		Path:        "/spot-trade-records/{id}/fills/{fillId}",
		Parameters: []apitool.ToolParameterVo{
			spotTradeIdentifierParameter,
			apitool.NewPathParameterVo("fillId", "買賣編號"),
		},
	},
	{
		Name:        "trading_update_spot_trade_plan",
		Description: "修改現貨交易計畫（整份取代）。平倉後已鎖定，改用 trading_add_spot_trade_note。",
		Verb:        apitool.RequestVerbReplace,
		Path:        "/spot-trade-records/{id}/plan",
		Parameters: []apitool.ToolParameterVo{
			spotTradeIdentifierParameter,
			apitool.NewOptionalBodyParameterVo("plannedStopLossPrice", apitool.ToolParameterKindString, "計畫止損價，低於第一筆買進價"),
			apitool.NewOptionalBodyParameterVo("plannedTakeProfitPrice", apitool.ToolParameterKindString, "計畫止盈價，在止損的另一邊"),
			apitool.NewOptionalBodyParameterVo("entryReason", apitool.ToolParameterKindString, "進場理由"),
			apitool.NewOptionalBodyParameterVo("confidence", apitool.ToolParameterKindInteger, "信心（1～5）"),
		},
	},
	{
		Name:        "trading_add_spot_trade_note",
		Description: "在現貨交易上加附註（任何狀態都能加）。",
		Verb:        apitool.RequestVerbSubmit,
		Path:        "/spot-trade-records/{id}/notes",
		Parameters: []apitool.ToolParameterVo{
			spotTradeIdentifierParameter,
			apitool.NewRequiredBodyParameterVo("content", apitool.ToolParameterKindString, "附註內容"),
		},
	},
	{
		Name:        "trading_write_spot_trade_review",
		Description: "寫或改現貨交易檢討（整份取代）。平倉後才能寫。",
		Verb:        apitool.RequestVerbReplace,
		Path:        "/spot-trade-records/{id}/review",
		Parameters: []apitool.ToolParameterVo{
			spotTradeIdentifierParameter,
			apitool.NewOptionalBodyParameterVo("wentWell", apitool.ToolParameterKindString, "哪裡做對"),
			apitool.NewOptionalBodyParameterVo("wentWrong", apitool.ToolParameterKindString, "哪裡做錯"),
			apitool.NewOptionalBodyParameterVo("nextTime", apitool.ToolParameterKindString, "下次怎麼做"),
			apitool.NewRequiredBodyParameterVo("executionScore", apitool.ToolParameterKindInteger, "執行評分（1～5）"),
			apitool.NewOptionalBodyParameterVo("mistakeTagIds", apitool.ToolParameterKindArray, "失誤標籤 ID"),
		},
	},
	{
		Name:        "trading_set_spot_trade_setup_tags",
		Description: "設定現貨交易型態標籤（**整組取代**；空陣列即全部拿掉）。",
		Verb:        apitool.RequestVerbReplace,
		Path:        "/spot-trade-records/{id}/setup-tags",
		Parameters: []apitool.ToolParameterVo{
			spotTradeIdentifierParameter,
			apitool.NewRequiredBodyParameterVo("setupTagIds", apitool.ToolParameterKindArray, "型態標籤 ID"),
		},
	},
	{
		Name:        "trading_list_spot_trades",
		Description: "列出現貨交易，由新到舊，預設最近 20 筆；回覆時說出總數。待檢討的是 status=closed。",
		Verb:        apitool.RequestVerbRead,
		Path:        "/spot-trade-records",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewOptionalQueryParameterVo("status", apitool.ToolParameterKindString, "open／closed／reviewed"),
			apitool.NewOptionalQueryParameterVo("symbol", apitool.ToolParameterKindString, "篩選現貨標的"),
			apitool.NewOptionalQueryParameterVo("market", apitool.ToolParameterKindString, "taiwanStock 或 crypto"),
			apitool.NewOptionalQueryParameterVo("period", apitool.ToolParameterKindString, "7d／30d／90d／all（省略不限）"),
			apitool.NewOptionalQueryParameterVo("limit", apitool.ToolParameterKindInteger, "最多幾筆（上限 200）"),
		},
	},
	{
		Name:        "trading_get_spot_trade",
		Description: "查看單筆現貨交易。算不出來的項目照原話說，不要說成 0。",
		Verb:        apitool.RequestVerbRead,
		Path:        "/spot-trade-records/{id}",
		Parameters: []apitool.ToolParameterVo{
			spotTradeIdentifierParameter,
		},
	},
	{
		Name:        "trading_delete_spot_trade",
		Description: "刪除一筆現貨交易與它的全部紀錄。**刪除前必須先向使用者確認是哪一筆**，不要猜。",
		Verb:        apitool.RequestVerbRemove,
		Path:        "/spot-trade-records/{id}",
		Parameters: []apitool.ToolParameterVo{
			spotTradeIdentifierParameter,
		},
	},
	{
		Name:        "trading_get_spot_trade_statistics",
		Description: "看現貨績效統計（只計期間內平倉；台股與加密貨幣分兩組，金額不跨幣別加總）。沒有已平倉時勝率不適用、不是 0%；平均 R 要說出以幾筆計。",
		Verb:        apitool.RequestVerbRead,
		Path:        "/spot-trade-records/statistics",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewOptionalQueryParameterVo("period", apitool.ToolParameterKindString, "7d／30d／90d／all（**省略即最近 30 天**）"),
		},
	},
	{
		Name:        "trading_compare_spot_trades_with_backtest",
		Description: "拿現貨交易策略的已平倉實單對照同期間重演，需要時間，逾時不要立刻重送。重演不計成本，回覆時要說出來。單列重演失敗時實盤照常。",
		Verb:        apitool.RequestVerbRead,
		Path:        "/trading-strategies/{id}/spot-trade-comparison",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewPathParameterVo("id", "K 線交易策略 ID"),
		},
		WaitTier: apitool.WaitTierBacktest,
	},
}
