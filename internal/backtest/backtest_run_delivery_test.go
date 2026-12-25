package backtest

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

// backtestAbilityNames are the four tools that backtest, spot and contract, a script
// and a trading strategy.
var backtestAbilityNames = []string{
	"trading_backtest_strategy_script",
	"trading_backtest_trading_strategy",
	"trading_backtest_contract_strategy_script",
	"trading_backtest_contract_trading_strategy",
}

func TestEveryBacktestTeachesSubmittingThenLookingAtTheRun(t *testing.T) {
	assistant := newAssistant(t)
	canonical := assistant.Tool(t, "trading_backtest_strategy_script").Description
	for _, taught := range []string{
		"不等算完", "trading_get_backtest_run", "把輪次編號說給使用者",
		"queued 會自動開始，不要重送", "同時筆數滿了就等", "trading_cancel_backtest_run",
	} {
		assert.Contains(t, canonical, taught)
	}

	for _, abilityName := range backtestAbilityNames {
		t.Run(abilityName, func(t *testing.T) {
			description := assistant.Tool(t, abilityName).Description

			assert.Contains(t, description, "立刻回輪次")
			assert.Contains(t, description, "不等算完")
			if abilityName != "trading_backtest_strategy_script" {
				// Reached directly, or by way of the contract script backtest it points to.
				assert.Contains(t, description, "_strategy_script")
			}
			for _, noLongerSaid := range []string{"整體的時間上限", "交到你手上之前會先精簡", "回來的是成績單"} {
				assert.NotContains(t, description, noLongerSaid)
			}
		})
	}
}

func backtestArgumentsWith(extra map[string]json.RawMessage) map[string]json.RawMessage {
	arguments := map[string]json.RawMessage{
		"id":             json.RawMessage(`11`),
		"script":         json.RawMessage(`"package main"`),
		"symbol":         json.RawMessage(`"BTCUSDT"`),
		"startTime":      json.RawMessage(`"2026-01-01T00:00:00Z"`),
		"endTime":        json.RawMessage(`"2026-02-01T00:00:00Z"`),
		"initialCapital": json.RawMessage(`"10000"`),
	}
	for name, value := range extra {
		arguments[name] = value
	}

	return arguments
}

func TestEveryBacktestStillSendsWhatItSentBefore(t *testing.T) {
	assistant := newAssistant(t)
	expectedPaths := map[string]string{
		"trading_backtest_strategy_script":           "/backtests",
		"trading_backtest_trading_strategy":          "/trading-strategies/11/backtests",
		"trading_backtest_contract_strategy_script":  "/contract-backtests",
		"trading_backtest_contract_trading_strategy": "/trading-strategies/11/contract-backtests",
	}

	for _, abilityName := range backtestAbilityNames {
		t.Run(abilityName, func(t *testing.T) {
			ability := assistant.Tool(t, abilityName)
			for _, requiredName := range []string{"startTime", "endTime"} {
				box, isDeclared := ability.Parameter(requiredName)
				require.True(t, isDeclared, requiredName)
				assert.True(t, box.IsRequired, requiredName)
			}
			// A spot backtest may accumulate or backtest a portfolio, so only a contract one always needs these.
			for _, contractRequiredName := range []string{"symbol", "initialCapital"} {
				box, isDeclared := ability.Parameter(contractRequiredName)
				require.True(t, isDeclared, contractRequiredName)
				assert.Equal(t, strings.Contains(abilityName, "contract"), box.IsRequired, contractRequiredName)
			}

			request, err := assistant.RequestOf(t, abilityName, backtestArgumentsWith(nil))
			require.NoError(t, err)
			assert.Equal(t, apitool.RequestVerbSubmit, request.Verb)
			assert.Equal(t, expectedPaths[abilityName], request.Path)
		})
	}
}

