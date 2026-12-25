package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Screening profiles say their own trading mode, unchanged by trading strategies losing theirs.
func TestAScreeningProfileStillSaysItsOwnTradingMode(t *testing.T) {
	assistant := newAssistant(t)
	for _, abilityName := range []string{
		"trading_create_symbol_screening_profile", "trading_update_symbol_screening_profile",
	} {
		t.Run(abilityName, func(t *testing.T) {
			tradingMode, isDeclared := assistant.Tool(t, abilityName).Parameter("tradingMode")

			require.True(t, isDeclared)
			assert.Contains(t, tradingMode.Description, "longShort／longOnly／shortOnly")
		})
	}
}
