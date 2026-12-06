package main

import (
	"time"

	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/domains"
	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/vo"
)

const spotTradePriceNote = "實際買進／賣出價（字串精確小數）。**須為使用者說的實際價格**，機器人參考價不是成交價，沒說先問他"

const spotTradeQuantityNote = "數量（字串精確小數，>0）。**台股以股計、必須是整數**（一張即 1,000 股，換算後請他確認）；加密貨幣可小數"

const spotTradeFeeNote = "手續費（字串精確小數；**沒說即 0**；台股賣出證交稅要併入手續費一起填）"

const spotTradePlanSideNote = "**止損必須低於第一筆買進價、止盈必須高於**（放錯邊拒絕）；無止損算不出 R 倍數"

func spotTradeFillParameters() []vo.ToolParameterVo {
	return []vo.ToolParameterVo{
		bodyParameter("kind", vo.ToolParameterKindString, "buy（買進）或 sell（賣出）", true),
		bodyParameter("filledAt", vo.ToolParameterKindString, tradeJournalRecordedAtNote, false),
		bodyParameter("price", vo.ToolParameterKindString, spotTradePriceNote, true),
		bodyParameter("quantity", vo.ToolParameterKindString, spotTradeQuantityNote, true),
		bodyParameter("fee", vo.ToolParameterKindString, spotTradeFeeNote, false),
	}
}

func spotTradeIdentifierParameter() vo.ToolParameterVo {
	return pathParameter("id", "現貨交易編號")
}

