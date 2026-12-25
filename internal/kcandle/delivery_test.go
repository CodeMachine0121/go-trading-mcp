package kcandle

import (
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

// The spot peek keeps its own two statuses and what each asks of the assistant.
func TestTools_PeekingAtSpotIsUnchangedByTheContractTwin(t *testing.T) {
	description := newAssistant(t).Tool(t, "trading_peek_live_k_candle").Description

	assert.Contains(t, description, "unavailable（分不到即時名額，**不會自己好**，要改觀察清單）")
	assert.Contains(t, description, "marketClosed（休市，什麼都別做）")
	assert.NotContains(t, description, "合約")
}
