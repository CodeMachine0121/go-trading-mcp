package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBothScreeningProfileWritesSayTheScriptMustBeACalculationOne(t *testing.T) {
	assistant := newAssistant(t)
	for _, abilityName := range []string{"trading_create_symbol_screening_profile", "trading_update_symbol_screening_profile"} {
		t.Run(abilityName, func(t *testing.T) {
			strategyScriptID, _ := assistant.Tool(t, abilityName).Parameter("strategyScriptId")

			assert.Contains(t, strategyScriptID.Description, "計算用策略腳本")
		})
	}
}
