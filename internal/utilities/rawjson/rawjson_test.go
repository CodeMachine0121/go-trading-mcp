package rawjson

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseObject_AcceptsNothingButAnObject(t *testing.T) {
	tests := []struct {
		name     string
		content  string
		want     Object
		isObject bool
	}{
		{name: "Success: values stay as written", content: ` { "price" : 1.10 , "list" : [1, 2] } `,
			want: Object{"price": json.RawMessage(`1.10`), "list": json.RawMessage(`[1, 2]`)}, isObject: true},
		{name: "Success: the last of two equal keys stays", content: `{"a":1,"a":2}`,
			want: Object{"a": json.RawMessage(`2`)}, isObject: true},
		{name: "Success: an empty object", content: `{}`, want: Object{}, isObject: true},
		{name: "Failure: null", content: `null`},
		{name: "Failure: a list", content: `[{"a":1}]`},
		{name: "Failure: cut short", content: `{"a":1`},
		{name: "Failure: nothing", content: ``},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			object, isObject := ParseObject([]byte(tt.content))

			assert.Equal(t, tt.isObject, isObject)
			assert.Equal(t, tt.want, object)
		})
	}
}

func TestObject_EncodeSortsTheKeysAndEscapesNoHTML(t *testing.T) {
	object, isObject := ParseObject([]byte(`{"b": {"z": 1.10, "a": 2}, "a": "<b> & \u003c"}`))
	require.True(t, isObject)

	assert.Equal(t, `{"a":"<b> & \u003c","b":{"z":1.10,"a":2}}`, string(object.Encode()))
}

func TestFields_EncodeKeepsTheOrderAndEveryByte(t *testing.T) {
	tests := []struct {
		name   string
		fields Fields
		want   string
	}{
		{name: "Success: in the order given", want: `{"b":[1, 2],"a<":1.10}`, fields: Fields{
			{Name: "b", Value: json.RawMessage(`[1, 2]`)}, {Name: "a<", Value: json.RawMessage(`1.10`)}}},
		{name: "Success: none at all", want: `{}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, string(tt.fields.Encode()))
		})
	}
}

func TestParseFields_KeepsTheOrderTheKeysWereWrittenIn(t *testing.T) {
	tests := []struct {
		name     string
		content  string
		want     Fields
		isObject bool
	}{
		{name: "Success: order, spaces and equal keys", content: ` { "b" : 1.10 , "a" : [1, 2] , "b" : null } `,
			want: Fields{{Name: "b", Value: json.RawMessage(`1.10`)}, {Name: "a", Value: json.RawMessage(`[1, 2]`)},
				{Name: "b", Value: json.RawMessage(`null`)}}, isObject: true},
		{name: "Success: an empty object", content: `{}`, want: Fields{}, isObject: true},
		{name: "Failure: null", content: `null`},
		{name: "Failure: a list", content: `[1]`},
		{name: "Failure: left out", content: ``},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fields, isObject := ParseFields([]byte(tt.content))

			assert.Equal(t, tt.isObject, isObject)
			assert.Equal(t, tt.want, fields)
		})
	}
}

func TestText_EscapesOnlyWhatJSONNeeds(t *testing.T) {
	assert.Equal(t, `"<a> & \"b\"\n無法計算"`, string(Text("<a> & \"b\"\n無法計算")))
}

func TestCount(t *testing.T) {
	assert.Equal(t, `50000`, string(Count(50000)))
}

func TestIsPresentAndOrNull(t *testing.T) {
	tests := []struct {
		name      string
		value     string
		isPresent bool
		orNull    string
	}{
		{name: "a value", value: `0`, isPresent: true, orNull: `0`},
		{name: "an empty text", value: `""`, isPresent: true, orNull: `""`},
		{name: "null", value: `null`, orNull: `null`},
		{name: "left out", value: ``, orNull: `null`},
		{name: "a value between spaces", value: " 0\n", isPresent: true, orNull: " 0\n"},
		{name: "null between spaces", value: "\t null ", orNull: "\t null "},
		{name: "nothing but spaces", value: " \r\n\t", orNull: `null`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.isPresent, IsPresent(json.RawMessage(tt.value)))
			assert.Equal(t, tt.orNull, string(OrNull(json.RawMessage(tt.value))))
		})
	}
}

func TestAppendField_LeavesEveryOtherByteAlone(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    string
	}{
		{name: "Success: the spaces stay", content: "{ \"b\" : 1.10 ,\n \"a\" : \"}\" }\n",
			want: "{ \"b\" : 1.10 ,\n \"a\" : \"}\" ,\"hint\":\"<\"}\n"},
		{name: "Success: an empty object gets no comma", content: `{ }`, want: `{ "hint":"<"}`},
		{name: "Failure: a list is left alone", content: `[1]`, want: `[1]`},
		{name: "Failure: null is left alone", content: `null`, want: `null`},
		{name: "Failure: a sentence is left alone", content: `not JSON }`, want: `not JSON }`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			content := []byte(tt.content)

			assert.Equal(t, tt.want, string(AppendField(content, "hint", Text("<"))))
			assert.Equal(t, tt.content, string(content), "the content that was handed in must not change")
		})
	}
}
