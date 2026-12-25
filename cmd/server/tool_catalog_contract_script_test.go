package main

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

// aStrategyScriptWrite is everything writing a strategy script requires, and nothing
// else, so each test adds only the parameter it is about.
func aStrategyScriptWrite() map[string]json.RawMessage {
	return map[string]json.RawMessage{
		"id":     json.RawMessage(`"7"`),
		"name":   json.RawMessage(`"資金費率觀察"`),
		"script": json.RawMessage(`"package main"`),
	}
}

// The kind goes out exactly as it was said, and only when it was said. A blank that
// left here as a kind would be the connector deciding the trading service's default
// for it — and on a rewrite that default is "keep", which no spelling can say.
func TestWritingAStrategyScriptForwardsTheMarketKindOnlyWhenGiven(t *testing.T) {
	assistant := newAssistant(t)
	testCases := []struct {
		name          string
		abilityName   string
		marketKind    string
		expectedInKey bool
	}{
		{name: "建立時說合約行情", abilityName: "trading_create_strategy_script",
			marketKind: `"contractKCandle"`, expectedInKey: true},
		{name: "建立時沒說", abilityName: "trading_create_strategy_script"},
		// The connector does not know which spellings exist; the trading service does.
		{name: "建立時說一種不認得的", abilityName: "trading_create_strategy_script",
			marketKind: `"options"`, expectedInKey: true},
		{name: "修改時照抄合約行情", abilityName: "trading_update_strategy_script",
			marketKind: `"contractKCandle"`, expectedInKey: true},
		{name: "修改時沒提", abilityName: "trading_update_strategy_script"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			filledIn := aStrategyScriptWrite()
			if testCase.marketKind != "" {
				filledIn["marketDataKind"] = json.RawMessage(testCase.marketKind)
			}

			request, err := assistant.RequestOf(t, testCase.abilityName, filledIn)
			require.NoError(t, err)

			sentBody := map[string]json.RawMessage{}
			require.NoError(t, json.Unmarshal(request.Body, &sentBody))
			sentKind, isSent := sentBody["marketDataKind"]
			assert.Equal(t, testCase.expectedInKey, isSent)
			if testCase.expectedInKey {
				assert.JSONEq(t, testCase.marketKind, string(sentKind))
			}
			// The rest of the script still goes out, so this is not passing on an
			// empty body.
			assert.JSONEq(t, `"資金費率觀察"`, string(sentBody["name"]))
		})
	}
}

// Both writing tools take the kind, and both meanings of leaving it out are said, as
// are the only two kinds there are.
func TestTheMarketKindBoxSaysWhatLeavingItOutMeans(t *testing.T) {
	assistant := newAssistant(t)
	for _, abilityName := range []string{"trading_create_strategy_script", "trading_update_strategy_script"} {
		t.Run(abilityName, func(t *testing.T) {
			box, isDeclared := assistant.Tool(t, abilityName).Parameter("marketDataKind")

			require.True(t, isDeclared)
			assert.False(t, box.IsRequired, "不說行情種類的舊寫法要照舊有效")
			assert.Equal(t, string(apitool.ToolParameterKindString), box.Kind)
			assert.Contains(t, box.Description, "建立後不得更換")
		})
	}

	// Exactly two, and what leaving it out means, said once for every tool that takes it.
	assert.Contains(t, serverInstructions(t), "marketDataKind：kCandle（現貨 K 線，建立時的預設）或 contractKCandle（永續合約）")
	assert.Contains(t, assistant.Tool(t, "trading_update_strategy_script").Description, "marketDataKind 不給時保留原本的")
}

// Every other parameter on a rewrite empties when left out; this one does not, and an
// assistant reading only the tool's own sentence would believe it does.
func TestRewritingAStrategyScriptSaysTheKindIsKept(t *testing.T) {
	assert.Contains(t, newAssistant(t).Tool(t, "trading_update_strategy_script").Description,
		"整份改寫；只有 marketDataKind 不給時保留原本的，且不能更換")
	assert.Contains(t, serverInstructions(t), "沒帶到的會變空，先讀出原樣帶回再改")
}

// The script parameter tells the two entry points apart, because the one written for the
// other kind does not run.
func TestTheScriptBoxTeachesBothEntryPoints(t *testing.T) {
	assistant := newAssistant(t)
	for _, abilityName := range []string{"trading_create_strategy_script", "trading_update_strategy_script"} {
		t.Run(abilityName, func(t *testing.T) {
			box, isDeclared := assistant.Tool(t, abilityName).Parameter("script")

			require.True(t, isDeclared)
			assert.Contains(t, box.Description, "func Calculate(data []indicator.KCandle)")
			assert.Contains(t, box.Description, "吃合約行情的收 []indicator.ContractKCandle")
		})
	}
}

