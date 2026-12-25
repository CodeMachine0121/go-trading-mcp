package main

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/domains"
	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/vo"
)

// Peeking at a contract asks the contract line's live address for that contract, needs
// nobody signed in, and stays on the line for the first update exactly as long as the
// spot peek does.
func TestPeekingAtAContractAsksItsOwnLiveLineForTheFirstUpdate(t *testing.T) {
	request, buildError := apiToolNamed(t, "trading_peek_live_contract_k_candle").BuildRequest(
		domains.NewToolArgumentsDomain(map[string]json.RawMessage{"symbol": json.RawMessage(`"BTCUSDT"`)}))

	require.NoError(t, buildError)
	assert.Equal(t, vo.RequestVerbRead, request.Verb)
	assert.Equal(t, "/contract-k-candles/live", request.Path)
	assert.Equal(t, "BTCUSDT", request.Query["symbol"])
	assert.Equal(t, 10*time.Second, request.LiveUpdateWaitLimit)

	spotRequest, spotBuildError := apiToolNamed(t, "trading_peek_live_k_candle").BuildRequest(
		domains.NewToolArgumentsDomain(map[string]json.RawMessage{"symbol": json.RawMessage(`"BTCUSDT"`)}))
	require.NoError(t, spotBuildError)
	assert.Equal(t, "/k-candles/live", spotRequest.Path, "現貨的看一眼照舊走現貨那一條")
}

// A contract peek names the contract it looks at; without one there is nothing to ask.
func TestPeekingAtAContractNeedsTheContractNamed(t *testing.T) {
	symbol, isDeclared := boxNamed(abilityNamed(t, "trading_peek_live_contract_k_candle"), "symbol")

	require.True(t, isDeclared)
	assert.True(t, symbol.IsRequired)
}

// What the assistant reads before it peeks: which market this is, what the figures
// are, what each status asks of it, and what gets it refused.
func TestPeekingAtAContractSaysWhatItShowsAndWhatGetsItRefused(t *testing.T) {
	description := abilityNamed(t, "trading_peek_live_contract_k_candle").Description

	for _, phrase := range []string{
		// Its own market, apart from spot.
		"**永續合約**",
		// Last price, not mark.
		"最新價，不含標記價格",
		// The three statuses, and what each asks of the assistant.
		"forming（還在走）", "closed（走完了，一分鐘內存入）", "stalled（重連中，等一下就好）",
		// Watched contracts only.
		"只看得到合約追蹤名單上的",
		// A quiet wait is an answer.
		"等滿沒有更新是正常結果",
	} {
		assert.Contains(t, description, phrase)
	}
	assert.NotContains(t, description, "unavailable")
	assert.NotContains(t, description, "marketClosed")
}

// The spot peek keeps its own two statuses and what each asks of the assistant.
func TestPeekingAtSpotIsUnchangedByTheContractTwin(t *testing.T) {
	description := abilityNamed(t, "trading_peek_live_k_candle").Description

	assert.Contains(t, description, "unavailable（分不到即時名額，**不會自己好**，要改觀察清單）")
	assert.Contains(t, description, "marketClosed（休市，什麼都別做）")
	assert.NotContains(t, description, "合約")
}
