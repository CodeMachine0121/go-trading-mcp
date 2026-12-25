package connectorauthorization

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/stretchr/testify/assert"
	mock "github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/CodeMachine0121/go-trading-mcp/internal/domainerror"
)

const (
	protectedResourceURL   = "https://trading-mcp.example.com/mcp"
	resourceMetadataURL    = "https://trading-mcp.example.com/.well-known/oauth-protected-resource/mcp"
	authorizationServerURL = "https://trading-api.example.com"

	// callTimeLimit ends a call nobody answers. An unexpected call to a mock ends the goroutine that made it, not the
	// test, and the caller would wait for as long as go test lets it.
	callTimeLimit = 5 * time.Second
)

// guardedConnector is a connector behind the guard. The trading service and the memory expect no call until a test says
// so.
type guardedConnector struct {
	url string
	// reachedUserID is whose call came past the guard, empty when none did.
	reachedUserID      string
	tradingService     *MockConnectorAuthorizationProxy
	rememberedVerdicts *MockConnectorAuthorizationVerdictRepository
}

func newGuardedConnector(t *testing.T) *guardedConnector {
	t.Helper()

	connector := &guardedConnector{
		tradingService:     NewMockConnectorAuthorizationProxy(t),
		rememberedVerdicts: NewMockConnectorAuthorizationVerdictRepository(t),
	}
	connectorAuthorizationHandler := NewHandler(
		NewConnectorAuthorizationUseCase(
			connector.tradingService, connector.rememberedVerdicts, time.Now, protectedResourceURL),
		protectedResourceURL, resourceMetadataURL, authorizationServerURL)

	router := http.NewServeMux()
	Register(router, Deps{
		Handler:       connectorAuthorizationHandler,
		MetadataPaths: []string{"/.well-known/oauth-protected-resource"},
	})
	router.Handle("/mcp", connectorAuthorizationHandler.Guard(http.HandlerFunc(
		func(writer http.ResponseWriter, request *http.Request) {
			connector.reachedUserID = auth.TokenInfoFromContext(request.Context()).UserID
			writer.WriteHeader(http.StatusOK)
		})))

	connectorStandIn := httptest.NewServer(router)
	t.Cleanup(connectorStandIn.Close)
	connector.url = connectorStandIn.URL

	return connector
}

// expectsAVerdict fails the test unless the trading service is asked once about the token, which the memory does not
// know, and the verdict is remembered once.
func (g *guardedConnector) expectsAVerdict(accessToken string, inspection ConnectorAuthorizationInspectionVo) {
	g.remembersNoVerdict(accessToken)
	g.tradingService.EXPECT().Inspect(mock.Anything, accessToken).Return(inspection, nil).Once()
	g.rememberedVerdicts.EXPECT().
		Save(accessToken, NewConnectorAuthorizationDomain(inspection), mock.Anything).
		Once()
}

// expectsNoVerdict fails the test unless the trading service is asked once about the token, which the memory does not
// know, and nothing is remembered.
func (g *guardedConnector) expectsNoVerdict(accessToken string, inspectionError error) {
	g.remembersNoVerdict(accessToken)
	g.tradingService.EXPECT().
		Inspect(mock.Anything, accessToken).
		Return(ConnectorAuthorizationInspectionVo{}, inspectionError).Once()
}

func (g *guardedConnector) remembersNoVerdict(accessToken string) {
	g.rememberedVerdicts.EXPECT().
		Find(accessToken, mock.Anything).
		Return(ConnectorAuthorizationDomain{}, false).
		Times(lookupsPerInspection)
}

func callConnector(t *testing.T, connectorURL string, authorization string) (int, http.Header, string) {
	t.Helper()

	request, _ := http.NewRequest(http.MethodPost, connectorURL+"/mcp", nil)
	if authorization != "" {
		request.Header.Set("Authorization", authorization)
	}

	response, err := (&http.Client{Timeout: callTimeLimit}).Do(request)
	require.NoError(t, err)
	defer func() { _ = response.Body.Close() }()
	body, err := io.ReadAll(response.Body)
	require.NoError(t, err)

	return response.StatusCode, response.Header, string(body)
}

