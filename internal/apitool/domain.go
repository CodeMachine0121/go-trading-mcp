package apitool

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
)

// ErrRequiredArgumentMissing is what a half-filled ask gets. It names the box, so the
// assistant can fill that one in rather than re-send the same thing and be refused
// again.
var ErrRequiredArgumentMissing = errors.New("必填欄位沒有填")

// ErrPathValueNotAllowed is what a value gets that would make the address name something else.
// Escaping does not help: "." and ".." have nothing to escape, and the trading service reads an
// escaped "/" as a "/" when it looks for the route.
var ErrPathValueNotAllowed = errors.New("放進網址的欄位不能是「.」或「..」，也不能含有「/」")

// ApiToolDomain is one declared tool at work: how one filled-in form turns into a request the trading service
// understands, and how its answer is handed on.
type ApiToolDomain struct {
	tool ApiToolVo
	// liveUpdateWaitLimit is how long to stay on the line for a live update. Zero for a tool that asks once.
	liveUpdateWaitLimit time.Duration
	// responseWaitLimit is how long to wait for an answer. Zero for the connector's usual wait.
	responseWaitLimit time.Duration
}

// NewApiToolDomain declares one tool; the methods below add what only some tools need. A tool that is written down as an
// ApiToolVo needs neither.
func NewApiToolDomain(
	name string,
	description string,
	verb RequestVerb,
	pathTemplate string,
	parameters ...ToolParameterVo,
) ApiToolDomain {
	return ApiToolDomain{tool: ApiToolVo{
		Name:        name,
		Description: description,
		Verb:        verb,
		Path:        pathTemplate,
		Parameters:  parameters,
	}}
}

// Watching turns this ability into one that stays on the line for a while rather
// than asking once, and says for how long.
//
// It is a separate step rather than a seventh argument on the constructor because
// exactly one ability in the catalog needs it, and an argument every declaration has
// to carry is an argument forty-nine of them would carry as zero.
func (apiToolDomain ApiToolDomain) Watching(waitLimit time.Duration) ApiToolDomain {
	apiToolDomain.liveUpdateWaitLimit = waitLimit

	return apiToolDomain
}

// Name is what the assistant calls this ability.
// Waiting gives this ability its own, longer wait for an answer. A replay can run for
// as long as the trading service allows it, and waiting only the usual thirty seconds
// would hand the assistant "cannot reach the trading service" about a replay that was
// about to finish — or about to say itself that it ran out of time.
func (apiToolDomain ApiToolDomain) Waiting(responseWaitLimit time.Duration) ApiToolDomain {
	apiToolDomain.responseWaitLimit = responseWaitLimit

	return apiToolDomain
}

// CondensedBy gives this ability the rule that makes a successful answer small enough for an assistant to read. The rule
// must hand on whatever it does not recognise as it arrived: condensing is never the reason an answer gets lost.
func (apiToolDomain ApiToolDomain) CondensedBy(condense func(content string) string) ApiToolDomain {
	apiToolDomain.tool.Condense = condense

	return apiToolDomain
}

// ExplainedBy marks this ability's successful answers as arriving with how they are to be
// read. The field says which answers those are: one without it is handed on without a
// guide (see ReadingHintDomain).
func (apiToolDomain ApiToolDomain) ExplainedBy(
	readingHint string, recognisedByField string,
) ApiToolDomain {
	apiToolDomain.tool.ReadingHint.Text = readingHint
	apiToolDomain.tool.ReadingHint.RecognisedByField = recognisedByField

	return apiToolDomain
}

// ExplainedOnceFinishedBy is ExplainedBy for an ability that answers with a run: one still
// queued or running is handed on without a guide. Anything that keeps running by nature,
// such as a strategy bot, is ExplainedBy instead, or its warnings would never arrive.
func (apiToolDomain ApiToolDomain) ExplainedOnceFinishedBy(
	readingHint string, recognisedByField string,
) ApiToolDomain {
	explainedApiToolDomain := apiToolDomain.ExplainedBy(readingHint, recognisedByField)
	explainedApiToolDomain.tool.ReadingHint.NeedsFinishedRun = true

	return explainedApiToolDomain
}

