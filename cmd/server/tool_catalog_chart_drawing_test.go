package main

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool/apitooltest"
)

func TestToolCatalog_NoToolCanRewriteAWholeChartDrawingBoard(t *testing.T) {
	for _, apiTool := range newAssistant(t).Tools() {
		arguments := map[string]string{}
		for _, parameter := range apiTool.Parameters {
			arguments[parameter.Name] = `"filled"`
		}

		request, err := apiTool.RequestFrom(t, apitooltest.Arguments(arguments))
		require.NoError(t, err, apiTool.Name)
		if !strings.HasPrefix(request.Path, "/users/me/chart-drawings/") {
			continue
		}

		isReadingTheBoard := request.Verb == apitool.RequestVerbRead && !strings.HasSuffix(request.Path, "/assistant-drawings")
		isTouchingAssistantDrawings := (request.Verb == apitool.RequestVerbSubmit || request.Verb == apitool.RequestVerbRemove) &&
			strings.HasSuffix(request.Path, "/assistant-drawings")
		assert.True(t, isReadingTheBoard || isTouchingAssistantDrawings,
			"外掛只能讀繪圖板、新增與移除助手繪圖：%s", apiTool.Name)
	}
}
