package apitool

import (
	"fmt"
	"net/url"
	"strings"
	"time"
)

// ToolParameterLocation says where a value goes in the request. The same symbol names the candle to read in the path,
// and filters a list in the query, so each parameter declares its own.
type ToolParameterLocation string

const (
	// ToolParameterInPath puts the value into the address, in the place of its name.
	ToolParameterInPath ToolParameterLocation = "path"
	// ToolParameterInQuery puts the value after the address, as a query parameter.
	ToolParameterInQuery ToolParameterLocation = "query"
	// ToolParameterInBody puts the value into the JSON body.
	ToolParameterInBody ToolParameterLocation = "body"
)

// ToolParameterKind is the JSON type a parameter accepts.
type ToolParameterKind string

const (
	ToolParameterKindString  ToolParameterKind = "string"
	ToolParameterKindInteger ToolParameterKind = "integer"
	ToolParameterKindNumber  ToolParameterKind = "number"
	ToolParameterKindBoolean ToolParameterKind = "boolean"
	ToolParameterKindObject  ToolParameterKind = "object"
	ToolParameterKindArray   ToolParameterKind = "array"
)

// ToolParameterVo is one parameter of a tool. Its description is the only thing the assistant reads before it chooses a
// value, so it has to say what the trading service will refuse.
type ToolParameterVo struct {
	Name        string
	Kind        ToolParameterKind
	Description string
	IsRequired  bool
	Location    ToolParameterLocation
}

// NewPathParameterVo is a value that names which thing, written into the address itself. Naming a thing is never
// optional, so it is always required and always text.
func NewPathParameterVo(name string, description string) ToolParameterVo {
	return ToolParameterVo{
		Name: name, Kind: ToolParameterKindString, Description: description, IsRequired: true, Location: ToolParameterInPath,
	}
}

// NewRequiredQueryParameterVo is a value that narrows what comes back and has to be given.
func NewRequiredQueryParameterVo(name string, kind ToolParameterKind, description string) ToolParameterVo {
	return ToolParameterVo{
		Name: name, Kind: kind, Description: description, IsRequired: true, Location: ToolParameterInQuery,
	}
}

// NewOptionalQueryParameterVo is a value that narrows what comes back and may be left out.
func NewOptionalQueryParameterVo(name string, kind ToolParameterKind, description string) ToolParameterVo {
	return ToolParameterVo{
		Name: name, Kind: kind, Description: description, IsRequired: false, Location: ToolParameterInQuery,
	}
}

// NewRequiredBodyParameterVo is a part of what is submitted that has to be given.
func NewRequiredBodyParameterVo(name string, kind ToolParameterKind, description string) ToolParameterVo {
	return ToolParameterVo{
		Name: name, Kind: kind, Description: description, IsRequired: true, Location: ToolParameterInBody,
	}
}

// NewOptionalBodyParameterVo is a part of what is submitted that may be left out.
func NewOptionalBodyParameterVo(name string, kind ToolParameterKind, description string) ToolParameterVo {
	return ToolParameterVo{
		Name: name, Kind: kind, Description: description, IsRequired: false, Location: ToolParameterInBody,
	}
}

// IsMissingIn is whether the arguments leave this parameter open. A null or an empty text in the address counts as
// missing too, because it would name something else: DELETE /strategy-scripts/ instead of one script. Anywhere else,
// what an empty value means is for the trading service to say.
func (p ToolParameterVo) IsMissingIn(arguments ToolArgumentsDomain) bool {
	return !arguments.Has(p.Name) || p.Location == ToolParameterInPath && arguments.PlainTextAt(p.Name) == ""
}

// PlaceValue puts the value of this parameter where it was declared to go. It refuses one that would make the address
// name something else. A value for the body is only named, not read: the body carries it as it arrived.
func (p ToolParameterVo) PlaceValue(arguments ToolArgumentsDomain, draft *requestDraft) error {
	switch p.Location {
	case ToolParameterInPath:
		value := arguments.PlainTextAt(p.Name)
		if value == "." || value == ".." || strings.Contains(value, "/") {
			return fmt.Errorf("%w：%s", ErrPathValueNotAllowed, p.Name)
		}
		draft.path = strings.ReplaceAll(draft.path, "{"+p.Name+"}", url.PathEscape(value))
	case ToolParameterInQuery:
		draft.query[p.Name] = arguments.PlainTextAt(p.Name)
	case ToolParameterInBody:
		draft.bodyNames = append(draft.bodyNames, p.Name)
	}

	return nil
}

// WaitTier says how long a tool may keep its caller waiting. WaitLimitsVo turns it into a duration.
type WaitTier int

const (
	// WaitTierUsual is the connector's usual wait for an answer.
	WaitTierUsual WaitTier = iota
	// WaitTierLong is for what the trading service does while the caller waits, such as filling in history.
	WaitTierLong
	// WaitTierBacktest is for an answer that backtests a stretch of the market, or waits for such a run.
	WaitTierBacktest
	// WaitTierLiveUpdate stays on the line for the next live update instead of taking one answer.
	WaitTierLiveUpdate
)

