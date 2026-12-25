package domains_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/domains"
)

func TestAReadingHintIsTheLastKeyAndNothingElseMoves(t *testing.T) {
	testCases := []struct {
		name     string
		content  string
		expected string
	}{
		{name: "an object", content: `{"z":1.10,"a":"0.30"}`, expected: `{"z":1.10,"a":"0.30","readingHint":"先看 <總數> & \"筆數\"\n再看"}`},
		{name: "its own spacing is kept", content: "{ \"z\" : 1 }\n", expected: "{ \"z\" : 1 ,\"readingHint\":\"先看 <總數> & \\\"筆數\\\"\\n再看\"}\n"},
		{name: "an empty object", content: `{}`, expected: `{"readingHint":"先看 <總數> & \"筆數\"\n再看"}`},
		{name: "a list", content: `[{"a":1}]`, expected: `[{"a":1}]`},
		{name: "a sentence", content: "已完成（交易服務沒有回傳內容）", expected: "已完成（交易服務沒有回傳內容）"},
		{name: "nothing", content: "null", expected: "null"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			assert.Equal(t, testCase.expected,
				domains.NewReadingHintDomain(testCase.content, "先看 <總數> & \"筆數\"\n再看").ToExplainedContent())
		})
	}
}

func TestAReplyThatIsNotARunIsExplainedInAnyState(t *testing.T) {
	testCases := []struct {
		name     string
		content  string
		expected bool
	}{
		{name: "says no state", content: `{"watchedSymbols":[]}`, expected: true},
		{name: "running", content: `{"status":"running","watchedSymbols":[]}`, expected: true},
		{name: "queued", content: `{"status":"queued","watchedSymbols":[]}`, expected: true},
		{name: "field missing", content: `{"status":"running"}`, expected: false},
		{name: "field empty", content: `{"watchedSymbols":null}`, expected: false},
		{name: "a list", content: `[{"watchedSymbols":[]}]`, expected: false},
		{name: "a sentence", content: "已完成", expected: false},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			assert.Equal(t, testCase.expected,
				domains.NewReadingHintDomain(testCase.content, "讀法").ExplainsReplyWith("watchedSymbols"))
		})
	}
}

func TestOnlyAFinishedReplyOfTheRightKindIsExplained(t *testing.T) {
	testCases := []struct {
		name     string
		content  string
		expected bool
	}{
		{name: "carries the field", content: `{"candidates":[]}`, expected: true},
		{name: "finished", content: `{"status":"succeeded","candidates":[]}`, expected: true},
		{name: "cancelled", content: `{"status":"cancelled","candidates":[]}`, expected: true},
		{name: "queued", content: `{"status":"queued","candidates":[]}`, expected: false},
		{name: "running", content: `{"status":"running","candidates":[]}`, expected: false},
		{name: "field missing", content: `{"status":"succeeded"}`, expected: false},
		{name: "field empty", content: `{"status":"succeeded","candidates":null}`, expected: false},
		{name: "a list", content: `[{"candidates":[]}]`, expected: false},
		{name: "a sentence", content: "已完成", expected: false},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			assert.Equal(t, testCase.expected,
				domains.NewReadingHintDomain(testCase.content, "讀法").ExplainsFinishedReplyWith("candidates"))
		})
	}
}