func TestLookingAtABacktestRunCanWaitAWhile(t *testing.T) {
	assistant := newAssistant(t)
	ability := assistant.Tool(t, "trading_get_backtest_run")
	idBox, hasID := ability.Parameter("id")
	require.True(t, hasID)
	assert.True(t, idBox.IsRequired)
	waitBox, hasWait := ability.Parameter("waitSeconds")
	require.True(t, hasWait)
	assert.False(t, waitBox.IsRequired)

	request, err := assistant.RequestOf(t, "trading_get_backtest_run", map[string]json.RawMessage{
		"id":          json.RawMessage(`40`),
		"waitSeconds": json.RawMessage(`30`),
	})

	require.NoError(t, err)
	assert.Equal(t, apitool.RequestVerbRead, request.Verb)
	assert.Equal(t, "/backtest-runs/40", request.Path)
	assert.Equal(t, map[string]string{"waitSeconds": "30"}, request.Query)
	assert.Empty(t, request.Body)
}

func TestLookingAtABacktestRunWithoutWaitingSendsNoWait(t *testing.T) {
	request, err := newAssistant(t).RequestOf(t, "trading_get_backtest_run", map[string]json.RawMessage{"id": json.RawMessage(`40`)})

	require.NoError(t, err)
	assert.Empty(t, request.Query)
}

func TestLookingAtABacktestRunTeachesHowToReadIt(t *testing.T) {
	description := newAssistant(t).Tool(t, "trading_get_backtest_run").Description

	for _, taught := range []string{
		"queued", "running", "succeeded", "failed", "cancelled", "progressPercent",
		"waitSeconds", "超過時間上限", "被重新啟動打斷", "不是腳本壞了",
		"result.readingHint", "會自動開始",
	} {
		assert.Contains(t, description, taught)
	}
}

func TestListingBacktestRunsFiltersOnlyWhatWasAsked(t *testing.T) {
	assistant := newAssistant(t)
	ability := assistant.Tool(t, "trading_list_backtest_runs")
	for _, optionalName := range []string{"status", "strategyScriptId", "tradingStrategyId", "limit"} {
		box, isDeclared := ability.Parameter(optionalName)
		require.True(t, isDeclared, optionalName)
		assert.False(t, box.IsRequired, optionalName)
	}

	request, err := assistant.RequestOf(t, "trading_list_backtest_runs", map[string]json.RawMessage{
		"status": json.RawMessage(`"failed"`),
		"limit":  json.RawMessage(`20`),
	})

	require.NoError(t, err)
	assert.Equal(t, apitool.RequestVerbRead, request.Verb)
	assert.Equal(t, "/backtest-runs", request.Path)
	assert.Equal(t, map[string]string{"status": "failed", "limit": "20"}, request.Query)

	for _, taught := range []string{"totalCount", "新到舊", "不要憑記憶重跑"} {
		assert.Contains(t, ability.Description, taught)
	}
	for _, taught := range []string{"預設 20", "上限 200"} {
		assert.Contains(t, assistant.ParameterDescription(t, "trading_list_backtest_runs", "limit"), taught)
	}
}

func TestCancellingABacktestRunNamesTheRun(t *testing.T) {
	assistant := newAssistant(t)
	ability := assistant.Tool(t, "trading_cancel_backtest_run")
	idBox, hasID := ability.Parameter("id")
	require.True(t, hasID)
	assert.True(t, idBox.IsRequired)

	request, err := assistant.RequestOf(t, "trading_cancel_backtest_run", map[string]json.RawMessage{"id": json.RawMessage(`42`)})

	require.NoError(t, err)
	assert.Equal(t, apitool.RequestVerbSubmit, request.Verb)
	assert.Equal(t, "/backtest-runs/42/cancel", request.Path)

	for _, taught := range []string{"排隊中", "進行中", "已經結束"} {
		assert.Contains(t, ability.Description, taught)
	}
}

func TestBothScriptBacktestsSayTheNamedScriptMustBeACalculationOne(t *testing.T) {
	assistant := newAssistant(t)
	for _, abilityName := range []string{"trading_backtest_strategy_script", "trading_backtest_contract_strategy_script"} {
		t.Run(abilityName, func(t *testing.T) {
			strategyScriptID, isDeclared := assistant.Tool(t, abilityName).Parameter("strategyScriptId")

			require.True(t, isDeclared)
			assert.Contains(t, strategyScriptID.Description, "既有的計算用策略腳本")
			assert.Contains(t, strategyScriptID.Description, "與 script 擇一")
		})
	}
}
