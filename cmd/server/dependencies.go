package main

import (
	"net/http"

	"github.com/CodeMachine0121/go-trading-mcp/internal/application"
	"github.com/CodeMachine0121/go-trading-mcp/internal/controller"
	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/service"
	"github.com/CodeMachine0121/go-trading-mcp/internal/infrastructure/clock"
	"github.com/CodeMachine0121/go-trading-mcp/internal/infrastructure/persistence"
	"github.com/CodeMachine0121/go-trading-mcp/internal/infrastructure/tradingservice"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func buildHttpHandler(applicationConfig ApplicationConfig) http.Handler {
	tradingServiceProxy := tradingservice.NewTradingServiceProxy(
		applicationConfig.TradingServiceBaseUrl, applicationConfig.TradingServiceRequestTimeout)
	connectorAuthorizationController := controller.NewConnectorAuthorizationController(
		application.NewConnectorAuthorizationApplication(service.NewConnectorAuthorizationService(
			tradingServiceProxy,
			persistence.NewConnectorAuthorizationVerdictRepository(),
			clock.NewClock(),
			applicationConfig.ProtectedResourceUrl(),
		)),
		applicationConfig.ProtectedResourceUrl(),
		applicationConfig.ResourceMetadataUrl(),
		applicationConfig.TradingServicePublicUrl,
	)

	server := buildMcpServer(applicationConfig, tradingServiceProxy)
	// Stateless: every call carries its own bearer, so any replica can answer any call.
	// PropagateRequestCancellation: a client that disconnects cancels the in-flight
	// proxied request instead of leaving the trading service working for nobody.
	mcpHandler := mcp.NewStreamableHTTPHandler(
		func(*http.Request) *mcp.Server { return server },
		&mcp.StreamableHTTPOptions{Stateless: true, PropagateRequestCancellation: true})

	router := http.NewServeMux()
	router.Handle(applicationConfig.McpPath, connectorAuthorizationController.Guard(mcpHandler))
	router.Handle(resourceMetadataPath, connectorAuthorizationController.MetadataHandler())
	router.Handle(resourceMetadataPath+applicationConfig.McpPath, connectorAuthorizationController.MetadataHandler())
	router.HandleFunc("/health", func(writer http.ResponseWriter, _ *http.Request) {
		writer.Header().Set("Content-Type", "application/json")
		_, _ = writer.Write([]byte(`{"status":"Healthy"}`))
	})

	return router
}

func buildMcpServer(
	applicationConfig ApplicationConfig,
	tradingServiceProxy *tradingservice.TradingServiceProxy,
) *mcp.Server {
	apiToolService := service.NewApiToolService(
		apiToolCatalog(
			applicationConfig.LiveUpdateWaitLimit,
			applicationConfig.TradingServiceLongRequestTimeout,
			applicationConfig.TradingServiceReplayTimeout),
		tradingServiceProxy,
	)

	server := mcp.NewServer(&mcp.Implementation{
		Name:    "go-trading-mcp",
		Version: "1.0.0",
		Title:   "交易助理外掛",
	}, &mcp.ServerOptions{
		Instructions: "這個外掛讓你代使用者操作交易服務：查行情、寫策略腳本、組交易策略、" +
			"重演一段行情、養策略機器人、設定通知，也能在使用者的 K 線圖上畫線。\n\n" +
			"交易服務內建的行情對話助手**刻意不在這裡**——代你去問另一個 AI 是在花它的錢，" +
			"而那個決定不該由你做。要用它請直接告訴使用者。\n\n" +
			"每一件事都以使用者在 Claude Code 授權給這個外掛的帳號進行，**絕不要向使用者要電子郵件或密碼**。" +
			"回覆要他重新連線時，請他到 Claude Code 的 /mcp 選單重新連線這個外掛，在瀏覽器登入並按允許。\n\n" +
			"被拒絕時，回覆裡的是交易服務自己的說法——請照它說的改一改再試，不要重送一模一樣的東西。" +
			"回覆說「等待交易服務回覆逾時」時是第三種情況：請求已經送出，交易服務**可能仍在處理、甚至已經做完**，" +
			"所以**絕不要原樣重送**——寫入或觸發類（新增、修改、補歷史、立刻跑一輪）先用讀取類能力確認目前的狀態再決定；" +
			"重型查詢則縮小範圍（區間、標的數）或稍後再試，也不要密集重試。" +
			"回覆說「連不到交易服務」時則相反：請求根本沒有送達，不是你送錯了，唯讀的事晚一點再試同一件事即可，但不要密集連打。\n\n" +
			"**幣安交易金鑰與自動下單，這個外掛只讀得到**：機器人回覆裡的 autoOrderEnabled，以及 trading_get_binance_trading_key_status 的有沒有設定與可交易市場。" +
			autoOrderReallyTradesNote +
			"機器人的進場滑價容忍度（autoOrderEntrySlippageTolerancePercentage）是機器人設定，這個外掛讀得到也改得動。" +
			binanceAutoOrderWebOnlyNote + tradingDirectionNeedsAutoOrderOffNote + "\n\n" +
			"**畫線只能動助手畫的**：trading_add_chart_drawings 新增、trading_remove_chart_drawings 移除的都只是助手繪圖，" +
			"使用者手畫的動不了，也不能移動或改色任何一個繪圖。畫之前先讀 K 線找真正的起始時間與高低點、優先用吸附（snapTo）；" +
			"畫完請使用者回到網頁的看盤工作區（或重新聚焦那一頁）才看得到。",
	})

	controller.NewApiToolController(
		application.NewApiToolApplication(apiToolService)).RegisterOn(server)

	return server
}
