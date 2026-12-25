package controller_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CodeMachine0121/go-trading-mcp/internal/application"
	"github.com/CodeMachine0121/go-trading-mcp/internal/controller"
	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/service"
	"github.com/CodeMachine0121/go-trading-mcp/internal/infrastructure/clock"
	"github.com/CodeMachine0121/go-trading-mcp/internal/infrastructure/persistence"
	"github.com/CodeMachine0121/go-trading-mcp/internal/infrastructure/tradingservice"
)

const (
	protectedResourceUrl   = "https://trading-mcp.example.com/mcp"
	resourceMetadataUrl    = "https://trading-mcp.example.com/.well-known/oauth-protected-resource/mcp"
	authorizationServerUrl = "https://trading-api.example.com"
)

func guardedConnector(t *testing.T, introspectionAnswers http.HandlerFunc) (*httptest.Server, *string) {
	t.Helper()

	tradingServiceStandIn := httptest.NewServer(introspectionAnswers)
	t.Cleanup(tradingServiceStandIn.Close)

	connectorAuthorizationController := controller.NewConnectorAuthorizationController(
		application.NewConnectorAuthorizationApplication(service.NewConnectorAuthorizationService(
			tradingservice.NewTradingServiceProxy(tradingServiceStandIn.URL, 5*time.Second),
			persistence.NewConnectorAuthorizationVerdictRepository(),
			clock.NewClock(),
			protectedResourceUrl,
		)),
		protectedResourceUrl, resourceMetadataUrl, authorizationServerUrl)

	reachedUserId := ""
	router := http.NewServeMux()
	router.Handle("/.well-known/oauth-protected-resource", connectorAuthorizationController.MetadataHandler())
	router.Handle("/mcp", connectorAuthorizationController.Guard(http.HandlerFunc(
		func(writer http.ResponseWriter, request *http.Request) {
			reachedUserId = auth.TokenInfoFromContext(request.Context()).UserID
			writer.WriteHeader(http.StatusOK)
		})))

	connectorStandIn := httptest.NewServer(router)
	t.Cleanup(connectorStandIn.Close)

	return connectorStandIn, &reachedUserId
}

func judging(body string) http.HandlerFunc {
	return func(writer http.ResponseWriter, _ *http.Request) {
		_, _ = writer.Write([]byte(body))
	}
}

func liveJudgementFor(audience string) string {
	return `{"active":true,"sub":"42","aud":"` + audience + `","exp":` +
		jsonNumber(time.Now().Add(15*time.Minute).Unix()) + `}`
}

func jsonNumber(value int64) string {
	encoded, _ := json.Marshal(value)

	return string(encoded)
}

func callConnector(t *testing.T, connectorUrl string, authorization string) (int, http.Header, string) {
	t.Helper()

	request, _ := http.NewRequest(http.MethodPost, connectorUrl+"/mcp", nil)
	if authorization != "" {
		request.Header.Set("Authorization", authorization)
	}

	response, requestError := http.DefaultClient.Do(request)
	require.NoError(t, requestError)
	defer func() { _ = response.Body.Close() }()
	body, readError := io.ReadAll(response.Body)
	require.NoError(t, readError)

	return response.StatusCode, response.Header, string(body)
}

func TestACallWithoutAValidConnectorAuthorizationIsTurnedAwayAndPointedAtTheMetadata(t *testing.T) {
	testCases := []struct {
		name          string
		authorization string
		judgement     string
	}{
		{"沒有帶授權", "", liveJudgementFor(protectedResourceUrl)},
		{"不是 Bearer", "Basic amFtZXM6c2VjcmV0", liveJudgementFor(protectedResourceUrl)},
		{"交易服務判定失效", "Bearer stale", `{"active":false}`},
		{"發給別的服務", "Bearer elsewhere", liveJudgementFor("https://elsewhere.example.com/mcp")},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			connectorStandIn, reachedUserId := guardedConnector(t, judging(testCase.judgement))

			status, header, _ := callConnector(t, connectorStandIn.URL, testCase.authorization)

			assert.Equal(t, http.StatusUnauthorized, status)
			assert.Equal(t, `Bearer resource_metadata="`+resourceMetadataUrl+`"`,
				header.Get("WWW-Authenticate"))
			assert.Empty(t, *reachedUserId)
		})
	}
}

