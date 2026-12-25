package user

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

func TestTools_AskingWhoIAmSaysWhetherIAmAnAdministrator(t *testing.T) {
	description := newAssistant(t).Tool(t, "trading_get_current_user").Description

	assert.Contains(t, description, "isAdmin")
	assert.Contains(t, description, "管理員")
}

func TestTools_ChangingThePasswordWarnsThatThisConnectorMustBeReconnected(t *testing.T) {
	description := newAssistant(t).Tool(t, "trading_change_password").Description

	assert.Contains(t, description, "包含這個外掛的授權")
	assert.Contains(t, description, "/mcp 選單重新連線")
	assert.NotContains(t, description, "仍然有效")
}
