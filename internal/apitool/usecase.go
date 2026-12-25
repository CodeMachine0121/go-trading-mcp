package apitool

import (
	"context"
	"fmt"
)

// APIToolUseCase carries out the declared tools: it builds the request, sends it and hands the answer on.
type APIToolUseCase struct {
	toolsByName      map[string]APIToolDomain
	toolRequestProxy IToolRequestProxy
	waitLimits       WaitLimitsVo
}

// NewAPIToolUseCase starts without any tool; see Declare.
func NewAPIToolUseCase(toolRequestProxy IToolRequestProxy, waitLimits WaitLimitsVo) *APIToolUseCase {
	return &APIToolUseCase{
		toolsByName:      map[string]APIToolDomain{},
		toolRequestProxy: toolRequestProxy,
		waitLimits:       waitLimits,
	}
}

// Declare makes a tool callable. It panics when the name is taken, by whichever feature: the second tool would silently
// take the place of the first, and an assistant would call something else than what was listed.
//
// Declaring ends before the first call. After that the names are only read, which is why nothing guards them.
func (a *APIToolUseCase) Declare(apiTool APIToolVo) {
	if _, isDeclared := a.toolsByName[apiTool.Name]; isDeclared {
		panic(fmt.Sprintf("api tool %q is declared twice", apiTool.Name))
	}
	a.toolsByName[apiTool.Name] = apiTool.ToDomain(a.waitLimits)
}

// Call refuses a name that was never declared before anything is sent. The MCP server refuses such a name earlier
// still, because only the declared ones are registered on it.
func (a *APIToolUseCase) Call(
	ctx context.Context,
	toolCallDto ToolCallDto,
) ToolResultDto {
	apiTool, isDeclared := a.toolsByName[toolCallDto.ToolName]
	if !isDeclared {
		return ToolResultDto{
			Outcome: ToolOutcomeInvalidArguments,
			Content: "外掛沒有這個能力",
		}
	}

	request, err := apiTool.BuildRequest(
		NewToolArgumentsDomain(toolCallDto.Arguments))
	if err != nil {
		return ToolResultDto{
			Outcome: ToolOutcomeInvalidArguments,
			Content: err.Error(),
		}
	}

	response, err := a.toolRequestProxy.Send(ctx, request, toolCallDto.AccessToken)
	if err != nil {
		return NewFailureReasonDomain(err).ToToolResultDto()
	}

	if response.Outcome == TradingServiceIdentityNotRecognized {
		return NewFailureReasonDomain(ErrReconnectRequired).ToToolResultDto()
	}

	return apiTool.Relay(response).ToToolResultDto()
}
