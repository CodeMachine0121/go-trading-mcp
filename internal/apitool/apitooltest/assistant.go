// Package apitooltest puts the tools of a feature in front of an assistant, so that a test reads and calls them the way
// an assistant does. The engine is the real one; only the trading service is a mock.
package apitooltest

import (
	"context"
	"encoding/json"
	"maps"
	"slices"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

// WaitLimits are the waits of a connector that was set up as usual.
var WaitLimits = apitool.WaitLimitsVo{Long: 210 * time.Second, Backtest: 300 * time.Second, LiveUpdate: 10 * time.Second}

// Assistant is connected to a server that offers the tools under test. The trading service behind it remembers what it
// was asked and answers what the test wants. One assistant makes one call at a time.
type Assistant struct {
	session *mcp.ClientSession
	tools   []OfferedTool
	// received is what reached the trading service in the last call, nil when nothing did.
	received *apitool.TradingServiceRequestVo
	response apitool.TradingServiceResponseVo
}

// NewAssistant connects an assistant to a server on which register has offered its tools.
func NewAssistant(
	t *testing.T, waitLimits apitool.WaitLimitsVo, register func(server *mcp.Server, toolHandler *apitool.Handler),
) *Assistant {
	t.Helper()

	assistant := &Assistant{}
	toolRequestProxy := apitool.NewMockToolRequestProxy(gomock.NewController(t))
	toolRequestProxy.EXPECT().Send(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes().DoAndReturn(
		func(_ context.Context, request apitool.TradingServiceRequestVo, _ string) (apitool.TradingServiceResponseVo, error) {
			assistant.received = &request

			return assistant.response, nil
		})
	server := mcp.NewServer(&mcp.Implementation{Name: "connector", Version: "test"}, nil)
	register(server, apitool.NewHandler(apitool.NewAPIToolUseCase(toolRequestProxy, waitLimits)))

	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	_, err := server.Connect(context.Background(), serverTransport, nil)
	require.NoError(t, err)
	session, err := mcp.NewClient(&mcp.Implementation{Name: "assistant", Version: "test"}, nil).
		Connect(context.Background(), clientTransport, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = session.Close() })
	assistant.session = session

	for _, tool := range assistant.List(t).Tools {
		assistant.tools = append(assistant.tools, newOfferedTool(t, assistant, tool))
	}

	return assistant
}

// List is the catalogue exactly as the assistant receives it.
func (a *Assistant) List(t *testing.T) *mcp.ListToolsResult {
	t.Helper()

	listed, err := a.session.ListTools(context.Background(), nil)
	require.NoError(t, err)

	return listed
}

// Tools are all tools the assistant is offered.
func (a *Assistant) Tools() []OfferedTool {
	return slices.Clone(a.tools)
}

// Tool is one tool by its name. The test fails when it is not offered.
func (a *Assistant) Tool(t *testing.T, name string) OfferedTool {
	t.Helper()

	index := slices.IndexFunc(a.tools, func(tool OfferedTool) bool { return tool.Name == name })
	require.GreaterOrEqual(t, index, 0, "清單裡沒有這件能力：%s", name)

	return a.tools[index]
}

// ParameterDescription is what the assistant reads about one parameter of a tool. The test fails when the tool does not
// have it.
func (a *Assistant) ParameterDescription(t *testing.T, toolName string, parameterName string) string {
	t.Helper()

	parameter, isDeclared := a.Tool(t, toolName).Parameter(parameterName)
	require.True(t, isDeclared, "%s 沒有 %s", toolName, parameterName)

	return parameter.Description
}

// EveryArgument is a value of the right kind for every parameter that any of the tools declares, so that every tool
// builds a request and none is skipped for a parameter left open.
func (a *Assistant) EveryArgument() map[string]json.RawMessage {
	arguments := map[string]json.RawMessage{}
	for _, tool := range a.tools {
		for _, parameter := range tool.Parameters {
			arguments[parameter.Name] = parameter.AnyValue()
		}
	}

	return arguments
}

// RequestOf is what the trading service is asked when the assistant calls the tool with these arguments. See
// OfferedTool.RequestFrom.
func (a *Assistant) RequestOf(
	t *testing.T, toolName string, arguments map[string]json.RawMessage,
) (apitool.TradingServiceRequestVo, error) {
	t.Helper()

	return a.Tool(t, toolName).RequestFrom(t, arguments)
}

// ReplyOf is what the assistant reads when the trading service answers the tool with the response.
func (a *Assistant) ReplyOf(t *testing.T, toolName string, response apitool.TradingServiceResponseVo) Reply {
	t.Helper()

	return a.Tool(t, toolName).ReplyTo(t, response)
}

// ReadingHintOf is the guide that arrives with a successful answer of the tool, wherever it is put. The test fails when
// there is none.
func (a *Assistant) ReadingHintOf(t *testing.T, toolName string, content string) string {
	t.Helper()

	reply := a.ReplyOf(t, toolName,
		apitool.TradingServiceResponseVo{Outcome: apitool.TradingServiceSucceeded, Content: content})
	explained := struct {
		ReadingHint string `json:"readingHint"`
		Result      struct {
			ReadingHint string `json:"readingHint"`
		} `json:"result"`
	}{}
	require.NoError(t, json.Unmarshal([]byte(reply.Content), &explained))
	hint := explained.ReadingHint + explained.Result.ReadingHint
	require.NotEmpty(t, hint, toolName)

	return hint
}

// AssertRefusalReaches says that the tool hands the trading service's own refusal on word for word, which is why its
// description does not have to repeat the rule.
func (a *Assistant) AssertRefusalReaches(t *testing.T, toolName string, refusal string) {
	t.Helper()

	content := `{"message":"` + refusal + `"}`
	assert.Equal(t, Reply{Content: content, IsError: true}, a.ReplyOf(t, toolName,
		apitool.TradingServiceResponseVo{Outcome: apitool.TradingServiceRefused, Content: content}), toolName)
}

// Reply is what the assistant is given back. Why a call failed stands in the text and nowhere else: MCP only marks that
// it did.
type Reply struct {
	Content string
	IsError bool
}

// Arguments are the arguments of a call, each written as JSON.
func Arguments(values map[string]string) map[string]json.RawMessage {
	arguments := make(map[string]json.RawMessage, len(values))
	for name, value := range values {
		arguments[name] = json.RawMessage(value)
	}

	return arguments
}

// newOfferedTool reads the tool and its input schema.
func newOfferedTool(t *testing.T, assistant *Assistant, tool *mcp.Tool) OfferedTool {
	t.Helper()

	encodedSchema, err := json.Marshal(tool.InputSchema)
	require.NoError(t, err)
	schema := struct {
		Properties map[string]struct {
			Type        string `json:"type"`
			Description string `json:"description"`
		} `json:"properties"`
		Required []string `json:"required"`
	}{}
	require.NoError(t, json.Unmarshal(encodedSchema, &schema))

	parameters := make([]OfferedParameter, 0, len(schema.Properties))
	for _, name := range slices.Sorted(maps.Keys(schema.Properties)) {
		parameters = append(parameters, OfferedParameter{
			Name:        name,
			Kind:        schema.Properties[name].Type,
			Description: schema.Properties[name].Description,
			IsRequired:  slices.Contains(schema.Required, name),
		})
	}

	return OfferedTool{Name: tool.Name, Description: tool.Description, Parameters: parameters, assistant: assistant}
}