func TestAValidConnectorAuthorizationReachesTheConnectorAsItsUser(t *testing.T) {
	testCases := []struct {
		name     string
		audience string
	}{
		{"發給這個外掛", protectedResourceUrl},
		{"只差結尾斜線", protectedResourceUrl + "/"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			connectorStandIn, reachedUserId := guardedConnector(t, judging(liveJudgementFor(testCase.audience)))

			status, _, _ := callConnector(t, connectorStandIn.URL, "Bearer live")

			assert.Equal(t, http.StatusOK, status)
			assert.Equal(t, "42", *reachedUserId)
		})
	}
}

func TestATradingServiceThatCannotBeReachedIsNotAnsweredAsARejectedAuthorization(t *testing.T) {
	testCases := []struct {
		name      string
		answering func(writer http.ResponseWriter)
	}{
		{"交易服務回 503", func(writer http.ResponseWriter) { writer.WriteHeader(http.StatusServiceUnavailable) }},
		{"交易服務中途斷線", func(writer http.ResponseWriter) {
			connection, _, _ := writer.(http.Hijacker).Hijack()
			_ = connection.Close()
		}},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			tradingServiceHost := atomic.Value{}
			connectorStandIn, _ := guardedConnector(t, func(writer http.ResponseWriter, request *http.Request) {
				tradingServiceHost.Store(request.Host)
				testCase.answering(writer)
			})

			status, header, body := callConnector(t, connectorStandIn.URL, "Bearer live")

			assert.NotEqual(t, http.StatusUnauthorized, status)
			assert.Empty(t, header.Get("WWW-Authenticate"))
			assert.Contains(t, body, "連不到交易服務")
			require.NotEmpty(t, tradingServiceHost.Load())
			assert.NotContains(t, body, tradingServiceHost.Load().(string))
		})
	}
}

func TestTheMetadataSaysWhichResourceThisIsAndWhereToGetAnAuthorization(t *testing.T) {
	connectorStandIn, _ := guardedConnector(t, judging(`{"active":false}`))

	response, requestError := http.Get(connectorStandIn.URL + "/.well-known/oauth-protected-resource")
	require.NoError(t, requestError)
	t.Cleanup(func() { _ = response.Body.Close() })
	body, _ := io.ReadAll(response.Body)

	assert.Equal(t, http.StatusOK, response.StatusCode)
	assert.JSONEq(t, `{
		"resource": "`+protectedResourceUrl+`",
		"authorization_servers": ["`+authorizationServerUrl+`"],
		"bearer_methods_supported": ["header"]}`, string(body))
}

func TestATimedOutIntrospectionIsNotAnsweredAsARejectedAuthorizationOrUnreachable(t *testing.T) {
	tradingServiceHost := atomic.Value{}
	tradingServiceStandIn := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		tradingServiceHost.Store(request.Host)
		time.Sleep(250 * time.Millisecond)
		_, _ = writer.Write([]byte(liveJudgementFor(protectedResourceUrl)))
	}))
	t.Cleanup(tradingServiceStandIn.Close)

	connectorAuthorizationController := controller.NewConnectorAuthorizationController(
		application.NewConnectorAuthorizationApplication(service.NewConnectorAuthorizationService(
			tradingservice.NewTradingServiceProxy(tradingServiceStandIn.URL, 80*time.Millisecond),
			persistence.NewConnectorAuthorizationVerdictRepository(),
			clock.NewClock(),
			protectedResourceUrl,
		)),
		protectedResourceUrl, resourceMetadataUrl, authorizationServerUrl)

	router := http.NewServeMux()
	router.Handle("/mcp", connectorAuthorizationController.Guard(http.HandlerFunc(
		func(writer http.ResponseWriter, _ *http.Request) {
			writer.WriteHeader(http.StatusOK)
		})))
	connectorStandIn := httptest.NewServer(router)
	t.Cleanup(connectorStandIn.Close)

	status, header, body := callConnector(t, connectorStandIn.URL, "Bearer slow")

	assert.NotEqual(t, http.StatusUnauthorized, status)
	assert.Empty(t, header.Get("WWW-Authenticate"))
	assert.Contains(t, body, "等待交易服務回覆逾時")
	assert.NotContains(t, body, "連不到交易服務")
	require.NotEmpty(t, tradingServiceHost.Load())
	assert.NotContains(t, body, tradingServiceHost.Load().(string))
}
