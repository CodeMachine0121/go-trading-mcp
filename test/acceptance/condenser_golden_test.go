//go:build acceptance

package acceptance

import (
	"encoding/json"
	"net/http"
	"path"
	"testing"

	"github.com/stretchr/testify/assert"
)

const edgeFolder = "edge"

// TestCondenserGolden pins, byte for byte, what an assistant reads of each kind of answer. Files below backend come from
// the real trading service; those below edge are written by hand.
func TestCondenserGolden(t *testing.T) {
	const (
		backtestRun     = "trading_get_backtest_run"
		spotSeries      = "trading_get_k_candle_series"
		contractSeries  = "trading_get_contract_k_candle_series"
		strategyScripts = "trading_list_strategy_scripts"
		strategyBot     = "trading_get_strategy_bot"
		strategyBotRuns = "trading_list_strategy_bot_runs"
		chartDrawings   = "trading_get_chart_drawings"
		screeningRun    = "trading_get_symbol_screening_run"
	)
	arguments := map[string]json.RawMessage{
		backtestRun:     json.RawMessage(`{"id":7}`),
		spotSeries:      json.RawMessage(`{"symbol":"A","startTime":"2026-01-01T00:00:00Z","endTime":"2026-01-15T00:00:00Z","interval":"1h"}`),
		contractSeries:  json.RawMessage(`{"symbol":"A","startTime":"2026-01-01T00:00:00Z","endTime":"2026-01-15T00:00:00Z","interval":"1h"}`),
		strategyScripts: json.RawMessage(`{}`),
		strategyBot:     json.RawMessage(`{"id":1}`),
		strategyBotRuns: json.RawMessage(`{"id":1}`),
		chartDrawings:   json.RawMessage(`{"market":"spot","symbol":"A"}`),
		screeningRun:    json.RawMessage(`{"id":1}`),
	}
	tests := []struct {
		name   string
		tool   string
		folder string
		answer string
		// status is 200 when zero.
		status  int
		isError bool
		// isUntouched is set when the assistant must read exactly what the trading service wrote.
		isUntouched bool
	}{
		{name: "backtest: spot", tool: backtestRun, folder: recordedFolder, answer: "backtest_spot.json"},
		{name: "backtest: split for validation", tool: backtestRun, folder: recordedFolder, answer: "backtest_split.json"},
		{name: "backtest: contract", tool: backtestRun, folder: recordedFolder, answer: "backtest_contract.json"},
		{name: "backtest: more than 100 trades", tool: backtestRun, folder: recordedFolder, answer: "backtest_many_trades.json"},
		{name: "backtest: Smart DCA", tool: backtestRun, folder: recordedFolder, answer: "backtest_smart_dca.json"},
		{name: "backtest: portfolio", tool: backtestRun, folder: recordedFolder, answer: "backtest_portfolio.json"},
		{name: "backtest: portfolio with Smart DCA", tool: backtestRun, folder: recordedFolder, answer: "backtest_portfolio_smart_dca.json"},
		{name: "backtest: queued", tool: backtestRun, folder: recordedFolder, answer: "backtest_queued.json", isUntouched: true},
		{name: "backtest: running", tool: backtestRun, folder: recordedFolder, answer: "backtest_running.json", isUntouched: true},
		{name: "backtest: failed", tool: backtestRun, folder: recordedFolder, answer: "backtest_failed.json", isUntouched: true},
		{name: "backtest: 200 points are kept", tool: backtestRun, folder: edgeFolder, answer: "backtest_curve_200.json"},
		{name: "backtest: 201 points are sampled", tool: backtestRun, folder: edgeFolder, answer: "backtest_curve_201.json"},
		{name: "backtest: 100 trades, deposits and orders are kept", tool: backtestRun, folder: edgeFolder, answer: "backtest_records_100.json"},
		{name: "backtest: 101 trades, deposits and orders are cut", tool: backtestRun, folder: edgeFolder, answer: "backtest_records_101.json"},
		{name: "backtest: signs of HTML in a name", tool: backtestRun, folder: edgeFolder, answer: "backtest_html_in_name.json"},
		{name: "backtest: spaces between the tokens", tool: backtestRun, folder: edgeFolder, answer: "backtest_spaced.json"},
		{name: "backtest: no result", tool: backtestRun, folder: edgeFolder, answer: "backtest_null_result.json", isUntouched: true},
		{name: "backtest: a trap, not a wish: twr null gets the Smart DCA hint", tool: backtestRun, folder: edgeFolder, answer: "backtest_null_twr.json"},
		{name: "backtest: a trap, not a wish: symbolResults null gets the portfolio hint", tool: backtestRun, folder: edgeFolder, answer: "backtest_null_symbol_results.json"},

		{name: "sweep: one axis", tool: backtestRun, folder: recordedFolder, answer: "sweep_one_axis.json"},
		{name: "sweep: two axes", tool: backtestRun, folder: recordedFolder, answer: "sweep_two_axes.json"},
		{name: "sweep: contract, split for validation", tool: backtestRun, folder: recordedFolder, answer: "sweep_contract_split.json"},
		{name: "sweep: a failed cell", tool: backtestRun, folder: recordedFolder, answer: "sweep_failed_cell.json"},
		{name: "sweep: cells in another order", tool: backtestRun, folder: edgeFolder, answer: "sweep_swapped_cells.json", isUntouched: true},
		{name: "sweep: a cell is missing", tool: backtestRun, folder: edgeFolder, answer: "sweep_missing_cell.json", isUntouched: true},
		{name: "sweep: three axes", tool: backtestRun, folder: edgeFolder, answer: "sweep_three_axes.json", isUntouched: true},
		{name: "sweep: a figure only some cells have", tool: backtestRun, folder: edgeFolder, answer: "sweep_uneven_figures.json"},
		{name: "sweep: an object and a list in a summary", tool: backtestRun, folder: edgeFolder, answer: "sweep_nested_summary.json"},
		{name: "sweep: signs of HTML in the name of a figure", tool: backtestRun, folder: edgeFolder, answer: "sweep_html_in_figure_name.json"},

		{name: "walk-forward: several windows", tool: backtestRun, folder: recordedFolder, answer: "walk_forward.json"},
		{name: "walk-forward: nothing to choose", tool: backtestRun, folder: edgeFolder, answer: "walk_forward_nothing_to_choose.json"},
		{name: "walk-forward: a window that failed", tool: backtestRun, folder: edgeFolder, answer: "walk_forward_failure_text.json"},
		{name: "walk-forward: both figures null", tool: backtestRun, folder: edgeFolder, answer: "walk_forward_null_figures.json"},
		{name: "walk-forward: no axis", tool: backtestRun, folder: edgeFolder, answer: "walk_forward_no_axis.json"},

		{name: "spot candles", tool: spotSeries, folder: recordedFolder, answer: "k_candle_series.json"},
		{name: "contract candles", tool: contractSeries, folder: recordedFolder, answer: "contract_k_candle_series.json"},
		{name: "candles: 200 are kept", tool: spotSeries, folder: edgeFolder, answer: "k_candle_series_200.json", isUntouched: true},
		{name: "candles: 201 are cut", tool: spotSeries, folder: edgeFolder, answer: "k_candle_series_201.json"},
		{name: "candles: signs of HTML in a symbol", tool: spotSeries, folder: edgeFolder, answer: "k_candle_series_html_in_symbol.json"},
		{name: "candles: none in the answer", tool: contractSeries, folder: edgeFolder, answer: "k_candle_series_without_candles.json", isUntouched: true},

		{name: "scripts: own and adopted", tool: strategyScripts, folder: recordedFolder, answer: "strategy_scripts.json"},
		{name: "scripts: an empty source", tool: strategyScripts, folder: edgeFolder, answer: "strategy_scripts_empty_source.json", isUntouched: true},
		{name: "scripts: the length is in bytes", tool: strategyScripts, folder: edgeFolder, answer: "strategy_scripts_multibyte_source.json"},

		{name: "bot runs: more than 50 of two symbols", tool: strategyBotRuns, folder: recordedFolder, answer: "strategy_bot_runs.json"},
		{name: "bot runs: 50 are kept", tool: strategyBotRuns, folder: edgeFolder, answer: "strategy_bot_runs_50.json", isUntouched: true},
		{name: "bot runs: 51 are cut", tool: strategyBotRuns, folder: edgeFolder, answer: "strategy_bot_runs_51.json"},
		{name: "bot runs: signs of HTML in a reason", tool: strategyBotRuns, folder: edgeFolder, answer: "strategy_bot_runs_html_in_reason.json"},

		{name: "drawings: a long brush beside a line", tool: chartDrawings, folder: recordedFolder, answer: "chart_drawings.json"},
		{name: "drawings: 20 anchors are kept", tool: chartDrawings, folder: edgeFolder, answer: "chart_drawings_20_anchors.json", isUntouched: true},
		{name: "drawings: 21 anchors are sampled", tool: chartDrawings, folder: edgeFolder, answer: "chart_drawings_21_anchors.json"},
		{name: "drawings: signs of HTML in a text", tool: chartDrawings, folder: edgeFolder, answer: "chart_drawings_html_in_text.json"},

		{name: "bot: gets a hint", tool: strategyBot, folder: recordedFolder, answer: "strategy_bot.json"},
		{name: "bot: gets its hint while running", tool: strategyBot, folder: edgeFolder, answer: "strategy_bot_running.json"},
		{name: "screening: finished", tool: screeningRun, folder: recordedFolder, answer: "symbol_screening_finished.json"},
		{name: "screening: queued", tool: screeningRun, folder: recordedFolder, answer: "symbol_screening_queued.json", isUntouched: true},

		{name: "any: not JSON", tool: backtestRun, folder: edgeFolder, answer: "not_json.txt", isUntouched: true},
		{name: "any: a list where an object is expected", tool: backtestRun, folder: edgeFolder, answer: "list.json", isUntouched: true},
		{name: "any: a refusal", tool: backtestRun, folder: edgeFolder, answer: "refusal.json", status: http.StatusBadRequest, isError: true, isUntouched: true},
		{name: "any: nothing", tool: backtestRun, folder: edgeFolder, answer: "empty.txt"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			content := readTestdata(t, path.Join(tt.folder, tt.answer))
			status := http.StatusOK
			if tt.status != 0 {
				status = tt.status
			}
			connector := startConnector(t, startBackendStandIn(t, answerWith(status, content)).URL)

			reply := connector.CallTool(t, tt.tool, arguments[tt.tool])

			assert.Equal(t, tt.isError, reply.IsError)
			if tt.isUntouched {
				assert.Equal(t, string(content), reply.Text)
			}
			assertGolden(t, path.Join("condenser", tt.answer), []byte(reply.Text))
		})
	}
}

// TestCondenserGolden_Envelope pins what the protocol puts around the text, its way of escaping included.
func TestCondenserGolden_Envelope(t *testing.T) {
	content := readTestdata(t, path.Join(edgeFolder, "backtest_html_in_name.json"))
	connector := startConnector(t, startBackendStandIn(t, answerWith(http.StatusOK, content)).URL)

	answer := connector.Ask(t, callToolMessage(t, "trading_get_backtest_run", json.RawMessage(`{"id":7}`)))

	assertGolden(t, "condenser/envelope.json", answer.body)
}
