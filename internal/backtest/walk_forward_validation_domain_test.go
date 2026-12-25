package backtest

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// aWalkForwardWindow is one window as the trading service writes it; the validation return names the window.
func aWalkForwardWindow(windowName string) string {
	return `{"tuningStartTime":"2025-01-01T00:00:00Z","tuningEndTime":"2025-06-29T23:59:59.999999999Z",` +
		`"validationStartTime":"2025-06-30T00:00:00Z","validationEndTime":"2025-07-29T23:59:59.999999999Z",` +
		`"chosenValues":["20"],"tuningSelectionFigure":0.18,` +
		`"tuningSummary":{"totalReturnRate":0.18,"maximumDrawdown":0.1,"positionOpenCount":4},` +
		`"validationSummary":{"totalReturnRate":` + windowName + `,"maximumDrawdown":0.031234567890123456,"winRate":0.5,"positionOpenCount":2,` +
		`"maintenanceMarginBasis":{"source":"ladder"}},"noSelectableValues":false,"failureReason":""}`
}

const aWindowWithNothingChosen = `{"tuningStartTime":"2025-03-02T00:00:00Z","tuningEndTime":"2025-08-28T23:59:59.999999999Z",` +
	`"validationStartTime":"2025-08-29T00:00:00Z","validationEndTime":"2025-09-27T23:59:59.999999999Z",` +
	`"chosenValues":null,"tuningSelectionFigure":null,"tuningSummary":null,"validationSummary":null,"noSelectableValues":true,"failureReason":""}`

const aWindowWhoseValidationFailed = `{"tuningStartTime":"2025-04-01T00:00:00Z","tuningEndTime":"2025-09-27T23:59:59.999999999Z",` +
	`"validationStartTime":"2025-09-28T00:00:00Z","validationEndTime":"2025-10-27T23:59:59.999999999Z",` +
	`"chosenValues":["10"],"tuningSelectionFigure":0.05,"tuningSummary":{"totalReturnRate":0.05},"validationSummary":null,` +
	`"noSelectableValues":false,"failureReason":"腳本在第 7 根 K 線出錯 <x>"}`

func aWalkForwardResult(windows []string, efficiency string, combined string) string {
	return `{"selectionMetric":"totalReturnRate","axes":[{"label":"均線週期","field":"strategyScriptParameter","values":["10","20"]}],` +
		`"windows":[` + strings.Join(windows, ",") + `],"combinedValidationReturnRate":` + combined + `,"walkForwardEfficiency":` + efficiency + `}`
}

type condensedWalkForward struct {
	SelectionMetric string                       `json:"selectionMetric"`
	Axes            []string                     `json:"axes"`
	WindowCount     int                          `json:"windowCount"`
	Windows         []map[string]json.RawMessage `json:"windows"`
	Efficiency      json.RawMessage              `json:"walkForwardEfficiency"`
	Combined        json.RawMessage              `json:"combinedValidationReturnRate"`
}

func condensedWalkForwardOf(t *testing.T, result string) (condensedWalkForward, string) {
	t.Helper()
	content, isWalkForward := NewWalkForwardValidationResultDomain([]byte(result)).Condense()
	require.True(t, isWalkForward)
	condensed := condensedWalkForward{}
	require.NoError(t, json.Unmarshal([]byte(content), &condensed))

	return condensed, content
}

func TestWalkForwardValidationResultDomain_AFinishedWalkForwardValidationBecomesOneRowPerWindowThenItsTwoFigures(t *testing.T) {
	windows := []string{}
	for windowIndex := range 6 {
		windows = append(windows, aWalkForwardWindow(fmt.Sprintf("0.01%d", windowIndex)))
	}

	condensed, content := condensedWalkForwardOf(t, aWalkForwardResult(windows, "0.5", "0.045"))

	assert.Equal(t, "totalReturnRate", condensed.SelectionMetric)
	assert.Equal(t, []string{"均線週期"}, condensed.Axes)
	assert.Equal(t, 6, condensed.WindowCount)
	require.Len(t, condensed.Windows, 6)
	for windowIndex, window := range condensed.Windows {
		assert.JSONEq(t, `"2025-06-30T00:00:00Z"`, string(window["validationStartTime"]))
		assert.JSONEq(t, `"2025-07-29T23:59:59.999999999Z"`, string(window["validationEndTime"]))
		assert.JSONEq(t, `["20"]`, string(window["chosenValues"]))
		assert.Equal(t, "0.18", string(window["tuningSelectionFigure"]))
		assert.Equal(t, fmt.Sprintf("0.01%d", windowIndex), string(window["validationTotalReturnRate"]))
		// Copied as written: no decimal moves.
		assert.Equal(t, "0.031234567890123456", string(window["validationMaximumDrawdown"]))
		assert.Equal(t, "2", string(window["validationPositionOpenCount"]))
		assert.NotContains(t, window, "remark")
		assert.NotContains(t, window, "tuningSummary")
		assert.NotContains(t, window, "validationSummary")
	}
	assert.Equal(t, "0.5", string(condensed.Efficiency))
	assert.Equal(t, "0.045", string(condensed.Combined))
	// The windows come first and the two figures after them.
	assert.Less(t, strings.Index(content, `"windows"`), strings.Index(content, `"walkForwardEfficiency"`))
	assert.Less(t, strings.Index(content, `"walkForwardEfficiency"`), strings.Index(content, `"combinedValidationReturnRate"`))
	assert.NotContains(t, content, "maintenanceMarginBasis")
	assert.NotContains(t, content, "winRate")
}

