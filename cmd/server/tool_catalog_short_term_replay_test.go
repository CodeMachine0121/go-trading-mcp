package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

func backtestArgumentsWith(extra map[string]json.RawMessage) map[string]json.RawMessage {
	arguments := map[string]json.RawMessage{
		"id":             json.RawMessage(`11`),
		"script":         json.RawMessage(`"package main"`),
		"symbol":         json.RawMessage(`"BTCUSDT"`),
		"startTime":      json.RawMessage(`"2026-01-01T00:00:00Z"`),
		"endTime":        json.RawMessage(`"2026-02-01T00:00:00Z"`),
		"initialCapital": json.RawMessage(`"10000"`),
	}
	for name, value := range extra {
		arguments[name] = value
	}

	return arguments
}

func TestToolCatalog_EachToolWaitsAsLongAsItsTierSaysAndNoLonger(t *testing.T) {
	longWaiting := map[string]bool{
		"trading_calculate_indicator":          true,
		"trading_calculate_contract_indicator": true,
		"trading_run_strategy_bot_now":         true,
		"trading_add_to_contract_watchlist":    true,
		"trading_add_to_watchlist":             true,
		"trading_backfill_k_candles":           true,
		"trading_backfill_contract_k_candles":  true,
	}
	backtestWaiting := map[string]bool{
		"trading_compare_contract_trades_with_backtest": true,
		"trading_compare_spot_trades_with_backtest":     true,
		"trading_get_backtest_run":                      true,
		"trading_get_symbol_screening_run":              true,
	}

	foundLong := 0
	foundBacktest := 0
	for _, apiTool := range newAssistant(t).Tools() {
		request, err := apiTool.RequestFrom(t, backtestArgumentsWith(map[string]json.RawMessage{
			"market": json.RawMessage(`"crypto"`),
		}))
		if err != nil {
			continue
		}

		switch {
		case longWaiting[apiTool.Name]:
			foundLong++
			assert.Equal(t, 210*time.Second, request.ResponseWaitLimit, apiTool.Name)
		case backtestWaiting[apiTool.Name]:
			foundBacktest++
			assert.Equal(t, 300*time.Second, request.ResponseWaitLimit, apiTool.Name)
		default:
			assert.Zero(t, request.ResponseWaitLimit,
				"只有長耗時同步能力、當場重演與看一筆輪次該等比較久：%s", apiTool.Name)
		}
	}

	assert.Equal(t, len(longWaiting), foundLong, "七件長耗時能力都要在清單上且套用較長等待")
	assert.Equal(t, len(backtestWaiting), foundBacktest, "四件重演等待能力都要在清單上")
}

func TestToolCatalog_OnlyLookingAtABacktestRunCondensesWhatItHandsOn(t *testing.T) {
	equityPoints := make([]string, 0, 300)
	for pointIndex := range 300 {
		equityPoints = append(equityPoints, fmt.Sprintf(`{"equity":"%d"}`, pointIndex))
	}
	longResult := `{"summary":{},"equityCurve":[` + strings.Join(equityPoints, ",") + `]}`
	succeeded := apitool.TradingServiceResponseVo{Outcome: apitool.TradingServiceSucceeded, Content: longResult}

	for _, apiTool := range newAssistant(t).Tools() {
		relayed := apiTool.ReplyTo(t, succeeded).Content
		if apiTool.Name == "trading_get_backtest_run" {
			assert.Contains(t, relayed, `"equityCurvePointTotalCount":300`)
			continue
		}
		assert.Equal(t, longResult, relayed, "只有看一筆回測輪次會精簡：%s", apiTool.Name)
	}
}