// Every figure a contract bar carries, by the name a script reads it under.
func TestTheContractScriptNoteNamesEveryFigure(t *testing.T) {
	assistant := newAssistant(t)
	ability := assistant.Tool(t, "trading_create_strategy_script")
	for _, phrase := range []string{
		// The spot figures, under the same names.
		"現貨 K 線有的每一項都有且同名",
		"Symbol、OpenTimeUnixSeconds、Open、High、Low、Close、Volume、QuoteVolume、TakerBuyBaseVolume、TakerBuyQuoteVolume",
		// And what is added.
		"TradeCount", "Mark、Index、PremiumIndex（各含 Open／High／Low／Close）",
		"OpenInterest、OpenInterestValue", "AccountLongShare、AccountShortShare、AccountLongShortRatio",
		"TopTraderPositionLongShare、TopTraderPositionShortShare、TopTraderPositionLongShortRatio",
		// A missing value is a zero, and older statistics can be fetched.
		"沒有值一律是零，分不出「沒錄到」與「真的是零」",
		"較早的持倉統計用 trading_sync_contract_k_candle_history 補",
		// A carried rate is not a payment.
		"FundingRate（延續上次結算）與 FundingSettledInBar（為真那一格才真的收付）",
	} {
		assert.Contains(t, ability.Description, phrase)
	}
	assert.Contains(t, assistant.ParameterDescription(t, "trading_create_strategy_script", "script"), "吃合約行情的收 []indicator.ContractKCandle")
}

// Where a contract script can go — a contract bot included — said before the assistant
// takes it there, and never rewritten into a spot one to fit a spot bot.
func TestTheContractScriptNoteSaysWhereItCanGo(t *testing.T) {
	assistant := newAssistant(t)
	assert.Contains(t, assistant.Tool(t, "trading_calculate_contract_indicator").Description, "算式須收 []indicator.ContractKCandle")
	assert.Contains(t, assistant.Tool(t, "trading_backtest_contract_strategy_script").Description, "一支吃合約行情的策略腳本")
	assert.Contains(t, assistant.Tool(t, "trading_create_trading_strategy").Description, "吃合約行情的掛合約機器人")

	description := assistant.Tool(t, "trading_create_strategy_script").Description
	assert.Contains(t, description, "使用者要的是合約腳本時，不要改寫成吃 K 線的去湊")
	// The old sentences would now turn a person away from things that work.
	for _, definition := range assistant.Tools() {
		for _, outdated := range []string{
			"持倉統計只留三十天", "重演、交易策略、策略機器人還不能用它", "策略機器人目前只跑 K 線", "直接告訴他目前做不到",
		} {
			assert.NotContains(t, definition.Description, outdated, definition.Name)
		}
	}
}

// The shape of a contract bar is taught in one place only, and every other tool that has
// the assistant write or run a contract script points there: two wordings of one shape get
// a script that fits only one of them.
func TestTheContractScriptShapeIsTaughtOnceInBothPlaces(t *testing.T) {
	assistant := newAssistant(t)
	for _, definition := range assistant.Tools() {
		if definition.Name != "trading_create_strategy_script" {
			assert.NotContains(t, definition.Description, "FundingSettledInBar", definition.Name)
		}
	}
	assert.Contains(t, assistant.Tool(t, "trading_create_strategy_script").Description, "FundingSettledInBar")
	assert.Contains(t, assistant.Tool(t, "trading_update_strategy_script").Description, "合約行情的欄位見 trading_create_strategy_script")
	assert.Contains(t, assistant.Tool(t, "trading_calculate_contract_indicator").Description, "算式須收 []indicator.ContractKCandle")
}

