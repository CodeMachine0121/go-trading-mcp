package apitool

import (
	"fmt"
	"net/url"
	"strings"
	"time"
)

// ToolParameterLocation says where one filled-in box travels once the ask leaves
// this connector: into the address itself, onto the end of it, or inside it.
//
// It exists because the same value means different things in different places: a
// trading symbol names which candle to read when it sits in the address, and names
// which symbol to look for when it sits on the end of it. Only the ability itself
// knows which, so it is declared once, next to the box.
type ToolParameterLocation string

const (
	// ToolParameterInPath puts the value into the address of the thing being named.
	ToolParameterInPath ToolParameterLocation = "path"
	// ToolParameterInQuery puts the value onto the end of the address.
	ToolParameterInQuery ToolParameterLocation = "query"
	// ToolParameterInBody puts the value inside the ask.
	ToolParameterInBody ToolParameterLocation = "body"
)

// ToolParameterKind is the shape one box accepts.
type ToolParameterKind string

const (
	ToolParameterKindString  ToolParameterKind = "string"
	ToolParameterKindInteger ToolParameterKind = "integer"
	ToolParameterKindNumber  ToolParameterKind = "number"
	ToolParameterKindBoolean ToolParameterKind = "boolean"
	ToolParameterKindObject  ToolParameterKind = "object"
	ToolParameterKindArray   ToolParameterKind = "array"
)

// ToolParameterVo is one box an ability asks the assistant to fill in.
//
// The description is not decoration. It is the only thing the assistant reads before
// choosing what to put here, so a box whose description does not say what the
// trading service will refuse is a box the assistant will keep filling in wrongly.
type ToolParameterVo struct {
	Name        string
	Kind        ToolParameterKind
	Description string
	IsRequired  bool
	Location    ToolParameterLocation
}

// NewPathParameterVo is a value that names which thing, written into the address itself. Naming a thing is never optional,
// so it is always required and always text.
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

// IsMissingIn is whether the arguments leave this parameter open. A null or an empty text in the address counts as missing
// too, because it would name something else: DELETE /strategy-scripts/ instead of one script. Anywhere else, what an empty
// value means is for the trading service to say.
func (p ToolParameterVo) IsMissingIn(arguments ToolArgumentsDomain) bool {
	return !arguments.Has(p.Name) || p.Location == ToolParameterInPath && arguments.PlainTextAt(p.Name) == ""
}

