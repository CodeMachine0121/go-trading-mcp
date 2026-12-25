package tradingservice_test

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/vo"
	"github.com/CodeMachine0121/go-trading-mcp/internal/domainerror"
	"github.com/CodeMachine0121/go-trading-mcp/internal/infrastructure/tradingservice"
)

// arrival is what the stand-in trading service saw, so that a test can assert the ask
// was worded the way the ability declared it.
type arrival struct {
	method        string
	path          string
	rawQuery      string
	body          string
	authorization string
	accept        string
}

func standingInFor(t *testing.T, answer func(http.ResponseWriter)) (*tradingservice.TradingServiceProxy, *arrival) {
	t.Helper()

	seen := &arrival{}
	standIn := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		body, _ := io.ReadAll(request.Body)
		*seen = arrival{
			method:        request.Method,
			path:          request.URL.Path,
			rawQuery:      request.URL.RawQuery,
			body:          string(body),
			authorization: request.Header.Get("Authorization"),
			accept:        request.Header.Get("Accept"),
		}
		answer(writer)
	}))
	t.Cleanup(standIn.Close)

	return tradingservice.NewTradingServiceProxy(standIn.URL, 5*time.Second), seen
}

func TestEachVerbLeavesAsTheMethodThatMeansIt(t *testing.T) {
	testCases := []struct {
		verb           vo.RequestVerb
		expectedMethod string
	}{
		{vo.RequestVerbRead, http.MethodGet},
		{vo.RequestVerbSubmit, http.MethodPost},
		{vo.RequestVerbReplace, http.MethodPut},
		{vo.RequestVerbRemove, http.MethodDelete},
	}

	for _, testCase := range testCases {
		t.Run(string(testCase.verb), func(t *testing.T) {
			proxy, seen := standingInFor(t, func(writer http.ResponseWriter) {
				_, _ = writer.Write([]byte(`{}`))
			})

			_, sendError := proxy.Send(context.Background(),
				vo.TradingServiceRequestVo{Verb: testCase.verb, Path: "/k-candles"}, "")

			require.NoError(t, sendError)
			assert.Equal(t, testCase.expectedMethod, seen.method)
		})
	}
}

func TestAnAskArrivesWordedTheWayItWasBuilt(t *testing.T) {
	proxy, seen := standingInFor(t, func(writer http.ResponseWriter) {
		_, _ = writer.Write([]byte(`{"ok":true}`))
	})

	_, sendError := proxy.Send(context.Background(), vo.TradingServiceRequestVo{
		Verb:  vo.RequestVerbSubmit,
		Path:  "/k-candles/history",
		Query: map[string]string{"symbol": "BTCUSDT"},
		Body:  []byte(`{"lookbackDays":30}`),
	}, "james-token")

	require.NoError(t, sendError)
	assert.Equal(t, "/k-candles/history", seen.path)
	assert.Equal(t, "symbol=BTCUSDT", seen.rawQuery)
	assert.JSONEq(t, `{"lookbackDays":30}`, seen.body)
	assert.Equal(t, "Bearer james-token", seen.authorization)
}

func TestAnAskWithNoProofCarriesNoAuthorizationAtAll(t *testing.T) {
	proxy, seen := standingInFor(t, func(writer http.ResponseWriter) {
		_, _ = writer.Write([]byte(`{}`))
	})

	_, _ = proxy.Send(context.Background(),
		vo.TradingServiceRequestVo{Verb: vo.RequestVerbRead, Path: "/health"}, "")

	assert.Empty(t, seen.authorization)
}

