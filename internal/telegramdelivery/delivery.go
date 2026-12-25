package telegramdelivery

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

var tools = []apitool.APIToolVo{
	{
		Name:        "trading_get_telegram_delivery",
		Description: "讀目前的電報通知設定。",
		Verb:        apitool.RequestVerbRead,
		Path:        "/users/me/telegram-delivery",
	},
	{
		Name:        "trading_save_telegram_delivery",
		Description: "設定或覆蓋電報通知；設完用 trading_send_telegram_test_message 測試（chatId 填錯不會報錯，只會收不到）。",
		Verb:        apitool.RequestVerbReplace,
		Path:        "/users/me/telegram-delivery",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewRequiredBodyParameterVo("botToken", apitool.ToolParameterKindString, "電報機器人憑證"),
			apitool.NewRequiredBodyParameterVo("chatId", apitool.ToolParameterKindString, "目標對話 ID"),
		},
	},
	{
		Name:        "trading_remove_telegram_delivery",
		Description: "移除電報通知設定，之後不再送通知。",
		Verb:        apitool.RequestVerbRemove,
		Path:        "/users/me/telegram-delivery",
	},
	{
		Name:        "trading_send_telegram_test_message",
		Description: "用目前設定送一則電報測試訊息。",
		Verb:        apitool.RequestVerbSubmit,
		Path:        "/users/me/telegram-delivery/test-message",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewRequiredBodyParameterVo("message", apitool.ToolParameterKindString, "測試內容"),
		},
	},
}

// Deps is what the composition root hands over.
type Deps struct {
	ToolHandler *apitool.Handler
}

// Register offers the tools of the Telegram notifications on the server.
func Register(server *mcp.Server, deps Deps) {
	deps.ToolHandler.Register(server, tools...)
}
