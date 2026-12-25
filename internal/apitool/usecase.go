package apitool

import (
	"context"
	"fmt"
)

type ApiToolService struct {
	apiToolsPerNames    map[string]ApiToolDomain
	tradingServiceProxy ITradingServiceProxy
}

// NewApiToolService panics when two abilities share a name. Kept in a map, the second would silently take the place of the
// first, and an assistant would call something else than what was listed.
func NewApiToolService(
	apiTools []ApiToolDomain,
	tradingServiceProxy ITradingServiceProxy,
) *ApiToolService {
	apiToolsPerNames := make(map[string]ApiToolDomain, len(apiTools))
	for _, apiTool := range apiTools {
		if _, isDeclared := apiToolsPerNames[apiTool.Name()]; isDeclared {
			panic(fmt.Sprintf("api tool %q is declared twice", apiTool.Name()))
		}
		apiToolsPerNames[apiTool.Name()] = apiTool
	}

	return &ApiToolService{
		apiToolsPerNames:    apiToolsPerNames,
		tradingServiceProxy: tradingServiceProxy,
	}
}

func (apiToolService *ApiToolService) ListApiTools() []ToolDefinitionDto {
	definitionDtos := make([]ToolDefinitionDto, 0, len(apiToolService.apiToolsPerNames))
	for _, apiTool := range apiToolService.apiToolsPerNames {
		definitionDtos = append(definitionDtos, apiTool.ToDefinitionDto())
	}

	return definitionDtos
}

// CallApiTool refuses a name ListApiTools does not list, before anything is sent. The MCP server refuses such a name
// earlier still, because only the listed ones are registered on it.
func (apiToolService *ApiToolService) CallApiTool(
	ctx context.Context,
	toolCallDto ToolCallDto,
) ToolResultDto {
	apiTool, isDeclared := apiToolService.apiToolsPerNames[toolCallDto.ToolName]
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

	response, sendError := apiToolService.tradingServiceProxy.Send(ctx, request, toolCallDto.AccessToken)
	if sendError != nil {
		return NewFailureReasonDomain(sendError).ToToolResultDto()
	}

	if response.Outcome == TradingServiceIdentityNotRecognized {
		return NewFailureReasonDomain(ErrReconnectRequired).ToToolResultDto()
	}

	return apiTool.Relayed(response).ToToolResultDto()
}
