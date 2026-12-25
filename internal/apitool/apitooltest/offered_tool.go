package apitooltest

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

// OfferedTool is one tool as the assistant is told about it.
type OfferedTool struct {
	Name        string
	Description string
	// Parameters are sorted by name, as in the schema.
	Parameters []OfferedParameter
	assistant  *Assistant
}

// Parameter is one parameter by its name, and whether the tool declares it at all.
func (o OfferedTool) Parameter(name string) (OfferedParameter, bool) {
	for _, parameter := range o.Parameters {
		if parameter.Name == name {
			return parameter, true
		}
	}

	return OfferedParameter{}, false
}

// RequiredArguments holds a value of the right kind for every required parameter, and nothing else.
func (o OfferedTool) RequiredArguments() map[string]json.RawMessage {
	arguments := map[string]json.RawMessage{}
	for _, parameter := range o.Parameters {
		if parameter.IsRequired {
			arguments[parameter.Name] = parameter.AnyValue()
		}
	}

	return arguments
}

// RequestFrom is what the trading service is asked when the tool is called with these arguments. When the connector
// refuses the call itself, the error is what the assistant reads.
func (o OfferedTool) RequestFrom(
	t *testing.T, arguments map[string]json.RawMessage,
) (apitool.TradingServiceRequestVo, error) {
	t.Helper()

	reply := o.call(t, arguments, apitool.TradingServiceResponseVo{Outcome: apitool.TradingServiceSucceeded, Content: `{}`})
	if o.assistant.received == nil {
		return apitool.TradingServiceRequestVo{}, refusedCall(reply.Content)
	}

	return *o.assistant.received, nil
}

// ReplyTo is what the assistant is given when the trading service answers the tool with the response.
func (o OfferedTool) ReplyTo(t *testing.T, response apitool.TradingServiceResponseVo) Reply {
	t.Helper()

	reply := o.call(t, o.RequiredArguments(), response)
	require.NotNil(t, o.assistant.received, "%s refused the call itself: %s", o.Name, reply.Content)

	return reply
}

func (o OfferedTool) call(
	t *testing.T, arguments map[string]json.RawMessage, response apitool.TradingServiceResponseVo,
) Reply {
	t.Helper()

	o.assistant.received, o.assistant.response = nil, response
	result, err := o.assistant.session.CallTool(
		context.Background(), &mcp.CallToolParams{Name: o.Name, Arguments: arguments})
	require.NoError(t, err)
	require.Len(t, result.Content, 1)

	return Reply{Content: result.Content[0].(*mcp.TextContent).Text, IsError: result.IsError}
}

// OfferedParameter is one parameter as the input schema describes it.
type OfferedParameter struct {
	Name        string
	Kind        string
	Description string
	IsRequired  bool
}

// AnyValue is a value of the kind the parameter accepts. It also fits an address.
func (o OfferedParameter) AnyValue() json.RawMessage {
	return map[string]json.RawMessage{
		"string":  json.RawMessage(`"1"`),
		"integer": json.RawMessage(`1`),
		"number":  json.RawMessage(`1`),
		"boolean": json.RawMessage(`true`),
		"object":  json.RawMessage(`{}`),
		"array":   json.RawMessage(`[]`),
	}[o.Kind]
}

// refusedCall is what the assistant reads when the connector refuses a call. It is the error whose text it begins with.
type refusedCall string

func (r refusedCall) Error() string {
	return string(r)
}

func (r refusedCall) Is(target error) bool {
	return strings.HasPrefix(string(r), target.Error())
}
