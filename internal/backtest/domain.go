package backtest

import (
	"encoding/json"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
	"github.com/CodeMachine0121/go-trading-mcp/internal/utilities/rawjson"
)

// BacktestResultDomain is one backtest result as the trading service answered it, and the
// one thing this connector does to it before an assistant reads it: make a long backtest
// small enough to read.
//
// Only the lists that grow with the length of the backtest are touched — the equity
// curve is sampled evenly, first and last point always kept, and only the most recent
// trades, deposits and purchases are kept — and wherever one was shortened, the result
// says how long it was. The in-sample and validation parts are backtest results of their
// own and are condensed by the same rules. **Nothing else is touched**: the report card is copied
// through as the trading service wrote it, figure for figure, because this connector
// explains and relays; it does not reinterpret.
//
// It is read as raw JSON fields rather than decoded into figures, which is what lets
// the report card's exact decimals pass through untouched.
//
// A backtest run's detail carries its backtest result under "result" and is condensed in place,
// and a finished one is handed on with how to read it (see BacktestReadingHintDomain);
// a walk-forward validation's windows there are laid out as a short table by
// WalkForwardValidationResultDomain, and a parameter sweep's matrix as tables by
// ParameterSweepResultDomain.
type BacktestResultDomain struct {
	content string
}

func NewBacktestResultDomain(content string) BacktestResultDomain {
	return BacktestResultDomain{content: content}
}

// ToCondensedContent is the backtest result an assistant is handed. A result with
// nothing too long in it and nothing to explain comes back exactly as it arrived,
// and so does anything that is not a backtest result at all — condensing must never be the
// reason an answer does not reach the assistant.
func (backtestResultDomain BacktestResultDomain) ToCondensedContent() string {
	condensed, isChanged := backtestPart{content: []byte(backtestResultDomain.content)}.Condense()
	if !isChanged {
		return backtestResultDomain.content
	}

	return string(condensed)
}

// backtestPart is a backtest result, or a part of one that is read by the same rules: its in-sample and validation parts.
// A backtest run counts as one too; its lists are missing and its backtest is its result.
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
	if windows, isWalkForward := NewWalkForwardValidationResultDomain(r.content).ToCondensedContent(); isWalkForward {
		condensed, isChanged = json.RawMessage(windows), true
	} else if matrix, isMatrix := NewParameterSweepResultDomain(r.content).ToCondensedContent(); isMatrix {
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
