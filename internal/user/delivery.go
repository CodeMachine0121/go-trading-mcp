package user

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

var tools = []apitool.ApiToolVo{
	{
		Name:        "trading_get_current_user",
		Description: "查目前帳號的識別碼、電子郵件與是否為管理員（isAdmin）。",
		Verb:        apitool.RequestVerbRead,
		Path:        "/users/me",
	},
	{
		Name:        "trading_change_password",
		Description: "更換密碼。**改完會收回全部登入，包含這個外掛的授權**，需到 /mcp 選單重新連線；改前先告知使用者。",
		Verb:        apitool.RequestVerbSubmit,
		Path:        "/users/me/password",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewRequiredBodyParameterVo("currentPassword", apitool.ToolParameterKindString, "目前密碼"),
			apitool.NewRequiredBodyParameterVo("newPassword", apitool.ToolParameterKindString, "新密碼"),
		},
	},
}

// Deps is what the composition root hands over.
type Deps struct {
	ToolHandler *apitool.Handler
}

// Register offers the tools of the account that granted the authorization on the server.
func Register(server *mcp.Server, deps Deps) {
	deps.ToolHandler.Register(server, tools...)
}
