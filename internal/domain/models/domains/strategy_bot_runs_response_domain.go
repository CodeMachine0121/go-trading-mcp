package domains

import (
	"bytes"
	"encoding/json"
)

const (
	// condensedStrategyBotRunLimit is how many of the newest strategy bot runs an
	// assistant is handed at most before wrapping with truncation metadata.
	condensedStrategyBotRunLimit = 50
	strategyBotRunsTruncatedHint = "僅回傳最新 50 筆執行紀錄；查看特定標的請帶 symbol 參數篩選"
)

type condensedStrategyBotRunsPayload struct {
	Runs          []json.RawMessage `json:"runs"`
	TotalCount    int               `json:"totalCount"`
	ReturnedCount int               `json:"returnedCount"`
	Truncated     bool              `json:"truncated"`
	Hint          string            `json:"hint"`
}

// StrategyBotRunsResponseDomain is one strategy-bot run list answer as the trading
// service returned it (a newest-first JSON array). When it exceeds 50 entries, only the
// newest 50 raw entries are kept and wrapped with total/returned counts and a hint;
// anything at or under the limit or not a JSON array passes through untouched.
type StrategyBotRunsResponseDomain struct {
	content string
}

func NewStrategyBotRunsResponseDomain(content string) StrategyBotRunsResponseDomain {
	return StrategyBotRunsResponseDomain{content: content}
}

// ToCondensedContent returns the condensed run-list envelope when more than 50 runs
// were returned, or the original content untouched otherwise.
func (strategyBotRunsResponseDomain StrategyBotRunsResponseDomain) ToCondensedContent() string {
	runs := []json.RawMessage{}
	if decodeError := json.Unmarshal([]byte(strategyBotRunsResponseDomain.content), &runs); decodeError != nil ||
		len(runs) <= condensedStrategyBotRunLimit {
		return strategyBotRunsResponseDomain.content
	}

	keptRuns := runs[:condensedStrategyBotRunLimit]
	estimatedSize := len(strategyBotRunsTruncatedHint) + 128
	for _, run := range keptRuns {
		estimatedSize += len(run) + 1
	}

	buffer := bytes.Buffer{}
	buffer.Grow(estimatedSize)
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(condensedStrategyBotRunsPayload{
		Runs:          keptRuns,
		TotalCount:    len(runs),
		ReturnedCount: condensedStrategyBotRunLimit,
		Truncated:     true,
		Hint:          strategyBotRunsTruncatedHint,
	})

	return string(bytes.TrimSuffix(buffer.Bytes(), []byte{'\n'}))
}
