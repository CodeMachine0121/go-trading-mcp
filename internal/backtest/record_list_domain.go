package backtest

import "github.com/CodeMachine0121/go-trading-mcp/internal/utilities/rawjson"

const (
	// condensedEquityCurvePointLimit is how many equity curve points an assistant is
	// handed at most. Two hundred still draws the shape of a curve; fifty thousand
	// fill the room the assistant has for reading the report card.
	condensedEquityCurvePointLimit = 200
	// condensedRecordLimit is how many of the most recent trades, deposits or purchases
	// an assistant is handed at most.
	condensedRecordLimit = 100
)

// recordList is a list of a backtest result that gains a line each time something happens, oldest first.
type recordList struct {
	name string
	// totalCountName is where the result says how long the list was, once it has been shortened.
	totalCountName string
	limit          int
	// shorten chooses the lines to keep, at most limit of them.
	shorten func(records rawjson.List, limit int) rawjson.List
}

// recordLists are the only parts of a backtest result that grow with its length.
var recordLists = []recordList{
	{name: "equityCurve", totalCountName: "equityCurvePointTotalCount",
		limit: condensedEquityCurvePointLimit, shorten: rawjson.List.Sampled},
	{name: "closedTrades", totalCountName: "closedTradeTotalCount", limit: condensedRecordLimit, shorten: rawjson.List.Last},
	{name: "deposits", totalCountName: "depositTotalCount", limit: condensedRecordLimit, shorten: rawjson.List.Last},
	{name: "orders", totalCountName: "orderTotalCount", limit: condensedRecordLimit, shorten: rawjson.List.Last},
}

// ShortenIn shortens this list where it stands in the result. False means the result has no such list, or a short one.
func (l recordList) ShortenIn(result rawjson.Object) bool {
	records, isList := rawjson.ParseList(result[l.name])
	if !isList || len(records) <= l.limit {
		return false
	}

	result[l.name] = l.shorten(records, l.limit).Encode()
	result[l.totalCountName] = rawjson.Count(len(records))

	return true
}
