package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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
