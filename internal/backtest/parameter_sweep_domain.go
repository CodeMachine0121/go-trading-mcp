package backtest

import (
	"encoding/json"
	"slices"

	"github.com/CodeMachine0121/go-trading-mcp/internal/utilities/rawjson"
)

// ParameterSweepResultDomain is a finished parameter sweep's matrix as the trading service
// answered it — its axes and one summary per cell — and the one thing this connector does to
// it: lay it out as one table per figure — rows the first axis' values and columns the
// second's, or a single row when there is one axis — so a hundred cells can be read and compared.
//
// **It only rearranges.** Which tables there are is read off the scalar fields the cells'
// summaries actually carry, never a list of figure names written here, so a figure the trading
// service adds to its summaries becomes one more table with no change here; and every figure
// is copied as the raw JSON the trading service wrote, so no decimal moves. A matrix split for
// validation is laid out as its in-sample and validation parts only.
type ParameterSweepResultDomain struct {
	content []byte
}

func NewParameterSweepResultDomain(content []byte) ParameterSweepResultDomain {
	return ParameterSweepResultDomain{content: content}
}

// ToCondensedContent is the matrix laid out as tables; false means this is not a matrix it
// can read, and the caller passes the answer on untouched.
func (parameterSweepResultDomain ParameterSweepResultDomain) ToCondensedContent() (string, bool) {
	matrix, isMatrix := newSweepMatrix(parameterSweepResultDomain.content)
	if !isMatrix || !matrix.IsInOrder() {
		return "", false
	}

	segments := rawjson.Fields{}
	for _, segment := range matrix.Segments() {
		segments = append(segments, rawjson.Field{Name: segment.name, Value: segment.Tables(matrix.ColumnCount())})
	}
	failedCells := rawjson.List{}
	for _, cell := range matrix.cells {
		if cell.HasFailed() {
			failedCells = append(failedCells, rawjson.Fields{
				{Name: "values", Value: cell.Values.Encode()},
				{Name: "failureReason", Value: cell.FailureReason},
			}.Encode())
		}
	}

	return string(rawjson.Fields{
		{Name: "axes", Value: matrix.axes.Encode()},
		{Name: "cellCount", Value: rawjson.Count(len(matrix.cells))},
		{Name: "segments", Value: segments.Encode()},
		{Name: "failedCells", Value: failedCells.Encode()},
	}.Encode()), true
}

// sweepMatrix is the one or two axes of a sweep and its cells.
type sweepMatrix struct {
	axes         rawjson.List
	valuesByAxis []rawjson.List
	cells        []sweepCell
}

// newSweepMatrix returns false for content that has no cells, or not one or two axes with values.
func newSweepMatrix(content []byte) (sweepMatrix, bool) {
	matrix := struct {
		Axes  rawjson.List `json:"axes"`
		Cells []sweepCell  `json:"cells"`
	}{}
	if json.Unmarshal(content, &matrix) != nil ||
		len(matrix.Axes) == 0 || len(matrix.Axes) > 2 || matrix.Cells == nil {
		return sweepMatrix{}, false
	}

	valuesByAxis := make([]rawjson.List, 0, len(matrix.Axes))
	for _, axis := range matrix.Axes {
		parsedAxis := struct {
			Values rawjson.List `json:"values"`
		}{}
		if json.Unmarshal(axis, &parsedAxis) != nil || len(parsedAxis.Values) == 0 {
			return sweepMatrix{}, false
		}
		valuesByAxis = append(valuesByAxis, parsedAxis.Values)
	}

	return sweepMatrix{axes: matrix.Axes, valuesByAxis: valuesByAxis, cells: matrix.Cells}, true
}

// ColumnCount is how many cells one row has. One axis is one row across; two are the first axis down and the second
// across.
func (m sweepMatrix) ColumnCount() int {
	return len(m.valuesByAxis[len(m.valuesByAxis)-1])
}

// IsInOrder is whether there is one cell for every combination and each carries the values its position stands for. Cells
// are placed by position, so a matrix in any other order would be laid out wrongly.
func (m sweepMatrix) IsInOrder() bool {
	cellCount := 1
	for _, values := range m.valuesByAxis {
		cellCount *= len(values)
	}
	if len(m.cells) != cellCount {
		return false
	}

	for index, cell := range m.cells {
		expected := rawjson.List{}
		if len(m.valuesByAxis) == 2 {
			expected = append(expected, m.valuesByAxis[0][index/m.ColumnCount()])
		}
		expected = append(expected, m.valuesByAxis[len(m.valuesByAxis)-1][index%m.ColumnCount()])
		if !cell.Values.Equal(expected) {
			return false
		}
	}

	return true
}

// Segments are the stretches of time the cells report on: the whole of it, or the in-sample and the validation part of a
// matrix that was split.
func (m sweepMatrix) Segments() []sweepSegment {
	whole := sweepSegment{name: "whole"}
	inSample, validation := sweepSegment{name: "inSample"}, sweepSegment{name: "validation"}
	isSplit := false
	for _, cell := range m.cells {
		whole.Add(cell.Summary)
		inSample.Add(cell.InSampleSummary)
		validation.Add(cell.ValidationSummary)
		isSplit = isSplit || rawjson.IsPresent(cell.InSampleSummary)
	}
	if isSplit {
		return []sweepSegment{inSample, validation}
	}

	return []sweepSegment{whole}
}

// sweepCell is one combination of values and what came of it.
type sweepCell struct {
	Values            rawjson.List    `json:"values"`
	Summary           json.RawMessage `json:"summary"`
	InSampleSummary   json.RawMessage `json:"inSampleSummary"`
	ValidationSummary json.RawMessage `json:"validationSummary"`
	FailureReason     json.RawMessage `json:"failureReason"`
}

// HasFailed is whether the cell has a reason in place of a summary.
func (c sweepCell) HasFailed() bool {
	return !rawjson.IsPresent(c.Summary) && rawjson.IsPresent(c.FailureReason)
}

// sweepSegment is what all cells report on one stretch of time.
type sweepSegment struct {
	name string
	// figureNames are in the order the trading service first wrote them.
	figureNames []string
	// figuresByCell has one entry for each cell, also for one without a summary.
	figuresByCell []rawjson.Object
}

// Add takes in the summary of the next cell. Objects and lists in it are not figures a table can hold.
func (s *sweepSegment) Add(summary json.RawMessage) {
	figures := rawjson.Object{}
	fields, _ := rawjson.ParseFields(summary)
	for _, field := range fields {
		if field.Value[0] == '{' || field.Value[0] == '[' {
			continue
		}
		figures[field.Name] = field.Value
		if !slices.Contains(s.figureNames, field.Name) {
			s.figureNames = append(s.figureNames, field.Name)
		}
	}
	s.figuresByCell = append(s.figuresByCell, figures)
}

// Tables is one table for each figure. A cell without the figure is null in it.
func (s sweepSegment) Tables(columnCount int) json.RawMessage {
	tables := rawjson.Fields{}
	for _, name := range s.figureNames {
		rows := rawjson.List{}
		for rowOfCells := range slices.Chunk(s.figuresByCell, columnCount) {
			row := make(rawjson.List, 0, columnCount)
			for _, figures := range rowOfCells {
				row = append(row, rawjson.OrNull(figures[name]))
			}
			rows = append(rows, row.Encode())
		}
		tables = append(tables, rawjson.Field{Name: name, Value: rows.Encode()})
	}

	return tables.Encode()
}
