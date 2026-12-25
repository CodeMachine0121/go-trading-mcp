package main

import (
	"encoding/json"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

const (
	aStrategyBotReply       = `{"id":7,"watchedSymbols":[{"symbol":"BTCUSDT","allocationPercentage":"100","conflicting":false,"haltReason":"scriptFailed"}],"runState":"running","autoOrderEnabled":true}`
	aSpotReportReply        = `{"id":40,"status":"succeeded","result":{"summary":{"totalReturnRate":0.1}}}`
	aContractReportReply    = `{"id":41,"status":"succeeded","result":{"summary":{"totalReturnRate":0.1,"liquidationExitCount":0}}}`
	aFinishedScreeningReply = `{"id":9,"status":"succeeded","candidates":[{"symbol":"BTCUSDT","status":"passed"}]}`
)

func TestEveryExplainedAnswerKeepsItsFiguresAndGainsAShortGuide(t *testing.T) {
	assistant := newAssistant(t)
	testCases := []struct {
		abilityName string
		reply       string
		isInResult  bool
	}{
		{abilityName: "trading_create_strategy_bot", reply: aStrategyBotReply},
		{abilityName: "trading_get_strategy_bot", reply: aStrategyBotReply},
		{abilityName: "trading_update_strategy_bot", reply: aStrategyBotReply},
		{abilityName: "trading_run_strategy_bot_now", reply: aStrategyBotReply},
		{abilityName: "trading_get_symbol_screening_run", reply: aFinishedScreeningReply},
		{abilityName: "trading_get_backtest_run", reply: aSpotReportReply, isInResult: true},
		{abilityName: "trading_get_backtest_run", reply: aContractReportReply, isInResult: true},
	}

	for _, testCase := range testCases {
		t.Run(testCase.abilityName, func(t *testing.T) {
			explained := map[string]json.RawMessage{}
			require.NoError(t, json.Unmarshal([]byte(
				assistant.ReplyOf(t, testCase.abilityName,
					apitool.TradingServiceResponseVo{Outcome: apitool.TradingServiceSucceeded, Content: testCase.reply}).Content), &explained))
			if testCase.isInResult {
				result := map[string]json.RawMessage{}
				require.NoError(t, json.Unmarshal(explained["result"], &result))
				delete(result, "readingHint")
				unexplainedResult, err := json.Marshal(result)
				require.NoError(t, err)
				explained["result"] = unexplainedResult
			}
			delete(explained, "readingHint")
			unexplained, err := json.Marshal(explained)
			require.NoError(t, err)

			assert.JSONEq(t, testCase.reply, string(unexplained))
			assert.LessOrEqual(t, utf8.RuneCountInString(assistant.ReadingHintOf(t, testCase.abilityName, testCase.reply)), maximumReadingHintCharacters)
		})
	}
}

func TestAnswersWithNothingToExplainAreHandedOnUntouched(t *testing.T) {
	assistant := newAssistant(t)
	testCases := []struct {
		name        string
		abilityName string
		outcome     apitool.TradingServiceOutcome
		reply       string
	}{
		{"a refused bot", "trading_get_strategy_bot", apitool.TradingServiceRefused, aStrategyBotReply},
		{"a refused screening", "trading_get_symbol_screening_run", apitool.TradingServiceRefused, `{"message":"這是管理員功能"}`},
		{"a refused run", "trading_get_backtest_run", apitool.TradingServiceRefused, aSpotReportReply},
		{"a list of bots", "trading_list_strategy_bots", apitool.TradingServiceSucceeded, `[` + aStrategyBotReply + `]`},
		{"starting a bot", "trading_start_strategy_bot", apitool.TradingServiceSucceeded, aStrategyBotReply},
		{"stopping a bot", "trading_stop_strategy_bot", apitool.TradingServiceSucceeded, aStrategyBotReply},
		{"a running screening", "trading_get_symbol_screening_run", apitool.TradingServiceSucceeded, `{"id":9,"status":"running","candidates":[{"status":"waiting"}]}`},
		{"a queued screening", "trading_get_symbol_screening_run", apitool.TradingServiceSucceeded, `{"id":9,"status":"queued","candidates":[]}`},
		{"a running run", "trading_get_backtest_run", apitool.TradingServiceSucceeded, `{"id":40,"status":"running","result":null}`},
		{"a bot in an unknown shape", "trading_get_strategy_bot", apitool.TradingServiceSucceeded, `{"id":7}`},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			assert.Equal(t, testCase.reply, assistant.ReplyOf(t, testCase.abilityName,
				apitool.TradingServiceResponseVo{Outcome: testCase.outcome, Content: testCase.reply}).Content)
		})
	}
}
