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

// liveAnswer is the trading service's answer to a request that stays on the line: a stream of updates, or a refusal.
type liveAnswer struct {
	httpResponse *http.Response
	// waitLimit is how long the request may stay on the line, sending it included.
	waitLimit time.Duration
}

// FirstUpdate waits for one update and hangs up. When none comes within the wait limit the answer says so, and is not a
// failure: a quiet market has nothing to send.
func (a liveAnswer) FirstUpdate() (apitool.TradingServiceResponseVo, error) {
	if a.httpResponse.StatusCode != http.StatusOK {
		defer drainAndClose(a.httpResponse.Body)
		content, _ := io.ReadAll(io.LimitReader(a.httpResponse.Body, answerSizeCeiling))

		return toResponse(a.httpResponse.StatusCode, string(content)), nil
	}
	// A stream is not drained like other answers, because it does not end by itself.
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

	// Running out of time is the ordinary way to leave the loop. Anything else that ends the stream, such as a line
	// that is too long or a connection that was cut, must not read as a quiet market.
	if err := lines.Err(); err != nil && !errors.Is(err, context.DeadlineExceeded) {
		return apitool.TradingServiceResponseVo{}, fmt.Errorf(
			"%w：即時更新讀到一半斷了：%s", domainerror.ErrTradingServiceUnreachable, err.Error())
	}

	return apitool.TradingServiceResponseVo{
		Outcome: apitool.TradingServiceSucceeded,
		Content: fmt.Sprintf(
			"在 %s 之內沒有收到任何即時更新。這不是錯誤——市場安靜、或這一分鐘還沒有成交時本來就是這樣。",
			a.waitLimit),
	}, nil
}
