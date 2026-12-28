//go:build acceptance

package acceptance

import (
	"bytes"
	"encoding/json"
	"path"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// recordedFolder holds answers of the real trading service. They are kept by hand: nothing compares them with it.
const recordedFolder = "backend"

// TestRecordedAnswers_ShowWhatTheyAreRecordedFor notices a changed answer that lost the state a condenser is tested
// with.
func TestRecordedAnswers_ShowWhatTheyAreRecordedFor(t *testing.T) {
	tests := []struct {
		file   string
		status string
		// list is a path of field names to a list that must have more than moreThan elements.
		list     []string
		moreThan int
	}{
		{file: "backtest_spot.json", status: "succeeded", list: []string{"result", "equityCurve"}, moreThan: 200},
		{file: "backtest_split.json", status: "succeeded", list: []string{"result", "validation", "equityCurve"}, moreThan: 200},
		{file: "backtest_contract.json", status: "succeeded", list: []string{"result", "equityCurve"}, moreThan: 200},
		{file: "backtest_many_trades.json", status: "succeeded", list: []string{"result", "closedTrades"}, moreThan: 100},
		{file: "backtest_smart_dca.json", status: "succeeded", list: []string{"result", "deposits"}, moreThan: 1},
		{file: "backtest_portfolio.json", status: "succeeded", list: []string{"result", "symbolResults"}, moreThan: 1},
		{file: "backtest_portfolio_smart_dca.json", status: "succeeded", list: []string{"result", "symbolResults"}, moreThan: 1},
		{file: "backtest_queued.json", status: "queued"},
		{file: "backtest_running.json", status: "running"},
		{file: "backtest_failed.json", status: "failed"},
		{file: "sweep_one_axis.json", status: "succeeded", list: []string{"result", "cells"}, moreThan: 1},
		{file: "sweep_two_axes.json", status: "succeeded", list: []string{"result", "cells"}, moreThan: 1},
		{file: "sweep_contract_split.json", status: "succeeded", list: []string{"result", "cells"}, moreThan: 1},
		{file: "sweep_failed_cell.json", status: "succeeded", list: []string{"result", "cells"}, moreThan: 1},
		{file: "walk_forward.json", status: "succeeded", list: []string{"result", "windows"}, moreThan: 1},
		{file: "k_candle_series.json", list: []string{"kCandles"}, moreThan: 200},
		{file: "contract_k_candle_series.json", list: []string{"kCandles"}, moreThan: 200},
		{file: "strategy_scripts.json", list: []string{"adopted"}},
		{file: "strategy_bot_runs.json", moreThan: 50},
		{file: "chart_drawings.json", list: []string{"drawings"}, moreThan: 1},
		{file: "strategy_bot.json", list: []string{"watchedSymbols"}, moreThan: 1},
		{file: "symbol_screening_queued.json", status: "queued", list: []string{"candidates"}, moreThan: 1},
		{file: "symbol_screening_finished.json", status: "succeeded", list: []string{"candidates"}, moreThan: 1},
	}
	manifest := struct {
		Answers []struct {
			File string `json:"file"`
		} `json:"answers"`
	}{}
	require.NoError(t, json.Unmarshal(readTestdata(t, path.Join(recordedFolder, "manifest.json")), &manifest))
	assert.Len(t, manifest.Answers, len(tests))

	for _, tt := range tests {
		t.Run(tt.file, func(t *testing.T) {
			content := json.RawMessage(readTestdata(t, path.Join(recordedFolder, tt.file)))
			if tt.status != "" {
				assert.JSONEq(t, `"`+tt.status+`"`, string(rawFields(t, content)["status"]))
			}
			if tt.list == nil && tt.moreThan == 0 {
				return
			}
			for _, name := range tt.list {
				content = rawFields(t, content)[name]
			}
			elements := []json.RawMessage{}
			require.NoError(t, json.Unmarshal(content, &elements))
			assert.Greater(t, len(elements), tt.moreThan)
		})
	}
}

// TestRecordedAnswers_FieldsThatTellTheKindsApart is about fields the connector looks for by name alone: a null where
// there was nothing would choose another reading hint.
func TestRecordedAnswers_FieldsThatTellTheKindsApart(t *testing.T) {
	tests := []struct {
		file             string
		hasTWR           bool
		hasSymbolResults bool
		hasLiquidations  bool
	}{
		{file: "backtest_spot.json"},
		{file: "backtest_split.json"},
		{file: "backtest_contract.json", hasLiquidations: true},
		{file: "backtest_smart_dca.json", hasTWR: true},
		{file: "backtest_portfolio.json", hasSymbolResults: true},
		{file: "backtest_portfolio_smart_dca.json", hasTWR: true, hasSymbolResults: true},
	}
	for _, tt := range tests {
		t.Run(tt.file, func(t *testing.T) {
			result := rawFields(t, rawFields(t, readTestdata(t, path.Join(recordedFolder, tt.file)))["result"])
			_, hasTWR := result["twr"]
			_, hasSymbolResults := result["symbolResults"]
			_, hasLiquidations := rawFields(t, result["summary"])["liquidationExitCount"]

			assert.Equal(t, tt.hasTWR, hasTWR, "twr")
			assert.Equal(t, tt.hasSymbolResults, hasSymbolResults, "symbolResults")
			assert.Equal(t, tt.hasLiquidations, hasLiquidations, "summary.liquidationExitCount")
		})
	}
}

// TestRecordedAnswers_OrderOfSummaryFields: the tables of a sweep follow the order in which the first summary names its
// figures.
func TestRecordedAnswers_OrderOfSummaryFields(t *testing.T) {
	const sharedFigures = "profitFactor expectancy averageHoldingSeconds maximumConsecutiveLossCount costToGrossProfitRatio " +
		"sharpeRatio sortinoRatio calmarRatio buyAndHoldTotalReturnRate buyAndHoldMaximumDrawdown excessReturn " +
		"initialCapital finalEquity totalReturnRate maximumDrawdown winRate positionOpenCount stopLossExitCount takeProfitExitCount "
	tests := []struct {
		file    string
		summary string
		want    string
	}{
		{file: "sweep_two_axes.json", summary: "summary", want: sharedFigures + "totalTransactionCost conflictedCandleCount"},
		{file: "sweep_contract_split.json", summary: "inSampleSummary", want: sharedFigures + "liquidationExitCount totalTransactionCost " +
			"totalFundingFee longTradeCount longWinRate shortTradeCount shortWinRate blockedOpeningCount conflictedCandleCount"},
	}
	for _, tt := range tests {
		t.Run(tt.file, func(t *testing.T) {
			_, cells := readSweep(t, tt.file)

			assert.Equal(t, strings.Fields(tt.want), scalarNames(t, cells[0][tt.summary]))
		})
	}
}

// TestRecordedAnswers_OrderOfSweepCells: the connector places the cells by position, the first axis down and the second
// across.
func TestRecordedAnswers_OrderOfSweepCells(t *testing.T) {
	axes, cells := readSweep(t, "sweep_two_axes.json")
	require.Len(t, axes, 2)
	expected := [][]string{}
	for _, down := range axes[0] {
		for _, across := range axes[1] {
			expected = append(expected, []string{down, across})
		}
	}

	actual := [][]string{}
	for _, cell := range cells {
		values := []string{}
		require.NoError(t, json.Unmarshal(cell["values"], &values))
		actual = append(actual, values)
	}

	assert.Equal(t, expected, actual)
}

func rawFields(t *testing.T, content []byte) map[string]json.RawMessage {
	t.Helper()
	fields := map[string]json.RawMessage{}
	require.NoError(t, json.Unmarshal(content, &fields))

	return fields
}

// readSweep returns the values of each axis and the fields of each cell.
func readSweep(t *testing.T, file string) (axes [][]string, cells []map[string]json.RawMessage) {
	t.Helper()
	sweep := struct {
		Result struct {
			Axes []struct {
				Values []string `json:"values"`
			} `json:"axes"`
			Cells []map[string]json.RawMessage `json:"cells"`
		} `json:"result"`
	}{}
	require.NoError(t, json.Unmarshal(readTestdata(t, path.Join(recordedFolder, file)), &sweep))
	for _, axis := range sweep.Result.Axes {
		axes = append(axes, axis.Values)
	}

	return axes, sweep.Result.Cells
}

// scalarNames lists the fields of an object that hold neither an object nor a list, as they are written.
func scalarNames(t *testing.T, object []byte) []string {
	t.Helper()
	decoder := json.NewDecoder(bytes.NewReader(object))
	opening, err := decoder.Token()
	require.NoError(t, err)
	require.Equal(t, json.Delim('{'), opening)

	names := []string{}
	for decoder.More() {
		name, err := decoder.Token()
		require.NoError(t, err)
		value := json.RawMessage{}
		require.NoError(t, decoder.Decode(&value))
		if value[0] != '{' && value[0] != '[' {
			names = append(names, name.(string))
		}
	}

	return names
}