// Relayed is the trading service's answer as this ability hands it on. Only a
// successful answer from an ability that declares how is condensed, and
// only a successful one from an ability that explains its answers gets a guide; a
// refusal is the trading service's own sentence and always reaches the assistant
// exactly as it was said.
func (apiToolDomain ApiToolDomain) Relayed(
	response TradingServiceResponseVo,
) TradingServiceResponseVo {
	if response.Outcome != TradingServiceSucceeded {
		return response
	}

	if apiToolDomain.tool.Condense != nil {
		response.Content = apiToolDomain.tool.Condense(response.Content)
	}

	if apiToolDomain.tool.ReadingHint.Text != "" {
		explained := NewReadingHintDomain(response.Content, apiToolDomain.tool.ReadingHint.Text)
		isExplained := explained.ExplainsReplyWith(apiToolDomain.tool.ReadingHint.RecognisedByField)
		if apiToolDomain.tool.ReadingHint.NeedsFinishedRun {
			isExplained = explained.ExplainsFinishedReplyWith(apiToolDomain.tool.ReadingHint.RecognisedByField)
		}
		if isExplained {
			response.Content = explained.ToExplainedContent()
		}
	}

	return response
}

func (apiToolDomain ApiToolDomain) Name() string {
	return apiToolDomain.tool.Name
}

// BuildRequest turns one filled-in form into one ask.
//
// The caller says this once and gets something ready to send. Behind it: every
// required box checked, every placeholder in the address filled and escaped (or refused
// when its value would name something else), every value routed to the place its declaration named, and whatever is left over
// gathered into the contents. A caller that had to sequence those four would be a
// caller that could sequence them differently for the fifty-first ability.
func (apiToolDomain ApiToolDomain) BuildRequest(
	arguments ToolArgumentsDomain,
) (TradingServiceRequestVo, error) {
	// Only the first missing one is named: they are filled in one at a time. A null or an empty text in the address counts
	// as missing too, because it would name something else: DELETE /strategy-scripts/ instead of one script. Anywhere else,
	// what an empty value means is for the trading service to say.
	for _, parameter := range apiToolDomain.tool.Parameters {
		isEmptyInPath := parameter.Location == ToolParameterInPath && arguments.PlainTextAt(parameter.Name) == ""
		if parameter.IsRequired && (!arguments.Has(parameter.Name) || isEmptyInPath) {
			return TradingServiceRequestVo{}, fmt.Errorf("%w：%s", ErrRequiredArgumentMissing, parameter.Name)
		}
	}

	path := apiToolDomain.tool.Path
	query := map[string]string{}
	bodyNames := make([]string, 0, len(apiToolDomain.tool.Parameters))

	for _, parameter := range apiToolDomain.tool.Parameters {
		if !arguments.Has(parameter.Name) {
			continue
		}

		switch parameter.Location {
		case ToolParameterInPath:
			pathValue := arguments.PlainTextAt(parameter.Name)
			if pathValue == "." || pathValue == ".." || strings.Contains(pathValue, "/") {
				return TradingServiceRequestVo{}, fmt.Errorf("%w：%s", ErrPathValueNotAllowed, parameter.Name)
			}
			path = strings.ReplaceAll(path, "{"+parameter.Name+"}", url.PathEscape(pathValue))
		case ToolParameterInQuery:
			query[parameter.Name] = arguments.PlainTextAt(parameter.Name)
		case ToolParameterInBody:
			bodyNames = append(bodyNames, parameter.Name)
		}
	}

	return TradingServiceRequestVo{
		Verb:                apiToolDomain.tool.Verb,
		Path:                path,
		Query:               query,
		Body:                arguments.EncodedSubset(bodyNames),
		LiveUpdateWaitLimit: apiToolDomain.liveUpdateWaitLimit,
		ResponseWaitLimit:   apiToolDomain.responseWaitLimit,
	}, nil
}
