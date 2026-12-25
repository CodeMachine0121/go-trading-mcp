package tradingservice

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
	"github.com/CodeMachine0121/go-trading-mcp/internal/domainerror"
)

// liveAnswer is the trading service's answer to an ask that stays on the line: a stream of updates, or a refusal.
type liveAnswer struct {
	httpResponse *http.Response
	// waitLimit is how long the ask may stay on the line, sending it included.
	waitLimit time.Duration
}

// FirstUpdate stays on the line only as long as it is worth staying, and hangs up.
//
// It stops at the first update, because one update answers the question that was
// asked ("what does it look like now"), and everything after it is a second answer
// nobody waited for. It also stops when the wait limit runs out, with nothing — and
// nothing is a real answer here: an idle market at three in the morning is not a
// failure, and calling it one would have people restarting a connector that works.
func (a liveAnswer) FirstUpdate() (apitool.TradingServiceResponseVo, error) {
	if a.httpResponse.StatusCode != http.StatusOK {
		defer drainAndClose(a.httpResponse.Body)
		content, _ := io.ReadAll(io.LimitReader(a.httpResponse.Body, answerSizeCeiling))

		return responseOf(a.httpResponse.StatusCode, string(content)), nil
	}
	// Do not drain 200 SSE streams: closing immediately after the first event keeps
	// the return instant rather than waiting on a continuous server stream.
	defer func() { _ = a.httpResponse.Body.Close() }()

	lines := bufio.NewScanner(io.LimitReader(a.httpResponse.Body, answerSizeCeiling))
	for lines.Scan() {
		if update, isUpdate := strings.CutPrefix(lines.Text(), "data:"); isUpdate {
			return apitool.TradingServiceResponseVo{
				Outcome: apitool.TradingServiceSucceeded,
				Content: strings.TrimSpace(update),
			}, nil
		}
	}

	// Running out of time is the ordinary way to leave this loop, and it is not a
	// failure: a quiet market at three in the morning has nothing to send.
	//
	// Anything *else* that ends the stream is, and has to be told apart. A line too
	// long to read, or a connection cut mid-event, would otherwise arrive as "nothing
	// came through in ten seconds" — a sentence that is not true, and that sends
	// somebody to look at the market when they should be looking at the wire.
	if readError := lines.Err(); readError != nil && !errors.Is(readError, context.DeadlineExceeded) {
		return apitool.TradingServiceResponseVo{}, fmt.Errorf(
			"%w：即時更新讀到一半斷了：%s", domainerror.ErrTradingServiceUnreachable, readError.Error())
	}

	return apitool.TradingServiceResponseVo{
		Outcome: apitool.TradingServiceSucceeded,
		Content: fmt.Sprintf(
			"在 %s 之內沒有收到任何即時更新。這不是錯誤——市場安靜、或這一分鐘還沒有成交時本來就是這樣。",
			a.waitLimit),
	}, nil
}
