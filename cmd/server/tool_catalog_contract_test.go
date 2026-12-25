package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

// everyContractAbility is the contract line of the catalogue, by name.
var everyContractAbility = []string{
	"trading_create_contract_k_candle",
	"trading_list_contract_k_candles",
	"trading_get_contract_k_candle_series",
	"trading_get_contract_k_candle",
	"trading_update_contract_k_candle",
	"trading_delete_contract_k_candle",
	"trading_backfill_contract_k_candles",
	"trading_sync_contract_k_candle_history",
	"trading_get_contract_k_candle_history_sync",
	"trading_peek_live_contract_k_candle",
	"trading_list_contract_trading_symbols",
	"trading_add_to_contract_watchlist",
	"trading_remove_from_contract_watchlist",
	"trading_list_contract_funding_rate_settlements",
	"trading_list_contract_position_statistics",
	"trading_get_contract_maintenance_margin_tiers",
	"trading_calculate_contract_indicator",
	"trading_backtest_contract_strategy_script",
	"trading_backtest_contract_trading_strategy",
	"trading_record_contract_trade",
	"trading_add_contract_trade_fill",
	"trading_update_contract_trade_fill",
	"trading_remove_contract_trade_fill",
	"trading_update_contract_trade_plan",
	"trading_add_contract_trade_note",
	"trading_write_contract_trade_review",
	"trading_set_contract_trade_setup_tags",
	"trading_list_contract_trades",
	"trading_get_contract_trade",
	"trading_delete_contract_trade",
	"trading_get_contract_trade_statistics",
	"trading_compare_contract_trades_with_backtest",
}

// A contract tool never reaches a spot address, and a spot one never reaches a
// contract address — and the names say which is which. The same symbol names two
// instruments; asking the wrong side answers with plausible numbers for the wrong
// thing and no refusal.
func TestContractAbilitiesOnlyEverReachTheContractLine(t *testing.T) {
	assistant := newAssistant(t)
	isContractAbility := map[string]bool{}
	for _, abilityName := range everyContractAbility {
		isContractAbility[abilityName] = true
	}

	checkedContractAbilities := 0
	filledIn := assistant.EveryArgument()
	for _, apiTool := range assistant.Tools() {
		request, err := apiTool.RequestFrom(t, filledIn)
		require.NoError(t, err, apiTool.Name)

		// A contract trading strategy's backtest hangs under the trading strategy it
		// backtests, so "contract" may be the last segment rather than the first.
		assert.Equal(t, isContractAbility[apiTool.Name], strings.Contains(request.Path, "/contract-"),
			"%s 走到了 %s", apiTool.Name, request.Path)
		assert.Equal(t, isContractAbility[apiTool.Name], strings.Contains(apiTool.Name, "contract"),
			"合約的能力名字要帶 contract，現貨的不帶：%s", apiTool.Name)
		if isContractAbility[apiTool.Name] {
			checkedContractAbilities++
		}
	}
	assert.Equal(t, len(everyContractAbility), checkedContractAbilities)
}

