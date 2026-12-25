package main

import (
	"fmt"
	"slices"
	"strings"
)

// The figures below are nonsense as trading results; only the shape of the answers matters.
const (
	wholePeriod  = `"startTime":"2026-01-01T00:00:00Z","endTime":"2026-02-10T23:59:00Z","aggregationInterval":"1h"`
	costs        = `"entryCostPercentage":"0.1","exitCostPercentage":"0.1"`
	money        = `"initialCapital":"10000","positionSizingMode":"allIn",` + costs
	spotBacktest = `"strategyScriptId":{belowAverage},"symbol":"ALPHAUSDT",` + wholePeriod + `,` + money
	leveraged    = `"strategyScriptId":{belowAverageContract},"symbol":"ALPHAUSDT",` + wholePeriod + `,` + money + `,"leverage":"3","slippagePercentage":"0.05","tradingMode":"longShort"`
	accumulation = `"executionMode":"dcaAccumulation","allowScaleIn":true,"orderSizing":{"mode":"fixedAmount","value":"500"},` +
		`"recurringDeposit":{"amount":"1000","interval":"monthly","depositDay":"firstTradingDay","forceDeployDaysBeforeEnd":1}`
	portfolio = `"portfolio":{"symbols":["ALPHAUSDT","BETAUSDT"],"weights":["0.6","0.4"]}`

	finished     = `"status":"succeeded"`
	seriesPeriod = `symbol=ALPHAUSDT&startTime=2026-01-01T00:00:00Z&endTime=2026-01-15T23:59:00Z&interval=1h`
)

