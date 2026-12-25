package main

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const connectorPublicBaseUrl = "https://trading-mcp.example.com"

func assembledConnector(t *testing.T) *httptest.Server {
	t.Helper()

	tradingServiceStandIn := httptest.NewServer(http.HandlerFunc(
		func(writer http.ResponseWriter, request *http.Request) {
			if request.URL.Path != "/oauth/introspection" {
				writer.WriteHeader(http.StatusNotFound)
				return
			}

			_ = request.ParseForm()
			if request.PostForm.Get("token") != "live" {
				_, _ = writer.Write([]byte(`{"active":false}`))
				return
			}

			_, _ = writer.Write([]byte(`{"active":true,"sub":"42","aud":"` + connectorPublicBaseUrl +
				`/mcp","exp":` + strconv.FormatInt(time.Now().Add(15*time.Minute).Unix(), 10) + `}`))
		}))
	t.Cleanup(tradingServiceStandIn.Close)

	connectorStandIn := httptest.NewServer(newConnector(ApplicationConfig{
		McpPath:                          "/mcp",
		PublicBaseUrl:                    connectorPublicBaseUrl,
		TradingServiceBaseUrl:            tradingServiceStandIn.URL,
		TradingServicePublicUrl:          "https://trading-api.example.com",
		TradingServiceRequestTimeout:     time.Second,
		TradingServiceLongRequestTimeout: time.Second,
		TradingServiceReplayTimeout:      time.Second,
		LiveUpdateWaitLimit:              time.Second,
	}).Handler)
	t.Cleanup(connectorStandIn.Close)

	return connectorStandIn
}

type bearerAdding struct{}

func (bearerAdding) RoundTrip(request *http.Request) (*http.Response, error) {
	request.Header.Set("Authorization", "Bearer live")

	return http.DefaultTransport.RoundTrip(request)
}

func assistantSessionOn(t *testing.T, connectorStandIn *httptest.Server) *mcp.ClientSession {
	t.Helper()

	assistantSession, connectError := mcp.NewClient(
		&mcp.Implementation{Name: "assistant", Version: "test"}, nil).
		Connect(context.Background(), &mcp.StreamableClientTransport{
			Endpoint:   connectorStandIn.URL + "/mcp",
			HTTPClient: &http.Client{Transport: bearerAdding{}},
		}, nil)
	require.NoError(t, connectError)
	t.Cleanup(func() { _ = assistantSession.Close() })

	return assistantSession
}

func TestTheAssembledConnectorOffersEveryAbilityOverTheWire(t *testing.T) {
	assistantSession := assistantSessionOn(t, assembledConnector(t))

	listed, listError := assistantSession.ListTools(context.Background(), nil)
	require.NoError(t, listError)

	offeredNames := map[string]bool{}
	for _, tool := range listed.Tools {
		offeredNames[tool.Name] = true
	}

	assert.Equal(t, everyAbilityTheTradingServiceOffers, offeredNames)
	assert.Contains(t, assistantSession.InitializeResult().Instructions, "/mcp")
	assert.NotContains(t, assistantSession.InitializeResult().Instructions, "trading_sign_in")
	assert.Contains(t, assistantSession.InitializeResult().Instructions, "絕不要向使用者要電子郵件或密碼")
}

func TestTheAssembledConnectorTurnsAwayACallWithoutAConnectorAuthorization(t *testing.T) {
	connectorStandIn := assembledConnector(t)

	answer, requestError := http.Post(connectorStandIn.URL+"/mcp", "application/json", nil)
	require.NoError(t, requestError)
	t.Cleanup(func() { _ = answer.Body.Close() })

	assert.Equal(t, http.StatusUnauthorized, answer.StatusCode)
	assert.Equal(t,
		`Bearer resource_metadata="`+connectorPublicBaseUrl+`/.well-known/oauth-protected-resource/mcp"`,
		answer.Header.Get("WWW-Authenticate"))
}

