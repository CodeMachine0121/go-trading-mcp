package tradingservice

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

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
	"github.com/CodeMachine0121/go-trading-mcp/internal/domainerror"
)

// arrival is what the stand-in trading service saw, so that a test can assert the request
// was worded the way the tool declared it.
type arrival struct {
	method        string
	path          string
	rawQuery      string
	body          string
	authorization string
	accept        string
}

func standingInFor(t *testing.T, answer func(http.ResponseWriter)) (*TradingServiceProxy, *arrival) {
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

	return NewTradingServiceProxy(standIn.URL, 5*time.Second), seen
}

// holdingAnswers starts a trading service that keeps every answer back until the test ends. Of each answer, begin writes
// what arrives before that.
func holdingAnswers(t *testing.T, begin func(http.ResponseWriter)) *httptest.Server {
	t.Helper()

	testEnds := make(chan struct{})
	standIn := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		begin(writer)
		<-testEnds
	}))
	t.Cleanup(func() {
		close(testEnds)
		standIn.Close()
	})

	return standIn
}

func holdBackEverything(http.ResponseWriter) {}

func holdBackTheBody(writer http.ResponseWriter) {
	writer.WriteHeader(http.StatusOK)
	writer.(http.Flusher).Flush()
}

func TestTradingServiceProxy_EachVerbLeavesAsTheMethodThatMeansIt(t *testing.T) {
	testCases := []struct {
		verb           apitool.RequestVerb
		expectedMethod string
	}{
		{apitool.RequestVerbRead, http.MethodGet},
		{apitool.RequestVerbSubmit, http.MethodPost},
		{apitool.RequestVerbReplace, http.MethodPut},
		{apitool.RequestVerbRemove, http.MethodDelete},
	}

	for _, testCase := range testCases {
		t.Run(string(testCase.verb), func(t *testing.T) {
			proxy, seen := standingInFor(t, func(writer http.ResponseWriter) {
				_, _ = writer.Write([]byte(`{}`))
			})

			_, err := proxy.Send(context.Background(),
				apitool.TradingServiceRequestVo{Verb: testCase.verb, Path: "/k-candles"}, "")

			require.NoError(t, err)
			assert.Equal(t, testCase.expectedMethod, seen.method)
		})
	}
}

func TestTradingServiceProxy_ARequestArrivesAsItWasBuilt(t *testing.T) {
	proxy, seen := standingInFor(t, func(writer http.ResponseWriter) {
		_, _ = writer.Write([]byte(`{"ok":true}`))
	})

	_, err := proxy.Send(context.Background(), apitool.TradingServiceRequestVo{
		Verb:  apitool.RequestVerbSubmit,
		Path:  "/k-candles/history",
		Query: map[string]string{"symbol": "BTCUSDT"},
		Body:  []byte(`{"lookbackDays":30}`),
	}, "james-token")

	require.NoError(t, err)
	assert.Equal(t, "/k-candles/history", seen.path)
	assert.Equal(t, "symbol=BTCUSDT", seen.rawQuery)
	assert.JSONEq(t, `{"lookbackDays":30}`, seen.body)
	assert.Equal(t, "Bearer james-token", seen.authorization)
}

func TestTradingServiceProxy_ARequestWithoutATokenCarriesNoAuthorizationAtAll(t *testing.T) {
	proxy, seen := standingInFor(t, func(writer http.ResponseWriter) {
		_, _ = writer.Write([]byte(`{}`))
	})

	_, _ = proxy.Send(context.Background(),
		apitool.TradingServiceRequestVo{Verb: apitool.RequestVerbRead, Path: "/health"}, "")

	assert.Empty(t, seen.authorization)
}

