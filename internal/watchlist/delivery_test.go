package watchlist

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

// Taking a contract off the watchlist blinds every contract bot watching it, so the
// tool says so before the assistant tidies a watchlist a live bot depends on.
func TestTools_RemovingAContractFromTheWatchlistWarnsOfTheBotsWatchingIt(t *testing.T) {
	description := newAssistant(t).Tool(t, "trading_remove_from_contract_watchlist").Description

	for _, phrase := range []string{"監聽它的合約機器人", "每一輪跳過它", "trading_list_strategy_bots"} {
		assert.Contains(t, description, phrase)
	}
}

func TestTools_JoiningTheContractWatchlistNamesTheContract(t *testing.T) {
	request, err := newAssistant(t).RequestOf(t, "trading_add_to_contract_watchlist", map[string]json.RawMessage{
		"symbol": json.RawMessage(`"BTCUSDT"`),
	})

	require.NoError(t, err)
	assert.Equal(t, "/contract-watchlist", request.Path)
	assert.JSONEq(t, `{"symbol":"BTCUSDT"}`, string(request.Body))
}

func TestTools_RemovingAContractFromTheWatchlistBlindsOnlyThatWatchedSymbol(t *testing.T) {
	description := newAssistant(t).Tool(t, "trading_remove_from_contract_watchlist").Description

	assert.Contains(t, description, "監聽它的合約機器人會每一輪跳過它")
	assert.Contains(t, description, "移除前先用 trading_list_strategy_bots 確認")
}
