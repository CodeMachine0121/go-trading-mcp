package main

import (
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

const resourceMetadataPath = "/.well-known/oauth-protected-resource"

// serverSettings is everything about this connector that differs between one machine and another. Every setting has a
// default, so the connector runs without a .env file.
type serverSettings struct {
	ServerBindAddress            string
	ServerPort                   string
	MCPPath                      string
	PublicBaseURL                string
	TradingServiceBaseURL        string
	TradingServicePublicURL      string
	TradingServiceRequestTimeout time.Duration
	// TradingServiceLongRequestTimeout is for the tools whose work is done while the caller waits: calculating an
	// indicator, running a bot now, adding to a watchlist and filling in history. It must outlast the trading service's
	// own limits, the longest of which is 180 seconds for a script or order flow.
	TradingServiceLongRequestTimeout time.Duration
	// TradingServiceBacktestTimeout is for comparing on the spot, and for looking at a run with a wait. It must outlast
	// the trading service's own limits.
	TradingServiceBacktestTimeout time.Duration
	LiveUpdateWaitLimit           time.Duration
}

// newServerSettings reads the environment variables.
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

// ProtectedResourceURL is the public address of the MCP endpoint. It is built from the settings and not from the
// request, because Traefik changes the scheme on the way in.
func (s serverSettings) ProtectedResourceURL() string {
	return s.PublicBaseURL + s.MCPPath
}

// ResourceMetadataURL is where a client reads how to obtain an authorization.
func (s serverSettings) ResourceMetadataURL() string {
	return s.PublicBaseURL + resourceMetadataPath + s.MCPPath
}

// WaitLimits is how long each tier of the slow tools waits.
func (s serverSettings) WaitLimits() apitool.WaitLimitsVo {
	return apitool.WaitLimitsVo{
		Long:       s.TradingServiceLongRequestTimeout,
		Backtest:   s.TradingServiceBacktestTimeout,
		LiveUpdate: s.LiveUpdateWaitLimit,
	}
}

func textWithDefault(name string, fallback string) string {
	declared := os.Getenv(name)
	if declared == "" {
		return fallback
	}

	return declared
}

// wholeNumberWithDefault falls back for a value that cannot be read or used, instead of refusing to start: a typo in
// one wait limit should not take the whole connector down.
func wholeNumberWithDefault(name string, fallback int) int {
	declared := os.Getenv(name)
	if declared == "" {
		return fallback
	}

	wholeNumber, err := strconv.Atoi(declared)
	if err != nil || wholeNumber <= 0 {
		return fallback
	}

	return wholeNumber
}
