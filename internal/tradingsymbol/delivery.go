package tradingsymbol

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

var tools = []apitool.ApiToolVo{
	{
		Name:        "trading_list_trading_symbols",
		Description: "列出系統認得的現貨標的，觀察清單上的是 isWatched=true。交易時段與即時更新照欄位說，不要自行推算。",
		Verb:        apitool.RequestVerbRead,
		Path:        "/trading-symbols",
	},
	{
		Name:        "trading_list_contract_trading_symbols",
		Description: "列出系統認得的**永續合約**標的，追蹤中的是 isWatched=true。tradingSpecification 只含最小一級維持保證金率。",
		Verb:        apitool.RequestVerbRead,
		Path:        "/contract-trading-symbols",
	},
}

// Deps is what the composition root hands over.
type Deps struct {
	ToolHandler *apitool.Handler
}

// Register offers the tools that list the symbols, of spot and of contracts, on the server.
func Register(server *mcp.Server, deps Deps) {
	deps.ToolHandler.Register(server, tools...)
}
