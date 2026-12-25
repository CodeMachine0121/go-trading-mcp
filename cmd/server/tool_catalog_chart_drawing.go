package main

import (
	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/domains"
)

func chartDrawingBoardParameters() []apitool.ToolParameterVo {
	return []apitool.ToolParameterVo{
		pathParameter("market", "spot 或 contract"),
		pathParameter("symbol", "交易標的"),
	}
}

func chartDrawingApiTools() []apitool.ApiToolDomain {
	return []apitool.ApiToolDomain{
		apitool.NewApiToolDomain(
			"trading_get_chart_drawings",
			"看一份繪圖板，**畫線或移除前先讀一次**。source 為 assistant 的是助手畫的，manual 的是使用者手畫的。brush（奇異筆）是手畫曲線，錨點時間不一定對得上 K 線，過密時只回取樣的 20 點。",
			apitool.RequestVerbRead, "/users/me/chart-drawings/{market}/{symbol}",
			chartDrawingBoardParameters()...,
		).CondensedBy(func(content string) string {
			return domains.NewChartDrawingBoardResponseDomain(content).ToCondensedContent()
		}),
		apitool.NewApiToolDomain(
			"trading_add_chart_drawings",
			"在繪圖板上新增一批助手繪圖，不必先問使用者。整批檢查，一個不合就整批拒絕；每板最多 200 個。\n\n"+
				"先用 trading_get_k_candle_series 或 trading_get_contract_k_candle_series 以相同 interval 讀行情：每個 openTime 須正好是已存在那根 K 線的起始時間，**價格優先用 snapTo**。奇異筆（brush）只能由使用者手畫。畫完請使用者回到網頁的看盤工作區才看得到。",
			apitool.RequestVerbSubmit, "/users/me/chart-drawings/{market}/{symbol}/assistant-drawings",
			append(chartDrawingBoardParameters(),
				bodyParameter("interval", apitool.ToolParameterKindString, "K 線刻度：1m、5m、15m、1h、4h、1d", true),
				bodyParameter("drawings", apitool.ToolParameterKindArray,
					"1 到 20 個，如 {\"kind\":\"horizontalLine\",\"anchors\":[{\"openTime\":\"2026-10-19T08:00:00Z\",\"snapTo\":\"low\"}],\"color\":\"red\",\"lineWidth\":2,\"lineStyle\":\"dashed\"}。各 2 個錨點：trendLine／ray／fibonacciRetracement／rectangle／dateAndPriceRange；各 1 個：horizontalLine／horizontalRay／verticalLine。錨點為 openTime 加 snapTo（open／high／low／close）或 price 二選一。樣式可省略：color（red／orange／yellow／green／teal／cyan／blue／indigo／purple／pink／gray／silver）、lineWidth（1 到 4）、lineStyle（solid／dashed／dotted）", true),
			)...,
		),
		apitool.NewApiToolDomain(
			"trading_remove_chart_drawings",
			"移除助手畫的繪圖：給 ids 移除指名的，不給就移除這份繪圖板上助手畫的全部。指名到使用者手畫的或不存在的會整次拒絕；手畫的請使用者自己在網頁上刪。",
			apitool.RequestVerbRemove, "/users/me/chart-drawings/{market}/{symbol}/assistant-drawings",
			append(chartDrawingBoardParameters(),
				queryParameter("ids", apitool.ToolParameterKindString, "逗號分隔的助手繪圖編號；不給即移除全部", false),
			)...,
		),
	}
}