func TestHandler_ACallWithoutAValidConnectorAuthorizationIsTurnedAwayAndPointedAtTheMetadata(t *testing.T) {
	inAQuarterOfAnHour := time.Now().Add(15 * time.Minute)
	testCases := []struct {
		name          string
		authorization string
		// inspections are the verdicts the trading service is asked for, by token.
		inspections map[string]ConnectorAuthorizationInspectionVo
	}{
		{name: "no authorization", authorization: ""},
		{name: "not a bearer token", authorization: "Basic amFtZXM6c2VjcmV0"},
		{name: "no longer active", authorization: "Bearer stale",
			inspections: map[string]ConnectorAuthorizationInspectionVo{"stale": {IsActive: false}}},
		{name: "granted to another service", authorization: "Bearer elsewhere",
			inspections: map[string]ConnectorAuthorizationInspectionVo{
				"elsewhere": judgedLive("https://elsewhere.example.com/mcp", inAQuarterOfAnHour)}},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			connector := newGuardedConnector(t)
			for accessToken, inspection := range testCase.inspections {
				connector.expectsAVerdict(accessToken, inspection)
			}

			status, header, _ := callConnector(t, connector.url, testCase.authorization)

			assert.Equal(t, http.StatusUnauthorized, status)
			assert.Equal(t, `Bearer resource_metadata="`+resourceMetadataURL+`"`,
				header.Get("WWW-Authenticate"))
			assert.Empty(t, connector.reachedUserID)
		})
	}
}

func TestHandler_AValidConnectorAuthorizationReachesTheConnectorAsItsUser(t *testing.T) {
	testCases := []struct {
		name     string
		audience string
	}{
		{"granted to this connector", protectedResourceURL},
		{"differs only by a trailing slash", protectedResourceURL + "/"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			connector := newGuardedConnector(t)
			connector.expectsAVerdict("live", judgedLive(testCase.audience, time.Now().Add(15*time.Minute)))

			status, _, _ := callConnector(t, connector.url, "Bearer live")

			assert.Equal(t, http.StatusOK, status)
			assert.Equal(t, "42", connector.reachedUserID)
		})
	}
}

func TestHandler_ATradingServiceThatCannotBeReachedIsNotAnsweredAsARejectedAuthorization(t *testing.T) {
	const tradingServiceHost = "trading-service.internal:8080"
	testCases := []struct {
		name            string
		inspectionError error
	}{
		{"the trading service answers 503", fmt.Errorf("%w：%s 回了 503", domainerror.ErrTradingServiceUnreachable, tradingServiceHost)},
		{"the connection is cut", fmt.Errorf("Post http://%s/oauth/introspection: EOF", tradingServiceHost)},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			connector := newGuardedConnector(t)
			connector.expectsNoVerdict("live", testCase.inspectionError)

			status, header, body := callConnector(t, connector.url, "Bearer live")

			assert.NotEqual(t, http.StatusUnauthorized, status)
			assert.Empty(t, header.Get("WWW-Authenticate"))
			assert.Contains(t, body, "連不到交易服務")
			assert.NotContains(t, body, tradingServiceHost)
		})
	}
}

func TestHandler_TheMetadataSaysWhichResourceThisIsAndWhereToGetAnAuthorization(t *testing.T) {
	connector := newGuardedConnector(t)

	response, err := http.Get(connector.url + "/.well-known/oauth-protected-resource")
	require.NoError(t, err)
	t.Cleanup(func() { _ = response.Body.Close() })
	body, _ := io.ReadAll(response.Body)

	assert.Equal(t, http.StatusOK, response.StatusCode)
	assert.JSONEq(t, `{
		"resource": "`+protectedResourceURL+`",
		"authorization_servers": ["`+authorizationServerURL+`"],
		"bearer_methods_supported": ["header"]}`, string(body))
}

func TestHandler_ATimedOutIntrospectionIsNotAnsweredAsARejectedAuthorizationOrUnreachable(t *testing.T) {
	const tradingServiceHost = "trading-service.internal:8080"
	connector := newGuardedConnector(t)
	connector.expectsNoVerdict("slow", fmt.Errorf("%w：%s", domainerror.ErrTradingServiceTimedOut, tradingServiceHost))

	status, header, body := callConnector(t, connector.url, "Bearer slow")

	assert.NotEqual(t, http.StatusUnauthorized, status)
	assert.Empty(t, connector.reachedUserID)
	assert.Empty(t, header.Get("WWW-Authenticate"))
	assert.Contains(t, body, "等待交易服務回覆逾時")
	assert.NotContains(t, body, "連不到交易服務")
	assert.NotContains(t, body, tradingServiceHost)
}
