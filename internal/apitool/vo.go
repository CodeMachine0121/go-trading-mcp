package apitool

import "time"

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

// NewToolParameterVo declares one box.
func NewToolParameterVo(
	name string,
	kind ToolParameterKind,
	description string,
	isRequired bool,
	location ToolParameterLocation,
) ToolParameterVo {
	return ToolParameterVo{
		Name:        name,
		Kind:        kind,
		Description: description,
		IsRequired:  isRequired,
		Location:    location,
	}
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
	// on the trading service's side, like a replay, say a longer one.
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
