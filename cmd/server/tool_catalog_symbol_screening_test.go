package main

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

var symbolScreeningAbilityNames = []string{
	"trading_list_symbol_screening_profiles",
	"trading_get_symbol_screening_profile",
	"trading_create_symbol_screening_profile",
	"trading_update_symbol_screening_profile",
	"trading_delete_symbol_screening_profile",
	"trading_submit_symbol_screening_run",
	"trading_list_symbol_screening_runs",
	"trading_get_symbol_screening_run",
	"trading_cancel_symbol_screening_run",
}

func TestEveryScreeningAbilitySaysOnlyAdministratorsMayUseItAndNotToRetry(t *testing.T) {
	assert.Contains(t, serverInstructions(t),
		"**標【管理員】的能力**：被拒絕時照原話轉達、不要重試，也不要教使用者怎麼變成管理員")

	markedAbilityNames := []string{}
	for _, definition := range newAssistant(t).Tools() {
		if strings.HasPrefix(definition.Description, "【管理員】") {
			markedAbilityNames = append(markedAbilityNames, definition.Name)
		}
	}
	assert.ElementsMatch(t, symbolScreeningAbilityNames, markedAbilityNames)
}
