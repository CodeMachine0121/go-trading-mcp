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
		{"交易服務不認得這份外掛授權", ErrReconnectRequired, ToolOutcomeReconnectRequired},
		{"等待交易服務回覆逾時", domainerror.ErrTradingServiceTimedOut, ToolOutcomeTradingServiceTimedOut},
		{"底層截止逾時", context.DeadlineExceeded, ToolOutcomeTradingServiceTimedOut},
		{"交易服務不在", domainerror.ErrTradingServiceUnreachable, ToolOutcomeTradingServiceUnreachable},
		{"交易服務的回答太大", domainerror.ErrTradingServiceAnswerTooLarge, ToolOutcomeTradingServiceAnswerTooLarge},
		{"其他沒見過的狀況", errors.New("something else"), ToolOutcomeTradingServiceUnreachable},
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
		{"已包裝的逾時哨兵", fmt.Errorf("%w：%w", domainerror.ErrTradingServiceTimedOut, context.DeadlineExceeded)},
		{"裸截止逾時", fmt.Errorf("request failed: %w", context.DeadlineExceeded)},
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
