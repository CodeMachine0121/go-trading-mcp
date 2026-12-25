package strategyscript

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
func TestTools_WritingAStrategyScriptForwardsTheMarketKindOnlyWhenGiven(t *testing.T) {
	assistant := newAssistant(t)
	testCases := []struct {
		name          string
		toolName      string
		marketKind    string
		expectedInKey bool
	}{
		{name: "creating with the contract kind", toolName: "trading_create_strategy_script",
			marketKind: `"contractKCandle"`, expectedInKey: true},
		{name: "creating without a kind", toolName: "trading_create_strategy_script"},
		// The connector does not know which spellings exist; the trading service does.
		{name: "creating with an unknown kind", toolName: "trading_create_strategy_script",
			marketKind: `"options"`, expectedInKey: true},
		{name: "rewriting with the contract kind", toolName: "trading_update_strategy_script",
			marketKind: `"contractKCandle"`, expectedInKey: true},
		{name: "rewriting without a kind", toolName: "trading_update_strategy_script"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			filledIn := aStrategyScriptWrite()
			if testCase.marketKind != "" {
				filledIn["marketDataKind"] = json.RawMessage(testCase.marketKind)
			}

			request, err := assistant.RequestOf(t, testCase.toolName, filledIn)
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
func TestTools_TheMarketKindParameterSaysWhatLeavingItOutMeans(t *testing.T) {
	assistant := newAssistant(t)
	for _, toolName := range []string{"trading_create_strategy_script", "trading_update_strategy_script"} {
		t.Run(toolName, func(t *testing.T) {
			parameter, isDeclared := assistant.Tool(t, toolName).Parameter("marketDataKind")

			require.True(t, isDeclared)
			assert.False(t, parameter.IsRequired, "不說行情種類的舊寫法要照舊有效")
			assert.Equal(t, string(apitool.ToolParameterKindString), parameter.Kind)
			assert.Contains(t, parameter.Description, "建立後不得更換")
		})
	}

	// Leaving it out of a rewrite is not the same as choosing the default.
	assert.Contains(t, assistant.Tool(t, "trading_update_strategy_script").Description, "marketDataKind 不給時保留原本的")
}

// Every other parameter on a rewrite empties when left out; this one does not, and an
// assistant reading only the tool's own sentence would believe it does.
func TestTools_RewritingAStrategyScriptSaysTheKindIsKept(t *testing.T) {
	assert.Contains(t, newAssistant(t).Tool(t, "trading_update_strategy_script").Description,
		"整份改寫；只有 marketDataKind 不給時保留原本的，且不能更換")
}

// The script parameter tells the two entry points apart, because the one written for the
// other kind does not run.
func TestTools_TheScriptParameterTeachesBothEntryPoints(t *testing.T) {
	assistant := newAssistant(t)
	for _, toolName := range []string{"trading_create_strategy_script", "trading_update_strategy_script"} {
		t.Run(toolName, func(t *testing.T) {
			parameter, isDeclared := assistant.Tool(t, toolName).Parameter("script")

			require.True(t, isDeclared)
			assert.Contains(t, parameter.Description, "func Calculate(data []indicator.KCandle)")
			assert.Contains(t, parameter.Description, "吃合約行情的收 []indicator.ContractKCandle")
		})
	}
}

// Every figure a contract bar carries, by the name a script reads it under.
func TestTools_TheContractScriptNoteNamesEveryFigure(t *testing.T) {
	assistant := newAssistant(t)
	tool := assistant.Tool(t, "trading_create_strategy_script")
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
		assert.Contains(t, tool.Description, phrase)
	}
	assert.Contains(t, assistant.ParameterDescription(t, "trading_create_strategy_script", "script"), "吃合約行情的收 []indicator.ContractKCandle")
}

func TestTools_TheContractScriptNoteNamesTheFootprint(t *testing.T) {
	description := newAssistant(t).Tool(t, "trading_create_strategy_script").Description
	for _, phrase := range []string{
		"Footprint（PriceStep、由低到高的 Levels〔Price、BuyVolume、SellVolume、TradeCount〕、Delta、PointOfControl）",
		"**訂單流足跡**要宣告 kind 為 orderFlowPriceStep 的旋鈕才有",
	} {
		assert.Contains(t, description, phrase)
	}
	assert.NotContains(t, description, "每次現拿")
}

func TestTools_AnOrderFlowPriceStepIsForwardedUntouched(t *testing.T) {
	declared := `[{"name":"寬","kind":"orderFlowPriceStep","defaultValue":0.5}]`

	request, err := newAssistant(t).RequestOf(t, "trading_create_strategy_script", map[string]json.RawMessage{
		"name":           json.RawMessage(`"足跡"`),
		"script":         json.RawMessage(`"package main"`),
		"marketDataKind": json.RawMessage(`"contractKCandle"`),
		"parameters":     json.RawMessage(declared),
	})

	require.NoError(t, err)
	sentBody := map[string]json.RawMessage{}
	require.NoError(t, json.Unmarshal(request.Body, &sentBody))
	assert.JSONEq(t, declared, string(sentBody["parameters"]))
}