func TestWalkForwardValidationResultDomain_AWalkForwardFigureThatCannotBeWorkedOutSaysSo(t *testing.T) {
	testCases := []struct {
		name               string
		result             string
		expectedEfficiency string
		expectedCombined   string
	}{
		{name: "the efficiency only", result: aWalkForwardResult([]string{aWalkForwardWindow("0.1")}, "null", "0.1"),
			expectedEfficiency: `"無法計算"`, expectedCombined: "0.1"},
		{name: "both", result: aWalkForwardResult([]string{aWindowWithNothingChosen}, "null", "null"),
			expectedEfficiency: `"無法計算"`, expectedCombined: `"無法計算"`},
		{name: "both left out", result: `{"selectionMetric":"winRate","axes":[],"windows":[]}`,
			expectedEfficiency: `"無法計算"`, expectedCombined: `"無法計算"`},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			condensed, _ := condensedWalkForwardOf(t, testCase.result)

			assert.Equal(t, testCase.expectedEfficiency, string(condensed.Efficiency))
			assert.Equal(t, testCase.expectedCombined, string(condensed.Combined))
		})
	}
}

func TestWalkForwardValidationResultDomain_AWindowWithoutAValidationResultSaysWhy(t *testing.T) {
	condensed, content := condensedWalkForwardOf(t, aWalkForwardResult(
		[]string{aWalkForwardWindow("0.1"), aWalkForwardWindow("0.2"), aWindowWithNothingChosen, aWindowWhoseValidationFailed},
		"0.5", "0.32"))

	require.Len(t, condensed.Windows, 4)
	nothingChosen := condensed.Windows[2]
	assert.JSONEq(t, `"沒有可選的旋鈕值"`, string(nothingChosen["remark"]))
	assert.Equal(t, "null", string(nothingChosen["chosenValues"]))
	assert.Equal(t, "null", string(nothingChosen["validationTotalReturnRate"]))
	assert.Equal(t, "null", string(nothingChosen["validationPositionOpenCount"]))
	failed := condensed.Windows[3]
	assert.JSONEq(t, `"腳本在第 7 根 K 線出錯 <x>"`, string(failed["remark"]))
	assert.JSONEq(t, `["10"]`, string(failed["chosenValues"]))
	assert.Equal(t, "null", string(failed["validationMaximumDrawdown"]))
	// Written back unescaped, as the trading service wrote it.
	assert.Contains(t, content, "<x>")
}

func TestWalkForwardValidationResultDomain_WhatIsNotAWalkForwardValidationResultIsLeftAlone(t *testing.T) {
	for _, content := range []string{
		`{"axes":[{"label":"槓桿","values":["2"]}],"cells":[]}`,
		`{"summary":{"totalReturnRate":0.1},"closedTrades":[]}`,
		`{"windows":null}`,
		`not json`,
	} {
		_, isWalkForward := NewWalkForwardValidationResultDomain([]byte(content)).Condense()

		assert.False(t, isWalkForward, content)
	}
}

func TestWalkForwardValidationResultDomain_ABacktestRunDetailLaysOutAWalkForwardValidationAndLeavesASweepToItsTables(t *testing.T) {
	walkingDetail := `{"id":41,"status":"succeeded","walkForwardValidation":{"windowCount":1},"result":` +
		aWalkForwardResult([]string{aWalkForwardWindow("0.1")}, "null", "0.1") + `}`
	sweptDetail := `{"id":40,"status":"succeeded","result":{"axes":[{"label":"槓桿","values":["2","3"]}],"cells":[` +
		aSweepCell(`"2"`, aSweepSummary("a")) + `,` + aSweepCell(`"3"`, aSweepSummary("b")) + `]}}`

	walking := map[string]json.RawMessage{}
	require.NoError(t, json.Unmarshal([]byte(NewBacktestResultDomain(walkingDetail).Condense()), &walking))
	swept := map[string]json.RawMessage{}
	require.NoError(t, json.Unmarshal([]byte(NewBacktestResultDomain(sweptDetail).Condense()), &swept))

	walkingResult := condensedWalkForward{}
	require.NoError(t, json.Unmarshal(walking["result"], &walkingResult))
	assert.Equal(t, 1, walkingResult.WindowCount)
	assert.Equal(t, `"無法計算"`, string(walkingResult.Efficiency))
	assert.JSONEq(t, `{"windowCount":1}`, string(walking["walkForwardValidation"]))
	assert.Contains(t, string(swept["result"]), `"segments"`)
	assert.NotContains(t, string(swept["result"]), `"windows"`)

	_, walkingHint := withoutReadingHint(t, NewBacktestResultDomain(walkingDetail).Condense())
	assert.Contains(t, walkingHint, "walkForwardEfficiency")
	_, sweptHint := withoutReadingHint(t, NewBacktestResultDomain(sweptDetail).Condense())
	assert.NotContains(t, sweptHint, "walkForwardEfficiency")
}

func TestWalkForwardValidationResultDomain_TwoAxesKeepOnlyTheirNamesInOrder(t *testing.T) {
	result := `{"selectionMetric":"winRate","axes":[{"label":"均線週期","values":["10"]},{"label":"回測止損距離","values":["1"]}],` +
		`"windows":[` + aWalkForwardWindow("0.1") + `],"walkForwardEfficiency":0.5,"combinedValidationReturnRate":0.1}`

	condensed, _ := condensedWalkForwardOf(t, result)

	assert.Equal(t, []string{"均線週期", "回測止損距離"}, condensed.Axes)
}
