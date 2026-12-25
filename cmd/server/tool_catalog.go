package main

import (
	"time"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/domains"
)

// pathParameter is a value that names *which* thing, written into the address itself.
// Naming a thing is never optional, so these are always required and always text.

func pathParameter(name string, description string) apitool.ToolParameterVo {
	return apitool.NewToolParameterVo(
		name, apitool.ToolParameterKindString, description, true, apitool.ToolParameterInPath)
}

// queryParameter is a value that narrows what comes back.
func queryParameter(
	name string,
	kind apitool.ToolParameterKind,
	description string,
	isRequired bool,
) apitool.ToolParameterVo {
	return apitool.NewToolParameterVo(name, kind, description, isRequired, apitool.ToolParameterInQuery)
}

// bodyParameter is a value that is part of what is being submitted.
func bodyParameter(
	name string,
	kind apitool.ToolParameterKind,
	description string,
	isRequired bool,
) apitool.ToolParameterVo {
	return apitool.NewToolParameterVo(name, kind, description, isRequired, apitool.ToolParameterInBody)
}

// kCandlePriceParameters are the price and volume figures of one K candle.
//
// They are shared by creating one and rewriting one, because they are the same eight
// figures and the trading service applies the same rules to both. Written twice, one
// copy would eventually be missing a figure that the other has.
func kCandlePriceParameters() []apitool.ToolParameterVo {
	return []apitool.ToolParameterVo{
		bodyParameter("open", apitool.ToolParameterKindString, "開盤價", true),
		bodyParameter("high", apitool.ToolParameterKindString, "最高價", true),
		bodyParameter("low", apitool.ToolParameterKindString, "最低價", true),
		bodyParameter("close", apitool.ToolParameterKindString, "收盤價", true),
		bodyParameter("volume", apitool.ToolParameterKindString, "成交量", true),
		bodyParameter("quoteVolume", apitool.ToolParameterKindString, "成交額（台股請省略）", false),
		bodyParameter("takerBuyBaseVolume", apitool.ToolParameterKindString, "主動買入量（台股請省略）", false),
		bodyParameter("takerBuyQuoteVolume", apitool.ToolParameterKindString, "主動買入額（台股請省略）", false),
	}
}

// condensedKCandleSeries is the one rule for a long series, of spot and contract candles alike.
func condensedKCandleSeries(content string) string {
	return domains.NewKCandleSeriesResponseDomain(content).ToCondensedContent()
}

func strategyScriptWriteParameters() []apitool.ToolParameterVo {
	return []apitool.ToolParameterVo{
		bodyParameter("name", apitool.ToolParameterKindString, "策略腳本名稱", true),
		bodyParameter("description", apitool.ToolParameterKindString, "市集讀者唯一看得到的說明", false),
		bodyParameter("script", apitool.ToolParameterKindString,
			"Go 純運算算式：package main／import \"indicator\"／func Calculate(data []indicator.KCandle) 回傳 resultType；吃合約行情的收 []indicator.ContractKCandle。可用 math／sort，禁 os／net／time／亂數", true),
		bodyParameter("resultType", apitool.ToolParameterKindString,
			"float（預設）／floatList／bool／boolList／signal（回測必用）", false),
		bodyParameter("marketDataKind", apitool.ToolParameterKindString,
			"行情種類，建立後不得更換", false),
		bodyParameter("parameters", apitool.ToolParameterKindArray,
			"算式宣告的旋鈕（見系統說明）", false),
	}
}

// strategyScriptUsageParameter is the one box naming a strategy script's usage, taken by creating a script and by
// switching one. Rewriting a script deliberately does not take it: the trading service refuses a rewrite carrying a
// usage, so the box stays off the list the two writes share.
func strategyScriptUsageParameter(whenLeftOut string, isRequired bool) apitool.ToolParameterVo {
	return bodyParameter("usage", apitool.ToolParameterKindString, "chart 或 calculation"+whenLeftOut, isRequired)
}

// backtestParameters are the account rules a replay trades by. Shared by replaying a
// strategy script and replaying a trading strategy, spot and contract alike.
//
// The test for belonging here is one question: **does that endpoint actually use it?**
// The two exit distances do — both replays read them, because a trading strategy has
// no opinion about what its owner can sit through — so they are here, and a box added
// once is a box both abilities get.
//
// **Which set of rules to trade by is not here, and neither is borrowing.** A spot
// replay has one set of rules and lends nothing, so there is nothing to ask. The
// contract replays extend this list with their own boxes (contractBacktestParameters),
// the way contract candles are their own line rather than a flag on spot ones — a box
// here would put a choice back on the two replays that cannot honour it. The spot ones
// extend it too (spotBacktestParameters): only they accumulate or replay a portfolio,
// which is also why the symbol and the starting capital are not here — a contract
// replay always needs both, and a spot one does not.
func backtestParameters() []apitool.ToolParameterVo {
	return []apitool.ToolParameterVo{
		bodyParameter("startTime", apitool.ToolParameterKindString, "起點", true),
		bodyParameter("endTime", apitool.ToolParameterKindString, "終點", true),
		bodyParameter("fillTiming", apitool.ToolParameterKindString,
			"close（預設，當根收盤價）或 nextOpen（下根開盤價，最後一根不成交）。研發短線策略請用 nextOpen", false),
		bodyParameter("validationStartTime", apitool.ToolParameterKindString,
			"切成調參段（inSample）與驗證段（validation）的時刻，兩段各自空手重演；不給則只有整段", false),
		bodyParameter("positionSizingMode", apitool.ToolParameterKindString,
			"allIn（預設）／percentage／fixedAmount", false),
		bodyParameter("positionSizingValue", apitool.ToolParameterKindString,
			"搭配 positionSizingMode 的數字", false),
		bodyParameter("stopLossPercentage", apitool.ToolParameterKindString,
			"止損距進場價。不給就是不模擬止損。與機器人 positionPlan 同名、不同事", false),
		bodyParameter("takeProfitPercentage", apitool.ToolParameterKindString,
			"止盈距進場價，可單獨給。同一根同時碰到止損與止盈算止損", false),
		bodyParameter("entryCostPercentage", apitool.ToolParameterKindString,
			"開倉手續費，佔押下去的金額（合約為名目）。不給就是不計，成績偏樂觀；比較不同交易頻率時務必填", false),
		bodyParameter("exitCostPercentage", apitool.ToolParameterKindString,
			"平倉手續費與稅。不給時沿用 entryCostPercentage。參考（先向使用者確認）：台股買 0.0855、賣 0.3855；幣安吃單各 0.1", false),
		bodyParameter("slippagePercentage", apitool.ToolParameterKindString,
			"每次成交的不利滑點（強平不算）。不給就是不計，成績偏樂觀", false),
		bodyParameter("parameterSweep", apitool.ToolParameterKindObject, "參數掃描，寫法見 trading_get_backtest_run", false),
		bodyParameter("walkForwardValidation", apitool.ToolParameterKindObject, "滾動驗證，寫法見 trading_get_backtest_run", false),
	}
}

