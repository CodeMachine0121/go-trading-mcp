package service

import (
	"context"
	"fmt"

	_interface "github.com/CodeMachine0121/go-trading-mcp/internal/domain/interface"
	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/domains"
	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/dto"
	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/vo"
)

type ApiToolService struct {
	apiToolsPerNames    map[string]domains.ApiToolDomain
	tradingServiceProxy _interface.ITradingServiceProxy
}

// NewApiToolService panics when two abilities share a name. Kept in a map, the second would silently take the place of the
// first, and an assistant would call something else than what was listed.
func NewApiToolService(
	apiTools []domains.ApiToolDomain,
	tradingServiceProxy _interface.ITradingServiceProxy,
) *ApiToolService {
	apiToolsPerNames := make(map[string]domains.ApiToolDomain, len(apiTools))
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

func (apiToolService *ApiToolService) ListApiTools() []dto.ToolDefinitionDto {
	definitionDtos := make([]dto.ToolDefinitionDto, 0, len(apiToolService.apiToolsPerNames))
	for _, apiTool := range apiToolService.apiToolsPerNames {
		definitionDtos = append(definitionDtos, apiTool.ToDefinitionDto())
	}

	return definitionDtos
}

// CallApiTool refuses a name ListApiTools does not list, before anything is sent. The MCP server refuses such a name
// earlier still, because only the listed ones are registered on it.
func (apiToolService *ApiToolService) CallApiTool(
	ctx context.Context,
	toolCallDto dto.ToolCallDto,
) dto.ToolResultDto {
	apiTool, isDeclared := apiToolService.apiToolsPerNames[toolCallDto.ToolName]
	if !isDeclared {
		return dto.ToolResultDto{
			Outcome: dto.ToolOutcomeInvalidArguments,
			Content: "外掛沒有這個能力",
		}
	}

	request, buildError := apiTool.BuildRequest(
		domains.NewToolArgumentsDomain(toolCallDto.Arguments))
	if buildError != nil {
		return dto.ToolResultDto{
			Outcome: dto.ToolOutcomeInvalidArguments,
			Content: buildError.Error(),
		}
	}

	response, sendError := apiToolService.tradingServiceProxy.Send(ctx, request, toolCallDto.AccessToken)
	if sendError != nil {
		return domains.NewFailureReasonDomain(sendError).ToToolResultDto()
	}

	if response.Outcome == vo.TradingServiceIdentityNotRecognized {
		return domains.NewFailureReasonDomain(domains.ErrReconnectRequired).ToToolResultDto()
	}

	return apiTool.Relayed(response).ToToolResultDto()
}
