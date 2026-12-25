package apitool

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestToolArgumentsDomain_AValueReadsInAnAddressTheWayAPersonWroteIt(t *testing.T) {
	testCases := []struct {
		name         string
		rawValue     string
		expectedText string
	}{
		{"a text loses its quotes", `"BTCUSDT"`, "BTCUSDT"},
		{"a number stays as it is", `7`, "7"},
		{"a yes or no stays as it is", `true`, "true"},
		{"a time loses its quotes", `"2026-08-28T09:00:00Z"`, "2026-08-28T09:00:00Z"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			arguments := NewToolArgumentsDomain(
				map[string]json.RawMessage{"value": json.RawMessage(testCase.rawValue)})

			assert.Equal(t, testCase.expectedText, arguments.PlainTextAt("value"))
		})
	}
}

func TestToolArgumentsDomain_AParameterThatWasNotGivenIsEmptyRatherThanAnything(t *testing.T) {
	arguments := NewToolArgumentsDomain(nil)

	assert.False(t, arguments.Has("symbol"))
	assert.Equal(t, "", arguments.PlainTextAt("symbol"))
}

func TestToolArgumentsDomain_GatheringContentsTakesOnlyWhatWasNamedAndOnlyWhatWasFilledIn(t *testing.T) {
	arguments := NewToolArgumentsDomain(map[string]json.RawMessage{
		"symbol":       json.RawMessage(`"BTCUSDT"`),
		"lookbackDays": json.RawMessage(`30`),
		"interval":     json.RawMessage(`"1h"`),
	})

	contents := arguments.EncodedSubset([]string{"symbol", "lookbackDays", "notFilledIn"})

	assert.JSONEq(t, `{"symbol":"BTCUSDT","lookbackDays":30}`, string(contents))
}

func TestToolArgumentsDomain_NothingToGatherIsNothingAtAllRatherThanAnEmptySet(t *testing.T) {
	arguments := NewToolArgumentsDomain(map[string]json.RawMessage{
		"symbol": json.RawMessage(`"BTCUSDT"`),
	})

	assert.Nil(t, arguments.EncodedSubset([]string{}))
	assert.Nil(t, arguments.EncodedSubset([]string{"notFilledIn"}))
}
