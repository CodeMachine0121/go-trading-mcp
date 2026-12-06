package main

import (
	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/domains"
	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/vo"
)

const chartDrawingAssistantOnlyNote = "\n\n**只能動助手畫的**（source 為 assistant）：使用者手畫的（source 是 manual）動不了，也沒有任何能力可以移動、改色、鎖定；請他在網頁的看盤工作區上動、**不要改用別的辦法去刪**（見系統說明）。"

const chartDrawingBrushNote = "\n\n**奇異筆（kind 是 brush）**：手畫自由曲線，anchors 是一連串點（2～200 個），**openTime 不一定是 K 線的起始時間**，勿拿去畫線；超過 20 點時外掛會等距取樣至 20 點（頭尾必留）並在該筆補上 anchorTotalCount。"

const chartDrawingSeeItOnTheWebNote = "\n\n畫完請使用者**回到網頁的看盤工作區（或重新聚焦那一頁）**才看得到。"

func chartDrawingBoardParameters() []vo.ToolParameterVo {
	return []vo.ToolParameterVo{
		pathParameter("market", "spot（現貨）或 contract（永續合約）"),
		pathParameter("symbol", "交易標的（如 BTCUSDT，不分大小寫）"),
	}
}

func chartDrawingApiTools() []domains.ApiToolDomain {
	return []domains.ApiToolDomain{
		domains.NewApiToolDomain(
			"trading_get_chart_drawings",
			"看繪圖板（market、symbol、revision、drawings，含 id、kind、anchors——奇異筆例外——樣式與 source：manual／assistant；空板回 revision 0）。**畫線之前先讀一次**，移除前也先找 source 是 assistant 的編號。"+
				chartDrawingBrushNote+
				chartDrawingAssistantOnlyNote,
			vo.RequestVerbRead, "/users/me/chart-drawings/{market}/{symbol}",
			chartDrawingBoardParameters()...,
		).CondensingChartDrawingBoard(),
		domains.NewApiToolDomain(
			"trading_add_chart_drawings",
			"新增一批助手繪圖（1～20 個，整批檢查生效，**不必先問使用者確認**；上限：板最多 200 個、一次最多 20 個，拒絕會說還剩幾個空位）。"+
				"先讀行情再畫（現貨用 trading_get_k_candle_series、合約用 trading_get_contract_k_candle_series，**interval 給與這次相同的刻度**、不要用 displayableCandleCount），每錨點 openTime 須**正好是那個刻度上一根已經存在的 K 線的起始時間**；"+
				"**價格優先用吸附**（snapTo：open／high／low／close，與 price 二選一、不能兩個都給）。"+
				"**奇異筆（brush）不能畫**：只能由使用者手畫，助手不能新增，送了交易服務會整批拒絕（改用可畫種類或請他自己在網頁上畫）。"+
				"被拒請**照它說的改一改再送，不要原樣重送**。"+
				chartDrawingAssistantOnlyNote+
				chartDrawingSeeItOnTheWebNote,
			vo.RequestVerbSubmit, "/users/me/chart-drawings/{market}/{symbol}/assistant-drawings",
			append(chartDrawingBoardParameters(),
				bodyParameter("interval", vo.ToolParameterKindString, "K 線刻度：1m、5m、15m、1h、4h、1d", true),
				bodyParameter("drawings", vo.ToolParameterKindArray,
					"繪圖陣列（1 到 20 個），如 {\"kind\":\"horizontalLine\",\"anchors\":[{\"openTime\":\"2026-10-19T08:00:00Z\",\"snapTo\":\"low\"}],\"color\":\"red\",\"lineWidth\":2,\"lineStyle\":\"dashed\"}。"+
						"錨點數：trendLine／ray／fibonacciRetracement／rectangle／dateAndPriceRange 各 **2 個**；horizontalLine／horizontalRay／verticalLine 各 **1 個**；brush（奇異筆）只能由使用者手畫，不能新增。"+
						"錨點：openTime + snapTo（open／high／low／close）或 price。"+
						"樣式省略即照那一種繪圖的預設樣式：color（red／orange／yellow／green／teal／cyan／blue／indigo／purple／pink／gray／silver）、lineWidth（1 到 4）、lineStyle（solid／dashed／dotted）", true),
			)...,
		),
		domains.NewApiToolDomain(
			"trading_remove_chart_drawings",
			"移除繪圖板上助手畫的繪圖：給 ids 移除指名，**不給 ids 即移除這份繪圖板上助手畫的全部**（無助手繪圖回移除了 0 個）。"+
				"指名含手畫或這份繪圖板上沒有的編號也整次拒絕、一個都不刪。"+
				chartDrawingAssistantOnlyNote,
			vo.RequestVerbRemove, "/users/me/chart-drawings/{market}/{symbol}/assistant-drawings",
			append(chartDrawingBoardParameters(),
				queryParameter("ids", vo.ToolParameterKindString, "逗號分隔的助手繪圖編號（如 \"12,15\"）；不給即移除全部", false),
			)...,
		),
	}
}
