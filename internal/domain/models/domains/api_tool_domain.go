package domains

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/dto"
	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/vo"
)

// ErrRequiredArgumentMissing is what a half-filled ask gets. It names the box, so the
// assistant can fill that one in rather than re-send the same thing and be refused
// again.
var ErrRequiredArgumentMissing = errors.New("必填欄位沒有填")

// ErrPathValueNotAllowed is what a value gets that would make the address name something else.
// Escaping does not help: "." and ".." have nothing to escape, and the trading service reads an
// escaped "/" as a "/" when it looks for the route.
var ErrPathValueNotAllowed = errors.New("放進網址的欄位不能是「.」或「..」，也不能含有「/」")

// ApiToolDomain is one thing this connector can do, and everything about how one
// filled-in form turns into an ask the trading service understands.
//
// **It is a declaration, not a piece of code.** Every ability shares one path
// through this connector; what differs between fifty of them is only what is written
// down here. Adding the fifty-first is adding a line — not a handler, not a branch,
// not a place for one of fifty to be forgotten.
//
// It deliberately holds no rule about what the values *mean*. Whether a lookback of
// four thousand days is allowed, whether that trading symbol exists, whether that
// strategy script is yours — all of it belongs to the trading service, and a copy
// kept here is a copy that will one day disagree with the original.
type ApiToolDomain struct {
	name         string
	description  string
	verb         vo.RequestVerb
	pathTemplate string
	parameters   []vo.ToolParameterVo
	// liveUpdateWaitLimit is how long to stay on the line for an ability that
	// watches. Zero for every ordinary one.
	liveUpdateWaitLimit time.Duration
	// responseWaitLimit is how long to wait for an answer when this ability waits
	// longer than the connector's usual. Zero for every ordinary one.
	responseWaitLimit time.Duration
	// condensationKind says which large-response condensation rule applies when this
	// ability succeeds. ResponseCondensationNone hands the answer on untouched.
	condensationKind vo.ResponseCondensationKind
	// readingHint is how a successful answer is to be read, and
	// readingHintRecognisedByField the field that tells the answer is the kind it
	// explains. Both empty for an ability whose answer needs no explaining.
	readingHint                  string
	readingHintRecognisedByField string
	// readingHintWaitsForFinish is whether the answer is a run that may still be queued
	// or running, which is handed on without the guide until it finishes.
	readingHintWaitsForFinish bool
}

