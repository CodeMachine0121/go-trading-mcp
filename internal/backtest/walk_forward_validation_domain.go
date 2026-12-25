package backtest

import (
	"encoding/json"

	"github.com/CodeMachine0121/go-trading-mcp/internal/utilities/rawjson"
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
// with nothing chosen gets the remark "沒有可選的旋鈕值", and a failed validation backtest gets its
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
		Windows                      []walkForwardWindow `json:"windows"`
		WalkForwardEfficiency        json.RawMessage     `json:"walkForwardEfficiency"`
		CombinedValidationReturnRate json.RawMessage     `json:"combinedValidationReturnRate"`
	}{}
	if json.Unmarshal(walkForwardValidationResultDomain.content, &result) != nil || result.Windows == nil {
		return "", false
	}

	labels := rawjson.List{}
	for _, axis := range result.Axes {
		labels = append(labels, rawjson.OrNull(axis.Label))
	}
	rows := rawjson.List{}
	for _, window := range result.Windows {
		rows = append(rows, window.Row())
	}
	totals := rawjson.Fields{
		{Name: "walkForwardEfficiency", Value: result.WalkForwardEfficiency},
		{Name: "combinedValidationReturnRate", Value: result.CombinedValidationReturnRate},
	}
	for index, total := range totals {
		if !rawjson.IsPresent(total.Value) {
			totals[index].Value = rawjson.Text(walkForwardFigureUnworkable)
		}
	}

	return string(append(rawjson.Fields{
		{Name: "selectionMetric", Value: rawjson.OrNull(result.SelectionMetric)},
		{Name: "axes", Value: labels.Encode()},
		{Name: "windowCount", Value: rawjson.Count(len(result.Windows))},
		{Name: "windows", Value: rows.Encode()},
	}, totals...).Encode()), true
}

// walkForwardWindow is one window as the trading service answered it. A figure that was left out reads as null.
type walkForwardWindow struct {
	ValidationStartTime   json.RawMessage `json:"validationStartTime"`
	ValidationEndTime     json.RawMessage `json:"validationEndTime"`
	ChosenValues          json.RawMessage `json:"chosenValues"`
	TuningSelectionFigure json.RawMessage `json:"tuningSelectionFigure"`
	ValidationSummary     json.RawMessage `json:"validationSummary"`
	NoSelectableValues    bool            `json:"noSelectableValues"`
	FailureReason         string          `json:"failureReason"`
}

// Row is the window as one row of the table, with a remark when nothing could be chosen or its validation failed.
func (w walkForwardWindow) Row() json.RawMessage {
	figures := struct {
		TotalReturnRate   json.RawMessage `json:"totalReturnRate"`
		MaximumDrawdown   json.RawMessage `json:"maximumDrawdown"`
		PositionOpenCount json.RawMessage `json:"positionOpenCount"`
	}{}
	// A window without a validation summary has none of these figures.
	_ = json.Unmarshal(w.ValidationSummary, &figures)

	row := rawjson.Fields{
		{Name: "validationStartTime", Value: rawjson.OrNull(w.ValidationStartTime)},
		{Name: "validationEndTime", Value: rawjson.OrNull(w.ValidationEndTime)},
		{Name: "chosenValues", Value: rawjson.OrNull(w.ChosenValues)},
		{Name: "tuningSelectionFigure", Value: rawjson.OrNull(w.TuningSelectionFigure)},
		{Name: "validationTotalReturnRate", Value: rawjson.OrNull(figures.TotalReturnRate)},
		{Name: "validationMaximumDrawdown", Value: rawjson.OrNull(figures.MaximumDrawdown)},
		{Name: "validationPositionOpenCount", Value: rawjson.OrNull(figures.PositionOpenCount)},
	}
	switch {
	case w.NoSelectableValues:
		row = append(row, rawjson.Field{Name: "remark", Value: rawjson.Text(walkForwardNoSelectableValues)})
	case w.FailureReason != "":
		row = append(row, rawjson.Field{Name: "remark", Value: rawjson.Text(w.FailureReason)})
	}

	return row.Encode()
}
