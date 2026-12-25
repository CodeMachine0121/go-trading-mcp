package main

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

// Peeking at a contract asks the contract line's live address for that contract, needs
// nobody signed in, and stays on the line for the first update exactly as long as the
// spot peek does.
func TestToolCatalog_PeekingAtAContractAsksItsOwnLiveLineForTheFirstUpdate(t *testing.T) {
	assistant := newAssistant(t)
	request, err := assistant.RequestOf(t, "trading_peek_live_contract_k_candle", map[string]json.RawMessage{"symbol": json.RawMessage(`"BTCUSDT"`)})

	require.NoError(t, err)
	assert.Equal(t, apitool.RequestVerbRead, request.Verb)
	assert.Equal(t, "/contract-k-candles/live", request.Path)
	assert.Equal(t, "BTCUSDT", request.Query["symbol"])
	assert.Equal(t, 10*time.Second, request.LiveUpdateWaitLimit)

	spotRequest, err := assistant.RequestOf(t, "trading_peek_live_k_candle", map[string]json.RawMessage{"symbol": json.RawMessage(`"BTCUSDT"`)})
	require.NoError(t, err)
	assert.Equal(t, "/k-candles/live", spotRequest.Path, "現貨的看一眼照舊走現貨那一條")
}
