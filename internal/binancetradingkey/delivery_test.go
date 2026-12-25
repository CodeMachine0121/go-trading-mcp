package binancetradingkey

import (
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

func TestTools_ReadingTheBinanceTradingKeyStatusAsksTheStatusViewOnly(t *testing.T) {
	tool := newAssistant(t).Tool(t, "trading_get_binance_trading_key_status")

	request, err := tool.RequestFrom(t, nil)

	require.NoError(t, err)
	assert.Equal(t, apitool.RequestVerbRead, request.Verb)
	assert.Equal(t, "/users/me/binance-trading-key/status", request.Path)
	assert.Empty(t, tool.Parameters)
}

func TestTools_ReadingTheBinanceTradingKeyStatusSaysHowToReportEachAnswer(t *testing.T) {
	description := newAssistant(t).Tool(t, "trading_get_binance_trading_key_status").Description

	for _, phrase := range []string{
		"configured", "可交易哪些市場",
		"絕不要請他把金鑰貼進對話",
		"configured 為 false 時只說「尚未設定」", "使用者自己到網頁的設定頁設定",
	} {
		assert.Contains(t, description, phrase)
	}
}
