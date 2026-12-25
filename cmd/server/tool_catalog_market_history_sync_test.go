package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// A history sync that finished with little stored must not read as broken, and the
// closed days it skipped must not be mistaken for skipped candles.
func TestToolCatalog_TheSpotHistorySyncToolsSayWhatAPresumedClosedDayIs(t *testing.T) {
	assistant := newAssistant(t)
	testCases := []struct {
		toolName   string
		mustSay    []string
		mustNotSay []string
	}{
		{toolName: "trading_sync_k_candle_history",
			mustSay: []string{"用 trading_get_k_candle_history_sync 看進度"}},
		{toolName: "trading_get_k_candle_history_sync",
			mustSay: []string{
				"presumedClosedDayCount 是當成休市跳過的天數",
				"skippedCount 是不合格的根數",
				"連續 15 個交易日沒資料多半是代號不對",
			}},
		// Contracts trade round the clock, so they have no closed day to skip.
		{toolName: "trading_sync_contract_k_candle_history",
			mustNotSay: []string{"presumedClosedDayCount"}},
		{toolName: "trading_get_contract_k_candle_history_sync",
			mustNotSay: []string{"presumedClosedDayCount"}},
	}

	for _, testCase := range testCases {
		t.Run(testCase.toolName, func(t *testing.T) {
			tool := assistant.Tool(t, testCase.toolName)
			described := tool.Description
			for _, parameter := range tool.Parameters {
				described += parameter.Description
			}

			for _, phrase := range testCase.mustSay {
				assert.Contains(t, described, phrase)
			}
			for _, phrase := range testCase.mustNotSay {
				assert.NotContains(t, described, phrase)
			}
		})
	}
}
