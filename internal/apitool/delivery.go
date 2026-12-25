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
	apiToolUseCase *ApiToolUseCase
}

func NewHandler(apiToolUseCase *ApiToolUseCase) *Handler {
	return &Handler{apiToolUseCase: apiToolUseCase}
}

// Register offers the tools on the server. Each feature calls it once, before the server listens. It panics when a name
// is already taken, also by another feature.
//
// Describing and declaring are one act: the form the assistant is shown comes from the declaration that later places the
// values, so the two cannot drift apart. The raw AddTool is on purpose: the generic one would write its own schemas and
// refusals.
func (h *Handler) Register(server *mcp.Server, apiTools ...ApiToolVo) {
	for _, apiTool := range apiTools {
		h.RegisterBuilt(server, apiTool.ToDomain(h.apiToolUseCase.waitLimits))
	}
}

// RegisterBuilt is Register for tools that were put together with the methods of ApiToolDomain.
func (h *Handler) RegisterBuilt(server *mcp.Server, apiTools ...ApiToolDomain) {
	call := func(ctx context.Context, request *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		arguments := map[string]json.RawMessage{}
		if len(request.Params.Arguments) > 0 {
			if decodeError := json.Unmarshal(request.Params.Arguments, &arguments); decodeError != nil {
				return replyTo(request.Params.Name, ToolResultDto{
					Outcome: ToolOutcomeInvalidArguments,
					Content: "送來的欄位不是一組可以讀的資料：" + decodeError.Error(),
				}), nil
			}
		}

		return replyTo(request.Params.Name, h.apiToolUseCase.CallApiTool(ctx, ToolCallDto{
			ToolName:    request.Params.Name,
			Arguments:   arguments,
			AccessToken: mcpCaller{request: request}.AccessToken(),
		})), nil
	}

	for _, apiTool := range apiTools {
		h.apiToolUseCase.Declare(apiTool)
		server.AddTool(apiTool.tool.ToMcpTool(), call)
	}
}

// ToMcpTool is the tool as the assistant is shown it: its name, what it is for, and the form to fill in.
func (apiToolVo ApiToolVo) ToMcpTool() *mcp.Tool {
	properties := map[string]any{}
	// Never nil: a form without required parameters says [], not null.
	required := make([]string, 0, len(apiToolVo.Parameters))

	for _, parameter := range apiToolVo.Parameters {
		properties[parameter.Name] = map[string]any{
			"type":        string(parameter.Kind),
			"description": parameter.Description,
		}

		if parameter.IsRequired {
			required = append(required, parameter.Name)
		}
	}

	return &mcp.Tool{
		Name:        apiToolVo.Name,
		Description: apiToolVo.Description,
		InputSchema: map[string]any{
			"type":       "object",
			"properties": properties,
			"required":   required,
		},
	}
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
func (mcpCaller mcpCaller) AccessToken() string {
	extra := mcpCaller.request.GetExtra()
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
