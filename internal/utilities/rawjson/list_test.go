package rawjson

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseList_AcceptsNothingButAList(t *testing.T) {
	tests := []struct {
		name    string
		content string
		// encoded is the list written back.
		encoded string
		isList  bool
	}{
		{name: "Success: every element stays as written", content: ` [ 1.10 , {"b": 1, "a": "<"} , null ] `,
			encoded: `[1.10,{"b": 1, "a": "<"},null]`, isList: true},
		{name: "Success: an empty list", content: `[]`, encoded: `[]`, isList: true},
		{name: "Success: null is an empty list", content: `null`, encoded: `[]`, isList: true},
		{name: "Failure: an object", content: `{"a":1}`, encoded: `[]`},
		{name: "Failure: left out", content: ``, encoded: `[]`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			list, isList := ParseList([]byte(tt.content))

			assert.Equal(t, tt.isList, isList)
			assert.Equal(t, tt.encoded, string(list.Encode()))
		})
	}
}

func TestList_Shortened(t *testing.T) {
	list, isList := ParseList([]byte(`[0,1,2,3,4,5,6,7,8,9]`))
	require.True(t, isList)
	tests := []struct {
		name string
		got  List
		want string
	}{
		{name: "sampled: both ends stay", got: list.Sampled(4), want: `[0,3,6,9]`},
		{name: "sampled: distances are rounded down", got: list.Sampled(5), want: `[0,2,4,6,9]`},
		{name: "sampled: only the ends", got: list.Sampled(2), want: `[0,9]`},
		{name: "sampled: a list that fits is whole", got: list.Sampled(10), want: `[0,1,2,3,4,5,6,7,8,9]`},
		{name: "last: the end of the list", got: list.Last(3), want: `[7,8,9]`},
		{name: "last: a list that fits is whole", got: list.Last(11), want: `[0,1,2,3,4,5,6,7,8,9]`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, string(tt.got.Encode()))
		})
	}
}

func TestList_Equal(t *testing.T) {
	tests := []struct {
		name  string
		other string
		want  bool
	}{
		{name: "the same values", other: `[ "a" , 1.10 ]`, want: true},
		{name: "written another way", other: `["a",1.1]`},
		{name: "one fewer", other: `["a"]`},
	}
	list, isList := ParseList([]byte(`["a",1.10]`))
	require.True(t, isList)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			other, isList := ParseList([]byte(tt.other))
			require.True(t, isList)

			assert.Equal(t, tt.want, list.Equal(other))
		})
	}
}