// NewApiToolDomain declares one ability.
func NewApiToolDomain(
	name string,
	description string,
	verb vo.RequestVerb,
	pathTemplate string,
	parameters ...vo.ToolParameterVo,
) ApiToolDomain {
	return ApiToolDomain{
		name:         name,
		description:  description,
		verb:         verb,
		pathTemplate: pathTemplate,
		parameters:   parameters,
	}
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

// CondensingReplayResults marks this ability as answering with a replay result, so
// that a long one is condensed before an assistant reads it (see ReplayResultDomain).
func (apiToolDomain ApiToolDomain) CondensingReplayResults() ApiToolDomain {
	apiToolDomain.condensationKind = vo.ResponseCondensationReplayResult

	return apiToolDomain
}

// CondensingStrategyScriptList marks this ability as answering with a strategy-script
// list whose inline source code is omitted before an assistant reads it.
func (apiToolDomain ApiToolDomain) CondensingStrategyScriptList() ApiToolDomain {
	apiToolDomain.condensationKind = vo.ResponseCondensationStrategyScriptList

	return apiToolDomain
}

// CondensingStrategyBotRuns marks this ability as answering with a strategy-bot run
// list that is capped to the newest runs when long.
func (apiToolDomain ApiToolDomain) CondensingStrategyBotRuns() ApiToolDomain {
	apiToolDomain.condensationKind = vo.ResponseCondensationStrategyBotRuns

	return apiToolDomain
}

// CondensingKCandleSeries marks this ability as answering with a K-candle series that
// keeps only the latest contiguous candles when long.
func (apiToolDomain ApiToolDomain) CondensingKCandleSeries() ApiToolDomain {
	apiToolDomain.condensationKind = vo.ResponseCondensationKCandleSeries

	return apiToolDomain
}

// CondensingChartDrawingBoard marks this ability as answering with a chart drawing
// board whose dense brush strokes are sampled down before an assistant reads it.
func (apiToolDomain ApiToolDomain) CondensingChartDrawingBoard() ApiToolDomain {
	apiToolDomain.condensationKind = vo.ResponseCondensationChartDrawingBoard

	return apiToolDomain
}

// ExplainedBy marks this ability's successful answers as arriving with how they are to be
// read. The field says which answers those are: one without it is handed on without a
// guide (see ReadingHintDomain).
func (apiToolDomain ApiToolDomain) ExplainedBy(
	readingHint string, recognisedByField string,
) ApiToolDomain {
	apiToolDomain.readingHint = readingHint
	apiToolDomain.readingHintRecognisedByField = recognisedByField

	return apiToolDomain
}

// ExplainedOnceFinishedBy is ExplainedBy for an ability that answers with a run: one still
// queued or running is handed on without a guide. Anything that keeps running by nature,
// such as a strategy bot, is ExplainedBy instead, or its warnings would never arrive.
func (apiToolDomain ApiToolDomain) ExplainedOnceFinishedBy(
	readingHint string, recognisedByField string,
) ApiToolDomain {
	explainedApiToolDomain := apiToolDomain.ExplainedBy(readingHint, recognisedByField)
	explainedApiToolDomain.readingHintWaitsForFinish = true

	return explainedApiToolDomain
}

// Relayed is the trading service's answer as this ability hands it on. Only a
// successful answer from an ability with a declared condensation kind is condensed, and
// only a successful one from an ability that explains its answers gets a guide; a
// refusal is the trading service's own sentence and always reaches the assistant
// exactly as it was said.
func (apiToolDomain ApiToolDomain) Relayed(
	response vo.TradingServiceResponseVo,
) vo.TradingServiceResponseVo {
	if response.Outcome != vo.TradingServiceSucceeded {
		return response
	}

	switch apiToolDomain.condensationKind {
	case vo.ResponseCondensationReplayResult:
		response.Content = NewReplayResultDomain(response.Content).ToCondensedContent()
	case vo.ResponseCondensationStrategyScriptList:
		response.Content = NewStrategyScriptListResponseDomain(response.Content).ToCondensedContent()
	case vo.ResponseCondensationStrategyBotRuns:
		response.Content = NewStrategyBotRunsResponseDomain(response.Content).ToCondensedContent()
	case vo.ResponseCondensationKCandleSeries:
		response.Content = NewKCandleSeriesResponseDomain(response.Content).ToCondensedContent()
	case vo.ResponseCondensationChartDrawingBoard:
		response.Content = NewChartDrawingBoardResponseDomain(response.Content).ToCondensedContent()
	}

	if apiToolDomain.readingHint != "" {
		explained := NewReadingHintDomain(response.Content, apiToolDomain.readingHint)
		isExplained := explained.ExplainsReplyWith(apiToolDomain.readingHintRecognisedByField)
		if apiToolDomain.readingHintWaitsForFinish {
			isExplained = explained.ExplainsFinishedReplyWith(apiToolDomain.readingHintRecognisedByField)
		}
		if isExplained {
			response.Content = explained.ToExplainedContent()
		}
	}

	return response
}

func (apiToolDomain ApiToolDomain) Name() string {
	return apiToolDomain.name
}

// ToDefinitionDto is this ability as the assistant is told about it.
func (apiToolDomain ApiToolDomain) ToDefinitionDto() dto.ToolDefinitionDto {
	parameterDtos := make([]dto.ToolParameterDto, 0, len(apiToolDomain.parameters))
	for _, parameter := range apiToolDomain.parameters {
		parameterDtos = append(parameterDtos, dto.ToolParameterDto{
			Name:        parameter.Name,
			Kind:        string(parameter.Kind),
			Description: parameter.Description,
			IsRequired:  parameter.IsRequired,
		})
	}

	return dto.ToolDefinitionDto{
		Name:        apiToolDomain.name,
		Description: apiToolDomain.description,
		Parameters:  parameterDtos,
	}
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
) (vo.TradingServiceRequestVo, error) {
	if missingName, isMissing := apiToolDomain.firstMissingRequiredName(arguments); isMissing {
		return vo.TradingServiceRequestVo{},
			fmt.Errorf("%w：%s", ErrRequiredArgumentMissing, missingName)
	}

	path := apiToolDomain.pathTemplate
	query := map[string]string{}
	bodyNames := make([]string, 0, len(apiToolDomain.parameters))

	for _, parameter := range apiToolDomain.parameters {
		if !arguments.Has(parameter.Name) {
			continue
		}

		switch parameter.Location {
		case vo.ToolParameterInPath:
			pathValue := arguments.PlainTextAt(parameter.Name)
			if pathValue == "." || pathValue == ".." || strings.Contains(pathValue, "/") {
				return vo.TradingServiceRequestVo{}, fmt.Errorf("%w：%s", ErrPathValueNotAllowed, parameter.Name)
			}
			path = strings.ReplaceAll(path, "{"+parameter.Name+"}", url.PathEscape(pathValue))
		case vo.ToolParameterInQuery:
			query[parameter.Name] = arguments.PlainTextAt(parameter.Name)
		case vo.ToolParameterInBody:
			bodyNames = append(bodyNames, parameter.Name)
		}
	}

	return vo.TradingServiceRequestVo{
		Verb:                apiToolDomain.verb,
		Path:                path,
		Query:               query,
		Body:                arguments.EncodedSubset(bodyNames),
		LiveUpdateWaitLimit: apiToolDomain.liveUpdateWaitLimit,
		ResponseWaitLimit:   apiToolDomain.responseWaitLimit,
	}, nil
}

// firstMissingRequiredName finds the one box to complain about. One rather than all,
// because the assistant fixes them one at a time anyway and a list reads as a bigger
// problem than it is.
//
// A null or an empty text in the address counts as missing too: it would name something
// else, DELETE /strategy-scripts/ instead of one script. Anywhere else, what an empty
// value means is for the trading service to say.
func (apiToolDomain ApiToolDomain) firstMissingRequiredName(
	arguments ToolArgumentsDomain,
) (string, bool) {
	for _, parameter := range apiToolDomain.parameters {
		isEmptyInPath := parameter.Location == vo.ToolParameterInPath && arguments.PlainTextAt(parameter.Name) == ""
		if parameter.IsRequired && (!arguments.Has(parameter.Name) || isEmptyInPath) {
			return parameter.Name, true
		}
	}

	return "", false
}
