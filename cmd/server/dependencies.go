package main

import (
	"net/http"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
	"github.com/CodeMachine0121/go-trading-mcp/internal/backtest"
	"github.com/CodeMachine0121/go-trading-mcp/internal/binancetradingkey"
	"github.com/CodeMachine0121/go-trading-mcp/internal/chartdrawing"
	"github.com/CodeMachine0121/go-trading-mcp/internal/connectorauthorization"
	"github.com/CodeMachine0121/go-trading-mcp/internal/contractkcandle"
	"github.com/CodeMachine0121/go-trading-mcp/internal/contractmarketdata"
	"github.com/CodeMachine0121/go-trading-mcp/internal/health"
	"github.com/CodeMachine0121/go-trading-mcp/internal/indicator"
	"github.com/CodeMachine0121/go-trading-mcp/internal/infrastructure/memory"
	"github.com/CodeMachine0121/go-trading-mcp/internal/infrastructure/tradingservice"
	"github.com/CodeMachine0121/go-trading-mcp/internal/kcandle"
	"github.com/CodeMachine0121/go-trading-mcp/internal/strategybot"
	"github.com/CodeMachine0121/go-trading-mcp/internal/strategyscript"
	"github.com/CodeMachine0121/go-trading-mcp/internal/symbolscreening"
	"github.com/CodeMachine0121/go-trading-mcp/internal/telegramdelivery"
	"github.com/CodeMachine0121/go-trading-mcp/internal/tradejournal"
	"github.com/CodeMachine0121/go-trading-mcp/internal/tradingstrategy"
	"github.com/CodeMachine0121/go-trading-mcp/internal/tradingsymbol"
	"github.com/CodeMachine0121/go-trading-mcp/internal/user"
	"github.com/CodeMachine0121/go-trading-mcp/internal/utilities/httpgzip"
	"github.com/CodeMachine0121/go-trading-mcp/internal/watchlist"
)

