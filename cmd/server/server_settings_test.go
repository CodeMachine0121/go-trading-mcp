package main

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestServerSettings_TheConnectorRunsWithNoSettingsAtAll(t *testing.T) {
	settings := newServerSettings()

	assert.Equal(t, "8090", settings.ServerPort)
	assert.Equal(t, "/mcp", settings.MCPPath)
	assert.Equal(t, "http://localhost:8080", settings.TradingServiceBaseURL)
	assert.Equal(t, "http://localhost:8080", settings.TradingServicePublicURL)
	assert.Equal(t, "http://localhost:8090/mcp", settings.ProtectedResourceURL())
	assert.Equal(t, "http://localhost:8090/.well-known/oauth-protected-resource/mcp",
		settings.ResourceMetadataURL())
	assert.Equal(t, 30*time.Second, settings.TradingServiceRequestTimeout)
	assert.Equal(t, 210*time.Second, settings.TradingServiceLongRequestTimeout)
	assert.Equal(t, 300*time.Second, settings.TradingServiceBacktestTimeout)
	assert.Equal(t, 10*time.Second, settings.LiveUpdateWaitLimit)
}

func TestServerSettings_ASettingThatWasActuallySaidIsUsed(t *testing.T) {
	t.Setenv("TRADING_SERVICE_BASE_URL", "http://trading.internal:9000")
	t.Setenv("SERVER_PORT", "9999")
	t.Setenv("LIVE_UPDATE_WAIT_LIMIT_SECONDS", "3")
	t.Setenv("TRADING_SERVICE_REPLAY_TIMEOUT_SECONDS", "400")
	t.Setenv("TRADING_SERVICE_LONG_REQUEST_TIMEOUT_SECONDS", "250")

	settings := newServerSettings()

	assert.Equal(t, "http://trading.internal:9000", settings.TradingServiceBaseURL)
	assert.Equal(t, "9999", settings.ServerPort)
	assert.Equal(t, 3*time.Second, settings.LiveUpdateWaitLimit)
	assert.Equal(t, 400*time.Second, settings.TradingServiceBacktestTimeout)
	assert.Equal(t, 250*time.Second, settings.TradingServiceLongRequestTimeout)
}

func TestServerSettings_ATimingThatMakesNoSenseFallsBackRatherThanStoppingTheConnector(t *testing.T) {
	testCases := []struct {
		name     string
		declared string
	}{
		{"not a number", "十秒"},
		{"zero", "0"},
		{"a negative number", "-5"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Setenv("LIVE_UPDATE_WAIT_LIMIT_SECONDS", testCase.declared)

			assert.Equal(t, 10*time.Second, newServerSettings().LiveUpdateWaitLimit,
				"一個打錯的時間不該讓整個外掛起不來")
		})
	}
}

func TestServerSettings_TheConnectorOnlyListensOnLoopbackUnlessTheOperatorSaysOtherwise(t *testing.T) {
	assert.Equal(t, "127.0.0.1", newServerSettings().ServerBindAddress)
}

func TestServerSettings_ThePublicAddressesComeFromConfigurationWithoutATrailingSlash(t *testing.T) {
	t.Setenv("PUBLIC_BASE_URL", "https://trading-mcp.example.com/")
	t.Setenv("TRADING_SERVICE_PUBLIC_URL", "https://trading-api.example.com/")
	t.Setenv("MCP_PATH", "/connector")

	settings := newServerSettings()

	assert.Equal(t, "https://trading-mcp.example.com/connector", settings.ProtectedResourceURL())
	assert.Equal(t, "https://trading-mcp.example.com/.well-known/oauth-protected-resource/connector",
		settings.ResourceMetadataURL())
	assert.Equal(t, "https://trading-api.example.com", settings.TradingServicePublicURL)
}

func TestServerSettings_OpeningItUpIsPossibleButHasToBeSaidOutLoud(t *testing.T) {
	t.Setenv("SERVER_BIND_ADDRESS", "0.0.0.0")

	assert.Equal(t, "0.0.0.0", newServerSettings().ServerBindAddress)
}