func spotTradeJournalApiTools(replayWaitLimit time.Duration) []domains.ApiToolDomain {
	return []domains.ApiToolDomain{
		domains.NewApiToolDomain(
			"trading_record_spot_trade",
			"記一筆使用者手動買進的現貨交易（台股或加密貨幣，不下單）；回覆帶編號與時間（台股一張換算時把股數說出來請使用者確認）。"+
				"**現貨只有先買後賣，沒有做空、沒有槓桿**（提到做空或槓桿請不要送出）；"+tradeJournalAmbiguousSymbolNote+
				"價格須為實際價（參考價不是成交價，沒說先問）；**同一標的已有持有中會被拒絕**（改用 trading_add_spot_trade_fill 加買）；多筆買進依序一筆筆送，中途被拒就停下。沒有欄位可以指定擁有者。",
			vo.RequestVerbSubmit, "/spot-trade-records",
			bodyParameter("symbol", vo.ToolParameterKindString, "現貨標的（如 2330 或 BTCUSDT）", true),
			bodyParameter("firstBuyFill", vo.ToolParameterKindObject,
				"首筆買進：{\"kind\":\"buy\",\"filledAt\":\"2026-09-27T10:15:00+08:00\",\"price\":\"1050\",\"quantity\":\"1000\",\"fee\":\"1496\"}。"+
					"price／quantity 必填（kind 省略即買進）；參考價不是成交價；台股以股計、必須是整數；filledAt 省略即交易服務以現在記下；fee 沒說即 0", true),
			bodyParameter("tradingStrategyId", vo.ToolParameterKindInteger,
				"關聯交易策略 ID（**只能是使用者自己的 K 線（現貨）交易策略**，合約交易策略會被拒絕；不給即自行判斷）", false),
			bodyParameter("setupTagIds", vo.ToolParameterKindArray, "型態標籤 ID 陣列（與合約共用，用 trading_list_trade_tags 查）", false),
			bodyParameter("plan", vo.ToolParameterKindObject,
				"進場計畫（皆選填）：{\"plannedStopLossPrice\":\"1000\",\"plannedTakeProfitPrice\":\"1150\",\"entryReason\":\"…\",\"confidence\":3}。"+spotTradePlanSideNote, false),
		),
		domains.NewApiToolDomain(
			"trading_add_spot_trade_fill",
			"對持有中的現貨交易加買進或賣出。**賣出超過目前持有會被拒絕**；全部賣出即已平倉，回覆淨損益與報酬率並提醒可以寫檢討；**已平倉的交易不能再加買賣**；多筆依序送，中途被拒就停下。",
			vo.RequestVerbSubmit, "/spot-trade-records/{id}/fills",
			append([]vo.ToolParameterVo{spotTradeIdentifierParameter()}, spotTradeFillParameters()...)...,
		),
		domains.NewApiToolDomain(
			"trading_update_spot_trade_fill",
			"修正一筆買賣（**整筆取代，沒給的項目不會保留**，先用 trading_get_spot_trade 讀出原樣帶回）。**只有持有中的交易可以修正**；平倉後已鎖定，改加附註或刪除整筆重記。",
			vo.RequestVerbReplace, "/spot-trade-records/{id}/fills/{fillId}",
			append([]vo.ToolParameterVo{
				spotTradeIdentifierParameter(),
				pathParameter("fillId", "買賣編號"),
			}, spotTradeFillParameters()...)...,
		),
		domains.NewApiToolDomain(
			"trading_remove_spot_trade_fill",
			"刪除一筆買賣（**持有中才可刪**，不能刪到沒有買進；整筆放棄用 trading_delete_spot_trade）。",
			vo.RequestVerbRemove, "/spot-trade-records/{id}/fills/{fillId}",
			spotTradeIdentifierParameter(),
			pathParameter("fillId", "買賣編號"),
		),
		domains.NewApiToolDomain(
			"trading_update_spot_trade_plan",
			"修改現貨交易計畫（**整份取代，沒給的項目會被清空**，先用 trading_get_spot_trade 讀出原樣帶回）。**平倉後計畫已鎖定**，改用 trading_add_spot_trade_note 加附註。",
			vo.RequestVerbReplace, "/spot-trade-records/{id}/plan",
			spotTradeIdentifierParameter(),
			bodyParameter("plannedStopLossPrice", vo.ToolParameterKindString, "計畫止損價（字串精確小數）。"+spotTradePlanSideNote, false),
			bodyParameter("plannedTakeProfitPrice", vo.ToolParameterKindString, "計畫止盈價（字串精確小數）", false),
			bodyParameter("entryReason", vo.ToolParameterKindString, "進場理由", false),
			bodyParameter("confidence", vo.ToolParameterKindInteger, "信心（1～5）", false),
		),
		domains.NewApiToolDomain(
			"trading_add_spot_trade_note",
			"在現貨交易上加附註（任何狀態都能加；**附註不會改動原本的計畫**）。",
			vo.RequestVerbSubmit, "/spot-trade-records/{id}/notes",
			spotTradeIdentifierParameter(),
			bodyParameter("content", vo.ToolParameterKindString, "附註內容", true),
		),
		domains.NewApiToolDomain(
			"trading_write_spot_trade_review",
			"寫或改現貨交易檢討（**只能在平倉後寫**，持有中會被拒絕，之後還能改；**整份取代，沒給的項目會被清空**；失誤標籤與合約日誌共用）。",
			vo.RequestVerbReplace, "/spot-trade-records/{id}/review",
			spotTradeIdentifierParameter(),
			bodyParameter("wentWell", vo.ToolParameterKindString, "哪裡做對", false),
			bodyParameter("wentWrong", vo.ToolParameterKindString, "哪裡做錯", false),
			bodyParameter("nextTime", vo.ToolParameterKindString, "下次怎麼做", false),
			bodyParameter("executionScore", vo.ToolParameterKindInteger, "執行評分（1～5）", true),
			bodyParameter("mistakeTagIds", vo.ToolParameterKindArray, "失誤標籤 ID 陣列（先用 trading_list_trade_tags 查）", false),
		),
		domains.NewApiToolDomain(
			"trading_set_spot_trade_setup_tags",
			"設定現貨交易型態標籤（**整組取代**；空陣列即全部拿掉）。",
			vo.RequestVerbReplace, "/spot-trade-records/{id}/setup-tags",
			spotTradeIdentifierParameter(),
			bodyParameter("setupTagIds", vo.ToolParameterKindArray, "型態標籤 ID 陣列", true),
		),
		domains.NewApiToolDomain(
			"trading_list_spot_trades",
			"列出現貨交易（由新到舊，**省略 limit 即最近 20 筆**；回覆時說出總數；待檢討為 status=closed、台股為 market=taiwanStock）。"+tradeJournalAmbiguousSymbolNote,
			vo.RequestVerbRead, "/spot-trade-records",
			queryParameter("status", vo.ToolParameterKindString, "open／closed／reviewed", false),
			queryParameter("symbol", vo.ToolParameterKindString, "篩選現貨標的", false),
			queryParameter("market", vo.ToolParameterKindString, "taiwanStock 或 crypto", false),
			queryParameter("period", vo.ToolParameterKindString, "7d／30d／90d／all（省略不限）", false),
			queryParameter("limit", vo.ToolParameterKindInteger, "最多幾筆（上限 200）", false),
		),
		domains.NewApiToolDomain(
			"trading_get_spot_trade",
			"查看單筆現貨交易（買賣、計畫、附註、檢討、淨損益、報酬率、R 倍數、最大不利／有利、估算浮動損益、滑點；**現貨沒有資金費用與強平價**）。無法計算項目**不要說成 0**；別人的回找不到。",
			vo.RequestVerbRead, "/spot-trade-records/{id}",
			spotTradeIdentifierParameter(),
		),
		domains.NewApiToolDomain(
			"trading_delete_spot_trade",
			"刪除一筆現貨交易（買賣、附註、檢討一併刪除）。**刪除前必須先向使用者確認是哪一筆**（說出標的、編號），多筆時先列出請他指定、不要猜。",
			vo.RequestVerbRemove, "/spot-trade-records/{id}",
			spotTradeIdentifierParameter(),
		),
		domains.NewApiToolDomain(
			"trading_get_spot_trade_statistics",
			"看現貨績效統計（只計期間內平倉；**台股與加密貨幣分成兩組**，**金額不跨幣別加總**；平均 R 說出以幾筆計；無已平倉勝率**不是 0%**）。",
			vo.RequestVerbRead, "/spot-trade-records/statistics",
			queryParameter("period", vo.ToolParameterKindString, "7d／30d／90d／all（**省略即最近 30 天**）", false),
		),
		domains.NewApiToolDomain(
			"trading_compare_spot_trades_with_backtest",
			"拿現貨交易策略的已平倉實單對照同期間現貨重演（**重演不計成本**，回覆時說出；**需要時間**；單列失敗實盤照常、策略已刪除時說無法重演；逾時**不要立刻重送**）。",
			vo.RequestVerbRead, "/trading-strategies/{id}/spot-trade-comparison",
			pathParameter("id", "K 線交易策略 ID"),
		).Waiting(replayWaitLimit),
	}
}