func TestTradingServiceProxy_TheVerdictFollowsWhatTheTradingServiceAnswered(t *testing.T) {
	testCases := []struct {
		name            string
		statusCode      int
		expectedOutcome apitool.TradingServiceOutcome
	}{
		{"it was done", http.StatusOK, apitool.TradingServiceSucceeded},
		{"accepted, not done yet", http.StatusAccepted, apitool.TradingServiceSucceeded},
		{"against the rules", http.StatusBadRequest, apitool.TradingServiceRefused},
		{"unknown identity", http.StatusUnauthorized, apitool.TradingServiceIdentityNotRecognized},
		{"not yours", http.StatusForbidden, apitool.TradingServiceRefused},
		{"not found", http.StatusNotFound, apitool.TradingServiceRefused},
		{"already running", http.StatusConflict, apitool.TradingServiceRefused},
		{"the script does not run", http.StatusUnprocessableEntity, apitool.TradingServiceRefused},
		{"the quota is used up", http.StatusTooManyRequests, apitool.TradingServiceRefused},
		{"the database failed", http.StatusBadGateway, apitool.TradingServiceRefused},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			proxy, _ := standingInFor(t, func(writer http.ResponseWriter) {
				writer.WriteHeader(testCase.statusCode)
				_, _ = writer.Write([]byte(`{"message":"交易服務說的話"}`))
			})

			response, err := proxy.Send(context.Background(),
				apitool.TradingServiceRequestVo{Verb: apitool.RequestVerbRead, Path: "/k-candles"}, "")

			require.NoError(t, err)
			assert.Equal(t, testCase.expectedOutcome, response.Outcome)
			assert.Equal(t, `{"message":"交易服務說的話"}`, response.Content)
		})
	}
}

func TestTradingServiceProxy_SomethingDoneWithNothingToShowStillSaysItWasDone(t *testing.T) {
	proxy, _ := standingInFor(t, func(writer http.ResponseWriter) {
		writer.WriteHeader(http.StatusNoContent)
	})

	response, err := proxy.Send(context.Background(),
		apitool.TradingServiceRequestVo{Verb: apitool.RequestVerbRemove, Path: "/watchlist/BTCUSDT"}, "")

	require.NoError(t, err)
	assert.Equal(t, apitool.TradingServiceSucceeded, response.Outcome)
	assert.NotEmpty(t, response.Content, "空白的成功讀起來像壞掉了")
}

func TestTradingServiceProxy_ATradingServiceThatIsNotThereIsNotARefusal(t *testing.T) {
	proxy := NewTradingServiceProxy("http://127.0.0.1:1", time.Second)

	_, err := proxy.Send(context.Background(),
		apitool.TradingServiceRequestVo{Verb: apitool.RequestVerbRead, Path: "/health"}, "")

	assert.ErrorIs(t, err, domainerror.ErrTradingServiceUnreachable)
}

func TestTradingServiceProxy_WatchingStopsAtTheFirstUpdate(t *testing.T) {
	proxy, seen := standingInFor(t, func(writer http.ResponseWriter) {
		writer.Header().Set("Content-Type", "text/event-stream")
		_, _ = writer.Write([]byte("data: {\"symbol\":\"BTCUSDT\",\"status\":\"forming\"}\n\n" +
			"data: {\"symbol\":\"BTCUSDT\",\"status\":\"closed\"}\n\n"))
	})

	response, err := proxy.Send(context.Background(), apitool.TradingServiceRequestVo{
		Verb:                apitool.RequestVerbRead,
		Path:                "/k-candles/live",
		Query:               map[string]string{"symbol": "BTCUSDT"},
		LiveUpdateWaitLimit: 2 * time.Second,
	}, "")

	require.NoError(t, err)
	assert.Equal(t, apitool.TradingServiceSucceeded, response.Outcome)
	assert.JSONEq(t, `{"symbol":"BTCUSDT","status":"forming"}`, response.Content)
	assert.Equal(t, "text/event-stream", seen.accept)
}

func TestTradingServiceProxy_WatchingAQuietMarketIsNotAFailure(t *testing.T) {
	standIn := holdingAnswers(t, func(writer http.ResponseWriter) {
		writer.Header().Set("Content-Type", "text/event-stream")
		writer.(http.Flusher).Flush()
	})
	proxy := NewTradingServiceProxy(standIn.URL, 5*time.Second)

	response, err := proxy.Send(context.Background(), apitool.TradingServiceRequestVo{
		Verb:                apitool.RequestVerbRead,
		Path:                "/k-candles/live",
		LiveUpdateWaitLimit: 150 * time.Millisecond,
	}, "")

	require.NoError(t, err)
	assert.Equal(t, apitool.TradingServiceSucceeded, response.Outcome)
	assert.Contains(t, response.Content, "沒有收到任何即時更新")
}

