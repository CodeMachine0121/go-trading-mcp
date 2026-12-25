package controller_test

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CodeMachine0121/go-trading-mcp/internal/controller"
)

func TestCompressGzipCompressesJsonWhenClientAcceptsGzip(t *testing.T) {
	payload := `{"result":"` + strings.Repeat("trading_payload_", 100) + `"}`
	testCases := []struct {
		name           string
		acceptEncoding string
	}{
		{name: "plain gzip", acceptEncoding: "gzip"},
		{name: "multiple encodings with quality", acceptEncoding: "br, gzip;q=0.8, deflate"},
		{name: "uppercase token", acceptEncoding: "GZIP"},
		{name: "explicit positive quality", acceptEncoding: "deflate, gzip; q=1.0"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			handler := controller.CompressGzip(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
				writer.Header().Set("Content-Type", "application/json")
				writer.Header().Set("Content-Length", "99999")
				_, _ = writer.Write([]byte(payload))
			}))

			request := httptest.NewRequest(http.MethodPost, "/mcp", nil)
			request.Header.Set("Accept-Encoding", testCase.acceptEncoding)
			recorder := httptest.NewRecorder()

			handler.ServeHTTP(recorder, request)

			result := recorder.Result()
			t.Cleanup(func() { _ = result.Body.Close() })

			assert.Equal(t, http.StatusOK, result.StatusCode)
			assert.Equal(t, "gzip", result.Header.Get("Content-Encoding"))
			assert.Contains(t, result.Header.Values("Vary"), "Accept-Encoding")
			assert.Empty(t, result.Header.Get("Content-Length"))
			assert.Less(t, recorder.Body.Len(), len(payload))

			gzipReader, openError := gzip.NewReader(recorder.Body)
			require.NoError(t, openError)
			t.Cleanup(func() { _ = gzipReader.Close() })

			decompressed, readError := io.ReadAll(gzipReader)
			require.NoError(t, readError)
			assert.Equal(t, payload, string(decompressed))
		})
	}
}

func TestCompressGzipPassesThroughUncompressedWhenClientRejectsOrOmitsGzip(t *testing.T) {
	payload := `{"status":"ok"}`
	testCases := []struct {
		name           string
		acceptEncoding string
	}{
		{name: "no header", acceptEncoding: ""},
		{name: "deflate only", acceptEncoding: "deflate, br"},
		{name: "gzip q=0", acceptEncoding: "gzip;q=0"},
		{name: "gzip q=0.000 with spaces", acceptEncoding: "br, gzip; q=0.000"},
		{name: "gzip q=0 overrides wildcard", acceptEncoding: "gzip;q=0, *;q=1"},
		{name: "gzip with a quality that cannot be read", acceptEncoding: "gzip;q=high"},
		{name: "gzip with a quality above 1", acceptEncoding: "gzip;q=1.5"},
		{name: "gzip named twice, the last one counts", acceptEncoding: "gzip, gzip;q=0"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			handler := controller.CompressGzip(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
				writer.Header().Set("Content-Type", "application/json")
				_, _ = writer.Write([]byte(payload))
			}))

			request := httptest.NewRequest(http.MethodPost, "/mcp", nil)
			if testCase.acceptEncoding != "" {
				request.Header.Set("Accept-Encoding", testCase.acceptEncoding)
			}
			recorder := httptest.NewRecorder()

			handler.ServeHTTP(recorder, request)

			result := recorder.Result()
			t.Cleanup(func() { _ = result.Body.Close() })

			assert.Equal(t, http.StatusOK, result.StatusCode)
			assert.Empty(t, result.Header.Get("Content-Encoding"))
			assert.Contains(t, result.Header.Values("Vary"), "Accept-Encoding")
			assert.Equal(t, payload, recorder.Body.String())
		})
	}
}

func TestCompressGzipSkipsEventStreamsPreEncodedHeadAndBodylessStatuses(t *testing.T) {
	testCases := []struct {
		name           string
		method         string
		handler        http.HandlerFunc
		expectedStatus int
		expectedBody   string
		expectedEnc    string
	}{
		{
			name:   "SSE text/event-stream",
			method: http.MethodPost,
			handler: func(writer http.ResponseWriter, _ *http.Request) {
				writer.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
				writer.WriteHeader(http.StatusOK)
				_, _ = writer.Write([]byte("data: hello\n\n"))
			},
			expectedStatus: http.StatusOK,
			expectedBody:   "data: hello\n\n",
		},
		{
			name:   "already encoded response",
			method: http.MethodPost,
			handler: func(writer http.ResponseWriter, _ *http.Request) {
				writer.Header().Set("Content-Type", "application/json")
				writer.Header().Set("Content-Encoding", "br")
				_, _ = writer.Write([]byte("raw-brotli"))
			},
			expectedStatus: http.StatusOK,
			expectedBody:   "raw-brotli",
			expectedEnc:    "br",
		},
		{
			name:   "HEAD request",
			method: http.MethodHead,
			handler: func(writer http.ResponseWriter, _ *http.Request) {
				writer.Header().Set("Content-Type", "application/json")
				writer.WriteHeader(http.StatusOK)
			},
			expectedStatus: http.StatusOK,
			expectedBody:   "",
		},
		{
			name:   "204 No Content",
			method: http.MethodPost,
			handler: func(writer http.ResponseWriter, _ *http.Request) {
				writer.WriteHeader(http.StatusNoContent)
			},
			expectedStatus: http.StatusNoContent,
			expectedBody:   "",
		},
		{
			name:   "304 Not Modified",
			method: http.MethodGet,
			handler: func(writer http.ResponseWriter, _ *http.Request) {
				writer.WriteHeader(http.StatusNotModified)
			},
			expectedStatus: http.StatusNotModified,
			expectedBody:   "",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			request := httptest.NewRequest(testCase.method, "/mcp", nil)
			request.Header.Set("Accept-Encoding", "gzip")
			recorder := httptest.NewRecorder()

			controller.CompressGzip(testCase.handler).ServeHTTP(recorder, request)

			result := recorder.Result()
			t.Cleanup(func() { _ = result.Body.Close() })

			assert.Equal(t, testCase.expectedStatus, result.StatusCode)
			assert.Equal(t, testCase.expectedEnc, result.Header.Get("Content-Encoding"))
			assert.Contains(t, result.Header.Values("Vary"), "Accept-Encoding")
			assert.Equal(t, testCase.expectedBody, recorder.Body.String())
		})
	}
}

