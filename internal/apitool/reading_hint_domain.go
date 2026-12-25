package apitool

import "github.com/CodeMachine0121/go-trading-mcp/internal/utilities/rawjson"

// ReadingHintFieldName is where every reply says how it is to be read.
const ReadingHintFieldName = "readingHint"

// ReadingHintDomain is one reply together with how it is to be read, so that the guide
// arrives with the figures instead of being paid for in every conversation.
//
// It only ever adds: the guide becomes the last key of a JSON object and every byte the
// trading service wrote stays as it was. A list, a sentence or anything else that is not
// an object is handed back untouched, because wrapping it would change its shape.
type ReadingHintDomain struct {
	content string
	hint    string
}

func NewReadingHintDomain(content string, hint string) ReadingHintDomain {
	return ReadingHintDomain{content: content, hint: hint}
}

// ExplainsReplyWith is whether the reply is an object that has this field filled in,
// whatever state it says it is in.
func (readingHintDomain ReadingHintDomain) ExplainsReplyWith(fieldName string) bool {
	reply, _ := rawjson.ParseObject([]byte(readingHintDomain.content))

	return rawjson.IsPresent(reply[fieldName])
}

// ExplainsFinishedReplyWith is the same for a run that is asked for now and finishes
// later: while it is still queued or running there is nothing in it to read.
func (readingHintDomain ReadingHintDomain) ExplainsFinishedReplyWith(fieldName string) bool {
	reply, _ := rawjson.ParseObject([]byte(readingHintDomain.content))
	switch string(reply["status"]) {
	case `"queued"`, `"running"`:
		return false
	}

	return rawjson.IsPresent(reply[fieldName])
}

// ToExplainedContent is the reply with its guide as the last key.
func (readingHintDomain ReadingHintDomain) ToExplainedContent() string {
	return string(rawjson.AppendField(
		[]byte(readingHintDomain.content), ReadingHintFieldName, rawjson.Text(readingHintDomain.hint)))
}
