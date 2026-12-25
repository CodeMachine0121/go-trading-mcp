package main

import (
	"slices"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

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
// Three wait tiers exist beyond the usual one: WaitTierLiveUpdate for the live peek, WaitTierLong
// for the long synchronous abilities (indicator calculation, run-a-bot-now, watchlist adds, manual
// backfills) and WaitTierBacktest for replays. The longer two are deliberately longer than the
// trading service's own limits, so the trading service answers or refuses first rather than this
// connector cutting the ask off and having it read as a retryable outage.
func apiToolCatalog() []apitool.ApiToolVo {
	return slices.Concat(
		strategyBotApiTools,
		telegramDeliveryApiTools,
		binanceTradingKeyApiTools,
		tradeJournalApiTools,
		spotTradeJournalApiTools,
		symbolScreeningApiTools,
	)
}