// Every contract tool asks the trading service the way its contract line answers:
// the right kind of request, at the right address, with the named contract, candle and
// sync filled into it. A wrong kind of request or a mistyped address is refused as
// "nothing here", which an assistant cannot tell apart from "nothing held".
func TestEveryContractAbilityAsksTheRightWayAtTheRightAddress(t *testing.T) {
	assistant := newAssistant(t)
	testCases := []struct {
		abilityName  string
		expectedVerb apitool.RequestVerb
		expectedPath string
	}{
		{"trading_create_contract_k_candle", apitool.RequestVerbSubmit, "/contract-k-candles"},
		{"trading_list_contract_k_candles", apitool.RequestVerbRead, "/contract-k-candles"},
		{"trading_get_contract_k_candle_series", apitool.RequestVerbRead, "/contract-k-candles/series"},
		{"trading_get_contract_k_candle", apitool.RequestVerbRead, "/contract-k-candles/BTCUSDT/2026-09-23T08:00:00Z"},
		{"trading_update_contract_k_candle", apitool.RequestVerbReplace, "/contract-k-candles/BTCUSDT/2026-09-23T08:00:00Z"},
		{"trading_delete_contract_k_candle", apitool.RequestVerbRemove, "/contract-k-candles/BTCUSDT/2026-09-23T08:00:00Z"},
		{"trading_backfill_contract_k_candles", apitool.RequestVerbSubmit, "/contract-k-candles/backfill"},
		{"trading_sync_contract_k_candle_history", apitool.RequestVerbSubmit, "/contract-k-candles/history"},
		{"trading_get_contract_k_candle_history_sync", apitool.RequestVerbRead, "/contract-k-candles/history/7"},
		{"trading_peek_live_contract_k_candle", apitool.RequestVerbRead, "/contract-k-candles/live"},
		{"trading_list_contract_trading_symbols", apitool.RequestVerbRead, "/contract-trading-symbols"},
		{"trading_add_to_contract_watchlist", apitool.RequestVerbSubmit, "/contract-watchlist"},
		{"trading_remove_from_contract_watchlist", apitool.RequestVerbRemove, "/contract-watchlist/BTCUSDT"},
		{"trading_list_contract_funding_rate_settlements", apitool.RequestVerbRead, "/contract-funding-rate-settlements"},
		{"trading_list_contract_position_statistics", apitool.RequestVerbRead, "/contract-position-statistics"},
		{"trading_get_contract_maintenance_margin_tiers", apitool.RequestVerbRead, "/contract-maintenance-margin-tiers"},
		{"trading_calculate_contract_indicator", apitool.RequestVerbSubmit, "/contract-indicator-calculations"},
		{"trading_backtest_contract_strategy_script", apitool.RequestVerbSubmit, "/contract-backtests"},
		{"trading_backtest_contract_trading_strategy", apitool.RequestVerbSubmit, "/trading-strategies/7/contract-backtests"},
		{"trading_record_contract_trade", apitool.RequestVerbSubmit, "/contract-trade-records"},
		{"trading_add_contract_trade_fill", apitool.RequestVerbSubmit, "/contract-trade-records/7/fills"},
		{"trading_update_contract_trade_fill", apitool.RequestVerbReplace, "/contract-trade-records/7/fills/1"},
		{"trading_remove_contract_trade_fill", apitool.RequestVerbRemove, "/contract-trade-records/7/fills/1"},
		{"trading_update_contract_trade_plan", apitool.RequestVerbReplace, "/contract-trade-records/7/plan"},
		{"trading_add_contract_trade_note", apitool.RequestVerbSubmit, "/contract-trade-records/7/notes"},
		{"trading_write_contract_trade_review", apitool.RequestVerbReplace, "/contract-trade-records/7/review"},
		{"trading_set_contract_trade_setup_tags", apitool.RequestVerbReplace, "/contract-trade-records/7/setup-tags"},
		{"trading_list_contract_trades", apitool.RequestVerbRead, "/contract-trade-records"},
		{"trading_get_contract_trade", apitool.RequestVerbRead, "/contract-trade-records/7"},
		{"trading_delete_contract_trade", apitool.RequestVerbRemove, "/contract-trade-records/7"},
		{"trading_get_contract_trade_statistics", apitool.RequestVerbRead, "/contract-trade-records/statistics"},
		{"trading_compare_contract_trades_with_backtest", apitool.RequestVerbRead, "/trading-strategies/7/contract-trade-comparison"},
	}
	require.Len(t, testCases, len(everyContractAbility))

	for _, testCase := range testCases {
		t.Run(testCase.abilityName, func(t *testing.T) {
			filledIn := assistant.EveryArgument()
			filledIn["symbol"] = json.RawMessage(`"BTCUSDT"`)
			filledIn["openTime"] = json.RawMessage(`"2026-09-23T08:00:00Z"`)
			filledIn["id"] = json.RawMessage(`"7"`)

			request, err := assistant.RequestOf(t, testCase.abilityName, filledIn)

			require.NoError(t, err)
			assert.Equal(t, testCase.expectedVerb, request.Verb)
			assert.Equal(t, testCase.expectedPath, request.Path)
		})
	}
}

// Each contract series is asked for one contract over one stretch, and a question
// without the contract never leaves.
func TestTheContractSeriesAreAskedForOneContractOverOneStretch(t *testing.T) {
	assistant := newAssistant(t)
	testCases := []struct {
		abilityName  string
		expectedPath string
		takesStretch bool
	}{
		{abilityName: "trading_list_contract_funding_rate_settlements",
			expectedPath: "/contract-funding-rate-settlements", takesStretch: true},
		{abilityName: "trading_list_contract_position_statistics",
			expectedPath: "/contract-position-statistics", takesStretch: true},
		{abilityName: "trading_get_contract_maintenance_margin_tiers",
			expectedPath: "/contract-maintenance-margin-tiers"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.abilityName, func(t *testing.T) {
			filledIn := map[string]json.RawMessage{
				"symbol":    json.RawMessage(`"BTCUSDT"`),
				"startTime": json.RawMessage(`"2026-09-21T08:00:00Z"`),
				"endTime":   json.RawMessage(`"2026-09-23T08:00:00Z"`),
			}

			request, buildError := assistant.RequestOf(t, testCase.abilityName, filledIn)
			delete(filledIn, "symbol")
			_, withoutSymbolError := assistant.RequestOf(t, testCase.abilityName, filledIn)

			require.NoError(t, buildError)
			assert.Equal(t, testCase.expectedPath, request.Path)
			assert.Equal(t, "BTCUSDT", request.Query["symbol"])
			if testCase.takesStretch {
				assert.Equal(t, "2026-09-21T08:00:00Z", request.Query["startTime"])
				assert.Equal(t, "2026-09-23T08:00:00Z", request.Query["endTime"])
			}
			assert.ErrorContains(t, withoutSymbolError, "symbol")
		})
	}
}

