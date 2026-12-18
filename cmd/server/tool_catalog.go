package main

import (
	"time"

	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/domains"
	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/vo"
)

// pathParameter is a value that names *which* thing, written into the address itself.
// Naming a thing is never optional, so these are always required and always text.

// tradeJournalRecordedAtNote is shared by both journals because the trading service defaults the time the same way for each.
const tradeJournalRecordedAtNote = "時間（RFC3339 帶時區）。**省略即交易服務以現在記下**，回覆後用台北時間（或使用者時區）說出來請他確認"

const tradeJournalAmbiguousSymbolNote = "**同代號可能同時有現貨與合約**（如 BTCUSDT）：沒說是哪一本時**先問現貨還是合約**，得到回答前不要送出。"

func pathParameter(name string, description string) vo.ToolParameterVo {
	return vo.NewToolParameterVo(
		name, vo.ToolParameterKindString, description, true, vo.ToolParameterInPath)
}

// queryParameter is a value that narrows what comes back.
func queryParameter(
	name string,
	kind vo.ToolParameterKind,
	description string,
	isRequired bool,
) vo.ToolParameterVo {
	return vo.NewToolParameterVo(name, kind, description, isRequired, vo.ToolParameterInQuery)
}

// bodyParameter is a value that is part of what is being submitted.
func bodyParameter(
	name string,
	kind vo.ToolParameterKind,
	description string,
	isRequired bool,
) vo.ToolParameterVo {
	return vo.NewToolParameterVo(name, kind, description, isRequired, vo.ToolParameterInBody)
}

// kCandlePriceParameters are the price and volume figures of one K candle.
//
// They are shared by creating one and rewriting one, because they are the same eight
// figures and the trading service applies the same rules to both. Written twice, one
// copy would eventually be missing a figure that the other has.
func kCandlePriceParameters() []vo.ToolParameterVo {
	return []vo.ToolParameterVo{
		bodyParameter("open", vo.ToolParameterKindString, "開盤價（字串精確小數）", true),
		bodyParameter("high", vo.ToolParameterKindString, "最高價（≥low）", true),
		bodyParameter("low", vo.ToolParameterKindString, "最低價", true),
		bodyParameter("close", vo.ToolParameterKindString, "收盤價", true),
		bodyParameter("volume", vo.ToolParameterKindString, "成交量", true),
		bodyParameter("quoteVolume", vo.ToolParameterKindString, "成交額（台股請省略）", false),
		bodyParameter("takerBuyBaseVolume", vo.ToolParameterKindString, "主動買入量（台股請省略）", false),
		bodyParameter("takerBuyQuoteVolume", vo.ToolParameterKindString, "主動買入額（台股請省略）", false),
	}
}

func strategyScriptWriteParameters() []vo.ToolParameterVo {
	return []vo.ToolParameterVo{
		bodyParameter("name", vo.ToolParameterKindString, "策略腳本名稱", true),
		bodyParameter("description", vo.ToolParameterKindString, "說明（市集讀者唯一看得到的內容）", false),
		bodyParameter("script", vo.ToolParameterKindString,
			"Go 純運算算式：package main / import \"indicator\" / func Calculate(data <依 marketDataKind>) <依 resultType>（吃 K 線的收 []indicator.KCandle，吃合約行情的收 []indicator.ContractKCandle）；可用 math／sort，禁 os／net/http／time／亂數", true),
		bodyParameter("resultType", vo.ToolParameterKindString,
			"float（預設）／floatList／bool／boolList／signal（indicator.Signal，回測必用）", false),
		bodyParameter("marketDataKind", vo.ToolParameterKindString,
			"二選一：kCandle（現貨 K 線）或 contractKCandle（永續合約）。建立時不給就是 kCandle；修改時不給就是保留原本的；建立後不得更換", false),
		bodyParameter("parameters", vo.ToolParameterKindArray,
			"算式旋鈕。"+parameterKindsNote, false),
	}
}

// strategyScriptUsageParameter is the one box naming a strategy script's usage, taken by creating a script and by
// switching one; it alone spells the usages, so a new one is added here once. Each caller says only what leaving
// it out means there — or that it cannot be left out. Rewriting a script deliberately does not take it: the trading
// service refuses a rewrite carrying a usage, so the box stays off the list the two writes share.
func strategyScriptUsageParameter(whenLeftOut string, isRequired bool) vo.ToolParameterVo {
	return bodyParameter("usage", vo.ToolParameterKindString,
		"二選一：chart（圖表用）或 calculation（計算用）。"+whenLeftOut+"其他值會被拒絕", isRequired)
}

