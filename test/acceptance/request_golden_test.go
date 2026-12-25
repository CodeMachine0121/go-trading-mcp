//go:build acceptance

package acceptance

import (
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// exampleArguments is the value every parameter of a listed type is filled in with.
var exampleArguments = map[string]json.RawMessage{
	"string":  json.RawMessage(`"text"`),
	"integer": json.RawMessage(`1`),
	"number":  json.RawMessage(`1`),
	"boolean": json.RawMessage(`true`),
	"object":  json.RawMessage(`{"a":1}`),
	"array":   json.RawMessage(`[1]`),
}

// TestRequestGolden calls every tool with every parameter filled in and pins what the trading service receives:
// tools/list shows neither the verb nor the path nor where a parameter goes.
func TestRequestGolden(t *testing.T) {
	backend := startBackendStandIn(t, func(writer http.ResponseWriter, request *http.Request) {
		if request.Header.Get("Accept") == "text/event-stream" {
			_, _ = io.WriteString(writer, "data: {}\n\n")
			return
		}
		_, _ = io.WriteString(writer, `{}`)
	})
	connector := startConnector(t, backend.URL)
	tools := connector.ListedTools(t)
	slices.SortFunc(tools, func(a, b listedTool) int { return cmp.Compare(a.Name, b.Name) })

	lines := strings.Builder{}
	for index, tool := range tools {
		arguments := map[string]json.RawMessage{}
		for name, property := range tool.InputSchema.Properties {
			example, isKnown := exampleArguments[property.Type]
			require.True(t, isKnown, "%s.%s has the unknown type %q", tool.Name, name, property.Type)
			arguments[name] = example
		}
		connector.CallTool(t, tool.Name, arguments)

		received := backend.Received()
		require.Len(t, received, index+1, "%s must cause exactly one request", tool.Name)
		request := received[index]
		_, _ = fmt.Fprintf(&lines, "%s: %s %s body=%s accept=%s content-type=%s\n",
			tool.Name, request.method, request.uri, request.body, request.accept, request.contentType)
	}

	assertGolden(t, "catalogue/requests.txt", []byte(lines.String()))
}
