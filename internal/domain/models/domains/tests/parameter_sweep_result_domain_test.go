package domains_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/domains"
)

type condensedMatrix struct {
	Axes        []json.RawMessage                         `json:"axes"`
	CellCount   int                                       `json:"cellCount"`
	Segments    map[string]map[string][][]json.RawMessage `json:"segments"`
	FailedCells []struct {
		Values        []json.RawMessage `json:"values"`
		FailureReason string            `json:"failureReason"`
	} `json:"failedCells"`
}

// aSweepSummary is one cell's summary; the return rate names the cell so a test can see where it landed.
func aSweepSummary(cellName string) string {
	return fmt.Sprintf(`{"totalReturnRate":"%s","finalEquity":"10123.456789012345678901","winRate":null,`+
		`"maintenanceMarginBasis":{"source":"ladder"}}`, cellName)
}

func aSweepCell(values string, summary string) string {
	return `{"values":[` + values + `],"summary":` + summary + `,"inSampleSummary":null,"validationSummary":null,"failureReason":""}`
}

func aSweepMatrix(axes []string, cells []string) string {
	return `{"axes":[` + strings.Join(axes, ",") + `],"cells":[` + strings.Join(cells, ",") + `]}`
}

func condensedMatrixOf(t *testing.T, matrix string) condensedMatrix {
	t.Helper()
	content, isMatrix := domains.NewParameterSweepResultDomain([]byte(matrix)).ToCondensedContent()
	require.True(t, isMatrix)
	condensed := condensedMatrix{}
	require.NoError(t, json.Unmarshal([]byte(content), &condensed))

	return condensed
}

func tableOf(t *testing.T, condensed condensedMatrix, segment string, figure string) [][]string {
	t.Helper()
	table, hasTable := condensed.Segments[segment][figure]
	require.True(t, hasTable, "%s/%s", segment, figure)
	rows := [][]string{}
	for _, row := range table {
		cells := []string{}
		for _, cell := range row {
			cells = append(cells, string(cell))
		}
		rows = append(rows, cells)
	}

	return rows
}

const (
	emaPeriodAxis = `{"label":"均線週期","field":"strategyScriptParameter","strategyScriptParameterName":"均線週期","signalSourceLabel":"","values":["10","20","30"]}`
	stopLossAxis  = `{"label":"回測止損距離","field":"stopLossPercentage","strategyScriptParameterName":"","signalSourceLabel":"","values":["1","2"]}`
)

func twoAxisCells(summaryOf func(cellName string) string) []string {
	cells := []string{}
	for _, emaPeriod := range []string{"10", "20", "30"} {
		for _, stopLoss := range []string{"1", "2"} {
			cells = append(cells, aSweepCell(`"`+emaPeriod+`","`+stopLoss+`"`, summaryOf(emaPeriod+"x"+stopLoss)))
		}
	}

	return cells
}

