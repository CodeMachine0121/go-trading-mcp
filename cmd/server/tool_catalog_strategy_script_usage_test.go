package main

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

// aScriptWriteForm is the least a strategy script can be written with, plus whatever this case adds.
func aScriptWriteForm(extraBoxes map[string]json.RawMessage) map[string]json.RawMessage {
	boxes := map[string]json.RawMessage{
		"id":     json.RawMessage(`"5"`),
		"name":   json.RawMessage(`"二十根均線"`),
		"script": json.RawMessage(`"package main"`),
	}
	for name, value := range extraBoxes {
		boxes[name] = value
	}

	return boxes
}

// Creating a script forwards the usage only when one is given; left out, the trading
// service makes it a calculation script.
func TestCreatingAStrategyScriptForwardsTheUsageOnlyWhenGiven(t *testing.T) {
	assistant := newAssistant(t)
	testCases := []struct {
		name        string
		givenUsage  string
		mustSend    string
		mustNotSend string
	}{
		{name: "圖表用", givenUsage: `"chart"`, mustSend: `"usage":"chart"`},
		{name: "計算用", givenUsage: `"calculation"`, mustSend: `"usage":"calculation"`},
		{name: "不認得的用途照送，由交易服務拒絕", givenUsage: `"backtest"`, mustSend: `"usage":"backtest"`},
		{name: "沒說", mustNotSend: "usage"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			extraBoxes := map[string]json.RawMessage{}
			if testCase.givenUsage != "" {
				extraBoxes["usage"] = json.RawMessage(testCase.givenUsage)
			}

			request, err := assistant.RequestOf(t, "trading_create_strategy_script", aScriptWriteForm(extraBoxes))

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

func TestCreatingAStrategyScriptSaysWhatTheUsageIs(t *testing.T) {
	ability := newAssistant(t).Tool(t, "trading_create_strategy_script")

	usage, isDeclared := ability.Parameter("usage")
	require.True(t, isDeclared)
	assert.False(t, usage.IsRequired)
	assert.Equal(t, "chart 或 calculation（預設）", usage.Description)
	assert.Contains(t, ability.Description, "要畫在圖上看的給 chart，要組策略、篩選或回測的給 calculation")
	assert.Contains(t, serverInstructions(t), "用 trading_switch_strategy_script_usage 切換")
}

// A rewrite never carries a usage: the trading service refuses a rewrite that does, so
// one the assistant sends anyway is dropped rather than forwarded to be refused.
func TestRewritingAStrategyScriptNeverCarriesAUsage(t *testing.T) {
	assistant := newAssistant(t)
	ability := assistant.Tool(t, "trading_update_strategy_script")

	_, isDeclared := ability.Parameter("usage")
	assert.False(t, isDeclared)
	assert.Contains(t, ability.Description, "改用途用 trading_switch_strategy_script_usage")

	request, err := assistant.RequestOf(t, "trading_update_strategy_script", aScriptWriteForm(map[string]json.RawMessage{"usage": json.RawMessage(`"chart"`)}))
	require.NoError(t, err)
	assert.Equal(t, "/strategy-scripts/5", request.Path)
	assert.NotContains(t, string(request.Body), "usage")
}

// Switching goes to the script's own usage address with nothing but the usage.
func TestSwitchingAStrategyScriptsUsageSendsOnlyTheUsage(t *testing.T) {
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

func TestSwitchingAStrategyScriptsUsageHoldsBackAMissingUsage(t *testing.T) {
	_, err := newAssistant(t).RequestOf(t, "trading_switch_strategy_script_usage", map[string]json.RawMessage{"id": json.RawMessage(`"5"`)})

	require.ErrorIs(t, err, apitool.ErrRequiredArgumentMissing)
	assert.ErrorContains(t, err, "usage")
}

func TestSwitchingAStrategyScriptsUsageSaysWhenItIsRefusedAndWhatItKeeps(t *testing.T) {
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

func TestEveryAbilityAboutAScriptsUsageSaysWhereEachUsageGoes(t *testing.T) {
	instructions := serverInstructions(t)
	for _, phrase := range []string{
		"chart（圖表用，網頁指標選單只列這種）",
		"calculation（計算用；只有它能當信號來源、篩選腳本或直接回測）",
		"圖表上找不到指標時，徵得同意後用 trading_switch_strategy_script_usage 切換",
	} {
		assert.Contains(t, instructions, phrase)
	}
}

func TestTheMarketplaceSaysScriptsCarryTheirUsageIntoCopies(t *testing.T) {
	assistant := newAssistant(t)
	assert.Contains(t, assistant.Tool(t, "trading_adopt_strategy_script").Description, "作者之後的改動不會影響它")
	assert.Contains(t, assistant.Tool(t, "trading_switch_strategy_script_usage").Description, "含市集副本")
}

func TestBothTradingStrategyWritesSayOnlyCalculationScriptsMayBeSignalSources(t *testing.T) {
	assistant := newAssistant(t)
	for _, abilityName := range []string{"trading_create_trading_strategy", "trading_update_trading_strategy"} {
		t.Run(abilityName, func(t *testing.T) {
			signalSources, isDeclared := assistant.Tool(t, abilityName).Parameter("signalSources")

			require.True(t, isDeclared)
			assert.Contains(t, signalSources.Description, "只能指名你自己的（含市集副本）、計算用的策略腳本")
		})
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

func TestBothScreeningProfileWritesSayTheScriptMustBeACalculationOne(t *testing.T) {
	assistant := newAssistant(t)
	for _, abilityName := range []string{"trading_create_symbol_screening_profile", "trading_update_symbol_screening_profile"} {
		t.Run(abilityName, func(t *testing.T) {
			strategyScriptID, _ := assistant.Tool(t, abilityName).Parameter("strategyScriptId")

			assert.Contains(t, strategyScriptID.Description, "計算用策略腳本")
		})
	}
}

func TestBothIndicatorCalculationsSayEitherUsageCalculates(t *testing.T) {
	assistant := newAssistant(t)
	for _, abilityName := range []string{"trading_calculate_indicator", "trading_calculate_contract_indicator"} {
		t.Run(abilityName, func(t *testing.T) {
			strategyScriptID, _ := assistant.Tool(t, abilityName).Parameter("strategyScriptId")

			assert.Contains(t, strategyScriptID.Description, "兩種用途都能算")
		})
	}
}

// Both parameters that take a usage spell the same two, and only the switch insists on one.
func TestEveryUsageBoxSpellsTheSameTwoUsages(t *testing.T) {
	assistant := newAssistant(t)
	for _, testCase := range []struct {
		abilityName string
		isRequired  bool
	}{
		{abilityName: "trading_create_strategy_script", isRequired: false},
		{abilityName: "trading_switch_strategy_script_usage", isRequired: true},
	} {
		t.Run(testCase.abilityName, func(t *testing.T) {
			usage, isDeclared := assistant.Tool(t, testCase.abilityName).Parameter("usage")

			require.True(t, isDeclared)
			assert.Equal(t, testCase.isRequired, usage.IsRequired)
			assert.Contains(t, usage.Description, "chart 或 calculation")
		})
	}
}
