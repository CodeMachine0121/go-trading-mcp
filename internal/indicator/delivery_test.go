package indicator

import (
	"encoding/json"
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

// aContractCalculation is one filled-in contract indicator calculation naming an
// existing strategy script.
func aContractCalculation() map[string]json.RawMessage {
	return map[string]json.RawMessage{
		"strategyScriptId":    json.RawMessage(`7`),
		"symbol":              json.RawMessage(`"BTCUSDT"`),
		"startTime":           json.RawMessage(`"2026-09-22T08:00:00Z"`),
		"endTime":             json.RawMessage(`"2026-09-23T08:00:00Z"`),
		"aggregationInterval": json.RawMessage(`"1h"`),
	}
}

// Naming a contract strategy script for one day of BTCUSDT asks the contract line's
// calculation, as whoever is signed in, with everything that was said.
func TestTools_TheContractIndicatorCalculationAsksTheContractLine(t *testing.T) {
	request, err := newAssistant(t).RequestOf(t, "trading_calculate_contract_indicator", aContractCalculation())

	require.NoError(t, err)
	assert.Equal(t, apitool.RequestVerbSubmit, request.Verb)
	assert.Equal(t, "/contract-indicator-calculations", request.Path)
	assert.JSONEq(t, `{
		"strategyScriptId": 7,
		"symbol": "BTCUSDT",
		"startTime": "2026-09-22T08:00:00Z",
		"endTime": "2026-09-23T08:00:00Z",
		"aggregationInterval": "1h"
	}`, string(request.Body))
}

// A script brought along goes out with its result type, its knobs and this time's
// settings of them, untouched.
func TestTools_TheContractIndicatorCalculationCarriesABroughtAlongScript(t *testing.T) {
	filledIn := aContractCalculation()
	delete(filledIn, "strategyScriptId")
	filledIn["script"] = json.RawMessage(`"package main"`)
	filledIn["resultType"] = json.RawMessage(`"float"`)
	filledIn["parameters"] = json.RawMessage(`[{"name":"期數","kind":"lookbackCount","defaultValue":20}]`)
	filledIn["parameterValues"] = json.RawMessage(`[{"name":"期數","value":12}]`)

	request, err := newAssistant(t).RequestOf(t, "trading_calculate_contract_indicator", filledIn)

	require.NoError(t, err)
	sentBody := map[string]json.RawMessage{}
	require.NoError(t, json.Unmarshal(request.Body, &sentBody))
	assert.JSONEq(t, `"package main"`, string(sentBody["script"]))
	assert.JSONEq(t, `"float"`, string(sentBody["resultType"]))
	assert.JSONEq(t, `[{"name":"期數","kind":"lookbackCount","defaultValue":20}]`, string(sentBody["parameters"]))
	assert.JSONEq(t, `[{"name":"期數","value":12}]`, string(sentBody["parameterValues"]))
}

// The trading service asks both calculations for the same body, so both declare the
// same parameters, required alike, and every one of them goes into the body. Apart from
// the symbol, word for word too — they are read out of one list.
func TestTools_BothIndicatorCalculationsTakeTheSameParameters(t *testing.T) {
	assistant := newAssistant(t)
	spot := assistant.Tool(t, "trading_calculate_indicator")
	contract := assistant.Tool(t, "trading_calculate_contract_indicator")

	require.Len(t, contract.Parameters, len(spot.Parameters))
	for _, spotParameter := range spot.Parameters {
		contractParameter, isDeclared := contract.Parameter(spotParameter.Name)

		require.True(t, isDeclared, "合約指標計算少了這一格：%s", spotParameter.Name)
		assert.Equal(t, spotParameter.IsRequired, contractParameter.IsRequired, spotParameter.Name)
		assert.Equal(t, spotParameter.Kind, contractParameter.Kind, spotParameter.Name)
		if spotParameter.Name != "symbol" {
			assert.Equal(t, spotParameter, contractParameter, "這一格應該讀自同一份清單：%s", spotParameter.Name)
		}
	}

	for _, toolName := range []string{"trading_calculate_indicator", "trading_calculate_contract_indicator"} {
		filledIn := assistant.EveryArgument()
		request, err := assistant.RequestOf(t, toolName, filledIn)
		require.NoError(t, err)

		sentBody := map[string]json.RawMessage{}
		require.NoError(t, json.Unmarshal(request.Body, &sentBody))
		assert.Empty(t, request.Query, toolName)
		for _, parameter := range assistant.Tool(t, toolName).Parameters {
			assert.Contains(t, sentBody, parameter.Name, "%s 的 %s 該在內文裡", toolName, parameter.Name)
		}
	}
}

// Without a contract, or without the start of the stretch, nothing leaves — and the
// answer names the parameter.
func TestTools_TheContractIndicatorCalculationStopsAMissingParameter(t *testing.T) {
	assistant := newAssistant(t)
	for _, leftOut := range []string{"symbol", "startTime"} {
		t.Run(leftOut, func(t *testing.T) {
			filledIn := aContractCalculation()
			delete(filledIn, leftOut)

			_, err := assistant.RequestOf(t, "trading_calculate_contract_indicator", filledIn)

			assert.ErrorIs(t, err, apitool.ErrRequiredArgumentMissing)
			assert.ErrorContains(t, err, leftOut)
		})
	}
}

// What will get a contract calculation refused, said before it is sent.
func TestTools_TheContractIndicatorCalculationSaysWhatWillGetItRefused(t *testing.T) {
	description := newAssistant(t).Tool(t, "trading_calculate_contract_indicator").Description

	assert.Contains(t, description, "現貨的用 trading_calculate_indicator")
	assert.Contains(t, description, "算式須收 []indicator.ContractKCandle")
	assert.Contains(t, description, "走完的格子不夠算時會被拒絕並說出可用根數")
	assert.Contains(t, description, "先用 trading_backfill_contract_k_candles 補")
}

// The spot calculation refuses a contract strategy script, and says where it goes.
func TestTools_TheSpotCalculationSaysAContractScriptIsRefused(t *testing.T) {
	description := newAssistant(t).Tool(t, "trading_calculate_indicator").Description

	assert.Contains(t, description, "用算式算一次**現貨**指標")
	assert.Contains(t, description, "合約的用 trading_calculate_contract_indicator")
}

// Everything else about the spot calculation is as it was: the same address, the same
// parameters, the same ones required.
func TestTools_TheSpotCalculationStillAsksWhereItAlwaysDid(t *testing.T) {
	assistant := newAssistant(t)
	spot := assistant.Tool(t, "trading_calculate_indicator")

	type parameterShape struct {
		kind       apitool.ToolParameterKind
		isRequired bool
	}
	shapePerParameterNames := map[string]parameterShape{}
	for _, parameter := range spot.Parameters {
		shapePerParameterNames[parameter.Name] = parameterShape{kind: apitool.ToolParameterKind(parameter.Kind), isRequired: parameter.IsRequired}
	}
	assert.Equal(t, map[string]parameterShape{
		"strategyScriptId":    {apitool.ToolParameterKindInteger, false},
		"symbol":              {apitool.ToolParameterKindString, true},
		"startTime":           {apitool.ToolParameterKindString, true},
		"endTime":             {apitool.ToolParameterKindString, false},
		"aggregationInterval": {apitool.ToolParameterKindString, false},
		"script":              {apitool.ToolParameterKindString, false},
		"resultType":          {apitool.ToolParameterKindString, false},
		"parameters":          {apitool.ToolParameterKindArray, false},
		"parameterValues":     {apitool.ToolParameterKindArray, false},
	}, shapePerParameterNames)

	symbol, isDeclared := spot.Parameter("symbol")
	require.True(t, isDeclared)
	assert.Equal(t, "交易標的", symbol.Description)

	filledIn := aContractCalculation()
	request, err := assistant.RequestOf(t, "trading_calculate_indicator", filledIn)
	require.NoError(t, err)
	assert.Equal(t, apitool.RequestVerbSubmit, request.Verb)
	assert.Equal(t, "/indicator-calculations", request.Path)
}

func TestTools_BothIndicatorCalculationsSayEitherUsageCalculates(t *testing.T) {
	assistant := newAssistant(t)
	for _, toolName := range []string{"trading_calculate_indicator", "trading_calculate_contract_indicator"} {
		t.Run(toolName, func(t *testing.T) {
			strategyScriptID, _ := assistant.Tool(t, toolName).Parameter("strategyScriptId")

			assert.Contains(t, strategyScriptID.Description, "兩種用途都能算")
		})
	}
}
