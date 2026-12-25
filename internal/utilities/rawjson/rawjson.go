// Package rawjson takes JSON apart and puts it together again without decoding what is inside. A figure therefore
// arrives digit for digit as it was written. No sign of HTML is escaped: an escaped "<" would reach the assistant as a
// literal escape sequence.
package rawjson

import (
	"bytes"
	"encoding/json"
	"slices"
	"strconv"
)

// Object is a JSON object whose values are kept as they were written, without the spaces around them.
type Object map[string]json.RawMessage

// ParseObject returns false for anything that is not an object, null included. Of two equal keys the last one stays.
func ParseObject(content []byte) (Object, bool) {
	object := Object{}
	if err := json.Unmarshal(content, &object); err != nil || object == nil {
		return nil, false
	}

	return object, true
}

// Encode writes the object on one line with its keys sorted, and drops the spaces between the tokens of its values.
func (o Object) Encode() json.RawMessage {
	return Encode(o)
}

// Field is one name of an object and its value.
type Field struct {
	Name  string
	Value json.RawMessage
}

// Fields are an object whose keys are written in the order given here.
type Fields []Field

// ParseFields keeps the order the keys were written in, and every one of two equal keys. It returns false for anything
// that is not an object.
func ParseFields(content []byte) (Fields, bool) {
	if _, isObject := ParseObject(content); !isObject {
		return nil, false
	}

	fields := Fields{}
	decoder := json.NewDecoder(bytes.NewReader(content))
	// The content was read whole as an object, so stepping through it cannot fail.
	_, _ = decoder.Token()
	for decoder.More() {
		name, _ := decoder.Token()
		field := Field{Name: name.(string)}
		_ = decoder.Decode(&field.Value)
		fields = append(fields, field)
	}

	return fields, true
}

// Encode writes every value byte for byte.
func (f Fields) Encode() json.RawMessage {
	encodedFields := make([][]byte, 0, len(f))
	for _, field := range f {
		encodedFields = append(encodedFields, slices.Concat(Text(field.Name), []byte{':'}, field.Value))
	}

	return slices.Concat([]byte{'{'}, bytes.Join(encodedFields, []byte{','}), []byte{'}'})
}

// Encode writes one value on one line, without the line break json.Encoder ends with. The value must be one that JSON
// can hold: text, a raw value, or a struct or map of those.
func Encode[T any](value T) json.RawMessage {
	buffer := bytes.Buffer{}
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(value)

	return bytes.TrimSuffix(buffer.Bytes(), []byte{'\n'})
}

// Text is a string as a JSON value.
func Text(text string) json.RawMessage {
	return Encode(text)
}

// Count is a whole number as a JSON value.
func Count(count int) json.RawMessage {
	return json.RawMessage(strconv.Itoa(count))
}

// IsPresent returns false for a value that was left out and for null, whatever spaces are around it.
func IsPresent(value json.RawMessage) bool {
	trimmed := bytes.TrimSpace(value)

	return len(trimmed) > 0 && string(trimmed) != "null"
}

// OrNull is the value itself, or null for one that was left out. Nothing but spaces is left out too.
func OrNull(value json.RawMessage) json.RawMessage {
	if len(bytes.TrimSpace(value)) == 0 {
		return json.RawMessage("null")
	}

	return value
}

// AppendField writes one more key at the end of an object and leaves every byte that was there as it is. Anything that
// is not an object comes back unchanged.
func AppendField(content []byte, name string, value json.RawMessage) json.RawMessage {
	object, isObject := ParseObject(content)
	if !isObject {
		return content
	}

	separator := []byte{','}
	if len(object) == 0 {
		separator = nil
	}
	// The content was read whole as an object, so its last brace is the one closing it.
	closingBraceIndex := bytes.LastIndexByte(content, '}')

	return slices.Concat(
		content[:closingBraceIndex], separator, Text(name), []byte{':'}, value, content[closingBraceIndex:])
}
