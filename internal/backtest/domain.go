package backtest

import (
	"encoding/json"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
	"github.com/CodeMachine0121/go-trading-mcp/internal/utilities/rawjson"
)

// BacktestResultDomain is one backtest result, or the detail of a run that carries one, made small enough for an
// assistant to read.
//
// Only the lists that grow with the length of the backtest are shortened, and the result then says how long they were.
// The in-sample and validation parts are results of their own and follow the same rules. Everything else is copied as
// the trading service wrote it: the figures stay raw JSON, so no decimal moves.
type BacktestResultDomain struct {
	content string
}

// NewBacktestResultDomain takes any successful answer; Condense finds out whether it is a backtest result.
func NewBacktestResultDomain(content string) BacktestResultDomain {
	return BacktestResultDomain{content: content}
}

// Condense hands on whatever has nothing too long in it and nothing to explain exactly as it arrived, and so anything
// that is not a backtest result: condensing is never the reason an answer gets lost.
func (b BacktestResultDomain) Condense() string {
	condensed, isChanged := backtestPart{content: []byte(b.content)}.Condense()
	if !isChanged {
		return b.content
	}

	return string(condensed)
}

// backtestPart is a backtest result, or a part of one that is read by the same rules: its in-sample and validation
// parts. A backtest run counts as one too; its lists are missing and its backtest is its result.
type backtestPart struct {
	content json.RawMessage
}

// Condense is the part with its long lists shortened, also those of the parts in it. False means it stays as it is.
func (p backtestPart) Condense() (json.RawMessage, bool) {
	fields, isObject := rawjson.ParseObject(p.content)
	if !isObject {
		return nil, false
	}

	isChanged := false
	for _, list := range recordLists {
		isChanged = list.ShortenIn(fields) || isChanged
	}
	for _, name := range []string{"inSample", "validation"} {
		if condensed, isCondensed := (backtestPart{content: fields[name]}).Condense(); isCondensed {
			fields[name] = condensed
			isChanged = true
		}
	}
	if condensed, isCondensed := newRunResult(fields).Condense(); isCondensed {
		fields["result"] = condensed
		isChanged = true
	}
	if !isChanged {
		return nil, false
	}

	return fields.Encode(), true
}

// runResult is what a backtest run carries under "result": a backtest result, or, where that would be, the windows of a
// walk-forward validation or the matrix of a parameter sweep.
type runResult struct {
	content json.RawMessage
	// isFinished is false while the run is queued or running: there is nothing in the result to read yet.
	isFinished bool
}

func newRunResult(run rawjson.Object) runResult {
	status := string(run["status"])

	return runResult{content: run["result"], isFinished: status != `"queued"` && status != `"running"`}
}

// Condense is the result laid out for reading, with how to read it once the run has finished. The guide goes on the
// whole result once: its in-sample and validation parts are read by the same one. False means it stays as it is.
func (r runResult) Condense() (json.RawMessage, bool) {
	condensed, isChanged := r.content, false
	if windows, isWalkForward := NewWalkForwardValidationResultDomain(r.content).Condense(); isWalkForward {
		condensed, isChanged = json.RawMessage(windows), true
	} else if matrix, isMatrix := NewParameterSweepResultDomain(r.content).Condense(); isMatrix {
		condensed, isChanged = json.RawMessage(matrix), true
	} else if backtest, isCondensed := (backtestPart{content: r.content}).Condense(); isCondensed {
		condensed, isChanged = backtest, true
	}

	hint, isRecognised := NewBacktestReadingHintDomain(condensed).Hint()
	if !isRecognised || !r.isFinished {
		return condensed, isChanged
	}

	return rawjson.AppendField(condensed, apitool.ReadingHintFieldName, rawjson.Text(hint)), true
}
