package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

func TestToolCatalog_NoToolSaysAutoOrderDoesNotPlaceOrdersYet(t *testing.T) {
	for _, apiTool := range newAssistant(t).Tools() {
		assert.NotContains(t, apiTool.Description, "還不會下單", apiTool.Name)
		for _, parameter := range apiTool.Parameters {
			assert.NotContains(t, parameter.Description, "還不會下單", apiTool.Name+" "+parameter.Name)
		}
	}
}

func TestToolCatalog_NoToolWritesABinanceTradingKeyOrSwitchesAutoOrder(t *testing.T) {
	for _, apiTool := range newAssistant(t).Tools() {
		everyParameterFilledIn := map[string]json.RawMessage{}
		for _, parameter := range apiTool.Parameters {
			everyParameterFilledIn[parameter.Name] = json.RawMessage(`"7"`)
		}
		request, err := apiTool.RequestFrom(t, everyParameterFilledIn)
		require.NoError(t, err, apiTool.Name)

		assert.NotContains(t, request.Path, "/auto-order", apiTool.Name)
		if strings.HasPrefix(request.Path, "/users/me/binance-trading-key") {
			assert.Equal(t, apitool.RequestVerbRead, request.Verb, apiTool.Name)
			assert.Equal(t, "/users/me/binance-trading-key/status", request.Path, apiTool.Name)
		}
	}
}
