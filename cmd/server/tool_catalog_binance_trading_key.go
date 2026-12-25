package main

import "github.com/CodeMachine0121/go-trading-mcp/internal/apitool"

// Deliberately only the status view: every other trading key route and the auto-order switch accept web sign-in only.
func binanceTradingKeyApiTools() []apitool.ApiToolDomain {
	return []apitool.ApiToolDomain{
		apitool.NewApiToolDomain(
			"trading_get_binance_trading_key_status",
			"查幣安交易金鑰設定了沒、可交易哪些市場。configured 為 false 時只說「尚未設定」，請使用者自己到網頁的設定頁設定，**絕不要請他把金鑰貼進對話**。",
			apitool.RequestVerbRead, "/users/me/binance-trading-key/status",
		),
	}
}