func TestTheAssembledConnectorServesTheSameMetadataAtBothAddresses(t *testing.T) {
	connectorStandIn := assembledConnector(t)

	for _, path := range []string{
		"/.well-known/oauth-protected-resource", "/.well-known/oauth-protected-resource/mcp"} {
		t.Run(path, func(t *testing.T) {
			answer, requestError := http.Get(connectorStandIn.URL + path)
			require.NoError(t, requestError)
			t.Cleanup(func() { _ = answer.Body.Close() })
			body, _ := io.ReadAll(answer.Body)

			assert.Equal(t, http.StatusOK, answer.StatusCode)
			assert.JSONEq(t, `{
				"resource": "`+connectorPublicBaseUrl+`/mcp",
				"authorization_servers": ["https://trading-api.example.com"],
				"bearer_methods_supported": ["header"]}`, string(body))
		})
	}
}

func TestTheConnectorSaysItIsAliveWithoutAnAuthorizationOrTheTradingService(t *testing.T) {
	connectorStandIn := assembledConnector(t)

	answer, requestError := http.Get(connectorStandIn.URL + "/health")
	require.NoError(t, requestError)
	t.Cleanup(func() { _ = answer.Body.Close() })

	assert.Equal(t, http.StatusOK, answer.StatusCode)
}

func TestTheConnectorInstructionsKeepBinanceTradingKeysAndAutoOrderOnTheWeb(t *testing.T) {
	assistantSession := assistantSessionOn(t, assembledConnector(t))

	instructions := assistantSession.InitializeResult().Instructions
	for _, phrase := range []string{
		"幣安金鑰與自動下單開關**只能由使用者自己在網頁上做**",
		"**絕不要請使用者把 API Key 或 Secret Key 貼進對話**，他貼了也不要複述、不要轉送",
		"合約機器人開著自動下單時，**會真的在使用者的幣安帳戶上開倉與平倉**",
	} {
		assert.Contains(t, instructions, phrase)
	}
	assert.NotContains(t, instructions, "還不會下單")
}

func TestTheConnectorInstructionsSayItDrawsOnlyAssistantLines(t *testing.T) {
	assistantSession := assistantSessionOn(t, assembledConnector(t))

	instructions := assistantSession.InitializeResult().Instructions
	for _, phrase := range []string{
		"在使用者的 K 線圖上畫線",
		"只能動助手畫的",
		"使用者手畫的動不了",
	} {
		assert.Contains(t, instructions, phrase)
	}
}

