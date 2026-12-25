//go:build acceptance

package acceptance

import (
	"encoding/json"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	offeredToolCount = 114

	readBotTool   = "trading_get_strategy_bot"
	peekLiveTool  = "trading_peek_live_k_candle"
	metadataPath  = "/.well-known/oauth-protected-resource"
	oneSecondWait = "TRADING_SERVICE_REQUEST_TIMEOUT_SECONDS=1"
	oneSecondPeek = "LIVE_UPDATE_WAIT_LIMIT_SECONDS=1"
)

var (
	readBotArguments  = json.RawMessage(`{"id":7}`)
	peekLiveArguments = json.RawMessage(`{"symbol":"BTCUSDT"}`)
)

func TestConnector_IsHealthyWhileTheTradingServiceIsDown(t *testing.T) {
	answer := startConnector(t, unreachableURL(t)).Get(t, "/health")

	assert.Equal(t, http.StatusOK, answer.status)
	assert.Equal(t, `{"status":"Healthy"}`, string(answer.body))
}

func TestConnector_ListsEveryTool(t *testing.T) {
	assert.Len(t, startConnector(t, unusedBackend(t).URL).ListedTools(t), offeredToolCount)
}

func TestConnector_CallsTheTradingServiceAsTheUser(t *testing.T) {
	backend := startBackendStandIn(t, answerWith(http.StatusOK, []byte(`[{"id":1}]`)))

	reply := startConnector(t, backend.URL).CallTool(t, "trading_list_strategy_bots", json.RawMessage(`{"marketDataKind":"kCandle"}`))

	assert.Equal(t, toolReply{Text: `[{"id":1}]`}, reply)
	assert.Equal(t, []receivedRequest{{
		method: http.MethodGet, uri: "/strategy-bots?marketDataKind=kCandle", accept: "application/json", bearer: "Bearer " + liveToken,
	}}, backend.Received())
}

func TestConnector_PassesOnWhatWentWrong(t *testing.T) {
	const reconnect = "交易服務不認得這份外掛授權。請到 Claude Code 的 /mcp 選單重新連線這個外掛（重新授權），再試一次"
	tests := []struct {
		name   string
		answer http.HandlerFunc
		want   string
	}{
		{name: "a refusal keeps its words", answer: answerWith(http.StatusBadRequest, []byte(`{"message":"名稱要有 1 到 128 個字"}`)),
			want: `{"message":"名稱要有 1 到 128 個字"}`},
		{name: "a failure of the trading service keeps its words", answer: answerWith(http.StatusInternalServerError, []byte(`{"message":"boom"}`)),
			want: `{"message":"boom"}`},
		{name: "a token it does not know asks for a new connection", answer: answerWith(http.StatusUnauthorized, []byte(`{"message":"who?"}`)),
			want: reconnect},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reply := startConnector(t, startBackendStandIn(t, tt.answer).URL).CallTool(t, readBotTool, readBotArguments)

			assert.Equal(t, toolReply{Text: tt.want, IsError: true}, reply)
		})
	}
}

func TestConnector_RefusesAnEmptyPathValueWithoutAskingTheTradingService(t *testing.T) {
	backend := startBackendStandIn(t, answerWith(http.StatusOK, []byte(`{}`)))
	connector := startConnector(t, backend.URL)
	for _, arguments := range []string{`{"id":null}`, `{"id":""}`, `{}`} {
		t.Run(arguments, func(t *testing.T) {
			reply := connector.CallTool(t, "trading_delete_strategy_script", json.RawMessage(arguments))

			assert.Equal(t, toolReply{Text: "必填欄位沒有填：id", IsError: true}, reply)
			assert.Empty(t, backend.Received())
		})
	}
}

