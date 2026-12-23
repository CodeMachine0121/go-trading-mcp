package main

import (
	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/domains"
	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/vo"
)

// Deliberately only the status view: every other trading key route and the auto-order switch accept web sign-in only.
func binanceTradingKeyApiTools() []domains.ApiToolDomain {
	return []domains.ApiToolDomain{
		domains.NewApiToolDomain(
			"trading_get_binance_trading_key_status",
			"查幣安交易金鑰設定了沒、可交易哪些市場。configured 為 false 時只說「尚未設定」，請使用者自己到網頁的設定頁設定，**絕不要請他把金鑰貼進對話**。",
			vo.RequestVerbRead, "/users/me/binance-trading-key/status",
		),
	}
}
