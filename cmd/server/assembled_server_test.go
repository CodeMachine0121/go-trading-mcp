package main

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
	"github.com/CodeMachine0121/go-trading-mcp/internal/connectorauthorization"
)

// assembledServer is an MCP server with every feature the program registers, with an assistant connected to it. Only the trading
// service is a mock: it remembers what it was asked and answers what the test wants.
type assembledServer struct {
	session *mcp.ClientSession
	tools   []offeredTool
	// received is what reached the trading service in the last call, nil when nothing did.
	received *apitool.TradingServiceRequestVo
	response apitool.TradingServiceResponseVo
}

// sharedAssembledServer is put together once for all tests, because the server keeps nothing between two calls. Tests
// that call it must not run in parallel.
var sharedAssembledServer = sync.OnceValues(func() (*assembledServer, error) {
	assembled := &assembledServer{}
	toolRequestProxy := apitool.NewMockToolRequestProxy(gomock.NewController(panicOnMisuse{}))
	toolRequestProxy.EXPECT().Send(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes().DoAndReturn(
		func(_ context.Context, request apitool.TradingServiceRequestVo, _ string) (apitool.TradingServiceResponseVo, error) {
			assembled.received = &request

			return assembled.response, nil
		})
	waitLimits := ApplicationConfig{
		LiveUpdateWaitLimit:              10 * time.Second,
		TradingServiceLongRequestTimeout: 210 * time.Second,
		TradingServiceReplayTimeout:      300 * time.Second,
	}.WaitLimits()
	server := mcp.NewServer(&mcp.Implementation{Name: "connector", Version: "test"}, nil)
	registerFeatures(server, http.NewServeMux(),
		apitool.NewHandler(apitool.NewApiToolUseCase(toolRequestProxy, waitLimits)),
		connectorauthorization.Deps{Handler: connectorauthorization.NewHandler(nil, "", "", "")})

	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	if _, err := server.Connect(context.Background(), serverTransport, nil); err != nil {
		return nil, err
	}
	session, err := mcp.NewClient(&mcp.Implementation{Name: "assistant", Version: "test"}, nil).
		Connect(context.Background(), clientTransport, nil)
	if err != nil {
		return nil, err
	}
	assembled.session = session

	return assembled, assembled.listTools()
})

// panicOnMisuse reports for a mock that outlives the test that happened to come first.
type panicOnMisuse struct{}

func (panicOnMisuse) Errorf(format string, args ...any) {
	panic(fmt.Sprintf(format, args...))
}

func (panicOnMisuse) Fatalf(format string, args ...any) {
	panic(fmt.Sprintf(format, args...))
}

// connectedServer is the assembled server, which waits 10, 210 and 300 seconds for a live update, a long answer and a
// replay.
func connectedServer(t *testing.T) *assembledServer {
	t.Helper()

	assembled, err := sharedAssembledServer()
	require.NoError(t, err)

	return assembled
}

// listTools asks for the catalogue as an assistant does.
func (s *assembledServer) listTools() error {
	listed, err := s.session.ListTools(context.Background(), nil)
	if err != nil {
		return err
	}
	for _, tool := range listed.Tools {
		encodedSchema, err := json.Marshal(tool.InputSchema)
		if err != nil {
			return err
		}
		schema := struct {
			Properties map[string]struct {
				Type        string `json:"type"`
				Description string `json:"description"`
			} `json:"properties"`
			Required []string `json:"required"`
		}{}
		if err := json.Unmarshal(encodedSchema, &schema); err != nil {
			return err
		}

		parameters := make([]offeredParameter, 0, len(schema.Properties))
		for _, name := range slices.Sorted(maps.Keys(schema.Properties)) {
			parameters = append(parameters, offeredParameter{
				Name:        name,
				Kind:        schema.Properties[name].Type,
				Description: schema.Properties[name].Description,
				IsRequired:  slices.Contains(schema.Required, name),
			})
		}
		s.tools = append(s.tools, offeredTool{
			Name: tool.Name, Description: tool.Description, Parameters: parameters, server: s,
		})
	}

	return nil
}

// Call calls one tool while the trading service answers with the response.
func (s *assembledServer) Call(
	t *testing.T, toolName string, arguments map[string]json.RawMessage, response apitool.TradingServiceResponseVo,
) (content string, isError bool) {
	t.Helper()

	s.received, s.response = nil, response
	result, err := s.session.CallTool(context.Background(), &mcp.CallToolParams{Name: toolName, Arguments: arguments})
	require.NoError(t, err)
	require.Len(t, result.Content, 1)

	return result.Content[0].(*mcp.TextContent).Text, result.IsError
}

// offeredParameter is one parameter as the input schema describes it.
type offeredParameter struct {
	Name        string
	Kind        string
	Description string
	IsRequired  bool
}

// offeredTool is one tool as the assistant is told about it.
type offeredTool struct {
	Name        string
	Description string
	// Parameters are sorted by name, as in the schema.
	Parameters []offeredParameter
	server     *assembledServer
}

// RequestFrom is what the trading service is asked when the tool is called with these arguments. When the connector
// refuses the call itself, the error is what the assistant reads.
func (o offeredTool) RequestFrom(t *testing.T, arguments map[string]json.RawMessage) (apitool.TradingServiceRequestVo, error) {
	t.Helper()

	content, _ := o.server.Call(t, o.Name, arguments,
		apitool.TradingServiceResponseVo{Outcome: apitool.TradingServiceSucceeded, Content: `{}`})
	if o.server.received == nil {
		return apitool.TradingServiceRequestVo{}, refusedCall(content)
	}

	return *o.server.received, nil
}

// AnswerTo is what the assistant is given when the trading service answers with the response.
func (o offeredTool) AnswerTo(t *testing.T, response apitool.TradingServiceResponseVo) apitool.TradingServiceResponseVo {
	t.Helper()

	content, isError := o.server.Call(t, o.Name, o.RequiredArguments(), response)
	require.NotNil(t, o.server.received, "%s refused the call itself: %s", o.Name, content)
	if isError {
		return apitool.TradingServiceResponseVo{Outcome: apitool.TradingServiceRefused, Content: content}
	}

	return apitool.TradingServiceResponseVo{Outcome: apitool.TradingServiceSucceeded, Content: content}
}

// RequiredArguments holds a value of the declared kind for every required parameter, and nothing else.
func (o offeredTool) RequiredArguments() map[string]json.RawMessage {
	valuesByKind := map[string]json.RawMessage{
		"string":  json.RawMessage(`"1"`),
		"integer": json.RawMessage(`1`),
		"number":  json.RawMessage(`1`),
		"boolean": json.RawMessage(`true`),
		"object":  json.RawMessage(`{}`),
		"array":   json.RawMessage(`[]`),
	}
	arguments := map[string]json.RawMessage{}
	for _, parameter := range o.Parameters {
		if parameter.IsRequired {
			arguments[parameter.Name] = valuesByKind[parameter.Kind]
		}
	}

	return arguments
}

// refusedCall is what the assistant reads when the connector refuses a call. It is the error whose text it begins with.
type refusedCall string

func (r refusedCall) Error() string {
	return string(r)
}

func (r refusedCall) Is(target error) bool {
	return strings.HasPrefix(string(r), target.Error())
}

// everyTool is the whole catalogue of the assembled server.
func everyTool(t *testing.T) []offeredTool {
	t.Helper()

	return slices.Clone(connectedServer(t).tools)
}

// toolNamed is one tool, so that a test about one parameter does not have to walk the whole list.
func toolNamed(t *testing.T, name string) offeredTool {
	t.Helper()

	tools := everyTool(t)
	index := slices.IndexFunc(tools, func(tool offeredTool) bool { return tool.Name == name })
	require.GreaterOrEqual(t, index, 0, "清單裡沒有這件能力：%s", name)

	return tools[index]
}

// requestOf is what the trading service is asked when an assistant calls the tool.
func requestOf(t *testing.T, toolName string, arguments map[string]json.RawMessage) (apitool.TradingServiceRequestVo, error) {
	t.Helper()

	return toolNamed(t, toolName).RequestFrom(t, arguments)
}

// answerOf is what an assistant is given when the trading service answers the tool with the response.
func answerOf(t *testing.T, toolName string, response apitool.TradingServiceResponseVo) apitool.TradingServiceResponseVo {
	t.Helper()

	return toolNamed(t, toolName).AnswerTo(t, response)
}

// boxNamed is one declared parameter, and whether it was declared at all.
func boxNamed(tool offeredTool, name string) (offeredParameter, bool) {
	for _, parameter := range tool.Parameters {
		if parameter.Name == name {
			return parameter, true
		}
	}

	return offeredParameter{}, false
}