func TestTradingServiceProxy_WatchingSomethingTheTradingServiceRefusesIsStillARefusal(t *testing.T) {
	proxy, _ := standingInFor(t, func(writer http.ResponseWriter) {
		writer.WriteHeader(http.StatusBadRequest)
		_, _ = writer.Write([]byte(`{"message":"symbol 不得為空"}`))
	})

	response, err := proxy.Send(context.Background(), apitool.TradingServiceRequestVo{
		Verb:                apitool.RequestVerbRead,
		Path:                "/k-candles/live",
		LiveUpdateWaitLimit: time.Second,
	}, "")

	require.NoError(t, err)
	assert.Equal(t, apitool.TradingServiceRefused, response.Outcome)
	assert.Contains(t, response.Content, "symbol 不得為空")
}

func TestTradingServiceProxy_WatchingSomethingThatIsNotThereIsNotARefusalEither(t *testing.T) {
	proxy := NewTradingServiceProxy("http://127.0.0.1:1", time.Second)

	_, err := proxy.Send(context.Background(), apitool.TradingServiceRequestVo{
		Verb:                apitool.RequestVerbRead,
		Path:                "/k-candles/live",
		LiveUpdateWaitLimit: time.Second,
	}, "")

	assert.ErrorIs(t, err, domainerror.ErrTradingServiceUnreachable)
}

func TestTradingServiceProxy_AnAddressThatCannotBeBuiltIsSaidRatherThanSent(t *testing.T) {
	proxy := NewTradingServiceProxy("://not-an-address", time.Second)

	_, err := proxy.Send(context.Background(),
		apitool.TradingServiceRequestVo{Verb: apitool.RequestVerbRead, Path: "/health"}, "")

	assert.ErrorIs(t, err, domainerror.ErrTradingServiceUnreachable)
}

func TestTradingServiceProxy_AStreamThatBreaksMidWayIsNotReportedAsAQuietMarket(t *testing.T) {
	standIn := httptest.NewServer(http.HandlerFunc(
		func(writer http.ResponseWriter, _ *http.Request) {
			writer.Header().Set("Content-Type", "text/event-stream")
			writer.(http.Flusher).Flush()
			// 一行長到讀不完——對讀的人來說，這跟「線斷了」是同一件事。
			_, _ = writer.Write([]byte("data: " + strings.Repeat("x", 128*1024)))
		}))
	t.Cleanup(standIn.Close)

	proxy := NewTradingServiceProxy(standIn.URL, 5*time.Second)

	_, err := proxy.Send(context.Background(), apitool.TradingServiceRequestVo{
		Verb:                apitool.RequestVerbRead,
		Path:                "/k-candles/live",
		LiveUpdateWaitLimit: 2 * time.Second,
	}, "")

	assert.ErrorIs(t, err, domainerror.ErrTradingServiceUnreachable,
		"說成「這段時間沒有更新」會讓人去看市場，而該看的是線路")
}

