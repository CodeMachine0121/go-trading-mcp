package apitool

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/CodeMachine0121/go-trading-mcp/internal/domainerror"
)

func TestFailureReasonDomain_EachWayOfFailingAsksTheReaderForSomethingDifferent(t *testing.T) {
	testCases := []struct {
		name            string
		cause           error
		expectedOutcome ToolOutcome
	}{
		{"the authorization is not recognized", ErrReconnectRequired, ToolOutcomeReconnectRequired},
		{"the trading service timed out", domainerror.ErrTradingServiceTimedOut, ToolOutcomeTradingServiceTimedOut},
		{"a deadline from below", context.DeadlineExceeded, ToolOutcomeTradingServiceTimedOut},
		{"the trading service is not there", domainerror.ErrTradingServiceUnreachable, ToolOutcomeTradingServiceUnreachable},
		{"the answer is too large", domainerror.ErrTradingServiceAnswerTooLarge, ToolOutcomeTradingServiceAnswerTooLarge},
		{"anything else", errors.New("something else"), ToolOutcomeTradingServiceUnreachable},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			resultDto := NewFailureReasonDomain(testCase.cause).ToToolResultDto()

			assert.Equal(t, testCase.expectedOutcome, resultDto.Outcome)
			assert.NotEmpty(t, resultDto.Content)
			assert.False(t, resultDto.Succeeded())
		})
	}
}

func TestFailureReasonDomain_AFailureWrappedInContextIsStillRecognizedForWhatItIs(t *testing.T) {
	wrapped := fmt.Errorf("代辦時：%w", ErrReconnectRequired)

	resultDto := NewFailureReasonDomain(wrapped).ToToolResultDto()

	assert.Equal(t, ToolOutcomeReconnectRequired, resultDto.Outcome)
}

func TestFailureReasonDomain_NotBeingAbleToReachTheTradingServiceNeverReadsAsReconnecting(t *testing.T) {
	resultDto := NewFailureReasonDomain(errors.New("dial tcp: i/o timeout")).ToToolResultDto()

	assert.NotContains(t, resultDto.Content, "重新連線")
	assert.Contains(t, resultDto.Content, "連不到交易服務")
}

func TestFailureReasonDomain_TheReasonIsSaidOnceRatherThanOnceForEveryLayerItPassedThrough(t *testing.T) {
	alreadySaid := fmt.Errorf("%w：dial tcp: connection refused", domainerror.ErrTradingServiceUnreachable)

	resultDto := NewFailureReasonDomain(alreadySaid).ToToolResultDto()

	assert.Equal(t, ToolOutcomeTradingServiceUnreachable, resultDto.Outcome)
	assert.Equal(t, 1,
		strings.Count(resultDto.Content, domainerror.ErrTradingServiceUnreachable.Error()),
		"每經過一層就再說一次，讀起來像壞了兩次")
}

func TestFailureReasonDomain_ATimeoutNeverReadsAsUnreachableAndSaysTheReasonOnce(t *testing.T) {
	testCases := []struct {
		name  string
		cause error
	}{
		{"an already wrapped timeout", fmt.Errorf("%w：%w", domainerror.ErrTradingServiceTimedOut, context.DeadlineExceeded)},
		{"a bare deadline", fmt.Errorf("request failed: %w", context.DeadlineExceeded)},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			resultDto := NewFailureReasonDomain(testCase.cause).ToToolResultDto()

			assert.Equal(t, ToolOutcomeTradingServiceTimedOut, resultDto.Outcome)
			assert.Equal(t, 1, strings.Count(resultDto.Content, domainerror.ErrTradingServiceTimedOut.Error()))
			assert.NotContains(t, resultDto.Content, domainerror.ErrTradingServiceUnreachable.Error())
			assert.Contains(t, resultDto.Content, "請勿直接原樣重送")
		})
	}
}
