package strategybot

import (
	"github.com/CodeMachine0121/go-trading-mcp/internal/utilities/rawjson"
)

const (
	// condensedStrategyBotRunLimit is how many of the newest runs are kept.
	condensedStrategyBotRunLimit = 50
	strategyBotRunsTruncatedHint = "僅回傳最新 50 筆執行紀錄；查看特定標的請帶 symbol 參數篩選"
)

// condensedStrategyBotRunsPayload is a struct because the assistant reads its keys in this order.
type condensedStrategyBotRunsPayload struct {
	Runs          rawjson.List `json:"runs"`
	TotalCount    int          `json:"totalCount"`
	ReturnedCount int          `json:"returnedCount"`
	IsTruncated   bool         `json:"truncated"`
	Hint          string       `json:"hint"`
}

// StrategyBotRunsResponseDomain is the runs of one strategy bot as the trading service answered them, newest first. A
// long list keeps its newest runs as they were written, inside an object that says how many there were.
type StrategyBotRunsResponseDomain struct {
	content string
}

// NewStrategyBotRunsResponseDomain takes any successful answer; Condense finds out whether it is a list.
func NewStrategyBotRunsResponseDomain(content string) StrategyBotRunsResponseDomain {
	return StrategyBotRunsResponseDomain{content: content}
}

// Condense hands on a short list, and anything that is not a list, as it arrived.
func (s StrategyBotRunsResponseDomain) Condense() string {
	runs, isList := rawjson.ParseList([]byte(s.content))
	if !isList || len(runs) <= condensedStrategyBotRunLimit {
		return s.content
	}

	return string(rawjson.Encode(condensedStrategyBotRunsPayload{
		Runs:          runs[:condensedStrategyBotRunLimit],
		TotalCount:    len(runs),
		ReturnedCount: condensedStrategyBotRunLimit,
		IsTruncated:   true,
		Hint:          strategyBotRunsTruncatedHint,
	}))
}