func TestTradingServiceProxy_AnAnswerOverTheCeilingIsNeverHandedOnCutAsASuccess(t *testing.T) {
	const ceiling = 16 << 20
	tests := []struct {
		name        string
		status      int
		size        int
		wantOutcome apitool.TradingServiceOutcome
		wantErr     error
	}{
		{name: "Success: an answer of exactly the ceiling is whole", status: http.StatusOK, size: ceiling,
			wantOutcome: apitool.TradingServiceSucceeded},
		{name: "Failure: one byte more is too large", status: http.StatusOK, size: ceiling + 1,
			wantErr: domainerror.ErrTradingServiceAnswerTooLarge},
		{name: "Failure: a far larger answer is too large", status: http.StatusOK, size: 40 << 20,
			wantErr: domainerror.ErrTradingServiceAnswerTooLarge},
		{name: "Success: a refusal stays a refusal, cut at the ceiling", status: http.StatusBadRequest, size: ceiling + 1,
			wantOutcome: apitool.TradingServiceRefused},
		{name: "Success: an unknown identity still asks to reconnect", status: http.StatusUnauthorized, size: ceiling + 1,
			wantOutcome: apitool.TradingServiceIdentityNotRecognized},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			proxy, _ := standingInFor(t, func(writer http.ResponseWriter) {
				writer.WriteHeader(tt.status)
				_, _ = writer.Write([]byte(strings.Repeat("x", tt.size)))
			})

			response, err := proxy.Send(context.Background(),
				apitool.TradingServiceRequestVo{Verb: apitool.RequestVerbRead, Path: "/k-candles"}, "")

			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				assert.Empty(t, response.Content)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.wantOutcome, response.Outcome)
			assert.Len(t, response.Content, ceiling)
		})
	}
}

func TestTradingServiceProxy_GivesUpOnceItsWaitIsOver(t *testing.T) {
	testCases := []struct {
		name              string
		usualWaitLimit    time.Duration
		responseWaitLimit time.Duration
	}{
		{name: "the usual wait", usualWaitLimit: 50 * time.Millisecond},
		{name: "the longer wait of one request", usualWaitLimit: 10 * time.Millisecond, responseWaitLimit: 50 * time.Millisecond},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			proxy := NewTradingServiceProxy(holdingAnswers(t, holdBackEverything).URL, testCase.usualWaitLimit)

			_, err := proxy.Send(context.Background(), apitool.TradingServiceRequestVo{
				Verb: apitool.RequestVerbSubmit, Path: "/backtests", ResponseWaitLimit: testCase.responseWaitLimit,
			}, "")

			assert.ErrorIs(t, err, domainerror.ErrTradingServiceTimedOut)
			assert.NotErrorIs(t, err, domainerror.ErrTradingServiceUnreachable)
		})
	}
}

func TestTradingServiceProxy_ARequestThatWaitsLongerOutlastsTheUsualWait(t *testing.T) {
	const patientPath, usualPath = "/backtests", "/k-candles"
	patientArrived := make(chan struct{})
	releasePatient := make(chan struct{})
	usualGaveUp := make(chan struct{})
	standIn := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path == usualPath {
			<-usualGaveUp
			return
		}
		close(patientArrived)
		<-releasePatient
		_, _ = writer.Write([]byte(`{"summary":{}}`))
	}))
	t.Cleanup(standIn.Close)
	proxy := NewTradingServiceProxy(standIn.URL, 50*time.Millisecond)

	type answer struct {
		response apitool.TradingServiceResponseVo
		err      error
	}
	patientAnswer := make(chan answer, 1)
	go func() {
		response, err := proxy.Send(context.Background(), apitool.TradingServiceRequestVo{
			Verb: apitool.RequestVerbSubmit, Path: patientPath, ResponseWaitLimit: time.Minute,
		}, "")
		patientAnswer <- answer{response: response, err: err}
	}()
	<-patientArrived

	// A request that begins later and gives up shows that the usual wait has passed for the first one too.
	_, err := proxy.Send(context.Background(),
		apitool.TradingServiceRequestVo{Verb: apitool.RequestVerbRead, Path: usualPath}, "")
	close(usualGaveUp)
	close(releasePatient)

	assert.ErrorIs(t, err, domainerror.ErrTradingServiceTimedOut)
	patient := <-patientAnswer
	require.NoError(t, patient.err)
	assert.Equal(t, apitool.TradingServiceSucceeded, patient.response.Outcome)
}

