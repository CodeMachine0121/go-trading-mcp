//go:build acceptance

package acceptance

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestConnectorHarness_AcceptsAPortOnlyWhenItIsHealthy(t *testing.T) {
	tests := []struct {
		name   string
		status int
		want   bool
	}{
		{name: "Success: healthy", status: http.StatusOK, want: true},
		{name: "Failure: another program without this address", status: http.StatusNotFound},
		{name: "Failure: a program that is not ready", status: http.StatusServiceUnavailable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(answerWith(tt.status, nil))
			defer server.Close()

			assert.Equal(t, tt.want, (&connector{URL: server.URL}).IsHealthy())
		})
	}
}
