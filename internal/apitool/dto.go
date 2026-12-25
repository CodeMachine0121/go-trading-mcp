package apitool

import "encoding/json"

// Distinct failures because each asks for a different fix: reword, reconnect, or retry later.
type ToolOutcome string

const (
	// ToolOutcomeSucceeded means it was done, and Content is what came back.
	ToolOutcomeSucceeded ToolOutcome = "succeeded"
	// ToolOutcomeRefusedByTradingService means the trading service declined, in its
	// own words.
	ToolOutcomeRefusedByTradingService ToolOutcome = "refusedByTradingService"
	// ToolOutcomeTradingServiceUnreachable means this connector could not reach the
	// trading service at all. Explicitly not the caller's fault.
	ToolOutcomeTradingServiceUnreachable ToolOutcome = "tradingServiceUnreachable"
	// ToolOutcomeTradingServiceTimedOut means the ask reached the trading service
	// (or was in flight) and exceeded this connector's wait limit. The trading
	// service may still be running it, so callers must not blindly resend verbatim.
	ToolOutcomeTradingServiceTimedOut ToolOutcome = "tradingServiceTimedOut"
	// ToolOutcomeTradingServiceAnswerTooLarge means the trading service did it, but its
	// answer is larger than this connector reads, so none of it is handed on.
	ToolOutcomeTradingServiceAnswerTooLarge ToolOutcome = "tradingServiceAnswerTooLarge"
	// ToolOutcomeReconnectRequired means the person must reconnect from Claude Code.
	ToolOutcomeReconnectRequired ToolOutcome = "reconnectRequired"
	// ToolOutcomeInvalidArguments means a required box was left empty or holds a value
	// that cannot stand in the address, and Content says which one.
	ToolOutcomeInvalidArguments ToolOutcome = "invalidArguments"
)

// ToolResultDto is how one attempt ended and what there is to show for it.
//
// A refusal is a result, not an error: the trading service answered, and its answer
// is the most useful thing the assistant can be given. Only the connector's own
// breakages travel as errors.
type ToolResultDto struct {
	Outcome ToolOutcome
	Content string
}

// Succeeded reports whether there is an answer here rather than a reason there is not.
func (toolResultDto ToolResultDto) Succeeded() bool {
	return toolResultDto.Outcome == ToolOutcomeSucceeded
}

type ToolCallDto struct {
	ToolName    string
	Arguments   map[string]json.RawMessage
	AccessToken string
}

// ToolParameterDto is one box of an ability as the assistant is told about it.
type ToolParameterDto struct {
	Name        string
	Kind        string
	Description string
	IsRequired  bool
}

// ToolDefinitionDto is one ability as the assistant is told about it: what it is
// called, what it does, and what has to be filled in.
type ToolDefinitionDto struct {
	Name        string
	Description string
	Parameters  []ToolParameterDto
}
