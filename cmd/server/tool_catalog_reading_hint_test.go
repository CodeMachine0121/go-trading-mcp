package main

import (
	"encoding/json"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/dto"
	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/vo"
)

const (
	aStrategyBotReply       = `{"id":7,"watchedSymbols":[{"symbol":"BTCUSDT","allocationPercentage":"100","conflicting":false,"haltReason":"scriptFailed"}],"runState":"running","autoOrderEnabled":true}`
	aSpotReportReply        = `{"id":40,"status":"succeeded","result":{"summary":{"totalReturnRate":0.1}}}`
	aContractReportReply    = `{"id":41,"status":"succeeded","result":{"summary":{"totalReturnRate":0.1,"liquidationExitCount":0}}}`
	aFinishedSweepReply     = `{"id":42,"status":"succeeded","result":{"axes":[{"label":"槓桿","values":["2"]}],"cells":[{"values":["2"],"summary":{"winRate":0.5}}]}}`
	aWalkForwardReply       = `{"id":43,"status":"succeeded","result":{"axes":[{"label":"槓桿"}],"windows":[]}}`
	aFinishedScreeningReply = `{"id":9,"status":"succeeded","candidates":[{"symbol":"BTCUSDT","status":"passed"}]}`
)

// everyAbilityThatExplainsAStrategyBot answers with one bot and says how to read it.
var everyAbilityThatExplainsAStrategyBot = []string{
	"trading_create_strategy_bot",
	"trading_get_strategy_bot",
	"trading_update_strategy_bot",
	"trading_run_strategy_bot_now",
}

// assertRefusalReaches says this ability hands the trading service's own refusal on word
// for word, which is why its description does not have to repeat the rule.
func assertRefusalReaches(t *testing.T, abilityName string, refusal string) {
	t.Helper()

	reply := `{"message":"` + refusal + `"}`
	assert.Equal(t, reply, relayedBy(t, abilityName, vo.TradingServiceRefused, reply), abilityName)
}

// everyDefinition is the whole catalogue as the assistant is told about it.
func everyDefinition() []dto.ToolDefinitionDto {
	definitions := []dto.ToolDefinitionDto{}
	for _, apiTool := range apiToolCatalog(10*time.Second, 210*time.Second, 300*time.Second) {
		definitions = append(definitions, apiTool.ToDefinitionDto())
	}

	return definitions
}

func relayedBy(t *testing.T, abilityName string, outcome vo.TradingServiceOutcome, reply string) string {
	t.Helper()

	return apiToolNamed(t, abilityName).Relayed(vo.TradingServiceResponseVo{Outcome: outcome, Content: reply}).Content
}

// readingHintOf is the guide that arrives with this ability's answer, wherever it is put.
func readingHintOf(t *testing.T, abilityName string, reply string) string {
	t.Helper()

	explained := struct {
		ReadingHint string `json:"readingHint"`
		Result      struct {
			ReadingHint string `json:"readingHint"`
		} `json:"result"`
	}{}
	require.NoError(t, json.Unmarshal(
		[]byte(relayedBy(t, abilityName, vo.TradingServiceSucceeded, reply)), &explained))
	hint := explained.ReadingHint + explained.Result.ReadingHint
	require.NotEmpty(t, hint, abilityName)

	return hint
}

func TestEveryExplainedAnswerKeepsItsFiguresAndGainsAShortGuide(t *testing.T) {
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
				relayedBy(t, testCase.abilityName, vo.TradingServiceSucceeded, testCase.reply)), &explained))
			if testCase.isInResult {
				result := map[string]json.RawMessage{}
				require.NoError(t, json.Unmarshal(explained["result"], &result))
				delete(result, "readingHint")
				unexplainedResult, encodeError := json.Marshal(result)
				require.NoError(t, encodeError)
				explained["result"] = unexplainedResult
			}
			delete(explained, "readingHint")
			unexplained, encodeError := json.Marshal(explained)
			require.NoError(t, encodeError)

			assert.JSONEq(t, testCase.reply, string(unexplained))
			assert.LessOrEqual(t, utf8.RuneCountInString(readingHintOf(t, testCase.abilityName, testCase.reply)), maximumReadingHintCharacters)
		})
	}
}

// A bot is not a run that finishes: whatever state it is in, what stopped a symbol and
// whether real money is at stake have to reach the assistant.
func TestAStrategyBotIsExplainedWhateverStateItIsIn(t *testing.T) {
	for _, state := range []string{
		`"runState":"running"`, `"runState":"stopped"`, `"status":"running"`, `"status":"queued"`,
	} {
		for _, abilityName := range everyAbilityThatExplainsAStrategyBot {
			t.Run(abilityName+" "+state, func(t *testing.T) {
				hint := readingHintOf(t, abilityName,
					`{"id":7,`+state+`,"watchedSymbols":[{"symbol":"BTCUSDT","haltReason":"scriptFailed"}],"autoOrderEnabled":true}`)

				assert.Contains(t, hint, "haltReason")
				assert.Contains(t, hint, "autoOrderEnabled")
			})
		}
	}
}

func TestAnswersWithNothingToExplainAreHandedOnUntouched(t *testing.T) {
	testCases := []struct {
		name        string
		abilityName string
		outcome     vo.TradingServiceOutcome
		reply       string
	}{
		{"a refused bot", "trading_get_strategy_bot", vo.TradingServiceRefused, aStrategyBotReply},
		{"a refused screening", "trading_get_symbol_screening_run", vo.TradingServiceRefused, `{"message":"這是管理員功能"}`},
		{"a refused run", "trading_get_backtest_run", vo.TradingServiceRefused, aSpotReportReply},
		{"a list of bots", "trading_list_strategy_bots", vo.TradingServiceSucceeded, `[` + aStrategyBotReply + `]`},
		{"starting a bot", "trading_start_strategy_bot", vo.TradingServiceSucceeded, aStrategyBotReply},
		{"stopping a bot", "trading_stop_strategy_bot", vo.TradingServiceSucceeded, aStrategyBotReply},
		{"a running screening", "trading_get_symbol_screening_run", vo.TradingServiceSucceeded, `{"id":9,"status":"running","candidates":[{"status":"waiting"}]}`},
		{"a queued screening", "trading_get_symbol_screening_run", vo.TradingServiceSucceeded, `{"id":9,"status":"queued","candidates":[]}`},
		{"a running run", "trading_get_backtest_run", vo.TradingServiceSucceeded, `{"id":40,"status":"running","result":null}`},
		{"a bot in an unknown shape", "trading_get_strategy_bot", vo.TradingServiceSucceeded, `{"id":7}`},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			assert.Equal(t, testCase.reply, relayedBy(t, testCase.abilityName, testCase.outcome, testCase.reply))
		})
	}
}