func TestTheVerdictFollowsWhatTheTradingServiceAnswered(t *testing.T) {
	testCases := []struct {
		name            string
		statusCode      int
		expectedOutcome vo.TradingServiceOutcome
	}{
		{"做到了", http.StatusOK, vo.TradingServiceSucceeded},
		{"收下了，還沒做完", http.StatusAccepted, vo.TradingServiceSucceeded},
		{"規則不通過", http.StatusBadRequest, vo.TradingServiceRefused},
		{"不認得這份身分", http.StatusUnauthorized, vo.TradingServiceIdentityNotRecognized},
		{"不是你的", http.StatusForbidden, vo.TradingServiceRefused},
		{"找不到", http.StatusNotFound, vo.TradingServiceRefused},
		{"已經在跑了", http.StatusConflict, vo.TradingServiceRefused},
		{"算式跑不動", http.StatusUnprocessableEntity, vo.TradingServiceRefused},
		{"額度用完", http.StatusTooManyRequests, vo.TradingServiceRefused},
		{"資料庫讀寫失敗", http.StatusBadGateway, vo.TradingServiceRefused},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			proxy, _ := standingInFor(t, func(writer http.ResponseWriter) {
				writer.WriteHeader(testCase.statusCode)
				_, _ = writer.Write([]byte(`{"message":"交易服務說的話"}`))
			})

			response, sendError := proxy.Send(context.Background(),
				vo.TradingServiceRequestVo{Verb: vo.RequestVerbRead, Path: "/k-candles"}, "")

			require.NoError(t, sendError)
			assert.Equal(t, testCase.expectedOutcome, response.Outcome)
			assert.Equal(t, `{"message":"交易服務說的話"}`, response.Content)
		})
	}
}

func TestSomethingDoneWithNothingToShowStillSaysItWasDone(t *testing.T) {
	proxy, _ := standingInFor(t, func(writer http.ResponseWriter) {
		writer.WriteHeader(http.StatusNoContent)
	})

	response, sendError := proxy.Send(context.Background(),
		vo.TradingServiceRequestVo{Verb: vo.RequestVerbRemove, Path: "/watchlist/BTCUSDT"}, "")

	require.NoError(t, sendError)
	assert.Equal(t, vo.TradingServiceSucceeded, response.Outcome)
	assert.NotEmpty(t, response.Content, "空白的成功讀起來像壞掉了")
}

func TestATradingServiceThatIsNotThereIsNotARefusal(t *testing.T) {
	proxy := tradingservice.NewTradingServiceProxy("http://127.0.0.1:1", time.Second)

	_, sendError := proxy.Send(context.Background(),
		vo.TradingServiceRequestVo{Verb: vo.RequestVerbRead, Path: "/health"}, "")

	assert.ErrorIs(t, sendError, domainerror.ErrTradingServiceUnreachable)
}

func TestWatchingStopsAtTheFirstUpdate(t *testing.T) {
	proxy, seen := standingInFor(t, func(writer http.ResponseWriter) {
		writer.Header().Set("Content-Type", "text/event-stream")
		_, _ = writer.Write([]byte("data: {\"symbol\":\"BTCUSDT\",\"status\":\"forming\"}\n\n" +
			"data: {\"symbol\":\"BTCUSDT\",\"status\":\"closed\"}\n\n"))
	})

	response, sendError := proxy.Send(context.Background(), vo.TradingServiceRequestVo{
		Verb:                vo.RequestVerbRead,
		Path:                "/k-candles/live",
		Query:               map[string]string{"symbol": "BTCUSDT"},
		LiveUpdateWaitLimit: 2 * time.Second,
	}, "")

	require.NoError(t, sendError)
	assert.Equal(t, vo.TradingServiceSucceeded, response.Outcome)
	assert.JSONEq(t, `{"symbol":"BTCUSDT","status":"forming"}`, response.Content)
	assert.Equal(t, "text/event-stream", seen.accept)
}

func TestWatchingAQuietMarketIsNotAFailure(t *testing.T) {
	proxy, _ := standingInFor(t, func(writer http.ResponseWriter) {
		writer.Header().Set("Content-Type", "text/event-stream")
		writer.(http.Flusher).Flush()
		time.Sleep(400 * time.Millisecond)
	})

	response, sendError := proxy.Send(context.Background(), vo.TradingServiceRequestVo{
		Verb:                vo.RequestVerbRead,
		Path:                "/k-candles/live",
		LiveUpdateWaitLimit: 150 * time.Millisecond,
	}, "")

	require.NoError(t, sendError)
	assert.Equal(t, vo.TradingServiceSucceeded, response.Outcome)
	assert.Contains(t, response.Content, "沒有收到任何即時更新")
}

func TestWatchingSomethingTheTradingServiceRefusesIsStillARefusal(t *testing.T) {
	proxy, _ := standingInFor(t, func(writer http.ResponseWriter) {
		writer.WriteHeader(http.StatusBadRequest)
		_, _ = writer.Write([]byte(`{"message":"symbol 不得為空"}`))
	})

	response, sendError := proxy.Send(context.Background(), vo.TradingServiceRequestVo{
		Verb:                vo.RequestVerbRead,
		Path:                "/k-candles/live",
		LiveUpdateWaitLimit: time.Second,
	}, "")

	require.NoError(t, sendError)
	assert.Equal(t, vo.TradingServiceRefused, response.Outcome)
	assert.Contains(t, response.Content, "symbol 不得為空")
}