// recordingPlan is everything that is asked, in order. Two users take part: "reader" asks for every answer, and
// "publisher" only publishes a script that the reader adopts.
var recordingPlan = slices.Concat(
	[]stepVo{
		{method: "POST", route: "/users", body: `{"email":"reader@example.com","password":"made-up-Passw0rd"}`},
		{method: "POST", route: "/users", body: `{"email":"publisher@example.com","password":"made-up-Passw0rd"}`},
		{statements: `UPDATE "Users" SET is_enabled = true, is_admin = true;`},
		{method: "POST", route: "/sessions", body: `{"email":"reader@example.com","password":"made-up-Passw0rd"}`, remembersToken: "reader"},
		{method: "POST", route: "/sessions", body: `{"email":"publisher@example.com","password":"made-up-Passw0rd"}`, remembersToken: "publisher"},

		scriptedStrategyDto{user: "reader", remembersID: "belowAverage", file: "below_average.txt", Name: "Below average",
			Description: "Buys below the average of n candles, sells above it", MarketDataKind: "kCandle",
			Parameters: []scriptParameterDto{{Name: "n", Kind: "lookbackCount", DefaultValue: 5}}}.Step(),
		scriptedStrategyDto{user: "reader", remembersID: "belowAverageContract", file: "below_average_contract.txt", Name: "Below average, contract",
			Description: "The same on contract candles", MarketDataKind: "contractKCandle",
			Parameters: []scriptParameterDto{{Name: "n", Kind: "lookbackCount", DefaultValue: 5}}}.Step(),
		scriptedStrategyDto{user: "reader", remembersID: "failsFromFive", file: "fails_from_five.txt", Name: "Fails from five",
			Description: "Reads past the end of a list when n is 5 or more", MarketDataKind: "kCandle",
			Parameters: []scriptParameterDto{{Name: "n", Kind: "lookbackCount", DefaultValue: 5}}}.Step(),
		scriptedStrategyDto{user: "publisher", remembersID: "everyFourHours", file: "every_four_hours.txt", Name: "Every four hours",
			Description: "Buys and sells by the clock", MarketDataKind: "kCandle", Parameters: []scriptParameterDto{}}.Step(),
		{user: "publisher", method: "POST", route: "/strategy-scripts/{everyFourHours}/publication"},
		{user: "reader", method: "POST", route: "/marketplace/strategy-scripts/{everyFourHours}/adoption"},
		{user: "reader", method: "GET", route: "/strategy-scripts", keepsAs: "strategy_scripts.json", expects: "Every four hours"},

		{user: "reader", method: "GET", route: "/k-candles/series?" + seriesPeriod, keepsAs: "k_candle_series.json"},
		{user: "reader", method: "GET", route: "/contract-k-candles/series?" + seriesPeriod, keepsAs: "contract_k_candle_series.json"},
	},

	backtestVo{keepsAs: "backtest_spot.json", route: "/backtests", expects: finished, body: `{` + spotBacktest + `}`}.Steps(),
	backtestVo{keepsAs: "backtest_split.json", route: "/backtests", expects: finished,
		body: `{` + spotBacktest + `,"validationStartTime":"2026-01-29T00:00:00Z"}`}.Steps(),
	backtestVo{keepsAs: "backtest_contract.json", route: "/contract-backtests", expects: finished, body: `{` + leveraged + `}`}.Steps(),
	backtestVo{keepsAs: "backtest_many_trades.json", route: "/backtests", expects: finished,
		body: `{"strategyScriptId":{everyFourHours},"symbol":"ALPHAUSDT",` + wholePeriod + `,` + money + `}`}.Steps(),
	backtestVo{keepsAs: "backtest_smart_dca.json", route: "/backtests", expects: finished,
		body: `{"strategyScriptId":{belowAverage},"symbol":"ALPHAUSDT",` + wholePeriod + `,` + costs + `,` + accumulation + `}`}.Steps(),
	backtestVo{keepsAs: "backtest_portfolio.json", route: "/backtests", expects: finished,
		body: `{"strategyScriptId":{belowAverage},` + wholePeriod + `,` + money + `,` + portfolio + `}`}.Steps(),
	backtestVo{keepsAs: "backtest_portfolio_smart_dca.json", route: "/backtests", expects: finished,
		body: `{"strategyScriptId":{belowAverage},` + wholePeriod + `,` + costs + `,` + accumulation + `,` + portfolio + `}`}.Steps(),
	backtestVo{keepsAs: "backtest_failed.json", route: "/backtests", expects: `"status":"failed"`,
		body: `{"strategyScriptId":{failsFromFive},"symbol":"ALPHAUSDT",` + wholePeriod + `,` + money + `}`}.Steps(),

	backtestVo{keepsAs: "sweep_one_axis.json", route: "/backtests", expects: finished,
		body: `{` + spotBacktest + `,"parameterSweep":{"axes":[{"field":"strategyScriptParameter","strategyScriptParameterName":"n","from":"2","to":"6","step":"2"}]}}`}.Steps(),
	backtestVo{keepsAs: "sweep_two_axes.json", route: "/backtests", expects: finished,
		body: `{` + spotBacktest + `,"parameterSweep":{"axes":[{"field":"stopLossPercentage","values":["2","5"]},{"field":"takeProfitPercentage","values":["2","3","5"]}]}}`}.Steps(),
	backtestVo{keepsAs: "sweep_contract_split.json", route: "/contract-backtests", expects: finished,
		body: `{` + leveraged + `,"validationStartTime":"2026-01-29T00:00:00Z","parameterSweep":{"axes":[{"field":"leverage","values":["1","3"]}]}}`}.Steps(),
	backtestVo{keepsAs: "sweep_failed_cell.json", route: "/backtests", expects: finished,
		body: `{"strategyScriptId":{failsFromFive},"symbol":"ALPHAUSDT",` + wholePeriod + `,` + money +
			`,"parameterSweep":{"axes":[{"field":"strategyScriptParameter","strategyScriptParameterName":"n","values":["2","5"]}]}}`}.Steps(),
	backtestVo{keepsAs: "walk_forward.json", route: "/backtests", expects: finished,
		body: `{` + spotBacktest + `,"parameterSweep":{"axes":[{"field":"strategyScriptParameter","strategyScriptParameterName":"n","values":["3","5"]}]},` +
			`"walkForwardValidation":{"tuningStretchDays":14,"validationStretchDays":7,"selectionMetric":"totalReturnRate"}}`}.Steps(),

	[]stepVo{
		{user: "reader", method: "PUT", route: "/users/me/chart-drawings/spot/ALPHAUSDT",
			body: `{"revision":0,"drawings":[` +
				`{"id":1,"kind":"trendLine","anchors":[{"openTime":"2026-01-01T00:00:00Z","price":"120"},{"openTime":"2026-01-08T00:00:00Z","price":"100"}],` +
				`"color":"blue","lineWidth":2,"lineStyle":"solid","locked":false,"visible":true},` +
				`{"id":2,"kind":"brush","anchors":[` + brushAnchors + `],"color":"orange","lineWidth":1,"lineStyle":"dashed","locked":true,"visible":true}]}`},
		{user: "reader", method: "GET", route: "/users/me/chart-drawings/spot/ALPHAUSDT", keepsAs: "chart_drawings.json", expects: `"brush"`},

		// From here on nothing works on what is submitted.
		{restartsWith: withoutBackgroundJobs},

		{user: "reader", method: "POST", route: "/trading-strategies", remembersID: "tradingStrategy",
			body: `{"name":"Below average","marketDataKind":"kCandle",` +
				`"signalSources":[{"label":"A","strategyScriptId":{belowAverage},"aggregationInterval":"1h","parameterValues":[{"name":"n","value":5}]}],` +
				`"buyCondition":{"sourceLabel":"A","signal":"buy"},"sellCondition":{"sourceLabel":"A","signal":"sell"}}`},
		{user: "reader", method: "POST", route: "/strategy-bots", remembersID: "bot",
			body: `{"name":"Two symbols","symbols":["ALPHAUSDT","BETAUSDT"],"marketDataKind":"kCandle","tradingStrategyId":{tradingStrategy},` +
				`"triggerIntervalMinutes":60,"positionPlan":{"capital":"10000","sizingMode":"percentage","sizingValue":"10",` +
				`"stopLossPercentage":"5","takeProfitPercentage":"10"}}`},
		{user: "reader", method: "GET", route: "/strategy-bots/{bot}", keepsAs: "strategy_bot.json"},
		{statements: botRuns},
		{user: "reader", method: "GET", route: "/strategy-bots/{bot}/runs", keepsAs: "strategy_bot_runs.json",
			note: "the runs were written to the database: a real one needs a market and an hour each"},

		{user: "reader", method: "POST", route: "/symbol-screening-profiles", remembersID: "profile",
			body: `{"name":"Long only","strategyScriptId":{belowAverageContract},"aggregationInterval":"4h",` +
				`"parameterValues":[{"name":"n","value":5}],"baselineSymbols":["BETAUSDT"]}`},
		{user: "reader", method: "POST", route: "/symbol-screening-runs", remembersID: "screening",
			body: `{"profileId":{profile},"symbols":"ALPHAUSDT, GAMMAUSDT, DELTAUSDT"}`},
		{user: "reader", method: "GET", route: "/symbol-screening-runs/{screening}", keepsAs: "symbol_screening_queued.json",
			isAboutLastStep: true, expects: `"status":"queued"`},
		{statements: finishedScreening},
		{user: "reader", method: "GET", route: "/symbol-screening-runs/{screening}", keepsAs: "symbol_screening_finished.json", expects: finished,
			note: "the verdicts were written to the database: a real screening needs the exchange and depends on the day"},
	},

	backtestVo{keepsAs: "backtest_queued.json", route: "/backtests", expects: `"status":"queued"`, isLeftWaiting: true, body: `{` + spotBacktest + `}`}.Steps(),
	backtestVo{keepsAs: "backtest_running.json", route: "/backtests", expects: `"status":"running"`, isLeftWaiting: true, body: `{` + spotBacktest + `}`,
		between: `UPDATE "BacktestRuns" SET status = 'running', started_at = submitted_at, replica_name = 'recorder',
			completed_bar_count = 250, total_bar_count = 984 WHERE id = {run};`,
		note: "the progress was written to the database: a real one passes too fast to be read twice alike"}.Steps(),
)