// backtestParameters are the account rules a replay trades by. Shared by replaying a
// strategy script and replaying a trading strategy.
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
// here would put a choice back on the two replays that cannot honour it.
func backtestParameters() []vo.ToolParameterVo {
	return []vo.ToolParameterVo{
		bodyParameter("symbol", vo.ToolParameterKindString, "要在哪一個交易標的上重演", true),
		bodyParameter("startTime", vo.ToolParameterKindString, "重演的起點（RFC3339 世界標準時間）", true),
		bodyParameter("endTime", vo.ToolParameterKindString, "重演的終點（RFC3339 世界標準時間）", true),
		bodyParameter("fillTiming", vo.ToolParameterKindString,
			"信號成交時點：close（預設，當根收盤價）或 nextOpen（下根開盤價；最後一根不成交；進場當根起判止損止盈）。**研發短線策略請用 nextOpen**。其他值拒絕", false),
		bodyParameter("validationStartTime", vo.ToolParameterKindString,
			"驗證起點（RFC3339 UTC）：切分為調參段（inSample）與驗證段（validation），各自空手重演。**只拿調參段調參數，只拿驗證段判斷好壞**。須落於期間內且兩段各至少一格；不給則只有整段", false),
		bodyParameter("initialCapital", vo.ToolParameterKindString, "起始資金（字串精確小數）", true),
		bodyParameter("positionSizingMode", vo.ToolParameterKindString,
			"每次進場押多少的方式；押全部時不必給 positionSizingValue", false),
		bodyParameter("positionSizingValue", vo.ToolParameterKindString,
			"搭配 positionSizingMode 的數字（字串精確小數）", false),
		bodyParameter("stopLossPercentage", vo.ToolParameterKindString,
			"止損距**進場價**百分點（字串精確小數，3 即 3%）。**不給就是完全不模擬止損**（非套預設）；負值或 >100 拒絕（正好 100 可以）。"+
				"**與機器人 positionPlan 同名、不同事**（後者從最新價量起）", false),
		bodyParameter("takeProfitPercentage", vo.ToolParameterKindString,
			"止盈距進場價百分點（規則同 stopLossPercentage，方向相反，可單獨給）。**同一根 K 線同時碰到止損與止盈時一律算止損**（保守規則）", false),
		bodyParameter("entryCostPercentage", vo.ToolParameterKindString,
			"開倉手續費，佔**押下去的金額**的百分之幾（字串精確小數，0.1 即 0.1%）。**不給就是完全不計手續費**，成績必然偏樂觀且偏差**與交易次數成正比**——"+
				"**比較不同交易頻率策略時，不填費率等於沒有在比較**。負值或 >100 拒絕（正好 100 可以）", false),
		bodyParameter("exitCostPercentage", vo.ToolParameterKindString,
			"平倉手續費與稅，佔成交金額的百分之幾（規則同 entryCostPercentage）。**不給時沿用 entryCostPercentage**（與止損止盈留白即不模擬**不一樣**）。"+
				"常見參考（須向使用者確認）：台股買 **0.0855**、賣 **0.3855**（含 0.3% 證交稅）；幣安吃單各 **0.1**", false),
		bodyParameter("slippagePercentage", vo.ToolParameterKindString,
			"每次成交不利滑點百分點（0.05 即 0.05%，買貴賣便宜；信號／止損／止盈皆算、合約的強平不算）。"+
				"**不給就是完全不計**，成績偏樂觀且偏差與交易次數成正比；負值或 >100 拒絕（正好 100 可以）", false),
		bodyParameter("parameterSweep", vo.ToolParameterKindObject, parameterSweepNote, false),
		bodyParameter("walkForwardValidation", vo.ToolParameterKindObject, walkForwardValidationNote, false),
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
// and not for a person browsing docs: it says what the ability does *and what will get
// it refused*, because an assistant that cannot see the second one discovers it by
// being refused. Second, nothing here repeats a rule the trading service enforces —
// the descriptions explain, they do not validate.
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
) []domains.ApiToolDomain {
	catalog := []domains.ApiToolDomain{}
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

func systemApiTools() []domains.ApiToolDomain {
	return []domains.ApiToolDomain{
		domains.NewApiToolDomain(
			"trading_health",
			"確認交易服務活著。它只檢查行程還在，不檢查任何業務功能——資料庫壞掉時它照樣回答活著。",
			vo.RequestVerbRead, "/health",
		),
	}
}

func accountApiTools() []domains.ApiToolDomain {
	return []domains.ApiToolDomain{
		domains.NewApiToolDomain(
			"trading_get_current_user",
			"查目前授權帳號的使用者識別碼、電子郵件與是否為管理員（isAdmin；僅管理員可用標的篩選）。",
			vo.RequestVerbRead, "/users/me",
		),
		domains.NewApiToolDomain(
			"trading_change_password",
			"更換密碼（新密碼上限 72 位元組）。**改完後交易服務會收回全部登入，包含這個外掛的授權**（最多撐 15 分鐘），屆時需到 Claude Code 的 /mcp 選單重新連線——改前先告知使用者。",
			vo.RequestVerbSubmit, "/users/me/password",
			bodyParameter("currentPassword", vo.ToolParameterKindString, "目前密碼", true),
			bodyParameter("newPassword", vo.ToolParameterKindString, "新密碼", true),
		),
	}
}

// parameterKindsNote is the one concise reminder of the four parameter kinds; full access rules live in ServerOptions.Instructions.
const parameterKindsNote = "每個為 {\"name\":…, \"kind\":…, \"defaultValue\":…}。" +
	"kind 四選一：lookbackCount（大於零整數，回看根數）、number、boolean（0 否非零是）、" +
	"orderFlowPriceStep（訂單流價位寬度，>0 最細 0.00000001，**只限 contractKCandle 至多一個**）；" +
	"取用方式（indicator.*／Footprint.PriceStep）詳見系統說明"

// parameterValuesCheckedNote is for the boxes of a run, which take this time's values too.
const parameterValuesCheckedNote = "。本次 parameterValues 同照上述規則檢查（如 orderFlowPriceStep 調成 0 整次拒絕）"
