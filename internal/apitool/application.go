package apitool

import (
	"context"
)

// ApiToolApplication is what an assistant's two questions come down to: what can you
// do, and please do this one.
type ApiToolApplication struct {
	apiToolService *ApiToolService
}

func NewApiToolApplication(apiToolService *ApiToolService) *ApiToolApplication {
	return &ApiToolApplication{apiToolService: apiToolService}
}

// ListApiTools is everything this connector can do.
func (apiToolApplication *ApiToolApplication) ListApiTools() []ToolDefinitionDto {
	return apiToolApplication.apiToolService.ListApiTools()
}

// CallApiTool carries out one ability.
func (apiToolApplication *ApiToolApplication) CallApiTool(
	ctx context.Context,
	toolCallDto ToolCallDto,
) ToolResultDto {
	return apiToolApplication.apiToolService.CallApiTool(ctx, toolCallDto)
}
