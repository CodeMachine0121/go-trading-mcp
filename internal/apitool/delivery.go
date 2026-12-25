package apitool

import (
	"context"
	"encoding/json"
	"log/slog"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const bearerScheme = "bearer "

// Handler puts the tools in front of the assistant and turns one call into one request.
type Handler struct {
	apiToolUseCase *APIToolUseCase
}

// NewHandler takes the use case that carries out the calls.
func NewHandler(apiToolUseCase *APIToolUseCase) *Handler {
	return &Handler{apiToolUseCase: apiToolUseCase}
}

// Register offers the tools on the server. Each feature calls it once, before the server listens. It panics when a name
// is already taken, also by another feature.
//
// Describing and declaring are one act: the form the assistant is shown comes from the declaration that later places
// the values, so the two cannot drift apart. The raw AddTool is on purpose: the generic one would write its own schemas
// and refusals.
func (h *Handler) Register(server *mcp.Server, apiTools ...APIToolVo) {
	call := func(ctx context.Context, request *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		arguments := map[string]json.RawMessage{}
		if len(request.Params.Arguments) > 0 {
			if err := json.Unmarshal(request.Params.Arguments, &arguments); err != nil {
				return replyTo(request.Params.Name, ToolResultDto{
					Outcome: ToolOutcomeInvalidArguments,
					Content: "送來的欄位不是一組可以讀的資料：" + err.Error(),
				}), nil
			}
		}

		return replyTo(request.Params.Name, h.apiToolUseCase.Call(ctx, ToolCallDto{
			ToolName:    request.Params.Name,
			Arguments:   arguments,
			AccessToken: mcpCaller{request: request}.AccessToken(),
		})), nil
	}

	for _, apiTool := range apiTools {
		h.apiToolUseCase.Declare(apiTool)
		server.AddTool(apiTool.ToMCPTool(), call)
	}
}

// ToMCPTool is the tool as the assistant is shown it: its name, what it is for, and the form to fill in.
func (a APIToolVo) ToMCPTool() *mcp.Tool {
	schema := inputSchemaDto{
		Properties: make(map[string]inputPropertyDto, len(a.Parameters)),
		Required:   make([]string, 0, len(a.Parameters)),
		Type:       "object",
	}
	for _, parameter := range a.Parameters {
		schema.Properties[parameter.Name] = inputPropertyDto{Description: parameter.Description, Type: parameter.Kind}
		if parameter.IsRequired {
			schema.Required = append(schema.Required, parameter.Name)
		}
	}

	return &mcp.Tool{Name: a.Name, Description: a.Description, InputSchema: schema}
}

// replyTo is how every answer and every failure reaches the assistant, marked as an error when it is one: an unmarked
// refusal would be read as the answer that was asked for.
//
// It also leaves the trace of the attempt: which tool and how it ended. The arguments, the answer and the authorization
// stay out of it, because a log outlives the process and gets copied into bug reports.
func replyTo(toolName string, resultDto ToolResultDto) *mcp.CallToolResult {
	slog.Info("代辦一件事",
		slog.String("ability", toolName),
		slog.Bool("succeeded", resultDto.Succeeded()),
		slog.String("outcome", string(resultDto.Outcome)),
	)

	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: resultDto.Content}},
		IsError: !resultDto.Succeeded(),
	}
}

// mcpCaller is whoever sent the request.
type mcpCaller struct {
	request *mcp.CallToolRequest
}

// AccessToken is the bearer authorization the caller brought, empty when there is none.
func (m mcpCaller) AccessToken() string {
	extra := m.request.GetExtra()
	if extra == nil || extra.Header == nil {
		return ""
	}

	authorization := extra.Header.Get("Authorization")
	if len(authorization) <= len(bearerScheme) ||
		!strings.EqualFold(authorization[:len(bearerScheme)], bearerScheme) {
		return ""
	}

	return strings.TrimSpace(authorization[len(bearerScheme):])
}
