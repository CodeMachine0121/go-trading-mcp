//go:build acceptance

package acceptance

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

const offeredToolCount = 114

func TestConnector_IsHealthyWhileTheTradingServiceIsDown(t *testing.T) {
	answer := startConnector(t, unreachableURL(t)).Get(t, "/health")

	assert.Equal(t, http.StatusOK, answer.status)
	assert.Equal(t, `{"status":"Healthy"}`, string(answer.body))
}

func TestConnector_ListsEveryTool(t *testing.T) {
	backend := startBackendStandIn(t, answerWith(http.StatusOK, []byte(`{}`)))

	assert.Len(t, startConnector(t, backend.URL).ListedTools(t), offeredToolCount)
	assert.Empty(t, backend.Received(), "listing the tools must not ask the trading service for anything")
}
