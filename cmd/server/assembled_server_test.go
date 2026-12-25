package main

import (
	"net/http"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool/apitooltest"
	"github.com/CodeMachine0121/go-trading-mcp/internal/connectorauthorization"
)

// newAssistant is connected to a server with every feature the program registers. It waits 10, 210 and 300 seconds for a
// live update, a long answer and a backtest.
func newAssistant(t *testing.T) *apitooltest.Assistant {
	t.Helper()

	waitLimits := serverSettings{
		LiveUpdateWaitLimit:              10 * time.Second,
		TradingServiceLongRequestTimeout: 210 * time.Second,
		TradingServiceBacktestTimeout:    300 * time.Second,
	}.WaitLimits()

	return apitooltest.NewAssistant(t, waitLimits, func(server *mcp.Server, toolHandler *apitool.Handler) {
		registerFeatures(server, http.NewServeMux(), toolHandler,
			connectorauthorization.Deps{Handler: connectorauthorization.NewHandler(nil, "", "", "")})
	})
}