func TestWatchingSomethingThatIsNotThereIsNotARefusalEither(t *testing.T) {
	proxy := tradingservice.NewTradingServiceProxy("http://127.0.0.1:1", time.Second)

	_, sendError := proxy.Send(context.Background(), vo.TradingServiceRequestVo{
		Verb:                vo.RequestVerbRead,
		Path:                "/k-candles/live",
		LiveUpdateWaitLimit: time.Second,
	}, "")

	assert.ErrorIs(t, sendError, domainerror.ErrTradingServiceUnreachable)
}

func TestAnAddressThatCannotBeBuiltIsSaidRatherThanSent(t *testing.T) {
	proxy := tradingservice.NewTradingServiceProxy("://not-an-address", time.Second)

	_, sendError := proxy.Send(context.Background(),
		vo.TradingServiceRequestVo{Verb: vo.RequestVerbRead, Path: "/health"}, "")

	assert.ErrorIs(t, sendError, domainerror.ErrTradingServiceUnreachable)
}

func TestAStreamThatBreaksMidWayIsNotReportedAsAQuietMarket(t *testing.T) {
	standIn := httptest.NewServer(http.HandlerFunc(
		func(writer http.ResponseWriter, _ *http.Request) {
			writer.Header().Set("Content-Type", "text/event-stream")
			writer.(http.Flusher).Flush()
			// 一行長到讀不完——對讀的人來說，這跟「線斷了」是同一件事。
			_, _ = writer.Write([]byte("data: " + strings.Repeat("x", 128*1024)))
		}))
	t.Cleanup(standIn.Close)

	proxy := tradingservice.NewTradingServiceProxy(standIn.URL, 5*time.Second)

	_, sendError := proxy.Send(context.Background(), vo.TradingServiceRequestVo{
		Verb:                vo.RequestVerbRead,
		Path:                "/k-candles/live",
		LiveUpdateWaitLimit: 2 * time.Second,
	}, "")

	assert.ErrorIs(t, sendError, domainerror.ErrTradingServiceUnreachable,
		"說成「這段時間沒有更新」會讓人去看市場，而該看的是線路")
}

func TestAnAnswerOverTheCeilingIsNeverHandedOnCutAsASuccess(t *testing.T) {
	const ceiling = 16 << 20
	tests := []struct {
		name        string
		status      int
		size        int
		wantOutcome vo.TradingServiceOutcome
		wantErr     error
	}{
		{name: "Success: an answer of exactly the ceiling is whole", status: http.StatusOK, size: ceiling,
			wantOutcome: vo.TradingServiceSucceeded},
		{name: "Failure: one byte more is too large", status: http.StatusOK, size: ceiling + 1,
			wantErr: domainerror.ErrTradingServiceAnswerTooLarge},
		{name: "Failure: a far larger answer is too large", status: http.StatusOK, size: 40 << 20,
			wantErr: domainerror.ErrTradingServiceAnswerTooLarge},
		{name: "Success: a refusal stays a refusal, cut at the ceiling", status: http.StatusBadRequest, size: ceiling + 1,
			wantOutcome: vo.TradingServiceRefused},
		{name: "Success: an unknown identity still asks to reconnect", status: http.StatusUnauthorized, size: ceiling + 1,
			wantOutcome: vo.TradingServiceIdentityNotRecognized},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			proxy, _ := standingInFor(t, func(writer http.ResponseWriter) {
				writer.WriteHeader(tt.status)
				_, _ = writer.Write([]byte(strings.Repeat("x", tt.size)))
			})

			response, sendError := proxy.Send(context.Background(),
				vo.TradingServiceRequestVo{Verb: vo.RequestVerbRead, Path: "/k-candles"}, "")

			if tt.wantErr != nil {
				require.ErrorIs(t, sendError, tt.wantErr)
				assert.Empty(t, response.Content)
				return
			}
			require.NoError(t, sendError)
			assert.Equal(t, tt.wantOutcome, response.Outcome)
			assert.Len(t, response.Content, ceiling)
		})
	}
}

