package apitool

import (
	"context"
	"errors"

	"github.com/CodeMachine0121/go-trading-mcp/internal/domainerror"
)

// ErrReconnectRequired is what the person has to do when the trading service does not recognise the authorization.
var ErrReconnectRequired = errors.New(
	"交易服務不認得這份外掛授權。請到 Claude Code 的 /mcp 選單重新連線這個外掛（重新授權），再試一次")

// failureOutcomes are the failures this connector can tell apart. The first match counts: a wait that this connector
// gave up says so itself and wraps context.DeadlineExceeded, and must not be introduced twice.
var failureOutcomes = []struct {
	cause   error
	outcome ToolOutcome
	// introduction stands in front of a cause that does not say itself what went wrong.
	introduction string
}{
	{cause: domainerror.ErrTradingServiceTimedOut, outcome: ToolOutcomeTradingServiceTimedOut},
	{cause: context.DeadlineExceeded, outcome: ToolOutcomeTradingServiceTimedOut,
		introduction: domainerror.ErrTradingServiceTimedOut.Error() + "："},
	{cause: domainerror.ErrTradingServiceAnswerTooLarge, outcome: ToolOutcomeTradingServiceAnswerTooLarge},
	{cause: domainerror.ErrTradingServiceUnreachable, outcome: ToolOutcomeTradingServiceUnreachable},
}

// FailureReasonDomain is why a call ended without an answer of the trading service.
type FailureReasonDomain struct {
	cause error
}

// NewFailureReasonDomain takes any error; ToToolResultDto recognises the known ones, also when they are wrapped.
func NewFailureReasonDomain(cause error) FailureReasonDomain {
	return FailureReasonDomain{cause: cause}
}

// ToToolResultDto is this failure in the shape a caller is given it. One that is not known reads as a trading service
// that could not be reached.
func (f FailureReasonDomain) ToToolResultDto() ToolResultDto {
	// Only the sentence that says what to do, without what was wrapped around it.
	if errors.Is(f.cause, ErrReconnectRequired) {
		return ToolResultDto{Outcome: ToolOutcomeReconnectRequired, Content: ErrReconnectRequired.Error()}
	}

	for _, known := range failureOutcomes {
		if errors.Is(f.cause, known.cause) {
			return ToolResultDto{Outcome: known.outcome, Content: known.introduction + f.cause.Error()}
		}
	}

	return ToolResultDto{
		Outcome: ToolOutcomeTradingServiceUnreachable,
		Content: domainerror.ErrTradingServiceUnreachable.Error() + "：" + f.cause.Error(),
	}
}
