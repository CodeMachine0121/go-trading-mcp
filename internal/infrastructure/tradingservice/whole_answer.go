package tradingservice

import (
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
	"github.com/CodeMachine0121/go-trading-mcp/internal/domainerror"
)

// wholeAnswer is the trading service's answer to an ask that is read to its end.
type wholeAnswer struct {
	httpResponse *http.Response
}

// Response reads the answer and hangs up. The context is the one the question was sent with: its wait covers the reading.
func (a wholeAnswer) Response(ctx context.Context) (apitool.TradingServiceResponseVo, error) {
	defer drainAndClose(a.httpResponse.Body)

	// One byte past the ceiling tells an answer that just fits from one that was cut.
	content, readError := io.ReadAll(io.LimitReader(a.httpResponse.Body, answerSizeCeiling+1))
	if readError != nil {
		return apitool.TradingServiceResponseVo{}, transportError(ctx, readError)
	}

	// Decided before the answer becomes a string, which would copy all of it. A refusal that was cut is still a refusal,
	// and an unknown identity still asks to reconnect.
	if len(content) > answerSizeCeiling && outcomeOf(a.httpResponse.StatusCode) == apitool.TradingServiceSucceeded {
		return apitool.TradingServiceResponseVo{}, fmt.Errorf(
			"%w：超過 %d MiB", domainerror.ErrTradingServiceAnswerTooLarge, answerSizeCeiling>>20)
	}

	return responseOf(
		a.httpResponse.StatusCode, string(content[:min(len(content), answerSizeCeiling)])), nil
}