func TestAnAskThatWaitsLongerOutlastsTheUsualWait(t *testing.T) {
	testCases := []struct {
		name              string
		responseWaitLimit time.Duration
		wantsAnswer       bool
	}{
		{name: "the usual wait gives up on a slow answer", responseWaitLimit: 0, wantsAnswer: false},
		{name: "a longer wait receives it", responseWaitLimit: 2 * time.Second, wantsAnswer: true},
		{name: "a longer wait still gives up past its own limit", responseWaitLimit: 100 * time.Millisecond, wantsAnswer: false},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			// The trading service takes 300ms; the usual wait is 150ms.
			standIn := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
				time.Sleep(300 * time.Millisecond)
				_, _ = writer.Write([]byte(`{"summary":{}}`))
			}))
			t.Cleanup(standIn.Close)
			proxy := tradingservice.NewTradingServiceProxy(standIn.URL, 150*time.Millisecond)

			response, sendError := proxy.Send(context.Background(), vo.TradingServiceRequestVo{
				Verb: vo.RequestVerbSubmit, Path: "/backtests", ResponseWaitLimit: testCase.responseWaitLimit,
			}, "")

			if testCase.wantsAnswer {
				require.NoError(t, sendError)
				assert.Equal(t, vo.TradingServiceSucceeded, response.Outcome)

				return
			}
			assert.ErrorIs(t, sendError, domainerror.ErrTradingServiceTimedOut)
			assert.NotErrorIs(t, sendError, domainerror.ErrTradingServiceUnreachable)
		})
	}
}

func TestInspectingAConnectorAuthorizationPostsTheTokenAsAFormAndReadsTheJudgement(t *testing.T) {
	proxy, seen := standingInFor(t, func(writer http.ResponseWriter) {
		_, _ = writer.Write([]byte(
			`{"active":true,"sub":"42","aud":"https://trading-mcp.example.com/mcp","exp":1790000000}`))
	})

	inspection, inspectionError := proxy.InspectConnectorAuthorization(context.Background(), "a-token")

	require.NoError(t, inspectionError)
	assert.Equal(t, http.MethodPost, seen.method)
	assert.Equal(t, "/oauth/introspection", seen.path)
	assert.Equal(t, "token=a-token", seen.body)
	assert.Empty(t, seen.authorization)
	assert.True(t, inspection.IsActive)
	assert.Equal(t, "42", inspection.Subject)
	assert.Equal(t, "https://trading-mcp.example.com/mcp", inspection.Audience)
	assert.Equal(t, time.Unix(1790000000, 0), inspection.ExpiresAt)
}

func TestAnInactiveJudgementIsAJudgementRatherThanAFailure(t *testing.T) {
	proxy, _ := standingInFor(t, func(writer http.ResponseWriter) {
		_, _ = writer.Write([]byte(`{"active":false}`))
	})

	inspection, inspectionError := proxy.InspectConnectorAuthorization(context.Background(), "a-token")

	require.NoError(t, inspectionError)
	assert.False(t, inspection.IsActive)
	assert.True(t, inspection.ExpiresAt.IsZero())
}

func TestNotGettingAJudgementIsBeingUnableToReachTheTradingService(t *testing.T) {
	testCases := []struct {
		name   string
		answer func(http.ResponseWriter)
	}{
		{"被限流", func(writer http.ResponseWriter) { writer.WriteHeader(http.StatusTooManyRequests) }},
		{"看不懂的回覆", func(writer http.ResponseWriter) { _, _ = writer.Write([]byte(`not json`)) }},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			proxy, _ := standingInFor(t, testCase.answer)

			_, inspectionError := proxy.InspectConnectorAuthorization(context.Background(), "a-token")

			assert.ErrorIs(t, inspectionError, domainerror.ErrTradingServiceUnreachable)
		})
	}
}

func TestInspectingWhenTheTradingServiceIsNotThereIsNotAJudgement(t *testing.T) {
	testCases := []struct {
		name    string
		baseUrl string
	}{
		{"沒有人在聽", "http://127.0.0.1:1"},
		{"位址組不出來", "://not-an-address"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			proxy := tradingservice.NewTradingServiceProxy(testCase.baseUrl, time.Second)

			_, inspectionError := proxy.InspectConnectorAuthorization(context.Background(), "a-token")

			assert.ErrorIs(t, inspectionError, domainerror.ErrTradingServiceUnreachable)
		})
	}
}

