package apitool

import "encoding/json"

// ToolArgumentsDomain is what the assistant filled in for one call.
//
// The values stay raw JSON. What a value means is for the trading service to say, and reading it into a Go type would
// be a second opinion that can disagree with the first.
type ToolArgumentsDomain struct {
	values map[string]json.RawMessage
}

// NewToolArgumentsDomain reads nil as no arguments.
func NewToolArgumentsDomain(values map[string]json.RawMessage) ToolArgumentsDomain {
	if values == nil {
		return ToolArgumentsDomain{values: map[string]json.RawMessage{}}
	}

	return ToolArgumentsDomain{values: values}
}

// Has is whether the parameter was filled in at all. A null counts as filled in.
func (t ToolArgumentsDomain) Has(name string) bool {
	_, isFilledIn := t.values[name]

	return isFilledIn
}

// PlainTextAt is the value as it is written in an address. A string loses its quotation marks: with them, the trading
// service would look for a symbol called "BTCUSDT", marks included.
func (t ToolArgumentsDomain) PlainTextAt(name string) string {
	rawValue, isFilledIn := t.values[name]
	if !isFilledIn {
		return ""
	}

	var text string
	if json.Unmarshal(rawValue, &text) == nil {
		return text
	}

	return string(rawValue)
}

// EncodedSubset is the named arguments as one JSON object, for the body of a request. A name that was not filled in is
// left out, because the trading service can tell a missing field from a null one. Without any of them there is no body:
// the result is nil and not an empty object.
func (t ToolArgumentsDomain) EncodedSubset(names []string) []byte {
	subset := make(map[string]json.RawMessage, len(names))
	for _, name := range names {
		if rawValue, isFilledIn := t.values[name]; isFilledIn {
			subset[name] = rawValue
		}
	}

	if len(subset) == 0 {
		return nil
	}

	encodedSubset, err := json.Marshal(subset)
	if err != nil {
		return nil
	}

	return encodedSubset
}
