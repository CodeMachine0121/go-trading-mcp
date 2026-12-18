package domains

import (
	"bytes"
	"encoding/json"
	"strconv"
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
	matrix := struct {
		Axes  []json.RawMessage `json:"axes"`
		Cells []struct {
			Values            []json.RawMessage `json:"values"`
			Summary           json.RawMessage   `json:"summary"`
			InSampleSummary   json.RawMessage   `json:"inSampleSummary"`
			ValidationSummary json.RawMessage   `json:"validationSummary"`
			FailureReason     json.RawMessage   `json:"failureReason"`
		} `json:"cells"`
	}{}
	if json.Unmarshal(parameterSweepResultDomain.content, &matrix) != nil ||
		len(matrix.Axes) == 0 || len(matrix.Axes) > 2 || matrix.Cells == nil {
		return "", false
	}

	axisValueCounts, valuesByAxis := []int{}, [][]json.RawMessage{}
	for _, axis := range matrix.Axes {
		axisValues := struct {
			Values []json.RawMessage `json:"values"`
		}{}
		if json.Unmarshal(axis, &axisValues) != nil || len(axisValues.Values) == 0 {
			return "", false
		}
		axisValueCounts = append(axisValueCounts, len(axisValues.Values))
		valuesByAxis = append(valuesByAxis, axisValues.Values)
	}
	// One axis is one row across; two are the first axis down and the second across.
	rowCount, columnCount := 1, axisValueCounts[0]
	if len(axisValueCounts) == 2 {
		rowCount, columnCount = axisValueCounts[0], axisValueCounts[1]
	}
	if len(matrix.Cells) != rowCount*columnCount {
		return "", false
	}
	// Cells are placed by position, so each must carry the values its position stands for;
	// a matrix in any other order is passed on untouched rather than laid out wrongly.
	for cellIndex, cell := range matrix.Cells {
		if len(cell.Values) != len(valuesByAxis) {
			return "", false
		}
		expectedValues := []json.RawMessage{valuesByAxis[0][cellIndex%len(valuesByAxis[0])]}
		if len(valuesByAxis) == 2 {
			expectedValues = []json.RawMessage{
				valuesByAxis[0][cellIndex/columnCount], valuesByAxis[1][cellIndex%columnCount],
			}
		}
		for valueIndex, value := range cell.Values {
			if !bytes.Equal(bytes.TrimSpace(value), bytes.TrimSpace(expectedValues[valueIndex])) {
				return "", false
			}
		}
	}

	isPresent := func(raw json.RawMessage) bool {
		return len(bytes.TrimSpace(raw)) > 0 && !bytes.Equal(bytes.TrimSpace(raw), []byte("null"))
	}
	isSplit := false
	for _, cell := range matrix.Cells {
		isSplit = isSplit || isPresent(cell.InSampleSummary)
	}

	// scalarFieldsOf reads a summary's scalar fields in the order the trading service wrote
	// them; nested objects and lists are not figures a table can hold.
	scalarFieldsOf := func(summary json.RawMessage) ([]string, map[string]json.RawMessage) {
		names, values := []string{}, map[string]json.RawMessage{}
		if !isPresent(summary) {
			return names, values
		}
		decoder := json.NewDecoder(bytes.NewReader(summary))
		if openingToken, _ := decoder.Token(); openingToken != json.Delim('{') {
			return names, values
		}
		// The summary was already read whole as JSON, so stepping through it cannot fail.
		for decoder.More() {
			nameToken, _ := decoder.Token()
			value := json.RawMessage{}
			_ = decoder.Decode(&value)
			name, _ := nameToken.(string)
			trimmed := bytes.TrimSpace(value)
			if trimmed[0] == '{' || trimmed[0] == '[' {
				continue
			}
			names, values[name] = append(names, name), trimmed
		}

		return names, values
	}

	writeString := func(buffer *bytes.Buffer, text string) {
		encoder := json.NewEncoder(buffer)
		encoder.SetEscapeHTML(false)
		_ = encoder.Encode(text)
		buffer.Truncate(buffer.Len() - 1)
	}

	segmentNames := []string{"whole"}
	if isSplit {
		segmentNames = []string{"inSample", "validation"}
	}

	output := bytes.Buffer{}
	output.WriteString(`{"axes":[`)
	for axisIndex, axis := range matrix.Axes {
		if axisIndex > 0 {
			output.WriteByte(',')
		}
		output.Write(bytes.TrimSpace(axis))
	}
	output.WriteString(`],"cellCount":`)
	output.WriteString(strconv.Itoa(len(matrix.Cells)))
	output.WriteString(`,"segments":{`)
	for segmentIndex, segmentName := range segmentNames {
		figureNames, figuresByCell := []string{}, make([]map[string]json.RawMessage, len(matrix.Cells))
		seenNames := map[string]bool{}
		for cellIndex, cell := range matrix.Cells {
			summary := cell.Summary
			switch segmentName {
			case "inSample":
				summary = cell.InSampleSummary
			case "validation":
				summary = cell.ValidationSummary
			}
			names, values := scalarFieldsOf(summary)
			figuresByCell[cellIndex] = values
			for _, name := range names {
				if !seenNames[name] {
					seenNames[name] = true
					figureNames = append(figureNames, name)
				}
			}
		}

		if segmentIndex > 0 {
			output.WriteByte(',')
		}
		writeString(&output, segmentName)
		output.WriteString(":{")
		for figureIndex, figureName := range figureNames {
			if figureIndex > 0 {
				output.WriteByte(',')
			}
			writeString(&output, figureName)
			output.WriteString(":[")
			for row := range rowCount {
				if row > 0 {
					output.WriteByte(',')
				}
				output.WriteByte('[')
				for column := range columnCount {
					if column > 0 {
						output.WriteByte(',')
					}
					figure, hasFigure := figuresByCell[row*columnCount+column][figureName]
					if !hasFigure {
						figure = json.RawMessage("null")
					}
					output.Write(figure)
				}
				output.WriteByte(']')
			}
			output.WriteByte(']')
		}
		output.WriteByte('}')
	}
	output.WriteString(`},"failedCells":[`)
	failedCount := 0
	for _, cell := range matrix.Cells {
		if isPresent(cell.Summary) || !isPresent(cell.FailureReason) {
			continue
		}
		if failedCount > 0 {
			output.WriteByte(',')
		}
		failedCount++
		output.WriteString(`{"values":[`)
		for valueIndex, value := range cell.Values {
			if valueIndex > 0 {
				output.WriteByte(',')
			}
			output.Write(bytes.TrimSpace(value))
		}
		output.WriteString(`],"failureReason":`)
		output.Write(bytes.TrimSpace(cell.FailureReason))
		output.WriteByte('}')
	}
	output.WriteString(`]}`)

	return output.String(), true
}