func TestAParameterSweepIsLaidOutAsOneTablePerFigure(t *testing.T) {
	t.Run("two axes make three rows of two", func(t *testing.T) {
		condensed := condensedMatrixOf(t, aSweepMatrix([]string{emaPeriodAxis, stopLossAxis}, twoAxisCells(aSweepSummary)))

		assert.Equal(t, 6, condensed.CellCount)
		require.Len(t, condensed.Axes, 2)
		assert.JSONEq(t, emaPeriodAxis, string(condensed.Axes[0]))
		assert.JSONEq(t, stopLossAxis, string(condensed.Axes[1]))
		assert.Equal(t, [][]string{
			{`"10x1"`, `"10x2"`}, {`"20x1"`, `"20x2"`}, {`"30x1"`, `"30x2"`},
		}, tableOf(t, condensed, "whole", "totalReturnRate"))
		assert.Equal(t, `"10123.456789012345678901"`, tableOf(t, condensed, "whole", "finalEquity")[2][1])
		assert.Equal(t, "null", tableOf(t, condensed, "whole", "winRate")[0][0])
		assert.NotContains(t, condensed.Segments["whole"], "maintenanceMarginBasis")
		assert.Empty(t, condensed.FailedCells)
		content, _ := domains.NewParameterSweepResultDomain(
			[]byte(aSweepMatrix([]string{emaPeriodAxis, stopLossAxis}, twoAxisCells(aSweepSummary)))).ToCondensedContent()
		assert.Equal(t, 1, strings.Count(content, `"totalReturnRate":[`), "one table per figure")
	})

	t.Run("one axis is a single row", func(t *testing.T) {
		leverageAxis := `{"label":"槓桿","field":"leverage","values":["2","3","5","10"]}`
		cells := []string{}
		for _, leverage := range []string{"2", "3", "5", "10"} {
			cells = append(cells, aSweepCell(`"`+leverage+`"`, aSweepSummary("L"+leverage)))
		}

		condensed := condensedMatrixOf(t, aSweepMatrix([]string{leverageAxis}, cells))

		assert.Equal(t, [][]string{{`"L2"`, `"L3"`, `"L5"`, `"L10"`}}, tableOf(t, condensed, "whole", "totalReturnRate"))
	})

	t.Run("a split sweep gives the in-sample and validation tables and no whole", func(t *testing.T) {
		cells := []string{}
		for _, stopLoss := range []string{"1", "2"} {
			cells = append(cells, `{"values":["`+stopLoss+`"],"summary":`+aSweepSummary("whole"+stopLoss)+
				`,"inSampleSummary":`+aSweepSummary("in"+stopLoss)+`,"validationSummary":`+aSweepSummary("out"+stopLoss)+`,"failureReason":""}`)
		}

		condensed := condensedMatrixOf(t, aSweepMatrix([]string{stopLossAxis}, cells))

		assert.NotContains(t, condensed.Segments, "whole")
		assert.Equal(t, [][]string{{`"in1"`, `"in2"`}}, tableOf(t, condensed, "inSample", "totalReturnRate"))
		assert.Equal(t, [][]string{{`"out1"`, `"out2"`}}, tableOf(t, condensed, "validation", "totalReturnRate"))
	})

	t.Run("failed cells are empty in every table and listed with their reason", func(t *testing.T) {
		cells := []string{}
		for _, emaPeriod := range []string{"10", "20", "30"} {
			for _, stopLoss := range []string{"1", "2"} {
				if emaPeriod == "20" {
					cells = append(cells, `{"values":["20","`+stopLoss+`"],"summary":null,"inSampleSummary":null,`+
						`"validationSummary":null,"failureReason":"腳本在第 2 根 K 線出錯"}`)
					continue
				}
				cells = append(cells, aSweepCell(`"`+emaPeriod+`","`+stopLoss+`"`, aSweepSummary(emaPeriod+"x"+stopLoss)))
			}
		}

		condensed := condensedMatrixOf(t, aSweepMatrix([]string{emaPeriodAxis, stopLossAxis}, cells))

		for _, figure := range []string{"totalReturnRate", "finalEquity"} {
			table := tableOf(t, condensed, "whole", figure)
			assert.Equal(t, []string{"null", "null"}, table[1], figure)
			assert.NotEqual(t, "null", table[0][0], figure)
		}
		require.Len(t, condensed.FailedCells, 2)
		for stopLossIndex, failedCell := range condensed.FailedCells {
			assert.Equal(t, "腳本在第 2 根 K 線出錯", failedCell.FailureReason)
			assert.JSONEq(t, `"20"`, string(failedCell.Values[0]))
			assert.JSONEq(t, fmt.Sprintf(`"%d"`, stopLossIndex+1), string(failedCell.Values[1]))
		}
	})

	t.Run("a figure the summaries newly carry becomes one more table", func(t *testing.T) {
		condensed := condensedMatrixOf(t, aSweepMatrix([]string{emaPeriodAxis, stopLossAxis},
			twoAxisCells(func(cellName string) string {
				return `{"totalReturnRate":"` + cellName + `","sharpeRatio":1.25}`
			})))

		assert.Equal(t, []string{"1.25", "1.25"}, tableOf(t, condensed, "whole", "sharpeRatio")[0])
		assert.Len(t, condensed.Segments["whole"], 2)
	})

	t.Run("a summary that is not an object has no figures", func(t *testing.T) {
		condensed := condensedMatrixOf(t, aSweepMatrix([]string{stopLossAxis},
			[]string{aSweepCell(`"1"`, `"odd"`), aSweepCell(`"2"`, `{"totalReturnRate":"x"}`)}))

		assert.Equal(t, [][]string{{"null", `"x"`}}, tableOf(t, condensed, "whole", "totalReturnRate"))
	})
}

