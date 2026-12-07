package vo

// ResponseCondensationKind names which response shape an ability condenses before
// handing a successful answer to the assistant.
//
// Each ability declares at most one kind on itself; the relay path stays a single
// switch without per-tool handlers.
type ResponseCondensationKind string

const (
	// ResponseCondensationNone hands the trading service's answer on untouched.
	ResponseCondensationNone ResponseCondensationKind = ""
	// ResponseCondensationReplayResult samples long equity curves and keeps the most recent trades.
	ResponseCondensationReplayResult ResponseCondensationKind = "replayResult"
	// ResponseCondensationStrategyScriptList omits script source code from list entries.
	ResponseCondensationStrategyScriptList ResponseCondensationKind = "strategyScriptList"
	// ResponseCondensationStrategyBotRuns keeps the newest runs when a bot has many.
	ResponseCondensationStrategyBotRuns ResponseCondensationKind = "strategyBotRuns"
	// ResponseCondensationKCandleSeries keeps the latest contiguous candles when a series is long.
	ResponseCondensationKCandleSeries ResponseCondensationKind = "kCandleSeries"
	// ResponseCondensationChartDrawingBoard samples dense freehand brush strokes.
	ResponseCondensationChartDrawingBoard ResponseCondensationKind = "chartDrawingBoard"
)