// PlaceValue puts the value where this parameter was declared to go. It refuses one that would make the address name
// something else.
func (p ToolParameterVo) PlaceValue(value string, draft *requestDraft) error {
	switch p.Location {
	case ToolParameterInPath:
		if value == "." || value == ".." || strings.Contains(value, "/") {
			return fmt.Errorf("%w：%s", ErrPathValueNotAllowed, p.Name)
		}
		draft.path = strings.ReplaceAll(draft.path, "{"+p.Name+"}", url.PathEscape(value))
	case ToolParameterInQuery:
		draft.query[p.Name] = value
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
	// WaitTierLiveUpdate stays on the line for the next live update instead of asking once.
	WaitTierLiveUpdate
)

// WaitLimitsVo is how long each tier waits, as this connector was set up. The usual tier is not here: the proxy knows it.
type WaitLimitsVo struct {
	Long       time.Duration
	Backtest   time.Duration
	LiveUpdate time.Duration
}

// ReadingHintVo is how a tool's successful answer is to be read. The zero value explains nothing.
type ReadingHintVo struct {
	Text string
	// RecognisedByField is the field that tells the answer is the kind the text explains. An answer without it is handed
	// on without the hint.
	RecognisedByField string
	// NeedsFinishedRun is for an answer that is a run: while it is queued or running, it is handed on without the hint.
	// Leave it out for what keeps running by nature, such as a strategy bot, or its warnings would never arrive.
	NeedsFinishedRun bool
}

// ApiToolVo is the declaration of one tool: everything in which it differs from the others. The way through the
// connector is the same for all of them.
//
// It holds no rule about what the values mean. That belongs to the trading service, and a copy kept here would one day
// disagree with the original.
type ApiToolVo struct {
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
func (apiToolVo ApiToolVo) ToDomain(waitLimits WaitLimitsVo) ApiToolDomain {
	apiTool := ApiToolDomain{tool: apiToolVo}
	switch apiToolVo.WaitTier {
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

// RequestVerb is what a request asks the trading service to do.
//
// It is deliberately not an HTTP method. The domain of this connector is "relay one
// ask to the trading service", and a domain that spelled its asks GET and DELETE
// would be a domain that knows how it travels — which is the proxy's business, not
// the domain's. The proxy owns the one table that turns these four into methods.
type RequestVerb string

const (
	// RequestVerbRead asks for something without changing it.
	RequestVerbRead RequestVerb = "read"
	// RequestVerbSubmit hands something over: a new record, or an action to perform.
	RequestVerbSubmit RequestVerb = "submit"
	// RequestVerbReplace rewrites something that already exists.
	RequestVerbReplace RequestVerb = "replace"
	// RequestVerbRemove takes something away.
	RequestVerbRemove RequestVerb = "remove"
)

// TradingServiceRequestVo is one ask, ready to hand to the trading service.
//
// It is the whole of what leaves the domain. Everything the assistant filled in has
// already been placed — into the address, onto the end of it, or inside it — so
// nothing downstream has to know which box went where, and nothing downstream can
// place one differently.
type TradingServiceRequestVo struct {
	Verb  RequestVerb
	Path  string
	Query map[string]string
	// Body is the ask's contents, or empty when this ability has nothing to put
	// inside. Empty means *no* contents, not an empty set of them: some of the
	// trading service's rules read "left out" and "given as nothing" differently.
	Body []byte
	// LiveUpdateWaitLimit is how long to stay on the line for an ability that
	// watches rather than asks. Zero — the ordinary case — means do not stay at all.
	LiveUpdateWaitLimit time.Duration
	// ResponseWaitLimit is how long to wait for this ask's answer. Zero — the ordinary
	// case — means the connector's usual wait; only the abilities that can take long
	// on the trading service's side, like a backtest, say a longer one.
	ResponseWaitLimit time.Duration
}

// TradingServiceOutcome is the trading service's verdict on one ask, in the only
// three flavours the domain has to tell apart.
//
// Being unreachable is deliberately not one of them: that is not the trading
// service's verdict, it is the absence of one, and it travels back as an error.
type TradingServiceOutcome string

const (
	// TradingServiceSucceeded means it did the thing and this is what came back.
	TradingServiceSucceeded TradingServiceOutcome = "succeeded"
	// TradingServiceRefused means it declined, and Content says why in its own words.
	TradingServiceRefused TradingServiceOutcome = "refused"
	// TradingServiceIdentityNotRecognized is the one refusal the person fixes by reconnecting, not by rewording.
	TradingServiceIdentityNotRecognized TradingServiceOutcome = "identityNotRecognized"
)

// TradingServiceResponseVo is what came back from one ask.
//
// Content is the trading service's own words, carried through untouched. Rewording
// it here would put a second author on a sentence the assistant has to act on, and
// the second author is the one who does not know the rules.
type TradingServiceResponseVo struct {
	Outcome TradingServiceOutcome
	Content string
}

// ToToolResultDto is this answer in the shape the caller is given it, in the trading
// service's own words either way.
func (tradingServiceResponseVo TradingServiceResponseVo) ToToolResultDto() ToolResultDto {
	if tradingServiceResponseVo.Outcome == TradingServiceSucceeded {
		return ToolResultDto{
			Outcome: ToolOutcomeSucceeded,
			Content: tradingServiceResponseVo.Content,
		}
	}

	return ToolResultDto{
		Outcome: ToolOutcomeRefusedByTradingService,
		Content: tradingServiceResponseVo.Content,
	}
}