func TestConnector_RefusesAPathValueThatNamesSomethingElseWithoutAskingTheTradingService(t *testing.T) {
	backend := startBackendStandIn(t, answerWith(http.StatusOK, []byte(`{}`)))
	connector := startConnector(t, backend.URL)
	for _, arguments := range []string{`{"id":"."}`, `{"id":".."}`, `{"id":"1/publication"}`} {
		t.Run(arguments, func(t *testing.T) {
			reply := connector.CallTool(t, "trading_delete_strategy_script", json.RawMessage(arguments))

			assert.Equal(t, toolReply{Text: "放進網址的欄位不能是「.」或「..」，也不能含有「/」：id", IsError: true}, reply)
			assert.Empty(t, backend.Received())
		})
	}
}

func TestConnector_RefusesAToolItDoesNotOfferWithoutAskingTheTradingService(t *testing.T) {
	backend := startBackendStandIn(t, answerWith(http.StatusOK, []byte(`{}`)))
	connector := startConnector(t, backend.URL)

	answer := connector.Ask(t, callToolMessage(t, "trading_place_an_order", json.RawMessage(`{}`)))

	assert.JSONEq(t, `{"jsonrpc":"2.0","id":1,"error":{"code":-32602,"message":"unknown tool \"trading_place_an_order\""}}`,
		string(answer.body))
	assert.Empty(t, backend.Received())
	assert.NotContains(t, connector.output.String(), "trading_place_an_order", "the call never reaches the code of the connector")
}

func TestConnector_SaysWhenAnAnswerIsTooLargeToHandOn(t *testing.T) {
	tooLarge := []byte(`["` + strings.Repeat("x", 16<<20) + `"]`)
	backend := startBackendStandIn(t, answerWith(http.StatusOK, tooLarge))

	reply := startConnector(t, backend.URL).CallTool(t, readBotTool, readBotArguments)

	assert.True(t, reply.IsError)
	require.Less(t, len(reply.Text), 1000, "no part of the answer is handed on")
	assert.Equal(t, "交易服務的回答太大，外掛沒有轉交。交易服務已經處理了這次請求，請勿直接原樣重送；"+
		"請縮小範圍後再決定下一步：超過 16 MiB", reply.Text)
	assert.Len(t, backend.Received(), 1)
}

func TestConnector_GivesUpOnASlowTradingServiceWithoutAskingTwice(t *testing.T) {
	backend := startBackendStandIn(t, func(_ http.ResponseWriter, request *http.Request) { <-request.Context().Done() })

	reply := startConnector(t, backend.URL, oneSecondWait).CallTool(t, readBotTool, readBotArguments)

	assert.True(t, reply.IsError)
	assert.True(t, strings.HasPrefix(reply.Text, "等待交易服務回覆逾時"), reply.Text)
	assert.Len(t, backend.Received(), 1)
}

func TestConnector_SaysWhenTheTradingServiceIsNotThere(t *testing.T) {
	// The connection is cut after the token was checked: a backend that is down from the start already fails that
	// check.
	backend := startBackendStandIn(t, func(writer http.ResponseWriter, _ *http.Request) {
		if connection, _, err := writer.(http.Hijacker).Hijack(); err == nil {
			_ = connection.(*net.TCPConn).SetLinger(0)
			_ = connection.Close()
		}
	})

	reply := startConnector(t, backend.URL).CallTool(t, readBotTool, readBotArguments)

	assert.True(t, reply.IsError)
	assert.True(t, strings.HasPrefix(reply.Text, "連不到交易服務"), reply.Text)
}

func TestConnector_PeeksAtTheFirstLiveUpdate(t *testing.T) {
	isLineClosed := make(chan struct{})
	backend := startBackendStandIn(t, func(writer http.ResponseWriter, request *http.Request) {
		_, _ = io.WriteString(writer, "event: candle\ndata: {\"status\":\"forming\"}\n\n")
		_ = http.NewResponseController(writer).Flush()
		<-request.Context().Done()
		close(isLineClosed)
	})

	// The wait limit is left at ten seconds: an answer that waits for the line to end would come much later than this
	// one.
	connector := startConnector(t, backend.URL)
	asked := time.Now()
	reply := connector.CallTool(t, peekLiveTool, peekLiveArguments)

	assert.Equal(t, toolReply{Text: `{"status":"forming"}`}, reply)
	assert.Less(t, time.Since(asked), 8*time.Second)
	select {
	case <-isLineClosed:
	case <-time.After(answerWaitLimit):
		assert.Fail(t, "the connector kept the line open")
	}
}