func TestTradingServiceProxy_InspectingAConnectorAuthorizationPostsTheTokenAsAFormAndReadsTheVerdict(t *testing.T) {
	proxy, seen := standingInFor(t, func(writer http.ResponseWriter) {
		_, _ = writer.Write([]byte(
			`{"active":true,"sub":"42","aud":"https://trading-mcp.example.com/mcp","exp":1790000000}`))
	})

	inspection, err := proxy.Inspect(context.Background(), "a-token")

	require.NoError(t, err)
	assert.Equal(t, http.MethodPost, seen.method)
	assert.Equal(t, "/oauth/introspection", seen.path)
	assert.Equal(t, "token=a-token", seen.body)
	assert.Empty(t, seen.authorization)
	assert.True(t, inspection.IsActive)
	assert.Equal(t, "42", inspection.Subject)
	assert.Equal(t, "https://trading-mcp.example.com/mcp", inspection.Audience)
	assert.Equal(t, time.Unix(1790000000, 0), inspection.ExpiresAt)
}

func TestTradingServiceProxy_AnInactiveVerdictIsAVerdictRatherThanAFailure(t *testing.T) {
	proxy, _ := standingInFor(t, func(writer http.ResponseWriter) {
		_, _ = writer.Write([]byte(`{"active":false}`))
	})

	inspection, err := proxy.Inspect(context.Background(), "a-token")

	require.NoError(t, err)
	assert.False(t, inspection.IsActive)
	assert.True(t, inspection.ExpiresAt.IsZero())
}

func TestTradingServiceProxy_NotGettingAVerdictIsBeingUnableToReachTheTradingService(t *testing.T) {
	testCases := []struct {
		name   string
		answer func(http.ResponseWriter)
	}{
		{"too many requests", func(writer http.ResponseWriter) { writer.WriteHeader(http.StatusTooManyRequests) }},
		{"the trading service answers 503", func(writer http.ResponseWriter) { writer.WriteHeader(http.StatusServiceUnavailable) }},
		{"the connection is cut", func(writer http.ResponseWriter) {
			if connection, _, err := writer.(http.Hijacker).Hijack(); err == nil {
				_ = connection.Close()
			}
		}},
		{"an answer that cannot be read", func(writer http.ResponseWriter) { _, _ = writer.Write([]byte(`not json`)) }},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			proxy, _ := standingInFor(t, testCase.answer)

			_, err := proxy.Inspect(context.Background(), "a-token")

			assert.ErrorIs(t, err, domainerror.ErrTradingServiceUnreachable)
		})
	}
}

func TestTradingServiceProxy_InspectingWhenTheTradingServiceIsNotThereIsNotAVerdict(t *testing.T) {
	testCases := []struct {
		name    string
		baseURL string
	}{
		{"nobody listens", "http://127.0.0.1:1"},
		{"the address cannot be built", "://not-an-address"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			proxy := NewTradingServiceProxy(testCase.baseURL, time.Second)

			_, err := proxy.Inspect(context.Background(), "a-token")

			assert.ErrorIs(t, err, domainerror.ErrTradingServiceUnreachable)
		})
	}
}