func TestAnythingButAReadableMatrixIsNotLaidOut(t *testing.T) {
	testCases := []struct {
		name    string
		content string
	}{
		{name: "not JSON", content: `not json`},
		{name: "a single replay's report", content: `{"symbol":"BTCUSDT","summary":{"totalReturnRate":0.1}}`},
		{name: "three axes", content: aSweepMatrix(
			[]string{`{"label":"a","values":["1"]}`, `{"label":"b","values":["1"]}`, `{"label":"c","values":["1"]}`},
			[]string{aSweepCell(`"1","1","1"`, aSweepSummary("a"))})},
		{name: "an axis with no values", content: aSweepMatrix([]string{`{"label":"x","values":[]}`}, []string{})},
		{name: "cells out of order", content: aSweepMatrix([]string{stopLossAxis},
			[]string{aSweepCell(`"2"`, aSweepSummary("a")), aSweepCell(`"1"`, aSweepSummary("b"))})},
		{name: "a cell missing a value", content: aSweepMatrix([]string{emaPeriodAxis, stopLossAxis},
			append([]string{aSweepCell(`"10"`, aSweepSummary("a"))}, twoAxisCells(aSweepSummary)[1:]...))},
		{name: "fewer cells than the axes make", content: aSweepMatrix([]string{emaPeriodAxis, stopLossAxis},
			[]string{aSweepCell(`"10","1"`, aSweepSummary("a"))})},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			_, isMatrix := domains.NewParameterSweepResultDomain([]byte(testCase.content)).ToCondensedContent()

			assert.False(t, isMatrix)
		})
	}
}

func TestABacktestRunDetailCarryingAMatrixIsLaidOut(t *testing.T) {
	matrix := aSweepMatrix([]string{emaPeriodAxis, stopLossAxis}, twoAxisCells(aSweepSummary))
	detail := `{"id":40,"status":"succeeded","parameterSweep":{"axes":[],"cellCount":6},"result":` + matrix + `}`

	condensed := map[string]json.RawMessage{}
	require.NoError(t, json.Unmarshal([]byte(domains.NewReplayResultDomain(detail).ToCondensedContent()), &condensed))

	assert.JSONEq(t, `"succeeded"`, string(condensed["status"]))
	assert.JSONEq(t, `{"axes":[],"cellCount":6}`, string(condensed["parameterSweep"]))
	result := condensedMatrix{}
	require.NoError(t, json.Unmarshal(condensed["result"], &result))
	assert.Equal(t, 6, result.CellCount)
	assert.Contains(t, result.Segments["whole"], "totalReturnRate")

	_, hint := withoutReadingHint(t, domains.NewReplayResultDomain(detail).ToCondensedContent())
	assert.Contains(t, hint, "不挑最佳一組")
}

func TestABacktestRunDetailWithoutAMatrixIsPassedOnAsBefore(t *testing.T) {
	stillRunning := `{"id":40,"status":"running","progressPercent":50,"parameterSweep":{"axes":[],"cellCount":6},"result":null}`
	assert.Equal(t, stillRunning, domains.NewReplayResultDomain(stillRunning).ToCondensedContent())

	shortReport := aReplayResultWith(3, 2, "")
	content, hint := withoutReadingHint(t, domains.NewReplayResultDomain(
		`{"id":41,"status":"succeeded","result":`+shortReport+`}`).ToCondensedContent())
	assert.NotEmpty(t, hint)
	assert.JSONEq(t, `{"id":41,"status":"succeeded"}`, content.runWithoutResult)
	assert.Equal(t, shortReport, content.result)
}

func TestAHundredCellSplitContractSweepComesBackAsOneSmallerAnswer(t *testing.T) {
	values := []string{}
	for value := range 10 {
		values = append(values, fmt.Sprintf(`"%d"`, value+1))
	}
	axis := `{"label":"x","field":"stopLossPercentage","values":[` + strings.Join(values, ",") + `]}`
	contractSummary := `{"totalReturnRate":0.12,"maximumDrawdown":0.05,"winRate":0.5,"finalEquity":"11200",` +
		`"liquidationExitCount":0,"totalFundingFee":"-3.5","maintenanceMarginBasis":{"kind":"ladder","confirmedAt":"2026-01-01T00:00:00Z"}}`
	cells := []string{}
	for _, first := range values {
		for _, second := range values {
			cells = append(cells, `{"values":[`+first+`,`+second+`],"summary":`+contractSummary+
				`,"inSampleSummary":`+contractSummary+`,"validationSummary":`+contractSummary+`,"failureReason":""}`)
		}
	}
	matrix := aSweepMatrix([]string{axis, strings.Replace(axis, "stopLossPercentage", "leverage", 1)}, cells)

	content, isMatrix := domains.NewParameterSweepResultDomain([]byte(matrix)).ToCondensedContent()

	require.True(t, isMatrix)
	assert.Less(t, len(content), len(matrix))
	condensed := condensedMatrixOf(t, matrix)
	assert.Equal(t, 100, condensed.CellCount)
	assert.Len(t, tableOf(t, condensed, "validation", "totalFundingFee"), 10)
	assert.Len(t, tableOf(t, condensed, "inSample", "liquidationExitCount")[9], 10)
}
