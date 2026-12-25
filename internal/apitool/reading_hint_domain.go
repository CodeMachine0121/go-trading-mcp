package apitool

import "github.com/CodeMachine0121/go-trading-mcp/internal/utilities/rawjson"

// ReadingHintFieldName is the field in which every answer says how it is to be read.
const ReadingHintFieldName = "readingHint"

// ReadingHintDomain is one answer together with how it is to be read. The guide arrives with the figures instead of
// being paid for in every conversation.
//
// It only adds: the guide becomes the last key of a JSON object, and every byte the trading service wrote stays as it
// was. Anything that is not an object is handed back untouched, because wrapping it would change its shape.
type ReadingHintDomain struct {
	content string
	hint    string
}

// NewReadingHintDomain takes an answer as it arrived and the guide to it.
func NewReadingHintDomain(content string, hint string) ReadingHintDomain {
	return ReadingHintDomain{content: content, hint: hint}
}

// CanExplain is whether the answer is an object that has this field filled in, whatever state it says it is in.
func (r ReadingHintDomain) CanExplain(fieldName string) bool {
	reply, _ := rawjson.ParseObject([]byte(r.content))

	return rawjson.IsPresent(reply[fieldName])
}

// CanExplainFinished is the same for a run, which has nothing to read in it while it is queued or running.
func (r ReadingHintDomain) CanExplainFinished(fieldName string) bool {
	reply, _ := rawjson.ParseObject([]byte(r.content))
	switch string(reply["status"]) {
	case `"queued"`, `"running"`:
		return false
	}

	return rawjson.IsPresent(reply[fieldName])
}

// ToExplainedContent is the answer with its guide as the last key.
func (r ReadingHintDomain) ToExplainedContent() string {
	return string(rawjson.AppendField(
		[]byte(r.content), ReadingHintFieldName, rawjson.Text(r.hint)))
}
