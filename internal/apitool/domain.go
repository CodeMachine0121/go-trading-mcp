package apitool

import (
	"errors"
	"fmt"
	"time"
)

// ErrRequiredArgumentMissing names the parameter that was left out, so that the assistant can fill in that one instead
// of sending the same call again.
var ErrRequiredArgumentMissing = errors.New("必填欄位沒有填")

// ErrPathValueNotAllowed is what a value gets that would make the address name something else.
// Escaping does not help: "." and ".." have nothing to escape, and the trading service reads an
// escaped "/" as a "/" when it looks for the route.
var ErrPathValueNotAllowed = errors.New("放進網址的欄位不能是「.」或「..」，也不能含有「/」")

// APIToolDomain is one declared tool at work: how one filled-in form turns into a request the trading service
// understands, and how its answer is handed on.
type APIToolDomain struct {
	tool APIToolVo
	// liveUpdateWaitLimit is how long to stay on the line for a live update. Zero for a tool that takes one answer.
	liveUpdateWaitLimit time.Duration
	// responseWaitLimit is how long to wait for an answer. Zero for the connector's usual wait.
	responseWaitLimit time.Duration
}

// Relay hands the trading service's answer on. Only a successful one is condensed or gets a guide, and only when the
// tool declares so. A refusal always reaches the assistant word for word.
func (a APIToolDomain) Relay(
	response TradingServiceResponseVo,
) TradingServiceResponseVo {
	if response.Outcome != TradingServiceSucceeded {
		return response
	}

	if a.tool.Condense != nil {
		response.Content = a.tool.Condense(response.Content)
	}

	if a.tool.ReadingHint.Text != "" {
		explained := NewReadingHintDomain(response.Content, a.tool.ReadingHint.Text)
		isExplained := explained.CanExplain(a.tool.ReadingHint.RecognisedByField)
		if a.tool.ReadingHint.NeedsFinishedRun {
			isExplained = explained.CanExplainFinished(a.tool.ReadingHint.RecognisedByField)
		}
		if isExplained {
			response.Content = explained.ToExplainedContent()
		}
	}

	return response
}

// BuildRequest checks the arguments against the declaration and puts each value where its parameter says. An error
// means that nothing may be sent.
func (a APIToolDomain) BuildRequest(
	arguments ToolArgumentsDomain,
) (TradingServiceRequestVo, error) {
	// Only the first missing one is named: they are filled in one at a time.
	for _, parameter := range a.tool.Parameters {
		if parameter.IsRequired && parameter.IsMissingIn(arguments) {
			return TradingServiceRequestVo{}, fmt.Errorf("%w：%s", ErrRequiredArgumentMissing, parameter.Name)
		}
	}

	draft := requestDraft{path: a.tool.Path, query: map[string]string{}}
	for _, parameter := range a.tool.Parameters {
		if !arguments.Has(parameter.Name) {
			continue
		}
		if err := parameter.PlaceValue(arguments.PlainTextAt(parameter.Name), &draft); err != nil {
			return TradingServiceRequestVo{}, err
		}
	}

	return TradingServiceRequestVo{
		Verb:                a.tool.Verb,
		Path:                draft.path,
		Query:               draft.query,
		Body:                arguments.EncodedSubset(draft.bodyNames),
		LiveUpdateWaitLimit: a.liveUpdateWaitLimit,
		ResponseWaitLimit:   a.responseWaitLimit,
	}, nil
}

// requestDraft is a request while the values are still being placed in it.
type requestDraft struct {
	path  string
	query map[string]string
	// bodyNames are the parameters that go into the body, which is encoded once all of them are known.
	bodyNames []string
}
