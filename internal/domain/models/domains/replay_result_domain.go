package domains

import (
	"bytes"
	"encoding/json"
	"strconv"
)

const (
	// condensedEquityCurvePointLimit is how many equity curve points an assistant is
	// handed at most. Two hundred still draws the shape of a curve; fifty thousand
	// fill the room the assistant has for reading the report card.
	condensedEquityCurvePointLimit = 200
	// condensedRecordLimit is how many of the most recent trades, deposits or purchases
	// an assistant is handed at most.
	condensedRecordLimit = 100
)

// condensedRecordLists are the lists that gain a line each time something happens in a
// replay, oldest first, and where the result says how long each one was.
var condensedRecordLists = []struct {
	name           string
	totalCountName string
}{
	{name: "closedTrades", totalCountName: "closedTradeTotalCount"},
	{name: "deposits", totalCountName: "depositTotalCount"},
	{name: "orders", totalCountName: "orderTotalCount"},
}

// ReplayResultDomain is one replay result as the trading service answered it, and the
// one thing this connector does to it before an assistant reads it: make a long replay
// small enough to read.
//
// Only the lists that grow with the length of the replay are touched — the equity
// curve is sampled evenly, first and last point always kept, and only the most recent
// trades, deposits and purchases are kept — and wherever one was shortened, the result
// says how long it was. The in-sample and validation parts are replay results of their
// own and are condensed by the same rules. **Nothing else is touched**: the report card is copied
// through as the trading service wrote it, figure for figure, because this connector
// explains and relays; it does not reinterpret.
//
// It is read as raw JSON fields rather than decoded into figures, which is what lets
// the report card's exact decimals pass through untouched.
//
// A backtest run's detail carries its replay result under "result" and is condensed in place,
// and a finished one is handed on with how to read it (see ReplayReadingHintDomain);
// a walk-forward validation's windows there are laid out as a short table by
// WalkForwardValidationResultDomain, and a parameter sweep's matrix as tables by
// ParameterSweepResultDomain.
type ReplayResultDomain struct {
	content string
}

func NewReplayResultDomain(content string) ReplayResultDomain {
	return ReplayResultDomain{content: content}
}

// ToCondensedContent is the replay result an assistant is handed. A result with
// nothing too long in it and nothing to explain comes back exactly as it arrived,
// and so does anything that is not a replay result at all — condensing must never be the
// reason an answer does not reach the assistant.
func (replayResultDomain ReplayResultDomain) ToCondensedContent() string {
	condensed, isChanged := replayResultDomain.condense([]byte(replayResultDomain.content))
	if !isChanged {
		return replayResultDomain.content
	}

	return string(condensed)
}

func (replayResultDomain ReplayResultDomain) condense(raw []byte) ([]byte, bool) {
	fields := map[string]json.RawMessage{}
	if decodeError := json.Unmarshal(raw, &fields); decodeError != nil || fields == nil {
		return raw, false
	}

	// shortenedLists are the lists written back shorter, joined by hand below so that
	// every element is copied through exactly as the trading service wrote it.
	shortenedLists := map[string][]json.RawMessage{}

	equityPoints := []json.RawMessage{}
	if json.Unmarshal(fields["equityCurve"], &equityPoints) == nil &&
		len(equityPoints) > condensedEquityCurvePointLimit {
		sampledPoints := make([]json.RawMessage, 0, condensedEquityCurvePointLimit)
		lastIndex := len(equityPoints) - 1
		for sampleIndex := range condensedEquityCurvePointLimit {
			sampledPoints = append(sampledPoints,
				equityPoints[sampleIndex*lastIndex/(condensedEquityCurvePointLimit-1)])
		}

		shortenedLists["equityCurve"] = sampledPoints
		fields["equityCurvePointTotalCount"] = json.RawMessage(strconv.Itoa(len(equityPoints)))
	}

	for _, recordList := range condensedRecordLists {
		records := []json.RawMessage{}
		if json.Unmarshal(fields[recordList.name], &records) == nil && len(records) > condensedRecordLimit {
			shortenedLists[recordList.name] = records[len(records)-condensedRecordLimit:]
			fields[recordList.totalCountName] = json.RawMessage(strconv.Itoa(len(records)))
		}
	}

	for listName, keptElements := range shortenedLists {
		estimatedListSize := len(keptElements) + 1
		for _, element := range keptElements {
			estimatedListSize += len(element)
		}

		joined := bytes.Buffer{}
		joined.Grow(estimatedListSize)
		joined.WriteByte('[')
		for elementIndex, element := range keptElements {
			if elementIndex > 0 {
				joined.WriteByte(',')
			}
			joined.Write(element)
		}
		joined.WriteByte(']')
		fields[listName] = joined.Bytes()
	}
	isChanged := len(shortenedLists) > 0

	for _, partName := range []string{"inSample", "validation", "result"} {
		part, hasPart := fields[partName]
		if !hasPart {
			continue
		}

		condensedPart, isPartChanged := part, false
		if partName == "result" {
			// A finished walk-forward validation carries its windows, and a finished parameter sweep a matrix, where a report would be.
			if condensedWindows, isWalkForward := NewWalkForwardValidationResultDomain(part).ToCondensedContent(); isWalkForward {
				condensedPart, isPartChanged = []byte(condensedWindows), true
			} else if condensedMatrix, isMatrix := NewParameterSweepResultDomain(part).ToCondensedContent(); isMatrix {
				condensedPart, isPartChanged = []byte(condensedMatrix), true
			}
		}
		if !isPartChanged {
			condensedPart, isPartChanged = replayResultDomain.condense(part)
		}

		// The guide goes on the whole result once; its in-sample and validation parts are read by the same one.
		if partName == "result" {
			hint, isRecognised := NewReplayReadingHintDomain(condensedPart).Hint()
			if isRecognised && NewReadingHintDomain(string(raw), hint).ExplainsFinishedReplyWith(partName) {
				condensedPart = []byte(NewReadingHintDomain(string(condensedPart), hint).ToExplainedContent())
				isPartChanged = true
			}
		}

		if isPartChanged {
			fields[partName] = json.RawMessage(condensedPart)
			isChanged = true
		}
	}

	if !isChanged {
		return raw, false
	}

	// Written back without HTML escaping, the way the trading service wrote it: an
	// escaped "<" or "&" in a strategy's name would reach the assistant as a literal
	// escape sequence.
	estimatedObjectSize := 2
	for fieldName, fieldValue := range fields {
		estimatedObjectSize += len(fieldName) + len(fieldValue) + 4
	}
	buffer := bytes.Buffer{}
	buffer.Grow(estimatedObjectSize)
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	// Every field is JSON the trading service wrote or a list joined from its own
	// elements, so there is nothing here that can fail to encode.
	_ = encoder.Encode(fields)

	return bytes.TrimSuffix(buffer.Bytes(), []byte{'\n'}), true
}
