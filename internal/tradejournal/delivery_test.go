package tradejournal

import (
	"encoding/json"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"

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

func TestTheTagAndFeeRateAbilitiesAskTheRightWayAtTheRightAddress(t *testing.T) {
	assistant := newAssistant(t)
	testCases := []struct {
		abilityName  string
		expectedVerb apitool.RequestVerb
		expectedPath string
	}{
		{"trading_get_trade_journal_settings", apitool.RequestVerbRead, "/users/me/trade-journal-settings"},
		{"trading_save_trade_journal_settings", apitool.RequestVerbReplace, "/users/me/trade-journal-settings"},
		{"trading_list_trade_tags", apitool.RequestVerbRead, "/users/me/trade-tags"},
		{"trading_create_trade_tag", apitool.RequestVerbSubmit, "/users/me/trade-tags"},
		{"trading_rename_trade_tag", apitool.RequestVerbReplace, "/users/me/trade-tags/7"},
		{"trading_delete_trade_tag", apitool.RequestVerbRemove, "/users/me/trade-tags/7"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.abilityName, func(t *testing.T) {
			filledIn := assistant.EveryArgument()
			filledIn["id"] = json.RawMessage(`"7"`)

			request := buildTradeJournalRequest(t, testCase.abilityName, filledIn)

			assert.Equal(t, testCase.expectedVerb, request.Verb)
			assert.Equal(t, testCase.expectedPath, request.Path)
		})
	}
}
