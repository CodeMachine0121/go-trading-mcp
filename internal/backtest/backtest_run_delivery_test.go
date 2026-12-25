package backtest

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

// backtestToolNames are the four tools that backtest, spot and contract, a script
// and a trading strategy.
var backtestToolNames = []string{
	"trading_backtest_strategy_script",
	"trading_backtest_trading_strategy",
	"trading_backtest_contract_strategy_script",
	"trading_backtest_contract_trading_strategy",
}

func TestTools_EveryBacktestTeachesSubmittingThenLookingAtTheRun(t *testing.T) {
	assistant := newAssistant(t)
	canonical := assistant.Tool(t, "trading_backtest_strategy_script").Description
	for _, taught := range []string{
		"不等算完", "trading_get_backtest_run", "把輪次編號說給使用者",
		"queued 會自動開始，不要重送", "同時筆數滿了就等", "trading_cancel_backtest_run",
	} {
		assert.Contains(t, canonical, taught)
	}

	for _, toolName := range backtestToolNames {
		t.Run(toolName, func(t *testing.T) {
			description := assistant.Tool(t, toolName).Description

			assert.Contains(t, description, "立刻回輪次")
			assert.Contains(t, description, "不等算完")
			if toolName != "trading_backtest_strategy_script" {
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

func TestTools_EveryBacktestStillSendsWhatItSentBefore(t *testing.T) {
	assistant := newAssistant(t)
	expectedPaths := map[string]string{
		"trading_backtest_strategy_script":           "/backtests",
		"trading_backtest_trading_strategy":          "/trading-strategies/11/backtests",
		"trading_backtest_contract_strategy_script":  "/contract-backtests",
		"trading_backtest_contract_trading_strategy": "/trading-strategies/11/contract-backtests",
	}

	for _, toolName := range backtestToolNames {
		t.Run(toolName, func(t *testing.T) {
			tool := assistant.Tool(t, toolName)
			for _, requiredName := range []string{"startTime", "endTime"} {
				parameter, isDeclared := tool.Parameter(requiredName)
				require.True(t, isDeclared, requiredName)
				assert.True(t, parameter.IsRequired, requiredName)
			}
			// A spot backtest may accumulate or backtest a portfolio, so only a contract one always needs these.
			for _, contractRequiredName := range []string{"symbol", "initialCapital"} {
				parameter, isDeclared := tool.Parameter(contractRequiredName)
				require.True(t, isDeclared, contractRequiredName)
				assert.Equal(t, strings.Contains(toolName, "contract"), parameter.IsRequired, contractRequiredName)
			}

			request, err := assistant.RequestOf(t, toolName, backtestArgumentsWith(nil))
			require.NoError(t, err)
			assert.Equal(t, apitool.RequestVerbSubmit, request.Verb)
			assert.Equal(t, expectedPaths[toolName], request.Path)
		})
	}
}

func TestTools_LookingAtABacktestRunCanWaitAWhile(t *testing.T) {
	assistant := newAssistant(t)
	tool := assistant.Tool(t, "trading_get_backtest_run")
	idParameter, hasID := tool.Parameter("id")
	require.True(t, hasID)
	assert.True(t, idParameter.IsRequired)
	waitParameter, hasWait := tool.Parameter("waitSeconds")
	require.True(t, hasWait)
	assert.False(t, waitParameter.IsRequired)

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

func TestTools_LookingAtABacktestRunWithoutWaitingSendsNoWait(t *testing.T) {
	request, err := newAssistant(t).RequestOf(t, "trading_get_backtest_run", map[string]json.RawMessage{"id": json.RawMessage(`40`)})

	require.NoError(t, err)
	assert.Empty(t, request.Query)
}

func TestTools_LookingAtABacktestRunTeachesHowToReadIt(t *testing.T) {
	description := newAssistant(t).Tool(t, "trading_get_backtest_run").Description

	for _, taught := range []string{
		"queued", "running", "succeeded", "failed", "cancelled", "progressPercent",
		"waitSeconds", "超過時間上限", "被重新啟動打斷", "不是腳本壞了",
		"result.readingHint", "會自動開始",
	} {
		assert.Contains(t, description, taught)
	}
}

func TestTools_ListingBacktestRunsFiltersOnlyWhatWasAsked(t *testing.T) {
	assistant := newAssistant(t)
	tool := assistant.Tool(t, "trading_list_backtest_runs")
	for _, optionalName := range []string{"status", "strategyScriptId", "tradingStrategyId", "limit"} {
		parameter, isDeclared := tool.Parameter(optionalName)
		require.True(t, isDeclared, optionalName)
		assert.False(t, parameter.IsRequired, optionalName)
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
		assert.Contains(t, tool.Description, taught)
	}
	for _, taught := range []string{"預設 20", "上限 200"} {
		assert.Contains(t, assistant.ParameterDescription(t, "trading_list_backtest_runs", "limit"), taught)
	}
}

func TestTools_CancellingABacktestRunNamesTheRun(t *testing.T) {
	assistant := newAssistant(t)
	tool := assistant.Tool(t, "trading_cancel_backtest_run")
	idParameter, hasID := tool.Parameter("id")
	require.True(t, hasID)
	assert.True(t, idParameter.IsRequired)

	request, err := assistant.RequestOf(t, "trading_cancel_backtest_run", map[string]json.RawMessage{"id": json.RawMessage(`42`)})

	require.NoError(t, err)
	assert.Equal(t, apitool.RequestVerbSubmit, request.Verb)
	assert.Equal(t, "/backtest-runs/42/cancel", request.Path)

	for _, taught := range []string{"排隊中", "進行中", "已經結束"} {
		assert.Contains(t, tool.Description, taught)
	}
}

func TestTools_BothScriptBacktestsSayTheNamedScriptMustBeACalculationOne(t *testing.T) {
	assistant := newAssistant(t)
	for _, toolName := range []string{"trading_backtest_strategy_script", "trading_backtest_contract_strategy_script"} {
		t.Run(toolName, func(t *testing.T) {
			strategyScriptID, isDeclared := assistant.Tool(t, toolName).Parameter("strategyScriptId")

			require.True(t, isDeclared)
			assert.Contains(t, strategyScriptID.Description, "既有的計算用策略腳本")
			assert.Contains(t, strategyScriptID.Description, "與 script 擇一")
		})
	}
}
