package contractkcandle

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
		Register(server, Deps{ToolHandler: toolHandler, CondenseKCandleSeries: func(content string) string { return content }})
	})
}

func TestRegister_NeedsTheRuleForALongSeries(t *testing.T) {
	tests := []struct {
		name      string
		condense  func(content string) string
		isRefused bool
	}{
		{name: "without the rule nothing is offered", condense: nil, isRefused: true},
		{name: "with the rule the tools are offered", condense: func(content string) string { return content }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			register := func() {
				Register(mcp.NewServer(&mcp.Implementation{Name: "connector", Version: "test"}, nil), Deps{
					ToolHandler:           apitool.NewHandler(apitool.NewAPIToolUseCase(nil, apitool.WaitLimitsVo{})),
					CondenseKCandleSeries: tt.condense,
				})
			}

			if tt.isRefused {
				assert.PanicsWithValue(t, "contractkcandle: Deps.CondenseKCandleSeries is missing", register)
				return
			}
			assert.NotPanics(t, register)
		})
	}
}

// A contract peek names the contract it looks at; without one there is nothing to ask.
func TestTools_PeekingAtAContractNeedsTheContractNamed(t *testing.T) {
	symbol, isDeclared := newAssistant(t).Tool(t, "trading_peek_live_contract_k_candle").Parameter("symbol")

	require.True(t, isDeclared)
	assert.True(t, symbol.IsRequired)
}

// What the assistant reads before it peeks: which market this is, what the figures
// are, what each status asks of it, and what gets it refused.
func TestTools_PeekingAtAContractSaysWhatItShowsAndWhatGetsItRefused(t *testing.T) {
	description := newAssistant(t).Tool(t, "trading_peek_live_contract_k_candle").Description

	for _, phrase := range []string{
		// Its own market, apart from spot.
		"**永續合約**",
		// Last price, not mark.
		"最新價，不含標記價格",
		// The three statuses, and what each asks of the assistant.
		"forming（還在走）", "closed（走完了，一分鐘內存入）", "stalled（重連中，等一下就好）",
		// Watched contracts only.
		"只看得到合約追蹤名單上的",
		// A quiet wait is an answer.
		"等滿沒有更新是正常結果",
	} {
		assert.Contains(t, description, phrase)
	}
	assert.NotContains(t, description, "unavailable")
	assert.NotContains(t, description, "marketClosed")
}

// contractCandleFigureNames are every figure a contract candle carries.
var contractCandleFigureNames = []string{
	"open", "high", "low", "close", "volume", "quoteVolume", "takerBuyBaseVolume", "takerBuyQuoteVolume",
	"tradeCount", "markOpen", "markHigh", "markLow", "markClose",
	"indexOpen", "indexHigh", "indexLow", "indexClose",
	"premiumIndexOpen", "premiumIndexHigh", "premiumIndexLow", "premiumIndexClose",
}

// Writing a contract candle asks for every figure, the three price lines included: a
// contract candle missing any of them is refused, and an optional parameter is one an
// assistant leaves out.
func TestTools_WritingAContractCandleAsksForEveryFigure(t *testing.T) {
	assistant := newAssistant(t)
	for _, toolName := range []string{"trading_create_contract_k_candle", "trading_update_contract_k_candle"} {
		t.Run(toolName, func(t *testing.T) {
			tool := assistant.Tool(t, toolName)
			for _, parameterName := range contractCandleFigureNames {
				parameter, isDeclared := tool.Parameter(parameterName)

				require.True(t, isDeclared, parameterName)
				assert.True(t, parameter.IsRequired, "合約 K 線每一項都必填：%s", parameterName)
			}
		})
	}
}

func filledInContractCandle() map[string]json.RawMessage {
	filledIn := map[string]json.RawMessage{
		"symbol":   json.RawMessage(`"BTCUSDT"`),
		"openTime": json.RawMessage(`"2026-09-23T08:00:00Z"`),
	}
	for _, figureName := range contractCandleFigureNames {
		filledIn[figureName] = json.RawMessage(`"1"`)
	}
	filledIn["tradeCount"] = json.RawMessage(`0`)
	filledIn["premiumIndexClose"] = json.RawMessage(`"-0.0005"`)

	return filledIn
}