func TestKeepAliveConnectionsAreReusedAcrossConcurrentRequests(t *testing.T) {
	const concurrency = 8

	var newConnections atomic.Int64
	gate := make(chan struct{})
	var wave1Arrived atomic.Int64
	allArrived := make(chan struct{})

	standIn := httptest.NewUnstartedServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path == "/wave1" {
			if wave1Arrived.Add(1) == concurrency {
				close(allArrived)
			}
			<-gate
		}
		_, _ = writer.Write([]byte(`{"ok":true}`))
	}))
	standIn.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateNew {
			newConnections.Add(1)
		}
	}
	standIn.Start()
	t.Cleanup(standIn.Close)

	proxy := tradingservice.NewTradingServiceProxy(standIn.URL, 5*time.Second)

	// Wave 1: open 8 concurrent connections simultaneously so all 8 enter the idle pool.
	wave1Failed := make(chan struct{})
	var failOnce sync.Once
	var wave1Group sync.WaitGroup
	for range concurrency {
		wave1Group.Add(1)
		go func() {
			defer wave1Group.Done()
			_, sendError := proxy.Send(context.Background(),
				vo.TradingServiceRequestVo{Verb: vo.RequestVerbRead, Path: "/wave1"}, "")
			if !assert.NoError(t, sendError) {
				failOnce.Do(func() { close(wave1Failed) })
			}
		}()
	}
	select {
	case <-allArrived:
	case <-wave1Failed:
		close(gate)
		wave1Group.Wait()
		t.FailNow()
	}
	close(gate)
	wave1Group.Wait()

	connectionsAfterWave1 := newConnections.Load()
	assert.Equal(t, int64(concurrency), connectionsAfterWave1)

	// Wave 2: 8 more concurrent requests must reuse the 8 pooled keep-alive connections
	// (would have had to dial 6 new ones under Go's default MaxIdleConnsPerHost of 2).
	var wave2Group sync.WaitGroup
	for range concurrency {
		wave2Group.Add(1)
		go func() {
			defer wave2Group.Done()
			_, sendError := proxy.Send(context.Background(),
				vo.TradingServiceRequestVo{Verb: vo.RequestVerbRead, Path: "/wave2"}, "")
			assert.NoError(t, sendError)
		}()
	}
	wave2Group.Wait()

	assert.Equal(t, connectionsAfterWave1, newConnections.Load(),
		"dedicated pool should keep all 8 idle connections open for reuse")
}

func TestNon200IntrospectionResponseDrainsBodyAndReusesConnection(t *testing.T) {
	var newConnections atomic.Int64
	var callCount atomic.Int64

	standIn := httptest.NewUnstartedServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		if callCount.Add(1) == 1 {
			writer.WriteHeader(http.StatusTooManyRequests)
			_, _ = writer.Write([]byte(`{"message":"rate limited"}`))
			return
		}
		_, _ = writer.Write([]byte(`{"active":true,"sub":"42","aud":"https://trading-mcp.example.com/mcp"}` + "\n"))
	}))
	standIn.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateNew {
			newConnections.Add(1)
		}
	}
	standIn.Start()
	t.Cleanup(standIn.Close)

	proxy := tradingservice.NewTradingServiceProxy(standIn.URL, 5*time.Second)

	_, firstError := proxy.InspectConnectorAuthorization(context.Background(), "token-1")
	assert.ErrorIs(t, firstError, domainerror.ErrTradingServiceUnreachable)

	inspection, secondError := proxy.InspectConnectorAuthorization(context.Background(), "token-2")
	require.NoError(t, secondError)
	assert.True(t, inspection.IsActive)

	_, thirdError := proxy.InspectConnectorAuthorization(context.Background(), "token-3")
	require.NoError(t, thirdError)

	assert.Equal(t, int64(1), newConnections.Load(),
		"draining non-200 bodies and trailing JSON newlines must preserve keep-alive reuse")
}

