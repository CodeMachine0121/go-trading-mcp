package contractmarketdata

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

var contractRangeParameters = []apitool.ToolParameterVo{
	apitool.NewRequiredQueryParameterVo("symbol", apitool.ToolParameterKindString, "合約標的"),
	apitool.NewRequiredQueryParameterVo("startTime", apitool.ToolParameterKindString, "起（含）"),
	apitool.NewRequiredQueryParameterVo("endTime", apitool.ToolParameterKindString, "訖（含）"),
}

var tools = []apitool.APIToolVo{
	{
		Name:        "trading_list_contract_funding_rate_settlements",
		Description: "查區間的資金費率結算。費率為正時做多的付給做空的；結算時間不要自行取整；markPrice 為 null 是沒記到，不是零。",
		Verb:        apitool.RequestVerbRead,
		Path:        "/contract-funding-rate-settlements",
		Parameters:  contractRangeParameters,
	},
	{
		Name:        "trading_list_contract_position_statistics",
		Description: "查區間的每 5 分鐘持倉統計。即時來源只留最近三十天，更早的用 trading_sync_contract_k_candle_history 補。",
		Verb:        apitool.RequestVerbRead,
		Path:        "/contract-position-statistics",
		Parameters:  contractRangeParameters,
	},
	{
		Name:        "trading_get_contract_maintenance_margin_tiers",
		Description: "查合約標的的完整維持保證金分級；空陣列表示交易服務沒設定金鑰或還沒抓到，不是錯誤。",
		Verb:        apitool.RequestVerbRead,
		Path:        "/contract-maintenance-margin-tiers",
		Parameters: []apitool.ToolParameterVo{
			apitool.NewRequiredQueryParameterVo("symbol", apitool.ToolParameterKindString, "合約標的"),
		},
	},
}

// Deps is what the composition root hands over.
type Deps struct {
	ToolHandler *apitool.Handler
}

// Register offers the tools of what a perpetual contract has besides its K candles on the server.
func Register(server *mcp.Server, deps Deps) {
	deps.ToolHandler.Register(server, tools...)
}
