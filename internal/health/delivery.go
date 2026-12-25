package health

import (
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

var tools = []apitool.ApiToolVo{
	{
		Name:        "trading_health",
		Description: "確認交易服務活著。它只檢查行程還在，不檢查任何業務功能。",
		Verb:        apitool.RequestVerbRead,
		Path:        "/health",
	},
}

// Deps is what the composition root hands over.
type Deps struct {
	ToolHandler *apitool.Handler
}

// Register offers the tool that checks whether the trading service is alive, and serves the address at which the
// connector says that it is alive itself. That address needs neither an authorization nor the trading service.
func Register(server *mcp.Server, mux *http.ServeMux, deps Deps) {
	deps.ToolHandler.Register(server, tools...)
	mux.HandleFunc("/health", func(writer http.ResponseWriter, _ *http.Request) {
		writer.Header().Set("Content-Type", "application/json")
		_, _ = writer.Write([]byte(`{"status":"Healthy"}`))
	})
}
