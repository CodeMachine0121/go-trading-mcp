//go:build acceptance

package acceptance

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"
	"time"
)

const (
	liveToken           = "live-token"
	otherServiceToken   = "token-of-another-service"
	introspectionPath   = "/oauth/introspection"
	otherServiceAddress = "https://another-service.example.com/mcp"
)

// receivedRequest is one request as the trading service would have seen it.
type receivedRequest struct {
	method      string
	uri         string
	body        string
	accept      string
	contentType string
	bearer      string
}

// backendStandIn is an HTTP server in the place of the trading service. It recognises the tokens above, hands every other
// request to the handler of the test, and remembers what it was sent.
type backendStandIn struct {
	URL string

	mutex    sync.Mutex
	received []receivedRequest
}

func startBackendStandIn(t *testing.T, answer http.HandlerFunc) *backendStandIn {
	t.Helper()
	backend := &backendStandIn{}
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path == introspectionPath {
			writeIntrospection(writer, request)
			return
		}
		body, err := io.ReadAll(request.Body)
		if err != nil {
			http.Error(writer, err.Error(), http.StatusInternalServerError)
			return
		}
		backend.remember(receivedRequest{
			method:      request.Method,
			uri:         request.URL.RequestURI(),
			body:        string(body),
			accept:      request.Header.Get("Accept"),
			contentType: request.Header.Get("Content-Type"),
			bearer:      request.Header.Get("Authorization"),
		})
		answer(writer, request)
	}))
	t.Cleanup(server.Close)
	backend.URL = server.URL

	return backend
}

func writeIntrospection(writer http.ResponseWriter, request *http.Request) {
	audience := connectorPublicBaseURL + "/mcp"
	switch request.PostFormValue("token") {
	case liveToken:
	case otherServiceToken:
		audience = otherServiceAddress
	default:
		_, _ = io.WriteString(writer, `{"active":false}`)
		return
	}
	expiration := strconv.FormatInt(time.Now().Add(time.Hour).Unix(), 10)
	_, _ = io.WriteString(writer, `{"active":true,"sub":"42","aud":"`+audience+`","exp":`+expiration+`}`)
}

func (b *backendStandIn) remember(request receivedRequest) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	b.received = append(b.received, request)
}

// Received returns every request so far except the token checks, oldest first.
func (b *backendStandIn) Received() []receivedRequest {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	return append([]receivedRequest{}, b.received...)
}

// answerWith answers every request with the same status and body.
func answerWith(status int, body []byte) http.HandlerFunc {
	return func(writer http.ResponseWriter, _ *http.Request) {
		writer.Header().Set("Content-Type", "application/json; charset=utf-8")
		writer.WriteHeader(status)
		_, _ = writer.Write(body)
	}
}