func TestConnector_SaysThatNoLiveUpdateCame(t *testing.T) {
	backend := startBackendStandIn(t, func(writer http.ResponseWriter, request *http.Request) {
		_ = http.NewResponseController(writer).Flush()
		<-request.Context().Done()
	})

	reply := startConnector(t, backend.URL, oneSecondPeek).CallTool(t, peekLiveTool, peekLiveArguments)

	assert.Equal(t, toolReply{Text: "在 1s 之內沒有收到任何即時更新。這不是錯誤——市場安靜、或這一分鐘還沒有成交時本來就是這樣。"}, reply)
}

func TestConnector_RefusesWhoeverItCannotTrust(t *testing.T) {
	connector := startConnector(t, unusedBackend(t).URL)
	tests := []struct {
		name  string
		token string
	}{
		{name: "no token"},
		{name: "a token nobody knows", token: "made-up"},
		{name: "a token for another service", token: otherServiceToken},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			answer, err := connector.Post(listToolsMessage, tt.token, "identity")
			require.NoError(t, err)

			assert.Equal(t, http.StatusUnauthorized, answer.status)
			assert.Equal(t, []string{`Bearer resource_metadata="` + connectorPublicBaseURL + metadataPath + `/mcp"`},
				answer.header.Values("WWW-Authenticate"))
		})
	}
}

func TestConnector_TellsWhereToGetAToken(t *testing.T) {
	const metadata = `{"resource":"` + connectorPublicBaseURL + `/mcp","authorization_servers":["` + tradingPublicURL + `"],"bearer_methods_supported":["header"]}`
	connector := startConnector(t, unreachableURL(t))
	for _, path := range []string{metadataPath, metadataPath + "/mcp"} {
		t.Run(path, func(t *testing.T) {
			answer := connector.Get(t, path)

			assert.Equal(t, http.StatusOK, answer.status)
			assert.Equal(t, metadata, strings.TrimSpace(string(answer.body)))
		})
	}
}

func TestConnector_AnswersAnAcceptedCallBeforeItStops(t *testing.T) {
	isAsked, mayAnswer := make(chan struct{}), make(chan struct{})
	backend := startBackendStandIn(t, func(writer http.ResponseWriter, request *http.Request) {
		close(isAsked)
		select {
		case <-mayAnswer:
			_, _ = io.WriteString(writer, `[]`)
		case <-request.Context().Done():
		}
	})
	connector := startConnector(t, backend.URL)
	type postResult struct {
		answer httpAnswer
		err    error
	}
	answered := make(chan postResult, 1)
	message := callToolMessage(t, "trading_list_strategy_bots", json.RawMessage(`{}`))
	go func() {
		answer, err := connector.Post(message, liveToken, "identity")
		answered <- postResult{answer: answer, err: err}
	}()
	<-isAsked

	connector.AskToStop(t)
	// The connector takes no new call once it has noticed the signal; only then may the one it has go on.
	require.Eventually(t, func() bool {
		connection, err := net.Dial("tcp", strings.TrimPrefix(connector.URL, "http://"))
		if err == nil {
			_ = connection.Close()
		}
		return err != nil
	}, stopWaitLimit, 20*time.Millisecond)
	close(mayAnswer)

	result := <-answered
	require.NoError(t, result.err)
	assert.Equal(t, toolReply{Text: `[]`}, readToolReply(t, result.answer.body))
	assert.Zero(t, connector.ExitCode(t))
}