// newConnector puts the whole connector together, from the trading service up to the listener. Nothing listens yet.
//
// The listener has the guards a public-facing process needs. ReadHeaderTimeout and IdleTimeout protect against
// slow-header and abandoned connections. There is deliberately NO WriteTimeout: it is a deadline on the whole response,
// so it would cut off Streamable HTTP SSE replies and the 210–300 second tools mid-answer. How long a request may take is
// bounded per request by the proxy's own wait limits, not by the listener.
func newConnector(applicationConfig ApplicationConfig) *http.Server {
	tradingServiceProxy := tradingservice.NewTradingServiceProxy(
		applicationConfig.TradingServiceBaseUrl, applicationConfig.TradingServiceRequestTimeout)
	connectorAuthorizationHandler := connectorauthorization.NewHandler(
		connectorauthorization.NewConnectorAuthorizationUseCase(
			tradingServiceProxy,
			memory.NewConnectorAuthorizationVerdictRepository(),
			time.Now,
			applicationConfig.ProtectedResourceUrl(),
		),
		applicationConfig.ProtectedResourceUrl(),
		applicationConfig.ResourceMetadataUrl(),
		applicationConfig.TradingServicePublicUrl,
	)

	server := mcp.NewServer(&mcp.Implementation{
		Name:    "go-trading-mcp",
		Version: "1.0.0",
		Title:   "交易助理外掛",
	}, &mcp.ServerOptions{
		Instructions: connectorInstructions,
	})
	mux := http.NewServeMux()
	registerFeatures(server, mux,
		apitool.NewHandler(apitool.NewApiToolUseCase(tradingServiceProxy, applicationConfig.WaitLimits())),
		connectorauthorization.Deps{
			Handler:       connectorAuthorizationHandler,
			MetadataPaths: []string{resourceMetadataPath, resourceMetadataPath + applicationConfig.McpPath},
		})

	// Stateless: every call carries its own bearer, so any replica can answer any call.
	// JSONResponse: single-shot MCP calls return application/json so HTTP compression
	// applies cleanly without SSE framing overhead.
	// PropagateRequestCancellation: a client that disconnects cancels the in-flight
	// proxied request instead of leaving the trading service working for nobody.
	mcpHandler := mcp.NewStreamableHTTPHandler(
		func(*http.Request) *mcp.Server { return server },
		&mcp.StreamableHTTPOptions{
			Stateless:                    true,
			JSONResponse:                 true,
			PropagateRequestCancellation: true,
		})
	mux.Handle(applicationConfig.McpPath,
		connectorAuthorizationHandler.Guard(httpgzip.CompressGzip(mcpHandler)))

	return &http.Server{
		Addr:              applicationConfig.ServerBindAddress + ":" + applicationConfig.ServerPort,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
}

// connectorInstructions are the rules three or more abilities need. They are paid for in
// every conversation and some clients cut them off, so what only one ability needs
// belongs on that ability.
const connectorInstructions = "這個外掛讓你代使用者操作交易服務：查行情、寫策略腳本、組交易策略、重演一段行情、養策略機器人、記交易日誌，也能在使用者的 K 線圖上畫線。\n" +
	"\n" +
	"**帳號**：以使用者授權的帳號進行，**絕不要向使用者要電子郵件或密碼**。要他重新連線時，請他到 Claude Code 的 /mcp 選單。交易服務內建的行情對話助手刻意不在這裡，要用請直接告訴使用者。\n" +
	"\n" +
	"**做不成時**：被拒絕是交易服務自己的說法，照它說的改一改再試，不要重送一樣的。「等待交易服務回覆逾時」表示可能仍在處理，**絕不要原樣重送**，先用讀取類能力確認目前的狀態。「連不到交易服務」表示請求根本沒有送達，晚一點再試。\n" +
	"\n" +
	"**欄位通則**（個別欄位另有說明的從其說明）\n" +
	"- 價格、金額、數量、百分比給字串精確小數；*Percentage 是百分點，\"3\" 即 3%，\"0.1\" 即 0.1%。\n" +
	"- 時間是 RFC3339 世界標準時間；交易日誌的 filledAt 帶使用者時區。\n" +
	"- 彙總刻度：1m／5m／15m／1h／4h／1d。\n" +
	"- marketDataKind：kCandle（現貨 K 線，建立時的預設）或 contractKCandle（永續合約）。同一代號在兩邊是兩種商品。\n" +
	"- 「整份改寫」「整組取代」：沒帶到的會變空，先讀出原樣帶回再改。\n" +
	"- 旋鈕 parameters：[{\"name\":…,\"kind\":…,\"defaultValue\":…}]，kind 為 lookbackCount（大於零整數，系統取最大值決定回看根數）、number、boolean（0 否、非零是）、orderFlowPriceStep（訂單流價位寬度，最細 0.00000001，只限合約且至多一個）；算式以 indicator.LookbackCount／Number／Boolean(\"名字\") 取用。parameterValues：[{\"name\":…,\"value\":…}]。\n" +
	"- 腳本用途 usage：chart（圖表用，網頁指標選單只列這種）或 calculation（計算用；只有它能當信號來源、篩選腳本或直接回測）。圖表上找不到指標時，徵得同意後用 trading_switch_strategy_script_usage 切換。\n" +
	"\n" +
	"**讀回覆**：有 readingHint 就先讀它再回答。清單過長會精簡並附總數（*TotalCount、totalCount），筆數與勝率讀總數或成績單，不要數明細。null 是沒有或算不出來，**不是 0**。\n" +
	"\n" +
	"**錢的事**：合約機器人開著自動下單時，**會真的在使用者的幣安帳戶上開倉與平倉**；現貨機器人不下單。幣安金鑰與自動下單開關**只能由使用者自己在網頁上做**；**絕不要請使用者把 API Key 或 Secret Key 貼進對話**，他貼了也不要複述、不要轉送。\n" +
	"\n" +
	"**交易日誌**：同一代號可能有現貨與合約，沒說是哪一本時先問，得到回答前不要送出。價格必須是使用者說的實際價，機器人的參考價不是。\n" +
	"\n" +
	"**標【管理員】的能力**：被拒絕時照原話轉達、不要重試，也不要教使用者怎麼變成管理員。\n" +
	"\n" +
	"**畫線**：只能動助手畫的，使用者手畫的動不了。"

// registerFeatures offers every feature, one statement each. A new tool is an entry in the table of its feature, and a new
// feature is one statement here: no handler, no branch, because every tool takes the same way through the connector.
//
// **One thing the trading service offers is deliberately not here: its own chat assistant.** Relaying it would let one
// AI spend another AI's budget, with a token bill attached and nobody between them deciding it was worth it. The person
// can still use that assistant directly; what is removed is a model's ability to reach for it unprompted.
//
// Two rules hold for every tool. First, the description is written for the assistant and paid for in every conversation,
// so it says only what neither a refusal nor the answer will say; how to read an answer travels with it as a
// readingHint. Where each kind of explanation goes is in the README. Second, nothing repeats a rule the trading service
// enforces: the descriptions explain, they do not validate.
//
// The two longer waits, WaitTierLong and WaitTierBacktest, are deliberately longer than the trading service's own
// limits. It then answers or refuses first, rather than this connector cutting the request off and having it read as an
// outage worth another try.
func registerFeatures(
	server *mcp.Server,
	mux *http.ServeMux,
	toolHandler *apitool.Handler,
	connectorAuthorizationDeps connectorauthorization.Deps,
) {
	connectorauthorization.Register(mux, connectorAuthorizationDeps)
	health.Register(server, mux, health.Deps{ToolHandler: toolHandler})
	user.Register(server, user.Deps{ToolHandler: toolHandler})
	kcandle.Register(server, kcandle.Deps{ToolHandler: toolHandler})
	contractkcandle.Register(server, contractkcandle.Deps{
		ToolHandler: toolHandler,
		CondenseKCandleSeries: func(content string) string {
			return kcandle.NewKCandleSeriesResponseDomain(content).ToCondensedContent()
		},
	})
	contractmarketdata.Register(server, contractmarketdata.Deps{ToolHandler: toolHandler})
	tradingsymbol.Register(server, tradingsymbol.Deps{ToolHandler: toolHandler})
	watchlist.Register(server, watchlist.Deps{ToolHandler: toolHandler})
	indicator.Register(server, indicator.Deps{ToolHandler: toolHandler})
	chartdrawing.Register(server, chartdrawing.Deps{ToolHandler: toolHandler})
	strategyscript.Register(server, strategyscript.Deps{ToolHandler: toolHandler})
	tradingstrategy.Register(server, tradingstrategy.Deps{ToolHandler: toolHandler})
	backtest.Register(server, backtest.Deps{ToolHandler: toolHandler})
	strategybot.Register(server, strategybot.Deps{ToolHandler: toolHandler})
	symbolscreening.Register(server, symbolscreening.Deps{ToolHandler: toolHandler})
	tradejournal.Register(server, tradejournal.Deps{ToolHandler: toolHandler})
	telegramdelivery.Register(server, telegramdelivery.Deps{ToolHandler: toolHandler})
	binancetradingkey.Register(server, binancetradingkey.Deps{ToolHandler: toolHandler})
}
