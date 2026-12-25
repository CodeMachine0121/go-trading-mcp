package strategyscript

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

// aScriptWriteForm is the least a strategy script can be written with, plus whatever this case adds.
func aScriptWriteForm(extraParameters map[string]json.RawMessage) map[string]json.RawMessage {
	parameters := map[string]json.RawMessage{
		"id":     json.RawMessage(`"5"`),
		"name":   json.RawMessage(`"二十根均線"`),
		"script": json.RawMessage(`"package main"`),
	}
	for name, value := range extraParameters {
		parameters[name] = value
	}

	return parameters
}

// Creating a script forwards the usage only when one is given; left out, the trading
// service makes it a calculation script.
func TestTools_CreatingAStrategyScriptForwardsTheUsageOnlyWhenGiven(t *testing.T) {
	assistant := newAssistant(t)
	testCases := []struct {
		name        string
		givenUsage  string
		mustSend    string
		mustNotSend string
	}{
		{name: "for charts", givenUsage: `"chart"`, mustSend: `"usage":"chart"`},
		{name: "for calculation", givenUsage: `"calculation"`, mustSend: `"usage":"calculation"`},
		{name: "an unknown usage is sent as given, for the trading service to refuse", givenUsage: `"backtest"`, mustSend: `"usage":"backtest"`},
		{name: "not given", mustNotSend: "usage"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			extraParameters := map[string]json.RawMessage{}
			if testCase.givenUsage != "" {
				extraParameters["usage"] = json.RawMessage(testCase.givenUsage)
			}

			request, err := assistant.RequestOf(t, "trading_create_strategy_script", aScriptWriteForm(extraParameters))

			require.NoError(t, err)
			if testCase.mustSend != "" {
				assert.Contains(t, string(request.Body), testCase.mustSend)
			}
			if testCase.mustNotSend != "" {
				assert.NotContains(t, string(request.Body), testCase.mustNotSend)
			}
		})
	}
}

func TestTools_CreatingAStrategyScriptSaysWhatTheUsageIs(t *testing.T) {
	tool := newAssistant(t).Tool(t, "trading_create_strategy_script")

	usage, isDeclared := tool.Parameter("usage")
	require.True(t, isDeclared)
	assert.False(t, usage.IsRequired)
	assert.Equal(t, "chart 或 calculation（預設）", usage.Description)
	assert.Contains(t, tool.Description, "要畫在圖上看的給 chart，要組策略、篩選或回測的給 calculation")
}

// A rewrite never carries a usage: the trading service refuses a rewrite that does, so
// one the assistant sends anyway is dropped rather than forwarded to be refused.
func TestTools_RewritingAStrategyScriptNeverCarriesAUsage(t *testing.T) {
	assistant := newAssistant(t)
	tool := assistant.Tool(t, "trading_update_strategy_script")

	_, isDeclared := tool.Parameter("usage")
	assert.False(t, isDeclared)
	assert.Contains(t, tool.Description, "改用途用 trading_switch_strategy_script_usage")

	request, err := assistant.RequestOf(t, "trading_update_strategy_script", aScriptWriteForm(map[string]json.RawMessage{"usage": json.RawMessage(`"chart"`)}))
	require.NoError(t, err)
	assert.Equal(t, "/strategy-scripts/5", request.Path)
	assert.NotContains(t, string(request.Body), "usage")
}

// Switching goes to the script's own usage address with nothing but the usage.
func TestTools_SwitchingAStrategyScriptsUsageSendsOnlyTheUsage(t *testing.T) {
	assistant := newAssistant(t)
	for _, givenUsage := range []string{"chart", "calculation"} {
		t.Run(givenUsage, func(t *testing.T) {
			request, err := assistant.RequestOf(t, "trading_switch_strategy_script_usage", map[string]json.RawMessage{
				"id":    json.RawMessage(`"5"`),
				"usage": json.RawMessage(`"` + givenUsage + `"`),
				"name":  json.RawMessage(`"不該送出"`),
			})

			require.NoError(t, err)
			assert.Equal(t, apitool.RequestVerbReplace, request.Verb)
			assert.Equal(t, "/strategy-scripts/5/usage", request.Path)
			assert.JSONEq(t, `{"usage":"`+givenUsage+`"}`, string(request.Body))
		})
	}
}

func TestTools_SwitchingAStrategyScriptsUsageHoldsBackAMissingUsage(t *testing.T) {
	_, err := newAssistant(t).RequestOf(t, "trading_switch_strategy_script_usage", map[string]json.RawMessage{"id": json.RawMessage(`"5"`)})

	require.ErrorIs(t, err, apitool.ErrRequiredArgumentMissing)
	assert.ErrorContains(t, err, "usage")
}

func TestTools_SwitchingAStrategyScriptsUsageSaysWhenItIsRefusedAndWhatItKeeps(t *testing.T) {
	description := newAssistant(t).Tool(t, "trading_switch_strategy_script_usage").Description

	for _, phrase := range []string{
		"含市集副本",
		"**切成 chart 時，正被交易策略或篩選設定用著就會被拒絕**",
		"strategyScriptUsageInUse", "會說出是哪幾份",
		"照原話告訴使用者先把它換掉，不要重送",
	} {
		assert.Contains(t, description, phrase)
	}
}

func TestTools_TheMarketplaceSaysScriptsCarryTheirUsageIntoCopies(t *testing.T) {
	assistant := newAssistant(t)
	assert.Contains(t, assistant.Tool(t, "trading_adopt_strategy_script").Description, "作者之後的改動不會影響它")
	assert.Contains(t, assistant.Tool(t, "trading_switch_strategy_script_usage").Description, "含市集副本")
}

// Both parameters that take a usage spell the same two, and only the switch insists on one.
func TestTools_EveryUsageParameterSpellsTheSameTwoUsages(t *testing.T) {
	assistant := newAssistant(t)
	for _, testCase := range []struct {
		toolName   string
		isRequired bool
	}{
		{toolName: "trading_create_strategy_script", isRequired: false},
		{toolName: "trading_switch_strategy_script_usage", isRequired: true},
	} {
		t.Run(testCase.toolName, func(t *testing.T) {
			usage, isDeclared := assistant.Tool(t, testCase.toolName).Parameter("usage")

			require.True(t, isDeclared)
			assert.Equal(t, testCase.isRequired, usage.IsRequired)
			assert.Contains(t, usage.Description, "chart 或 calculation")
		})
	}
}
