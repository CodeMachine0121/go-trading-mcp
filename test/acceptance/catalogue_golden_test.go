//go:build acceptance

package acceptance

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	toolsListGolden = "catalogue/tools_list.json"

	initializeMessage = `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"t","version":"1"}}}`
)

func TestCatalogueGolden(t *testing.T) {
	connector := startConnector(t, unusedBackend(t).URL)

	t.Run("tools/list", func(t *testing.T) {
		body := connector.Ask(t, listToolsMessage).body
		// Read before the comparison: -update replaces the file.
		previous, err := os.ReadFile(filepath.Join(testdataFolder, goldenFolder, toolsListGolden))
		if !assertGolden(t, toolsListGolden, body) && err == nil {
			logToolDifferences(t, previous, body)
		}
	})

	t.Run("tools/list, compressed", func(t *testing.T) {
		answer, err := connector.Post(listToolsMessage, liveToken, "gzip")
		require.NoError(t, err)
		require.Equal(t, "gzip", answer.header.Get("Content-Encoding"))
		reader, err := gzip.NewReader(bytes.NewReader(answer.body))
		require.NoError(t, err)
		unpacked, err := io.ReadAll(reader)
		require.NoError(t, err)

		assertGolden(t, toolsListGolden, unpacked)
	})

	t.Run("initialize", func(t *testing.T) {
		assertGolden(t, "catalogue/initialize.json", connector.Ask(t, initializeMessage).body)
	})
}

// unusedBackend is for tests in which the trading service has nothing to answer.
func unusedBackend(t *testing.T) *backendStandIn {
	t.Helper()
	backend := startBackendStandIn(t, answerWith(http.StatusOK, []byte(`{}`)))
	t.Cleanup(func() { assert.Empty(t, backend.Received()) })

	return backend
}

// logToolDifferences names the tools that were added, removed or changed between two answers to tools/list.
func logToolDifferences(t *testing.T, expected, actual []byte) {
	t.Helper()
	expectedTools, actualTools := toolsByName(t, expected), toolsByName(t, actual)
	for name, tool := range expectedTools {
		switch changed, isListed := actualTools[name]; {
		case !isListed:
			t.Logf("removed: %s", name)
		case !bytes.Equal(tool, changed):
			t.Logf("changed: %s", name)
		}
	}
	for name := range actualTools {
		if _, wasListed := expectedTools[name]; !wasListed {
			t.Logf("added: %s", name)
		}
	}
}

func toolsByName(t *testing.T, body []byte) map[string]json.RawMessage {
	t.Helper()
	listed := struct {
		Result struct {
			Tools []json.RawMessage `json:"tools"`
		} `json:"result"`
	}{}
	require.NoError(t, json.Unmarshal(body, &listed))

	tools := map[string]json.RawMessage{}
	for _, tool := range listed.Result.Tools {
		named := struct {
			Name string `json:"name"`
		}{}
		require.NoError(t, json.Unmarshal(tool, &named))
		tools[named.Name] = tool
	}

	return tools
}