func TestTheAssembledConnectorAnswersACallThatCarriesNoSession(t *testing.T) {
	connectorStandIn := assembledConnector(t)
	callWithoutSession := func(body string) (int, http.Header, []byte) {
		request, requestError := http.NewRequest(http.MethodPost, connectorStandIn.URL+"/mcp", strings.NewReader(body))
		require.NoError(t, requestError)
		request.Header.Set("Authorization", "Bearer live")
		request.Header.Set("Content-Type", "application/json")
		request.Header.Set("Accept", "application/json, text/event-stream")

		answer, answerError := http.DefaultClient.Do(request)
		require.NoError(t, answerError)
		defer func() { _ = answer.Body.Close() }()
		content, readError := io.ReadAll(answer.Body)
		require.NoError(t, readError)

		return answer.StatusCode, answer.Header, content
	}

	initializedStatus, initializedHeader, _ := callWithoutSession(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26","capabilities":{},"clientInfo":{"name":"t","version":"1"}}}`)
	assert.Equal(t, http.StatusOK, initializedStatus)
	assert.Empty(t, initializedHeader.Get("Mcp-Session-Id"))

	listedStatus, _, listedBody := callWithoutSession(`{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}`)
	assert.Equal(t, http.StatusOK, listedStatus)
	assert.Contains(t, string(listedBody), "trading_get_backtest_run")
}

func TestTheConnectorInstructionsNeverTellAnAssistantToBlindlyResendATimedOutAsk(t *testing.T) {
	assistantSession := assistantSessionOn(t, assembledConnector(t))

	instructions := assistantSession.InitializeResult().Instructions
	for _, phrase := range []string{
		"等待交易服務回覆逾時",
		"可能仍在處理",
		"絕不要原樣重送",
		"先用讀取類能力確認目前的狀態",
		"連不到交易服務",
		"請求根本沒有送達",
	} {
		assert.Contains(t, instructions, phrase)
	}
}

func TestTheHttpServerGuardsAgainstSlowHeadersWithoutCuttingLongAnswersShort(t *testing.T) {
	httpServer := newConnector(ApplicationConfig{
		ServerBindAddress: "127.0.0.1",
		ServerPort:        "8090",
		McpPath:           "/mcp",
		PublicBaseUrl:     connectorPublicBaseUrl,
	})

	assert.Equal(t, "127.0.0.1:8090", httpServer.Addr)
	assert.NotNil(t, httpServer.Handler)
	assert.Equal(t, 10*time.Second, httpServer.ReadHeaderTimeout)
	assert.Equal(t, 120*time.Second, httpServer.IdleTimeout)
	assert.Zero(t, httpServer.WriteTimeout,
		"a write timeout would cut off SSE replies and the 210-300 second abilities mid-answer")
}

func TestTheAssembledConnectorServesJsonAndGzipOverTheWireWithinBudget(t *testing.T) {
	connectorStandIn := assembledConnector(t)
	rawClient := &http.Client{Transport: &http.Transport{DisableCompression: true}}
	toolsListRequestBody := `{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}`

	sendMcpPost := func(acceptEncoding string) (int, http.Header, []byte) {
		request, requestError := http.NewRequest(
			http.MethodPost, connectorStandIn.URL+"/mcp", strings.NewReader(toolsListRequestBody))
		require.NoError(t, requestError)
		request.Header.Set("Authorization", "Bearer live")
		request.Header.Set("Content-Type", "application/json")
		request.Header.Set("Accept", "application/json, text/event-stream")
		if acceptEncoding != "" {
			request.Header.Set("Accept-Encoding", acceptEncoding)
		}

		response, doError := rawClient.Do(request)
		require.NoError(t, doError)
		defer func() { _ = response.Body.Close() }()
		wireBytes, readError := io.ReadAll(response.Body)
		require.NoError(t, readError)

		return response.StatusCode, response.Header, wireBytes
	}

	t.Run("gzipped JSON tools/list within the wire budget", func(t *testing.T) {
		status, header, wireBytes := sendMcpPost("gzip")

		assert.Equal(t, http.StatusOK, status)
		assert.True(t, strings.HasPrefix(header.Get("Content-Type"), "application/json"))
		assert.Equal(t, "gzip", header.Get("Content-Encoding"))
		assert.Contains(t, header.Values("Vary"), "Accept-Encoding")
		assert.LessOrEqualf(t, len(wireBytes), maximumGzipToolsListBytes,
			"gzipped tools/list wire size is %d bytes, over the limit of %d", len(wireBytes), maximumGzipToolsListBytes)

		gzipReader, openError := gzip.NewReader(strings.NewReader(string(wireBytes)))
		require.NoError(t, openError)
		t.Cleanup(func() { _ = gzipReader.Close() })

		decodedBytes, decompressError := io.ReadAll(gzipReader)
		require.NoError(t, decompressError)
		assert.True(t, json.Valid(decodedBytes))
		assert.Contains(t, string(decodedBytes), "trading_get_backtest_run")
	})

	t.Run("uncompressed fallback when client rejects gzip", func(t *testing.T) {
		status, header, wireBytes := sendMcpPost("gzip;q=0")

		assert.Equal(t, http.StatusOK, status)
		assert.True(t, strings.HasPrefix(header.Get("Content-Type"), "application/json"))
		assert.Empty(t, header.Get("Content-Encoding"))
		assert.Contains(t, header.Values("Vary"), "Accept-Encoding")
		assert.True(t, json.Valid(wireBytes))
		assert.LessOrEqualf(t, len(wireBytes), maximumRawToolsListBytes,
			"raw tools/list wire size is %d bytes, over the limit of %d", len(wireBytes), maximumRawToolsListBytes)
		assert.Contains(t, string(wireBytes), "trading_get_backtest_run")
	})
}