func TestAnOversizedAnswerStopsDrainingAtTheCeiling(t *testing.T) {
	serverReleased := make(chan struct{})

	standIn := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "application/json")
		chunk := []byte(strings.Repeat("x", 1<<20))
		// Write 17 MiB (16 MiB answer ceiling + 1 MiB beyond), then block until test ends
		// or client disconnects. An unbounded drain would hang here forever.
		for range 17 {
			if _, writeError := writer.Write(chunk); writeError != nil {
				return
			}
		}
		writer.(http.Flusher).Flush()
		select {
		case <-request.Context().Done():
		case <-serverReleased:
		}
	}))
	t.Cleanup(func() {
		close(serverReleased)
		standIn.Close()
	})

	proxy := tradingservice.NewTradingServiceProxy(standIn.URL, 5*time.Second)

	startedAt := time.Now()
	_, sendError := proxy.Send(context.Background(),
		vo.TradingServiceRequestVo{Verb: vo.RequestVerbRead, Path: "/k-candles"}, "")

	require.ErrorIs(t, sendError, domainerror.ErrTradingServiceAnswerTooLarge)
	assert.Less(t, time.Since(startedAt), 2*time.Second,
		"bounded drain must close after 64 KiB rather than waiting for the rest of a runaway body")
}

func TestTimeoutIsDistinguishedFromUnreachableOnSendAndIntrospection(t *testing.T) {
	testCases := []struct {
		name        string
		answer      func(writer http.ResponseWriter)
		call        func(proxy *tradingservice.TradingServiceProxy) error
		expectedErr error
		notErr      error
	}{
		{
			name: "Send 標頭逾時回逾時哨兵",
			answer: func(writer http.ResponseWriter) {
				time.Sleep(250 * time.Millisecond)
				_, _ = writer.Write([]byte(`{}`))
			},
			call: func(proxy *tradingservice.TradingServiceProxy) error {
				_, err := proxy.Send(context.Background(),
					vo.TradingServiceRequestVo{Verb: vo.RequestVerbRead, Path: "/slow"}, "")
				return err
			},
			expectedErr: domainerror.ErrTradingServiceTimedOut,
			notErr:      domainerror.ErrTradingServiceUnreachable,
		},
		{
			name: "Send 讀取內文逾時回逾時哨兵",
			answer: func(writer http.ResponseWriter) {
				writer.WriteHeader(http.StatusOK)
				writer.(http.Flusher).Flush()
				time.Sleep(250 * time.Millisecond)
				_, _ = writer.Write([]byte(`{}`))
			},
			call: func(proxy *tradingservice.TradingServiceProxy) error {
				_, err := proxy.Send(context.Background(),
					vo.TradingServiceRequestVo{Verb: vo.RequestVerbRead, Path: "/slow-body"}, "")
				return err
			},
			expectedErr: domainerror.ErrTradingServiceTimedOut,
			notErr:      domainerror.ErrTradingServiceUnreachable,
		},
		{
			name: "InspectConnectorAuthorization 標頭逾時回逾時哨兵",
			answer: func(writer http.ResponseWriter) {
				time.Sleep(250 * time.Millisecond)
				_, _ = writer.Write([]byte(`{"active":true}`))
			},
			call: func(proxy *tradingservice.TradingServiceProxy) error {
				_, err := proxy.InspectConnectorAuthorization(context.Background(), "token")
				return err
			},
			expectedErr: domainerror.ErrTradingServiceTimedOut,
			notErr:      domainerror.ErrTradingServiceUnreachable,
		},
		{
			name: "InspectConnectorAuthorization 讀取內文逾時回逾時哨兵",
			answer: func(writer http.ResponseWriter) {
				writer.WriteHeader(http.StatusOK)
				writer.(http.Flusher).Flush()
				time.Sleep(250 * time.Millisecond)
				_, _ = writer.Write([]byte(`{"active":true}`))
			},
			call: func(proxy *tradingservice.TradingServiceProxy) error {
				_, err := proxy.InspectConnectorAuthorization(context.Background(), "token")
				return err
			},
			expectedErr: domainerror.ErrTradingServiceTimedOut,
			notErr:      domainerror.ErrTradingServiceUnreachable,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			standIn := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
				testCase.answer(writer)
			}))
			t.Cleanup(standIn.Close)
			proxy := tradingservice.NewTradingServiceProxy(standIn.URL, 100*time.Millisecond)

			callError := testCase.call(proxy)

			assert.ErrorIs(t, callError, testCase.expectedErr)
			assert.NotErrorIs(t, callError, testCase.notErr)
		})
	}
}
