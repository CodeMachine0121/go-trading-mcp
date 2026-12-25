package apitool

import (
	"context"
	"fmt"
)

// ApiToolUseCase carries out the declared tools: it builds the request, sends it and hands the answer on.
type ApiToolUseCase struct {
	apiToolsPerNames map[string]ApiToolDomain
	toolRequestProxy IToolRequestProxy
	waitLimits       WaitLimitsVo
}

func NewApiToolUseCase(toolRequestProxy IToolRequestProxy, waitLimits WaitLimitsVo) *ApiToolUseCase {
	return &ApiToolUseCase{
		apiToolsPerNames: map[string]ApiToolDomain{},
		toolRequestProxy: toolRequestProxy,
		waitLimits:       waitLimits,
	}
}

// Declare makes a tool callable. It panics when the name is taken, by whichever feature: the second tool would silently
// take the place of the first, and an assistant would call something else than what was listed.
//
// Declaring ends before the first call. After that the names are only read, which is why nothing guards them.
func (apiToolUseCase *ApiToolUseCase) Declare(apiTool ApiToolVo) {
	if _, isDeclared := apiToolUseCase.apiToolsPerNames[apiTool.Name]; isDeclared {
		panic(fmt.Sprintf("api tool %q is declared twice", apiTool.Name))
	}
	apiToolUseCase.apiToolsPerNames[apiTool.Name] = apiTool.ToDomain(apiToolUseCase.waitLimits)
}

// CallApiTool refuses a name that was never declared before anything is sent. The MCP server refuses such a name earlier
// still, because only the declared ones are registered on it.
func (apiToolUseCase *ApiToolUseCase) CallApiTool(
	ctx context.Context,
	toolCallDto ToolCallDto,
) ToolResultDto {
	apiTool, isDeclared := apiToolUseCase.apiToolsPerNames[toolCallDto.ToolName]
	if !isDeclared {
		return ToolResultDto{
			Outcome: ToolOutcomeInvalidArguments,
			Content: "外掛沒有這個能力",
		}
	}

	request, buildError := apiTool.BuildRequest(
		NewToolArgumentsDomain(toolCallDto.Arguments))
	if buildError != nil {
		return ToolResultDto{
			Outcome: ToolOutcomeInvalidArguments,
			Content: buildError.Error(),
		}
	}

	response, sendError := apiToolUseCase.toolRequestProxy.Send(ctx, request, toolCallDto.AccessToken)
	if sendError != nil {
		return NewFailureReasonDomain(sendError).ToToolResultDto()
	}

	if response.Outcome == TradingServiceIdentityNotRecognized {
		return NewFailureReasonDomain(ErrReconnectRequired).ToToolResultDto()
	}

	return apiTool.Relayed(response).ToToolResultDto()
}
