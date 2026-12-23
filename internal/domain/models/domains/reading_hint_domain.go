package domains

import (
	"bytes"
	"encoding/json"
	"strings"
)

// readingHintFieldName is where every reply says how it is to be read.
const readingHintFieldName = "readingHint"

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
	fields := map[string]json.RawMessage{}
	if json.Unmarshal([]byte(readingHintDomain.content), &fields) != nil {
		return false
	}
	field, hasField := fields[fieldName]

	return hasField && string(field) != "null"
}

// ExplainsFinishedReplyWith is the same for a run that is asked for now and finishes
// later: while it is still queued or running there is nothing in it to read.
func (readingHintDomain ReadingHintDomain) ExplainsFinishedReplyWith(fieldName string) bool {
	fields := map[string]json.RawMessage{}
	if json.Unmarshal([]byte(readingHintDomain.content), &fields) != nil {
		return false
	}

	switch string(fields["status"]) {
	case `"queued"`, `"running"`:
		return false
	}

	return readingHintDomain.ExplainsReplyWith(fieldName)
}

// ToExplainedContent is the reply with its guide as the last key.
func (readingHintDomain ReadingHintDomain) ToExplainedContent() string {
	fields := map[string]json.RawMessage{}
	if json.Unmarshal([]byte(readingHintDomain.content), &fields) != nil || fields == nil {
		return readingHintDomain.content
	}

	// The content was read whole as an object, so its last brace is the one closing it.
	closingBraceIndex := strings.LastIndexByte(readingHintDomain.content, '}')
	explained := bytes.Buffer{}
	explained.Grow(len(readingHintDomain.content) + len(readingHintDomain.hint) + 32)
	explained.WriteString(readingHintDomain.content[:closingBraceIndex])
	if len(fields) > 0 {
		explained.WriteByte(',')
	}
	explained.WriteString(`"` + readingHintFieldName + `":`)
	encoder := json.NewEncoder(&explained)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(readingHintDomain.hint)
	// The encoder ends every value with a line break of its own.
	explained.Truncate(explained.Len() - 1)
	explained.WriteString(readingHintDomain.content[closingBraceIndex:])

	return explained.String()
}