// The kind decides which calculation a script can be handed to, so what it means is said
// before any script is read.
func TestEveryStrategyScriptReadSaysItCarriesTheKind(t *testing.T) {
	// The answers carry marketDataKind on every script, so the word is explained once.
	assert.Contains(t, serverInstructions(t), "marketDataKind：kCandle（現貨 K 線，建立時的預設）或 contractKCandle（永續合約）")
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
func TestTheContractIndicatorCalculationAsksTheContractLine(t *testing.T) {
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
func TestTheContractIndicatorCalculationCarriesABroughtAlongScript(t *testing.T) {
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
func TestBothIndicatorCalculationsTakeTheSameBoxes(t *testing.T) {
	assistant := newAssistant(t)
	spot := assistant.Tool(t, "trading_calculate_indicator")
	contract := assistant.Tool(t, "trading_calculate_contract_indicator")

	require.Len(t, contract.Parameters, len(spot.Parameters))
	for _, spotBox := range spot.Parameters {
		contractBox, isDeclared := contract.Parameter(spotBox.Name)

		require.True(t, isDeclared, "合約指標計算少了這一格：%s", spotBox.Name)
		assert.Equal(t, spotBox.IsRequired, contractBox.IsRequired, spotBox.Name)
		assert.Equal(t, spotBox.Kind, contractBox.Kind, spotBox.Name)
		if spotBox.Name != "symbol" {
			assert.Equal(t, spotBox, contractBox, "這一格應該讀自同一份清單：%s", spotBox.Name)
		}
	}

	for _, abilityName := range []string{"trading_calculate_indicator", "trading_calculate_contract_indicator"} {
		filledIn := assistant.EveryArgument()
		request, err := assistant.RequestOf(t, abilityName, filledIn)
		require.NoError(t, err)

		sentBody := map[string]json.RawMessage{}
		require.NoError(t, json.Unmarshal(request.Body, &sentBody))
		assert.Empty(t, request.Query, abilityName)
		for _, box := range assistant.Tool(t, abilityName).Parameters {
			assert.Contains(t, sentBody, box.Name, "%s 的 %s 該在內文裡", abilityName, box.Name)
		}
	}
}

// Without a contract, or without the start of the stretch, nothing leaves — and the
// answer names the parameter.
func TestTheContractIndicatorCalculationStopsAMissingBox(t *testing.T) {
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
func TestTheContractIndicatorCalculationSaysWhatWillGetItRefused(t *testing.T) {
	description := newAssistant(t).Tool(t, "trading_calculate_contract_indicator").Description

	assert.Contains(t, description, "現貨的用 trading_calculate_indicator")
	assert.Contains(t, description, "算式須收 []indicator.ContractKCandle")
	assert.Contains(t, description, "走完的格子不夠算時會被拒絕並說出可用根數")
	assert.Contains(t, description, "先用 trading_backfill_contract_k_candles 補")
}

// The spot calculation refuses a contract strategy script, and says where it goes.
func TestTheSpotCalculationSaysAContractScriptIsRefused(t *testing.T) {
	description := newAssistant(t).Tool(t, "trading_calculate_indicator").Description

	assert.Contains(t, description, "用算式算一次**現貨**指標")
	assert.Contains(t, description, "合約的用 trading_calculate_contract_indicator")
}

// Everything else about the spot calculation is as it was: the same address, the same
// parameters, the same ones required.
func TestTheSpotCalculationStillAsksWhereItAlwaysDid(t *testing.T) {
	assistant := newAssistant(t)
	spot := assistant.Tool(t, "trading_calculate_indicator")

	type boxShape struct {
		kind       apitool.ToolParameterKind
		isRequired bool
	}
	shapePerBoxNames := map[string]boxShape{}
	for _, box := range spot.Parameters {
		shapePerBoxNames[box.Name] = boxShape{kind: apitool.ToolParameterKind(box.Kind), isRequired: box.IsRequired}
	}
	assert.Equal(t, map[string]boxShape{
		"strategyScriptId":    {apitool.ToolParameterKindInteger, false},
		"symbol":              {apitool.ToolParameterKindString, true},
		"startTime":           {apitool.ToolParameterKindString, true},
		"endTime":             {apitool.ToolParameterKindString, false},
		"aggregationInterval": {apitool.ToolParameterKindString, false},
		"script":              {apitool.ToolParameterKindString, false},
		"resultType":          {apitool.ToolParameterKindString, false},
		"parameters":          {apitool.ToolParameterKindArray, false},
		"parameterValues":     {apitool.ToolParameterKindArray, false},
	}, shapePerBoxNames)

	symbol, isDeclared := spot.Parameter("symbol")
	require.True(t, isDeclared)
	assert.Equal(t, "交易標的", symbol.Description)

	filledIn := aContractCalculation()
	request, err := assistant.RequestOf(t, "trading_calculate_indicator", filledIn)
	require.NoError(t, err)
	assert.Equal(t, apitool.RequestVerbSubmit, request.Verb)
	assert.Equal(t, "/indicator-calculations", request.Path)
}