// apiToolCatalog is everything this connector can do.
//
// **One thing the trading service offers is deliberately not here: its own chat
// assistant.** Relaying it would let one AI spend another AI's budget — an assistant
// calling an assistant, with a token bill attached and nobody between them deciding
// it was worth it. The person can still use that assistant directly; what is removed
// is a model's ability to reach for it unprompted.
//
// **This list is the feature.** Every ability shares one path through the connector,
// so what makes fifty of them fifty different things is only what is written here.
// Adding the fifty-first is adding an entry — no handler, no branch, nothing in any
// other file.
//
// Two rules hold for every entry. First, the description is written for the assistant
// and paid for in every conversation, so it says only what neither a refusal nor the
// answer will say; how to read an answer travels with it as a readingHint. Where each
// kind of explanation goes is in the README. Second, nothing here repeats a rule the
// trading service enforces — the descriptions explain, they do not validate.
//
// Three wait tiers exist beyond the usual one: the live peek, the long synchronous
// abilities (indicator calculation, run-a-bot-now, watchlist adds, manual backfills)
// and replays. The longer two are deliberately longer than the trading service's own
// limits, so the trading service answers or refuses first rather than this connector
// cutting the ask off and having it read as a retryable outage.
func apiToolCatalog(
	liveUpdateWaitLimit time.Duration,
	longRequestWaitLimit time.Duration,
	replayWaitLimit time.Duration,
) []apitool.ApiToolDomain {
	catalog := []apitool.ApiToolDomain{}
	catalog = append(catalog, systemApiTools()...)
	catalog = append(catalog, accountApiTools()...)
	catalog = append(catalog, kCandleApiTools(liveUpdateWaitLimit, longRequestWaitLimit)...)
	catalog = append(catalog, tradingSymbolApiTools(longRequestWaitLimit)...)
	catalog = append(catalog, contractApiTools(liveUpdateWaitLimit, longRequestWaitLimit)...)
	catalog = append(catalog, indicatorApiTools(longRequestWaitLimit)...)
	catalog = append(catalog, strategyScriptApiTools()...)
	catalog = append(catalog, tradingStrategyApiTools()...)
	catalog = append(catalog, backtestApiTools()...)
	catalog = append(catalog, contractBacktestApiTools()...)
	catalog = append(catalog, backtestRunApiTools(replayWaitLimit)...)
	catalog = append(catalog, strategyBotApiTools(longRequestWaitLimit)...)
	catalog = append(catalog, telegramDeliveryApiTools()...)
	catalog = append(catalog, binanceTradingKeyApiTools()...)
	catalog = append(catalog, tradeJournalApiTools(replayWaitLimit)...)
	catalog = append(catalog, spotTradeJournalApiTools(replayWaitLimit)...)
	catalog = append(catalog, symbolScreeningApiTools(replayWaitLimit)...)
	catalog = append(catalog, chartDrawingApiTools()...)

	return catalog
}

func systemApiTools() []apitool.ApiToolDomain {
	return []apitool.ApiToolDomain{
		apitool.NewApiToolDomain(
			"trading_health",
			"確認交易服務活著。它只檢查行程還在，不檢查任何業務功能。",
			apitool.RequestVerbRead, "/health",
		),
	}
}

func accountApiTools() []apitool.ApiToolDomain {
	return []apitool.ApiToolDomain{
		apitool.NewApiToolDomain(
			"trading_get_current_user",
			"查目前帳號的識別碼、電子郵件與是否為管理員（isAdmin）。",
			apitool.RequestVerbRead, "/users/me",
		),
		apitool.NewApiToolDomain(
			"trading_change_password",
			"更換密碼。**改完會收回全部登入，包含這個外掛的授權**，需到 /mcp 選單重新連線；改前先告知使用者。",
			apitool.RequestVerbSubmit, "/users/me/password",
			bodyParameter("currentPassword", apitool.ToolParameterKindString, "目前密碼", true),
			bodyParameter("newPassword", apitool.ToolParameterKindString, "新密碼", true),
		),
	}
}
