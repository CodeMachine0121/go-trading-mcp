package main

import (
	"net/http"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
	"github.com/CodeMachine0121/go-trading-mcp/internal/backtest"
	"github.com/CodeMachine0121/go-trading-mcp/internal/binancetradingkey"
	"github.com/CodeMachine0121/go-trading-mcp/internal/chartdrawing"
	"github.com/CodeMachine0121/go-trading-mcp/internal/connectorauthorization"
	"github.com/CodeMachine0121/go-trading-mcp/internal/contractkcandle"
	"github.com/CodeMachine0121/go-trading-mcp/internal/contractmarketdata"
	"github.com/CodeMachine0121/go-trading-mcp/internal/health"
	"github.com/CodeMachine0121/go-trading-mcp/internal/indicator"
	"github.com/CodeMachine0121/go-trading-mcp/internal/infrastructure/memory"
	"github.com/CodeMachine0121/go-trading-mcp/internal/infrastructure/tradingservice"
	"github.com/CodeMachine0121/go-trading-mcp/internal/kcandle"
	"github.com/CodeMachine0121/go-trading-mcp/internal/strategybot"
	"github.com/CodeMachine0121/go-trading-mcp/internal/strategyscript"
	"github.com/CodeMachine0121/go-trading-mcp/internal/symbolscreening"
	"github.com/CodeMachine0121/go-trading-mcp/internal/telegramdelivery"
	"github.com/CodeMachine0121/go-trading-mcp/internal/tradejournal"
	"github.com/CodeMachine0121/go-trading-mcp/internal/tradingstrategy"
	"github.com/CodeMachine0121/go-trading-mcp/internal/tradingsymbol"
	"github.com/CodeMachine0121/go-trading-mcp/internal/user"
	"github.com/CodeMachine0121/go-trading-mcp/internal/utilities/httpgzip"
	"github.com/CodeMachine0121/go-trading-mcp/internal/watchlist"
)

// newConnector puts the whole connector together, from the trading service up to the listener. Nothing listens yet.
//
// The listener has the guards a public-facing process needs. ReadHeaderTimeout and IdleTimeout protect against
// slow-header and abandoned connections. There is deliberately NO WriteTimeout: it is a deadline on the whole response,
// so it would cut off Streamable HTTP SSE replies and the 210–300 second tools mid-answer. How long a request may take is
// bounded per request by the proxy's own wait limits, not by the listener.
func newConnector(applicationConfig ApplicationConfig) *http.Server {
	tradingServiceProxy := tradingservice.NewTradingServiceProxy(
		applicationConfig.TradingServiceBaseUrl, applicationConfig.TradingServiceRequestTimeout)
	connectorAuthorizationHandler := connectorauthorization.NewHandler(
		connectorauthorization.NewConnectorAuthorizationUseCase(
			tradingServiceProxy,
			memory.NewConnectorAuthorizationVerdictRepository(),
			time.Now,
			applicationConfig.ProtectedResourceUrl(),
		),
		applicationConfig.ProtectedResourceUrl(),
		applicationConfig.ResourceMetadataUrl(),
		applicationConfig.TradingServicePublicUrl,
	)

	server := mcp.NewServer(&mcp.Implementation{
		Name:    "go-trading-mcp",
		Version: "1.0.0",
		Title:   "交易助理外掛",
	}, &mcp.ServerOptions{
		Instructions: connectorInstructions,
	})
	mux := http.NewServeMux()
	registerFeatures(server, mux,
		apitool.NewHandler(apitool.NewApiToolUseCase(tradingServiceProxy, applicationConfig.WaitLimits())),
		connectorauthorization.Deps{
			Handler:       connectorAuthorizationHandler,
			MetadataPaths: []string{resourceMetadataPath, resourceMetadataPath + applicationConfig.McpPath},
		})

	// Stateless: every call carries its own bearer, so any replica can answer any call.
	// JSONResponse: single-shot MCP calls return application/json so HTTP compression
	// applies cleanly without SSE framing overhead.
	// PropagateRequestCancellation: a client that disconnects cancels the in-flight
	// proxied request instead of leaving the trading service working for nobody.
	mcpHandler := mcp.NewStreamableHTTPHandler(
		func(*http.Request) *mcp.Server { return server },
		&mcp.StreamableHTTPOptions{
			Stateless:                    true,
			JSONResponse:                 true,
			PropagateRequestCancellation: true,
		})
	mux.Handle(applicationConfig.McpPath,
		connectorAuthorizationHandler.Guard(httpgzip.CompressGzip(mcpHandler)))

	return &http.Server{
		Addr:              applicationConfig.ServerBindAddress + ":" + applicationConfig.ServerPort,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
}

// registerFeatures offers every feature, one statement each. A new tool is an entry in the table of its feature, and a new
// feature is one statement here: no handler, no branch, because every tool takes the same way through the connector.
//
// **One thing the trading service offers is deliberately not here: its own chat assistant.** Relaying it would let one
// AI spend another AI's budget, with a token bill attached and nobody between them deciding it was worth it. The person
// can still use that assistant directly; what is removed is a model's ability to reach for it unprompted.
//
// Two rules hold for every tool. First, the description is written for the assistant and paid for in every conversation,
// so it says only what neither a refusal nor the answer will say; how to read an answer travels with it as a
// readingHint. Where each kind of explanation goes is in the README. Second, nothing repeats a rule the trading service
// enforces: the descriptions explain, they do not validate.
//
// The two longer waits, WaitTierLong and WaitTierBacktest, are deliberately longer than the trading service's own
// limits. It then answers or refuses first, rather than this connector cutting the request off and having it read as an
// outage worth another try.
func registerFeatures(
	server *mcp.Server,
	mux *http.ServeMux,
	toolHandler *apitool.Handler,
	connectorAuthorizationDeps connectorauthorization.Deps,
) {
	connectorauthorization.Register(mux, connectorAuthorizationDeps)
	health.Register(server, mux, health.Deps{ToolHandler: toolHandler})
	user.Register(server, user.Deps{ToolHandler: toolHandler})
	kcandle.Register(server, kcandle.Deps{ToolHandler: toolHandler})
	contractkcandle.Register(server, contractkcandle.Deps{
		ToolHandler: toolHandler,
		CondenseKCandleSeries: func(content string) string {
			return kcandle.NewKCandleSeriesResponseDomain(content).ToCondensedContent()
		},
	})
	contractmarketdata.Register(server, contractmarketdata.Deps{ToolHandler: toolHandler})
	tradingsymbol.Register(server, tradingsymbol.Deps{ToolHandler: toolHandler})
	watchlist.Register(server, watchlist.Deps{ToolHandler: toolHandler})
	indicator.Register(server, indicator.Deps{ToolHandler: toolHandler})
	chartdrawing.Register(server, chartdrawing.Deps{ToolHandler: toolHandler})
	strategyscript.Register(server, strategyscript.Deps{ToolHandler: toolHandler})
	tradingstrategy.Register(server, tradingstrategy.Deps{ToolHandler: toolHandler})
	backtest.Register(server, backtest.Deps{ToolHandler: toolHandler})
	strategybot.Register(server, strategybot.Deps{ToolHandler: toolHandler})
	symbolscreening.Register(server, symbolscreening.Deps{ToolHandler: toolHandler})
	tradejournal.Register(server, tradejournal.Deps{ToolHandler: toolHandler})
	telegramdelivery.Register(server, telegramdelivery.Deps{ToolHandler: toolHandler})
	binancetradingkey.Register(server, binancetradingkey.Deps{ToolHandler: toolHandler})
}
