package main

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// waitLimits is how long one tool waits: for an answer, or for the first live update. Zero is the usual wait.
type waitLimits struct {
	response   time.Duration
	liveUpdate time.Duration
}

// waitLimitsOfTheSlowTools names every tool that waits longer than usual, and why it has to. All others wait as usual.
var waitLimitsOfTheSlowTools = map[string]waitLimits{
	// The trading service fetches from the exchange or computes while the caller waits.
	"trading_add_to_watchlist":             {response: 210 * time.Second},
	"trading_add_to_contract_watchlist":    {response: 210 * time.Second},
	"trading_backfill_k_candles":           {response: 210 * time.Second},
	"trading_backfill_contract_k_candles":  {response: 210 * time.Second},
	"trading_calculate_indicator":          {response: 210 * time.Second},
	"trading_calculate_contract_indicator": {response: 210 * time.Second},
	"trading_run_strategy_bot_now":         {response: 210 * time.Second},
	// It trades through a stretch of history first.
	"trading_get_backtest_run":                      {response: 300 * time.Second},
	"trading_get_symbol_screening_run":              {response: 300 * time.Second},
	"trading_compare_contract_trades_with_backtest": {response: 300 * time.Second},
	"trading_compare_spot_trades_with_backtest":     {response: 300 * time.Second},
	// They stay on the line until something happens.
	"trading_peek_live_k_candle":          {liveUpdate: 10 * time.Second},
	"trading_peek_live_contract_k_candle": {liveUpdate: 10 * time.Second},
}

// No golden file shows how long a tool waits, so every one of them is compared here. The required parameters are filled
// in from the declaration: a tool that could not be asked would otherwise be skipped without a word.
func TestToolCatalog_EveryToolWaitsAsLongAsWrittenHere(t *testing.T) {
	expected := map[string]waitLimits{}
	for toolName := range everyToolTheTradingServiceOffers {
		expected[toolName] = waitLimitsOfTheSlowTools[toolName]
	}
	require.Len(t, expected, 114)
	for toolName := range waitLimitsOfTheSlowTools {
		require.Contains(t, expected, toolName, "a wait is written here for a tool that does not exist")
	}

	actual := map[string]waitLimits{}
	for _, tool := range newAssistant(t).Tools() {
		request, err := tool.RequestFrom(t, tool.RequiredArguments())
		require.NoError(t, err, tool.Name)
		actual[tool.Name] = waitLimits{response: request.ResponseWaitLimit, liveUpdate: request.LiveUpdateWaitLimit}
	}

	assert.Equal(t, expected, actual)
}