// A filled-in contract candle leaves the connector whole: the negative premium and a
// trade count of zero go out as they were given.
func TestTools_AWrittenContractCandleCarriesItsPriceLines(t *testing.T) {
	request, err := newAssistant(t).RequestOf(t, "trading_create_contract_k_candle", filledInContractCandle())

	require.NoError(t, err)
	assert.Equal(t, "/contract-k-candles", request.Path)
	assert.Contains(t, string(request.Body), `"premiumIndexClose":"-0.0005"`)
	assert.Contains(t, string(request.Body), `"tradeCount":0`)
	for _, figureName := range contractCandleFigureNames {
		assert.Contains(t, string(request.Body), `"`+figureName+`":`)
	}
}

// A line left out never reaches the trading service: the connector stops it and says
// which parameter is missing.
func TestTools_AContractCandleMissingALineNeverLeavesTheConnector(t *testing.T) {
	assistant := newAssistant(t)
	testCases := []struct {
		toolName string
		leftOut  string
	}{
		{toolName: "trading_create_contract_k_candle", leftOut: "indexOpen"},
		{toolName: "trading_update_contract_k_candle", leftOut: "premiumIndexClose"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.toolName, func(t *testing.T) {
			filledIn := filledInContractCandle()
			delete(filledIn, testCase.leftOut)

			_, err := assistant.RequestOf(t, testCase.toolName, filledIn)

			assert.ErrorContains(t, err, testCase.leftOut)
		})
	}
}

// The series takes the spot series' two ways of asking for an interval, and hands
// on whichever one was given.
func TestTools_TheContractSeriesAsksForAnIntervalTheWayTheSpotOneDoes(t *testing.T) {
	assistant := newAssistant(t)
	request, err := assistant.RequestOf(t, "trading_get_contract_k_candle_series", map[string]json.RawMessage{
		"symbol":                 json.RawMessage(`"BTCUSDT"`),
		"startTime":              json.RawMessage(`"2026-09-16T00:00:00Z"`),
		"endTime":                json.RawMessage(`"2026-09-23T00:00:00Z"`),
		"displayableCandleCount": json.RawMessage(`100`),
	})

	require.NoError(t, err)
	assert.Equal(t, "100", request.Query["displayableCandleCount"])
	for _, parameterName := range []string{"interval", "displayableCandleCount"} {
		parameter, isDeclared := assistant.Tool(t, "trading_get_contract_k_candle_series").Parameter(parameterName)
		require.True(t, isDeclared, parameterName)
		assert.False(t, parameter.IsRequired, "兩種說法都不給時由系統挑，所以兩格都不是必填：%s", parameterName)
	}
}

// Every contract tool that reads data says what will get it refused, so an
// assistant learns it before sending rather than by being refused.
func TestTools_EveryContractReadSaysWhatWillGetItRefused(t *testing.T) {
	assistant := newAssistant(t)
	// A refusal names its own limit, so the general rule is said once; what the refusal
	// cannot say is which other tool takes the longer range.
	assert.Contains(t, assistant.Tool(t, "trading_list_contract_k_candles").Description,
		"長區間改用 trading_get_contract_k_candle_series")
	assert.Contains(t, assistant.Tool(t, "trading_get_contract_k_candle_series").Description,
		"超過 200 根只留最新 200 根")
}

// A contract history sync now fills in position statistics too, and asks for nothing
// more to do it: the same two parameters, the same lookback for both.
func TestTools_SyncingAContractHistoryStillAsksForOnlyTheSymbolAndTheLookback(t *testing.T) {
	assistant := newAssistant(t)
	tool := assistant.Tool(t, "trading_sync_contract_k_candle_history")

	parameters := map[string]bool{}
	for _, parameter := range tool.Parameters {
		parameters[parameter.Name] = parameter.IsRequired
	}

	assert.Equal(t, map[string]bool{"symbol": true, "lookbackDays": true}, parameters)
	progressParameters := assistant.Tool(t, "trading_get_contract_k_candle_history_sync").Parameters
	require.Len(t, progressParameters, 1)
	assert.Equal(t, "id", progressParameters[0].Name)
}
