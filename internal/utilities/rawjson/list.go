package rawjson

import (
	"bytes"
	"encoding/json"
	"slices"
)

// List is a JSON list whose elements are kept as they were written, without the spaces around them.
type List []json.RawMessage

// ParseList returns false for anything that is not a list. Null is an empty list.
func ParseList(content []byte) (List, bool) {
	list := List{}
	if err := json.Unmarshal(content, &list); err != nil {
		return nil, false
	}

	return list, true
}

// Encode joins the elements with commas and writes each of them byte for byte.
func (l List) Encode() json.RawMessage {
	size := len(l) + 1
	for _, element := range l {
		size += len(element)
	}
	encoded := slices.Grow([]byte{'['}, size)
	for index, element := range l {
		if index > 0 {
			encoded = append(encoded, ',')
		}
		encoded = append(encoded, element...)
	}

	return append(encoded, ']')
}

// Last is the end of the list, at most limit elements long.
func (l List) Last(limit int) List {
	return l[max(0, len(l)-limit):]
}

// Sampled takes elements at even distances, always the first and the last one, until there are limit of them. A list
// that is not longer comes back whole. The limit is at least 2.
func (l List) Sampled(limit int) List {
	if len(l) <= limit {
		return l
	}

	sampled := make(List, 0, limit)
	for index := range limit {
		sampled = append(sampled, l[index*(len(l)-1)/(limit-1)])
	}

	return sampled
}

// Equal is whether both lists hold the same values, written the same way.
func (l List) Equal(other List) bool {
	return slices.EqualFunc(l, other, func(one, another json.RawMessage) bool { return bytes.Equal(one, another) })
}
