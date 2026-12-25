package apitool

import "encoding/json"

// ToolOutcome is how a call ended. The failures are kept apart because each needs a different fix: reword, reconnect or
// retry later.
type ToolOutcome string

const (
	// ToolOutcomeSucceeded means it was done, and Content is what came back.
	ToolOutcomeSucceeded ToolOutcome = "succeeded"
	// ToolOutcomeRefusedByTradingService means the trading service declined, in its own words.
	ToolOutcomeRefusedByTradingService ToolOutcome = "refusedByTradingService"
	// ToolOutcomeTradingServiceUnreachable means the trading service could not be reached. It is not the caller's
	// fault.
	ToolOutcomeTradingServiceUnreachable ToolOutcome = "tradingServiceUnreachable"
	// ToolOutcomeTradingServiceTimedOut means no answer came within the wait limit. The trading service may still be
	// working on the request, so it must not be sent again as it is.
	ToolOutcomeTradingServiceTimedOut ToolOutcome = "tradingServiceTimedOut"
	// ToolOutcomeTradingServiceAnswerTooLarge means the trading service did it, but its answer is larger than this
	// connector reads, so none of it is handed on.
	ToolOutcomeTradingServiceAnswerTooLarge ToolOutcome = "tradingServiceAnswerTooLarge"
	// ToolOutcomeReconnectRequired means the person must reconnect from Claude Code.
	ToolOutcomeReconnectRequired ToolOutcome = "reconnectRequired"
	// ToolOutcomeInvalidArguments means the call was not sent: the tool does not exist, a required parameter is
	// missing, or a value cannot stand in the address. Content says which.
	ToolOutcomeInvalidArguments ToolOutcome = "invalidArguments"
)

// ToolResultDto is how one call ended and what there is to show for it. A refusal is a result and not an error, because
// the trading service's own words are what helps the assistant most.
type ToolResultDto struct {
	Outcome ToolOutcome
	Content string
}

// Succeeded is whether Content is an answer rather than the reason there is none.
func (t ToolResultDto) Succeeded() bool {
	return t.Outcome == ToolOutcomeSucceeded
}

// ToolCallDto is one call of a tool, as the assistant made it.
type ToolCallDto struct {
	ToolName    string
	Arguments   map[string]json.RawMessage
	AccessToken string
}

// inputSchemaDto is the form of one tool as JSON Schema. The assistant reads its keys in the order they stand here.
type inputSchemaDto struct {
	// Properties are written sorted by name.
	Properties map[string]inputPropertyDto `json:"properties"`
	// Required is never nil: a form without required parameters says [], not null.
	Required []string `json:"required"`
	Type     string   `json:"type"`
}

type inputPropertyDto struct {
	Description string            `json:"description"`
	Type        ToolParameterKind `json:"type"`
}