// What an assistant cannot find out by sending, said where it reads before sending.
func TestTheContractAbilitiesSayWhatCannotBeDiscoveredBySending(t *testing.T) {
	assistant := newAssistant(t)
	testCases := []struct {
		abilityName string
		mustSay     []string
		mustNotSay  []string
	}{
		// Who pays whom is the one fact about a funding rate that flips every result.
		{abilityName: "trading_list_contract_funding_rate_settlements",
			mustSay: []string{"費率為正時做多的付給做空的", "不要自行取整"}},
		// An empty past is not a fault, and a history sync fills it in.
		{abilityName: "trading_list_contract_position_statistics",
			mustSay:    []string{"即時來源只留最近三十天", "更早的用 trading_sync_contract_k_candle_history 補"},
			mustNotSay: []string{"從來沒有人錄"}},
		// A history sync fills the statistics of the same stretch in too.
		{abilityName: "trading_sync_contract_k_candle_history",
			mustSay: []string{"歷史 K 線與持倉統計", "只補缺漏"}},
		// The statistics' progress is a group of its own, never added to the candles'.
		{abilityName: "trading_get_contract_k_candle_history_sync",
			mustSay: []string{"positionStatistic 是持倉統計", "兩組不加總", "fetchFailureReason 是來源不答話（仍算 succeeded）"}},
		// The manual catch-up is the candles only; older statistics come from a sync.
		{abilityName: "trading_backfill_contract_k_candles",
			mustSay: []string{"只補 K 線", "持倉統計用 trading_sync_contract_k_candle_history"}},
		// An empty ladder is not a fault either: no account key.
		{abilityName: "trading_get_contract_maintenance_margin_tiers", mustSay: []string{"沒設定金鑰", "空陣列", "不是錯誤"}},
		// null on an old candle is not zero, and there is a way to fill it in.
		{abilityName: "trading_list_contract_k_candles",
			mustSay: []string{"null 是沒有資料，不是零", "trading_sync_contract_k_candle_history"}},
		// The specification's rate is only the smallest tier.
		{abilityName: "trading_list_contract_trading_symbols",
			mustSay: []string{"只含最小一級維持保證金率"}},
		// A slow add is not a hung one, and the two venues' codes differ.
		{abilityName: "trading_add_to_contract_watchlist", mustSay: []string{"二十秒", "1000SHIBUSDT"}},
		// Leaving the watchlist loses nothing.
		{abilityName: "trading_remove_from_contract_watchlist",
			mustSay: []string{"歷史不刪"}},
		// Two ways of asking for an interval cannot both be given.
		{abilityName: "trading_get_contract_k_candle_series",
			mustSay: []string{"與 displayableCandleCount 擇一", "與 interval 擇一", "null"}},
	}

	for _, testCase := range testCases {
		t.Run(testCase.abilityName, func(t *testing.T) {
			ability := assistant.Tool(t, testCase.abilityName)
			described := ability.Description
			for _, parameter := range ability.Parameters {
				described += parameter.Description
			}

			for _, phrase := range testCase.mustSay {
				assert.Contains(t, described, phrase)
			}
			for _, phrase := range testCase.mustNotSay {
				assert.NotContains(t, described, phrase)
			}
		})
	}
}

// Asking for the candles of one stretch, on each side, reaches that side's own
// address with the contract and the stretch — not merely "not the other side".
func TestReadingCandlesAsksTheRightLineForTheRightStretch(t *testing.T) {
	assistant := newAssistant(t)
	testCases := []struct {
		abilityName  string
		expectedPath string
	}{
		{abilityName: "trading_list_contract_k_candles", expectedPath: "/contract-k-candles"},
		{abilityName: "trading_get_contract_k_candle_series", expectedPath: "/contract-k-candles/series"},
		{abilityName: "trading_list_k_candles", expectedPath: "/k-candles"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.abilityName, func(t *testing.T) {
			request, err := assistant.RequestOf(t, testCase.abilityName, map[string]json.RawMessage{
				"symbol":    json.RawMessage(`"BTCUSDT"`),
				"startTime": json.RawMessage(`"2026-09-23T08:00:00Z"`),
				"endTime":   json.RawMessage(`"2026-09-23T09:00:00Z"`),
			})

			require.NoError(t, err)
			assert.Equal(t, testCase.expectedPath, request.Path)
			assert.Equal(t, "BTCUSDT", request.Query["symbol"])
			assert.Equal(t, "2026-09-23T08:00:00Z", request.Query["startTime"])
			assert.Equal(t, "2026-09-23T09:00:00Z", request.Query["endTime"])
		})
	}
}
