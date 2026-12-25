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

// guardedConnector remembers no verdict. The trading service expects no call until a test says so.
func guardedConnector(t *testing.T) (*httptest.Server, *string, *MockConnectorAuthorizationProxy) {
	t.Helper()

	tradingService := NewMockConnectorAuthorizationProxy(t)
	rememberedVerdicts := NewMockConnectorAuthorizationVerdictRepository(t)
	rememberedVerdicts.EXPECT().Find(mock.Anything, mock.Anything).Return(ConnectorAuthorizationDomain{}, false).Maybe()
	rememberedVerdicts.EXPECT().Save(mock.Anything, mock.Anything, mock.Anything).Return().Maybe()
	connectorAuthorizationHandler := NewHandler(
		NewConnectorAuthorizationUseCase(tradingService, rememberedVerdicts, time.Now, protectedResourceURL),
		protectedResourceURL, resourceMetadataURL, authorizationServerURL)

	reachedUserID := ""
	router := http.NewServeMux()
	Register(router, Deps{
		Handler:       connectorAuthorizationHandler,
		MetadataPaths: []string{"/.well-known/oauth-protected-resource"},
	})
	router.Handle("/mcp", connectorAuthorizationHandler.Guard(http.HandlerFunc(
		func(writer http.ResponseWriter, request *http.Request) {
			reachedUserID = auth.TokenInfoFromContext(request.Context()).UserID
			writer.WriteHeader(http.StatusOK)
		})))

	connectorStandIn := httptest.NewServer(router)
	t.Cleanup(connectorStandIn.Close)

	return connectorStandIn, &reachedUserID, tradingService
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
			connectorStandIn, reachedUserID, tradingService := guardedConnector(t)
			for accessToken, inspection := range testCase.inspections {
				tradingService.EXPECT().Inspect(mock.Anything, accessToken).Return(inspection, nil).Once()
			}

			status, header, _ := callConnector(t, connectorStandIn.URL, testCase.authorization)

			assert.Equal(t, http.StatusUnauthorized, status)
			assert.Equal(t, `Bearer resource_metadata="`+resourceMetadataURL+`"`,
				header.Get("WWW-Authenticate"))
			assert.Empty(t, *reachedUserID)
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
			connectorStandIn, reachedUserID, tradingService := guardedConnector(t)
			tradingService.EXPECT().
				Inspect(mock.Anything, "live").
				Return(judgedLive(testCase.audience, time.Now().Add(15*time.Minute)), nil).Once()

			status, _, _ := callConnector(t, connectorStandIn.URL, "Bearer live")

			assert.Equal(t, http.StatusOK, status)
			assert.Equal(t, "42", *reachedUserID)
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
			connectorStandIn, _, tradingService := guardedConnector(t)
			tradingService.EXPECT().
				Inspect(mock.Anything, "live").
				Return(ConnectorAuthorizationInspectionVo{}, testCase.inspectionError).Once()

			status, header, body := callConnector(t, connectorStandIn.URL, "Bearer live")

			assert.NotEqual(t, http.StatusUnauthorized, status)
			assert.Empty(t, header.Get("WWW-Authenticate"))
			assert.Contains(t, body, "連不到交易服務")
			assert.NotContains(t, body, tradingServiceHost)
		})
	}
}

func TestHandler_TheMetadataSaysWhichResourceThisIsAndWhereToGetAnAuthorization(t *testing.T) {
	connectorStandIn, _, _ := guardedConnector(t)

	response, err := http.Get(connectorStandIn.URL + "/.well-known/oauth-protected-resource")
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
	connectorStandIn, reachedUserID, tradingService := guardedConnector(t)
	tradingService.EXPECT().
		Inspect(mock.Anything, "slow").
		Return(ConnectorAuthorizationInspectionVo{},
			fmt.Errorf("%w：%s", domainerror.ErrTradingServiceTimedOut, tradingServiceHost)).Once()

	status, header, body := callConnector(t, connectorStandIn.URL, "Bearer slow")

	assert.NotEqual(t, http.StatusUnauthorized, status)
	assert.Empty(t, *reachedUserID)
	assert.Empty(t, header.Get("WWW-Authenticate"))
	assert.Contains(t, body, "等待交易服務回覆逾時")
	assert.NotContains(t, body, "連不到交易服務")
	assert.NotContains(t, body, tradingServiceHost)
}
