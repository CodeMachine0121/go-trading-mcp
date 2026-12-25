package main

import (
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

const resourceMetadataPath = "/.well-known/oauth-protected-resource"

// serverSettings is everything about this connector that differs between one
// machine and another.
//
// Every setting has a default, so the connector runs with no `.env` at all. The one
// that matters is the trading service's address: point it at the wrong place and
// nothing here works, which is why it is first.
type serverSettings struct {
	ServerBindAddress            string
	ServerPort                   string
	MCPPath                      string
	PublicBaseURL                string
	TradingServiceBaseURL        string
	TradingServicePublicURL      string
	TradingServiceRequestTimeout time.Duration
	// TradingServiceLongRequestTimeout covers the long synchronous abilities (indicator
	// calculation, run-a-bot-now, watchlist adds, manual backfills); it must outlast the
	// trading service's own limits (script/order-flow download 180s, one bot round 120s).
	TradingServiceLongRequestTimeout time.Duration
	// TradingServiceBacktestTimeout covers the on-the-spot comparisons and a run looked at with a wait; it must outlast the trading service's own limits.
	TradingServiceBacktestTimeout time.Duration
	LiveUpdateWaitLimit           time.Duration
}

// newServerSettings reads the environment.
func newServerSettings() serverSettings {
	return serverSettings{
		ServerBindAddress:     textWithDefault("SERVER_BIND_ADDRESS", "127.0.0.1"),
		ServerPort:            textWithDefault("SERVER_PORT", "8090"),
		MCPPath:               textWithDefault("MCP_PATH", "/mcp"),
		PublicBaseURL:         strings.TrimSuffix(textWithDefault("PUBLIC_BASE_URL", "http://localhost:8090"), "/"),
		TradingServiceBaseURL: textWithDefault("TRADING_SERVICE_BASE_URL", "http://localhost:8080"),
		TradingServicePublicURL: strings.TrimSuffix(
			textWithDefault("TRADING_SERVICE_PUBLIC_URL", "http://localhost:8080"), "/"),
		TradingServiceRequestTimeout: time.Duration(
			wholeNumberWithDefault("TRADING_SERVICE_REQUEST_TIMEOUT_SECONDS", 30)) * time.Second,
		TradingServiceLongRequestTimeout: time.Duration(
			wholeNumberWithDefault("TRADING_SERVICE_LONG_REQUEST_TIMEOUT_SECONDS", 210)) * time.Second,
		TradingServiceBacktestTimeout: time.Duration(
			wholeNumberWithDefault("TRADING_SERVICE_REPLAY_TIMEOUT_SECONDS", 300)) * time.Second,
		LiveUpdateWaitLimit: time.Duration(
			wholeNumberWithDefault("LIVE_UPDATE_WAIT_LIMIT_SECONDS", 10)) * time.Second,
	}
}

// Configured rather than derived: Traefik rewrites the scheme.
func (settings serverSettings) ProtectedResourceURL() string {
	return settings.PublicBaseURL + settings.MCPPath
}

func (settings serverSettings) ResourceMetadataURL() string {
	return settings.PublicBaseURL + resourceMetadataPath + settings.MCPPath
}

// WaitLimits is how long each tier of the slow tools waits.
func (settings serverSettings) WaitLimits() apitool.WaitLimitsVo {
	return apitool.WaitLimitsVo{
		Long:       settings.TradingServiceLongRequestTimeout,
		Backtest:   settings.TradingServiceBacktestTimeout,
		LiveUpdate: settings.LiveUpdateWaitLimit,
	}
}

func textWithDefault(name string, fallback string) string {
	declared := os.Getenv(name)
	if declared == "" {
		return fallback
	}

	return declared
}

// wholeNumberWithDefault reads a number, and treats an unreadable or unusable one as
// not having been said at all.
//
// Falling back rather than refusing to start is the right trade for a personal tool:
// a typo in one timing should not take the whole connector down, and every one of
// these has a default that works.
func wholeNumberWithDefault(name string, fallback int) int {
	declared := os.Getenv(name)
	if declared == "" {
		return fallback
	}

	wholeNumber, parseError := strconv.Atoi(declared)
	if parseError != nil || wholeNumber <= 0 {
		return fallback
	}

	return wholeNumber
}