// WaitLimitsVo is how long each tier waits, as this connector was set up. The usual tier is not here: the proxy knows
// it.
type WaitLimitsVo struct {
	Long       time.Duration
	Backtest   time.Duration
	LiveUpdate time.Duration
}

// ReadingHintVo is how a tool's successful answer is to be read. The zero value explains nothing.
type ReadingHintVo struct {
	Text string
	// RecognisedByField is the field that tells the answer is the kind the text explains. An answer without it is
	// handed on without the hint.
	RecognisedByField string
	// NeedsFinishedRun is for an answer that is a run: while it is queued or running, it is handed on without the hint.
	// Leave it out for what keeps running by nature, such as a strategy bot, or its warnings would never arrive.
	NeedsFinishedRun bool
}

// APIToolVo is the declaration of one tool: everything in which it differs from the others. The way through the
// connector is the same for all of them.
//
// It holds no rule about what the values mean. That belongs to the trading service, and a copy kept here would one day
// disagree with the original.
type APIToolVo struct {
	// Name is what the assistant calls. It occurs once in the whole connector.
	Name string
	// Description says what the tool does and when to use it. It is paid for in every conversation.
	Description string
	Verb        RequestVerb
	// Path is the address, with {name} where a path parameter goes.
	Path       string
	Parameters []ToolParameterVo
	WaitTier   WaitTier
	// Condense makes a successful answer small enough for an assistant to read; nil hands it on untouched. It must hand
	// on whatever it does not recognise as it arrived: condensing is never the reason an answer gets lost.
	Condense    func(content string) string
	ReadingHint ReadingHintVo
}

// ToDomain is the declared tool with the waits of this connector.
func (a APIToolVo) ToDomain(waitLimits WaitLimitsVo) APIToolDomain {
	apiTool := APIToolDomain{tool: a}
	switch a.WaitTier {
	case WaitTierLong:
		apiTool.responseWaitLimit = waitLimits.Long
	case WaitTierBacktest:
		apiTool.responseWaitLimit = waitLimits.Backtest
	case WaitTierLiveUpdate:
		apiTool.liveUpdateWaitLimit = waitLimits.LiveUpdate
	case WaitTierUsual:
	}

	return apiTool
}

// RequestVerb is what a request wants from the trading service. It is not an HTTP method on purpose: only the proxy
// knows how a request travels, and it turns the verb into a method.
type RequestVerb string

const (
	// RequestVerbRead gets something without changing it.
	RequestVerbRead RequestVerb = "read"
	// RequestVerbSubmit hands something over: a new record, or an action to perform.
	RequestVerbSubmit RequestVerb = "submit"
	// RequestVerbReplace rewrites something that already exists.
	RequestVerbReplace RequestVerb = "replace"
	// RequestVerbRemove takes something away.
	RequestVerbRemove RequestVerb = "remove"
)

// TradingServiceRequestVo is one request, ready to send. Every value is already in its place, so nothing after this has
// to know the parameters.
type TradingServiceRequestVo struct {
	Verb  RequestVerb
	Path  string
	Query map[string]string
	// Body is nil when there is nothing to put in it. That is not the same as an empty object, which some of the
	// trading service's rules read differently.
	Body []byte
	// LiveUpdateWaitLimit is how long to stay on the line for a live update. Zero means that the request takes one
	// answer.
	LiveUpdateWaitLimit time.Duration
	// ResponseWaitLimit is how long to wait for the answer. Zero means the connector's usual wait.
	ResponseWaitLimit time.Duration
}

// TradingServiceOutcome is the trading service's verdict on one request. Being unreachable is not one of them: that is
// no verdict at all, and comes back as an error.
type TradingServiceOutcome string

const (
	// TradingServiceSucceeded means it did the thing and this is what came back.
	TradingServiceSucceeded TradingServiceOutcome = "succeeded"
	// TradingServiceRefused means it declined, and Content says why in its own words.
	TradingServiceRefused TradingServiceOutcome = "refused"
	// TradingServiceIdentityNotRecognized is the one refusal the person fixes by reconnecting, not by rewording.
	TradingServiceIdentityNotRecognized TradingServiceOutcome = "identityNotRecognized"
)

// TradingServiceResponseVo is the answer to one request. Content is the trading service's own words: the assistant has
// to act on them, and the connector does not know the rules behind them.
type TradingServiceResponseVo struct {
	Outcome TradingServiceOutcome
	Content string
}

// ToToolResultDto is this answer as the caller gets it, in the trading service's own words either way.
func (t TradingServiceResponseVo) ToToolResultDto() ToolResultDto {
	if t.Outcome == TradingServiceSucceeded {
		return ToolResultDto{
			Outcome: ToolOutcomeSucceeded,
			Content: t.Content,
		}
	}

	return ToolResultDto{
		Outcome: ToolOutcomeRefusedByTradingService,
		Content: t.Content,
	}
}
