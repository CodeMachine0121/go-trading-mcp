package contractmarketdata

import (
	"encoding/json"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool/apitooltest"
)

// newAssistant is offered the tools of this feature.
func newAssistant(t *testing.T) *apitooltest.Assistant {
	t.Helper()

	return apitooltest.NewAssistant(t, apitooltest.WaitLimits, func(server *mcp.Server, toolHandler *apitool.Handler) {
		Register(server, Deps{ToolHandler: toolHandler})
	})
}

// Each contract series is asked for one contract over one stretch, and a question
// without the contract never leaves.
func TestTheContractSeriesAreAskedForOneContractOverOneStretch(t *testing.T) {
	assistant := newAssistant(t)
	testCases := []struct {
		abilityName  string
		expectedPath string
		takesStretch bool
	}{
		{abilityName: "trading_list_contract_funding_rate_settlements",
			expectedPath: "/contract-funding-rate-settlements", takesStretch: true},
		{abilityName: "trading_list_contract_position_statistics",
			expectedPath: "/contract-position-statistics", takesStretch: true},
		{abilityName: "trading_get_contract_maintenance_margin_tiers",
			expectedPath: "/contract-maintenance-margin-tiers"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.abilityName, func(t *testing.T) {
			filledIn := map[string]json.RawMessage{
				"symbol":    json.RawMessage(`"BTCUSDT"`),
				"startTime": json.RawMessage(`"2026-09-21T08:00:00Z"`),
				"endTime":   json.RawMessage(`"2026-09-23T08:00:00Z"`),
			}

			request, buildError := assistant.RequestOf(t, testCase.abilityName, filledIn)
			delete(filledIn, "symbol")
			_, withoutSymbolError := assistant.RequestOf(t, testCase.abilityName, filledIn)

			require.NoError(t, buildError)
			assert.Equal(t, testCase.expectedPath, request.Path)
			assert.Equal(t, "BTCUSDT", request.Query["symbol"])
			if testCase.takesStretch {
				assert.Equal(t, "2026-09-21T08:00:00Z", request.Query["startTime"])
				assert.Equal(t, "2026-09-23T08:00:00Z", request.Query["endTime"])
			}
			assert.ErrorContains(t, withoutSymbolError, "symbol")
		})
	}
}
