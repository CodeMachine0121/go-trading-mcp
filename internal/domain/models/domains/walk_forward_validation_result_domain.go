package domains

import (
	"bytes"
	"encoding/json"
	"strconv"
)

const (
	// walkForwardFigureUnworkable is written where the trading service answered null: the figure cannot be worked out.
	walkForwardFigureUnworkable = "無法計算"
	// walkForwardNoSelectableValues is the remark on a window whose tuning stretch had no cell to choose.
	walkForwardNoSelectableValues = "沒有可選的旋鈕值"
)

// WalkForwardValidationResultDomain is a finished walk-forward validation as the trading service
// answered it — one row per window and two figures over them — and the one thing this connector
// does to it: lay it out as a short table, one row per window, followed by the two figures.
//
// **It only rearranges.** Which cell each window chose, the combined validation return and the
// walk-forward efficiency are all worked out by the trading service; every figure is copied as
// the raw JSON it wrote, so no decimal moves. A null figure is written as "無法計算", a window
// with nothing chosen gets the remark "沒有可選的旋鈕值", and a failed validation replay gets its
// own words. Tuning summaries, whole validation summaries, trades and equity curves are left out.
type WalkForwardValidationResultDomain struct {
	content []byte
}

func NewWalkForwardValidationResultDomain(content []byte) WalkForwardValidationResultDomain {
	return WalkForwardValidationResultDomain{content: content}
}

// ToCondensedContent is the windows laid out as a short table; false means this is not a
// walk-forward validation result, and the caller passes the answer on untouched.
func (walkForwardValidationResultDomain WalkForwardValidationResultDomain) ToCondensedContent() (string, bool) {
	result := struct {
		SelectionMetric json.RawMessage `json:"selectionMetric"`
		Axes            []struct {
			Label json.RawMessage `json:"label"`
		} `json:"axes"`
		Windows []struct {
			ValidationStartTime   json.RawMessage `json:"validationStartTime"`
			ValidationEndTime     json.RawMessage `json:"validationEndTime"`
			ChosenValues          json.RawMessage `json:"chosenValues"`
			TuningSelectionFigure json.RawMessage `json:"tuningSelectionFigure"`
			ValidationSummary     json.RawMessage `json:"validationSummary"`
			NoSelectableValues    bool            `json:"noSelectableValues"`
			FailureReason         string          `json:"failureReason"`
		} `json:"windows"`
		WalkForwardEfficiency        json.RawMessage `json:"walkForwardEfficiency"`
		CombinedValidationReturnRate json.RawMessage `json:"combinedValidationReturnRate"`
	}{}
	if json.Unmarshal(walkForwardValidationResultDomain.content, &result) != nil || result.Windows == nil {
		return "", false
	}

	// rawOrNull copies a figure as written, and one left out as null.
	rawOrNull := func(raw json.RawMessage) []byte {
		trimmed := bytes.TrimSpace(raw)
		if len(trimmed) == 0 {
			return []byte("null")
		}

		return trimmed
	}
	writeString := func(buffer *bytes.Buffer, text string) {
		encoder := json.NewEncoder(buffer)
		encoder.SetEscapeHTML(false)
		_ = encoder.Encode(text)
		buffer.Truncate(buffer.Len() - 1)
	}
	// writeFigure writes a summary figure, or "無法計算" where the trading service could not work it out.
	writeFigure := func(buffer *bytes.Buffer, raw json.RawMessage) {
		figure := rawOrNull(raw)
		if bytes.Equal(figure, []byte("null")) {
			writeString(buffer, walkForwardFigureUnworkable)
			return
		}
		buffer.Write(figure)
	}

	output := bytes.Buffer{}
	output.WriteString(`{"selectionMetric":`)
	output.Write(rawOrNull(result.SelectionMetric))
	output.WriteString(`,"axes":[`)
	for axisIndex, axis := range result.Axes {
		if axisIndex > 0 {
			output.WriteByte(',')
		}
		output.Write(rawOrNull(axis.Label))
	}
	output.WriteString(`],"windowCount":`)
	output.WriteString(strconv.Itoa(len(result.Windows)))
	output.WriteString(`,"windows":[`)
	for windowIndex, window := range result.Windows {
		validationFigures := struct {
			TotalReturnRate   json.RawMessage `json:"totalReturnRate"`
			MaximumDrawdown   json.RawMessage `json:"maximumDrawdown"`
			PositionOpenCount json.RawMessage `json:"positionOpenCount"`
		}{}
		// A window with no validation summary reads every validation figure as null.
		_ = json.Unmarshal(rawOrNull(window.ValidationSummary), &validationFigures)

		if windowIndex > 0 {
			output.WriteByte(',')
		}
		output.WriteString(`{"validationStartTime":`)
		output.Write(rawOrNull(window.ValidationStartTime))
		output.WriteString(`,"validationEndTime":`)
		output.Write(rawOrNull(window.ValidationEndTime))
		output.WriteString(`,"chosenValues":`)
		output.Write(rawOrNull(window.ChosenValues))
		output.WriteString(`,"tuningSelectionFigure":`)
		output.Write(rawOrNull(window.TuningSelectionFigure))
		output.WriteString(`,"validationTotalReturnRate":`)
		output.Write(rawOrNull(validationFigures.TotalReturnRate))
		output.WriteString(`,"validationMaximumDrawdown":`)
		output.Write(rawOrNull(validationFigures.MaximumDrawdown))
		output.WriteString(`,"validationPositionOpenCount":`)
		output.Write(rawOrNull(validationFigures.PositionOpenCount))
		switch {
		case window.NoSelectableValues:
			output.WriteString(`,"remark":`)
			writeString(&output, walkForwardNoSelectableValues)
		case window.FailureReason != "":
			output.WriteString(`,"remark":`)
			writeString(&output, window.FailureReason)
		}
		output.WriteByte('}')
	}
	output.WriteString(`],"walkForwardEfficiency":`)
	writeFigure(&output, result.WalkForwardEfficiency)
	output.WriteString(`,"combinedValidationReturnRate":`)
	writeFigure(&output, result.CombinedValidationReturnRate)
	output.WriteByte('}')

	return output.String(), true
}
