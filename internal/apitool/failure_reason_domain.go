package apitool

import (
	"context"
	"errors"

	"github.com/CodeMachine0121/go-trading-mcp/internal/domainerror"
)

var ErrReconnectRequired = errors.New(
	"交易服務不認得這份外掛授權。請到 Claude Code 的 /mcp 選單重新連線這個外掛（重新授權），再試一次")

type FailureReasonDomain struct {
	cause error
}

// NewFailureReasonDomain takes whatever went wrong.
func NewFailureReasonDomain(cause error) FailureReasonDomain {
	return FailureReasonDomain{cause: cause}
}

// ToToolResultDto is this failure in the shape a caller is given it.
func (failureReasonDomain FailureReasonDomain) ToToolResultDto() ToolResultDto {
	switch {
	case errors.Is(failureReasonDomain.cause, ErrReconnectRequired):
		return ToolResultDto{
			Outcome: ToolOutcomeReconnectRequired,
			Content: ErrReconnectRequired.Error(),
		}
	case errors.Is(failureReasonDomain.cause, domainerror.ErrTradingServiceTimedOut):
		return ToolResultDto{
			Outcome: ToolOutcomeTradingServiceTimedOut,
			Content: failureReasonDomain.cause.Error(),
		}
	case errors.Is(failureReasonDomain.cause, context.DeadlineExceeded):
		return ToolResultDto{
			Outcome: ToolOutcomeTradingServiceTimedOut,
			Content: domainerror.ErrTradingServiceTimedOut.Error() + "：" + failureReasonDomain.cause.Error(),
		}
	case errors.Is(failureReasonDomain.cause, domainerror.ErrTradingServiceAnswerTooLarge):
		return ToolResultDto{
			Outcome: ToolOutcomeTradingServiceAnswerTooLarge,
			Content: failureReasonDomain.cause.Error(),
		}
	case errors.Is(failureReasonDomain.cause, domainerror.ErrTradingServiceUnreachable):
		return ToolResultDto{
			Outcome: ToolOutcomeTradingServiceUnreachable,
			Content: failureReasonDomain.cause.Error(),
		}
	default:
		return ToolResultDto{
			Outcome: ToolOutcomeTradingServiceUnreachable,
			Content: domainerror.ErrTradingServiceUnreachable.Error() + "：" + failureReasonDomain.cause.Error(),
		}
	}
}