func TestTradingServiceProxy_KeepAliveConnectionsAreReusedAcrossConcurrentRequests(t *testing.T) {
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

	proxy := NewTradingServiceProxy(standIn.URL, 5*time.Second)

	// Wave 1: open 8 concurrent connections simultaneously so all 8 enter the idle pool.
	wave1Failed := make(chan struct{})
	var failOnce sync.Once
	var wave1Group sync.WaitGroup
	for range concurrency {
		wave1Group.Add(1)
		go func() {
			defer wave1Group.Done()
			_, err := proxy.Send(context.Background(),
				apitool.TradingServiceRequestVo{Verb: apitool.RequestVerbRead, Path: "/wave1"}, "")
			if !assert.NoError(t, err) {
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
			_, err := proxy.Send(context.Background(),
				apitool.TradingServiceRequestVo{Verb: apitool.RequestVerbRead, Path: "/wave2"}, "")
			assert.NoError(t, err)
		}()
	}
	wave2Group.Wait()

	assert.Equal(t, connectionsAfterWave1, newConnections.Load(),
		"dedicated pool should keep all 8 idle connections open for reuse")
}

func TestTradingServiceProxy_Non200IntrospectionResponseDrainsBodyAndReusesConnection(t *testing.T) {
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

	proxy := NewTradingServiceProxy(standIn.URL, 5*time.Second)

	_, err := proxy.Inspect(context.Background(), "token-1")
	assert.ErrorIs(t, err, domainerror.ErrTradingServiceUnreachable)

	inspection, err := proxy.Inspect(context.Background(), "token-2")
	require.NoError(t, err)
	assert.True(t, inspection.IsActive)

	_, err = proxy.Inspect(context.Background(), "token-3")
	require.NoError(t, err)

	assert.Equal(t, int64(1), newConnections.Load(),
		"draining non-200 bodies and trailing JSON newlines must preserve keep-alive reuse")
}

func TestTradingServiceProxy_AnOversizedAnswerStopsDrainingAtTheCeiling(t *testing.T) {
	serverReleased := make(chan struct{})

	standIn := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "application/json")
		chunk := []byte(strings.Repeat("x", 1<<20))
		// Write 17 MiB (16 MiB answer ceiling + 1 MiB beyond), then block until test ends
		// or client disconnects. An unbounded drain would hang here forever.
		for range 17 {
			if _, err := writer.Write(chunk); err != nil {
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

	// Nothing but the ceiling ends this call: the body stays open and the wait limit is out of reach.
	proxy := NewTradingServiceProxy(standIn.URL, time.Hour)
	returned := make(chan error, 1)
	go func() {
		_, err := proxy.Send(context.Background(),
			apitool.TradingServiceRequestVo{Verb: apitool.RequestVerbRead, Path: "/k-candles"}, "")
		returned <- err
	}()

	select {
	case err := <-returned:
		assert.ErrorIs(t, err, domainerror.ErrTradingServiceAnswerTooLarge)
	case <-time.After(20 * time.Second):
		assert.Fail(t, "the proxy waits for the rest of a body that never ends")
	}
}

func TestTradingServiceProxy_TimeoutIsDistinguishedFromUnreachableOnSendAndIntrospection(t *testing.T) {
	testCases := []struct {
		name        string
		begin       func(writer http.ResponseWriter)
		call        func(proxy *TradingServiceProxy) error
		expectedErr error
		notErr      error
	}{
		{
			name:  "Send waits for the headers",
			begin: holdBackEverything,
			call: func(proxy *TradingServiceProxy) error {
				_, err := proxy.Send(context.Background(),
					apitool.TradingServiceRequestVo{Verb: apitool.RequestVerbRead, Path: "/slow"}, "")
				return err
			},
			expectedErr: domainerror.ErrTradingServiceTimedOut,
			notErr:      domainerror.ErrTradingServiceUnreachable,
		},
		{
			name:  "Send waits for the body",
			begin: holdBackTheBody,
			call: func(proxy *TradingServiceProxy) error {
				_, err := proxy.Send(context.Background(),
					apitool.TradingServiceRequestVo{Verb: apitool.RequestVerbRead, Path: "/slow-body"}, "")
				return err
			},
			expectedErr: domainerror.ErrTradingServiceTimedOut,
			notErr:      domainerror.ErrTradingServiceUnreachable,
		},
		{
			name:  "Inspect waits for the headers",
			begin: holdBackEverything,
			call: func(proxy *TradingServiceProxy) error {
				_, err := proxy.Inspect(context.Background(), "token")
				return err
			},
			expectedErr: domainerror.ErrTradingServiceTimedOut,
			notErr:      domainerror.ErrTradingServiceUnreachable,
		},
		{
			name:  "Inspect waits for the body",
			begin: holdBackTheBody,
			call: func(proxy *TradingServiceProxy) error {
				_, err := proxy.Inspect(context.Background(), "token")
				return err
			},
			expectedErr: domainerror.ErrTradingServiceTimedOut,
			notErr:      domainerror.ErrTradingServiceUnreachable,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			proxy := NewTradingServiceProxy(holdingAnswers(t, testCase.begin).URL, 100*time.Millisecond)

			err := testCase.call(proxy)

			assert.ErrorIs(t, err, testCase.expectedErr)
			assert.NotErrorIs(t, err, testCase.notErr)
		})
	}
}