func TestCompressGzipSupportsFlusherAndUnwrap(t *testing.T) {
	unwrappedMatched := false
	flushed := false

	recorder := httptest.NewRecorder()
	handler := controller.CompressGzip(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.Header().Set("Content-Type", "application/json")
		_, _ = writer.Write([]byte(`{"ok":true}`))

		flusher, implementsFlusher := writer.(http.Flusher)
		require.True(t, implementsFlusher)
		flusher.Flush()
		flushed = recorder.Flushed

		responseController := http.NewResponseController(writer)
		require.NoError(t, responseController.Flush())

		unwrapper, implementsUnwrap := writer.(interface{ Unwrap() http.ResponseWriter })
		require.True(t, implementsUnwrap)
		unwrappedMatched = unwrapper.Unwrap() == recorder
	}))

	request := httptest.NewRequest(http.MethodPost, "/mcp", nil)
	request.Header.Set("Accept-Encoding", "gzip")
	handler.ServeHTTP(recorder, request)

	assert.True(t, flushed)
	assert.True(t, unwrappedMatched)
	assert.Equal(t, "gzip", recorder.Header().Get("Content-Encoding"))
}

func TestCompressGzipCommitsTheFirstStatusAndNamesTheContentType(t *testing.T) {
	handler := controller.CompressGzip(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.Header().Set("Link", "</style.css>; rel=preload")
		writer.WriteHeader(http.StatusEarlyHints)
		_, _ = writer.Write([]byte("plain words"))
		writer.WriteHeader(http.StatusTeapot)
	}))
	connector := httptest.NewServer(handler)
	t.Cleanup(connector.Close)

	response, requestError := http.Get(connector.URL)
	require.NoError(t, requestError)
	t.Cleanup(func() { _ = response.Body.Close() })
	body, readError := io.ReadAll(response.Body)

	require.NoError(t, readError)
	assert.Equal(t, http.StatusOK, response.StatusCode)
	assert.Equal(t, "text/plain; charset=utf-8", response.Header.Get("Content-Type"))
	assert.True(t, response.Uncompressed, "the answer must have travelled compressed")
	assert.Equal(t, "plain words", string(body))
}

func TestCompressGzipDoesNotDuplicateVaryAcceptEncoding(t *testing.T) {
	recorder := httptest.NewRecorder()
	recorder.Header().Set("Vary", "Origin, Accept-Encoding")

	handler := controller.CompressGzip(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		_, _ = writer.Write([]byte(`{"ok":true}`))
	}))

	request := httptest.NewRequest(http.MethodPost, "/mcp", nil)
	handler.ServeHTTP(recorder, request)

	assert.Equal(t, []string{"Origin, Accept-Encoding"}, recorder.Header().Values("Vary"))
}

func TestCompressGzipFlushBeforeWriteCommitsHeadersAndCompressesCleanly(t *testing.T) {
	payload := `{"status":"flushed-first"}`
	recorder := httptest.NewRecorder()
	handler := controller.CompressGzip(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.Header().Set("Content-Type", "application/json")
		flusher, implementsFlusher := writer.(http.Flusher)
		require.True(t, implementsFlusher)
		flusher.Flush()
		_, _ = writer.Write([]byte(payload))
	}))

	request := httptest.NewRequest(http.MethodPost, "/mcp", nil)
	request.Header.Set("Accept-Encoding", "gzip")
	handler.ServeHTTP(recorder, request)

	result := recorder.Result()
	t.Cleanup(func() { _ = result.Body.Close() })

	assert.Equal(t, http.StatusOK, result.StatusCode)
	assert.Equal(t, "gzip", result.Header.Get("Content-Encoding"))
	assert.Contains(t, result.Header.Values("Vary"), "Accept-Encoding")
	assert.True(t, recorder.Flushed)

	gzipReader, openError := gzip.NewReader(recorder.Body)
	require.NoError(t, openError)
	t.Cleanup(func() { _ = gzipReader.Close() })

	decompressed, readError := io.ReadAll(gzipReader)
	require.NoError(t, readError)
	assert.Equal(t, payload, string(decompressed))
}

func TestCompressGzipFlushBeforeWriteSkipsEventStream(t *testing.T) {
	recorder := httptest.NewRecorder()
	handler := controller.CompressGzip(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.Header().Set("Content-Type", "text/event-stream")
		writer.(http.Flusher).Flush()
		_, _ = writer.Write([]byte("data: event\n\n"))
	}))

	request := httptest.NewRequest(http.MethodPost, "/mcp", nil)
	request.Header.Set("Accept-Encoding", "gzip")
	handler.ServeHTTP(recorder, request)

	assert.Empty(t, recorder.Header().Get("Content-Encoding"))
	assert.Equal(t, "data: event\n\n", recorder.Body.String())
}
