package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

func TestNoAbilitySaysAutoOrderDoesNotPlaceOrdersYet(t *testing.T) {
	for _, apiTool := range newAssistant(t).Tools() {
		assert.NotContains(t, apiTool.Description, "還不會下單", apiTool.Name)
		for _, parameter := range apiTool.Parameters {
			assert.NotContains(t, parameter.Description, "還不會下單", apiTool.Name+" "+parameter.Name)
		}
	}
}

func TestReadingTheBinanceTradingKeyStatusAsksTheStatusViewOnly(t *testing.T) {
	ability := newAssistant(t).Tool(t, "trading_get_binance_trading_key_status")

	request, err := ability.RequestFrom(t, nil)

	require.NoError(t, err)
	assert.Equal(t, apitool.RequestVerbRead, request.Verb)
	assert.Equal(t, "/users/me/binance-trading-key/status", request.Path)
	assert.Empty(t, ability.Parameters)
}

func TestReadingTheBinanceTradingKeyStatusSaysHowToReportEachAnswer(t *testing.T) {
	description := newAssistant(t).Tool(t, "trading_get_binance_trading_key_status").Description

	for _, phrase := range []string{
		"configured", "可交易哪些市場",
		"絕不要請他把金鑰貼進對話",
		"configured 為 false 時只說「尚未設定」", "使用者自己到網頁的設定頁設定",
	} {
		assert.Contains(t, description, phrase)
	}
}

func TestNoAbilityWritesABinanceTradingKeyOrSwitchesAutoOrder(t *testing.T) {
	for _, apiTool := range newAssistant(t).Tools() {
		everyBoxFilledIn := map[string]json.RawMessage{}
		for _, parameter := range apiTool.Parameters {
			everyBoxFilledIn[parameter.Name] = json.RawMessage(`"7"`)
		}
		request, err := apiTool.RequestFrom(t, everyBoxFilledIn)
		require.NoError(t, err, apiTool.Name)

		assert.NotContains(t, request.Path, "/auto-order", apiTool.Name)
		if strings.HasPrefix(request.Path, "/users/me/binance-trading-key") {
			assert.Equal(t, apitool.RequestVerbRead, request.Verb, apiTool.Name)
			assert.Equal(t, "/users/me/binance-trading-key/status", request.Path, apiTool.Name)
		}
	}
}
