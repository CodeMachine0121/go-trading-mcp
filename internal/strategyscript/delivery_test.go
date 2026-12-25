package strategyscript

import (
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool/apitooltest"
)

// newAssistant is offered the tools of this feature.
func newAssistant(t *testing.T) *apitooltest.Assistant {
	t.Helper()

	return apitooltest.NewAssistant(t, apitooltest.WaitLimits, func(server *mcp.Server, toolHandler *apitool.Handler) {
		Register(server, Deps{ToolHandler: toolHandler})
	})
}

func TestTools_AdoptingSaysItHandsOverACopyThatTheAuthorCanNoLongerChange(t *testing.T) {
	description := newAssistant(t).Tool(t, "trading_adopt_strategy_script").Description

	assert.Contains(t, description, "複製一份給你")
	assert.Contains(t, description, "看不到算式、改不動、不能再上架")
	assert.Contains(t, description, "不會影響它")
	assert.Contains(t, description, "已有同名的會被拒絕")
}