// brushAnchors are 25 points, more than an assistant is shown.
var brushAnchors = func() string {
	anchors := make([]string, 0, 25)
	for hour := range cap(anchors) {
		anchors = append(anchors, fmt.Sprintf(`{"openTime":"2026-01-%02dT%02d:00:00Z","price":"%d.5"}`, 1+hour/24, hour%24, 100+hour%7))
	}

	return strings.Join(anchors, ",")
}()

// botRuns are 30 rounds of each symbol, with and without a suggestion.
const botRuns = `
INSERT INTO "StrategyBotRunRecords" (strategy_bot_id, symbol, run_number, ran_at, result, suggested_direction, reference_price,
                                     suggested_stake, suggested_stop_loss_price, suggested_take_profit_price, suggested_quantity)
SELECT {bot}, symbol, round, timestamptz '2026-02-01 00:00:00+00' + round * interval '1 hour',
       CASE round % 3 WHEN 0 THEN 'buy' WHEN 1 THEN 'hold' ELSE 'sell' END,
       CASE round % 3 WHEN 0 THEN 'long' ELSE '' END,
       100 + round,
       CASE round % 3 WHEN 0 THEN 1000 END,
       CASE round % 3 WHEN 0 THEN (100 + round) * 0.95 END,
       CASE round % 3 WHEN 0 THEN (100 + round) * 1.1 END,
       CASE round % 3 WHEN 0 THEN 1000.0 / (100 + round) END
FROM generate_series(1, 30) AS round, (VALUES ('ALPHAUSDT'), ('BETAUSDT')) AS watched (symbol)
ORDER BY round, symbol;`

// finishedScreening gives the three candidates one verdict each: recommended, and refused at either stage.
const finishedScreening = `
UPDATE "SymbolScreeningRuns" SET status = 'succeeded', started_at = submitted_at, finished_at = submitted_at,
       processed_candidate_count = candidate_count WHERE id = {screening};
UPDATE "SymbolScreeningCandidates" SET status = 'passed', stage = 'portability', recommendation_rank = 1, findings = '{
  "historyDays": 900, "averageDailyQuoteVolume": "35000000.5",
  "segments": [
    {"startTime": "2024-01-01T00:00:00Z", "endTime": "2024-09-01T00:00:00Z", "returnRate": 0.12, "maximumDrawdown": 0.08, "closedTradeCount": 9, "liquidationCount": 0},
    {"startTime": "2024-09-01T00:00:00Z", "endTime": "2025-05-01T00:00:00Z", "returnRate": -0.03, "maximumDrawdown": 0.11, "closedTradeCount": 7, "liquidationCount": 0},
    {"startTime": "2025-05-01T00:00:00Z", "endTime": "2026-01-01T00:00:00Z", "returnRate": 0.07, "maximumDrawdown": 0.05, "closedTradeCount": 8, "liquidationCount": 0}],
  "returnWithoutBestSegment": 0.0379,
  "contribution": {"inMarketShare": 0.42, "overlapShare": 0.18, "baselineLongestGapDays": 40, "combinedLongestGapDays": 22, "gapReductionDays": 18}}'
WHERE run_id = {screening} AND symbol = 'ALPHAUSDT';
UPDATE "SymbolScreeningCandidates" SET status = 'rejected', stage = 'basicCondition', reason = '歷史只有 90 天，需要 730 天',
       findings = '{"historyDays": 90}' WHERE run_id = {screening} AND symbol = 'GAMMAUSDT';
UPDATE "SymbolScreeningCandidates" SET status = 'rejected', stage = 'portability', reason = '交易太少，無法判斷（共 2 筆，至少要 6 筆）', findings = '{
  "historyDays": 800, "averageDailyQuoteVolume": "21000000",
  "segments": [{"startTime": "2024-01-01T00:00:00Z", "endTime": "2026-01-01T00:00:00Z", "returnRate": 0.01, "maximumDrawdown": 0.02, "closedTradeCount": 2, "liquidationCount": 0}]}'
WHERE run_id = {screening} AND symbol = 'DELTAUSDT';`
