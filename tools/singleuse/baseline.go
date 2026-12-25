package main

// baselineExceptions are the functions that were used in one place only when the check arrived. They stand until their
// code moves, so the list may only get shorter: the check fails on an entry that is no longer needed, and a test holds
// the number. The waves are those of the refactoring plan.
var baselineExceptions = []exceptionVo{
	{function: "cmd/server.accountApiTools", reason: "wave 3a moves the market features"},
	{function: "cmd/server.apiToolCatalog", reason: "wave 3c leaves registerFeatures as the only wiring"},
	{function: "cmd/server.backtestApiTools", reason: "wave 3b moves the strategy features"},
	{function: "cmd/server.backtestRunApiTools", reason: "wave 3b moves the strategy features"},
	{function: "cmd/server.binanceTradingKeyApiTools", reason: "wave 3c moves the journals and settings"},
	{function: "cmd/server.buildHttpHandler", reason: "wave 3c leaves registerFeatures as the only wiring"},
	{function: "cmd/server.buildHttpServer", reason: "wave 3c leaves registerFeatures as the only wiring"},
	{function: "cmd/server.buildMcpServer", reason: "wave 3c leaves registerFeatures as the only wiring"},
	{function: "cmd/server.chartDrawingApiTools", reason: "wave 3a moves the market features"},
	{function: "cmd/server.contractApiTools", reason: "wave 3a moves the market features"},
	{function: "cmd/server.contractBacktestApiTools", reason: "wave 3b moves the strategy features"},
	{function: "cmd/server.contractTradePlanParameters", reason: "wave 3c moves the journals and settings"},
	{function: "cmd/server.indicatorApiTools", reason: "wave 3a moves the market features"},
	{function: "cmd/server.kCandleApiTools", reason: "wave 3a moves the market features"},
	{function: "cmd/server.loadApplicationConfig", reason: "wave 4 finishes the settings in server_settings.go"},
	{function: "cmd/server.spotTradeJournalApiTools", reason: "wave 3c moves the journals and settings"},
	{function: "cmd/server.strategyBotApiTools", reason: "wave 3b moves the strategy features"},
	{function: "cmd/server.strategyScriptApiTools", reason: "wave 3b moves the strategy features"},
	{function: "cmd/server.symbolScreeningApiTools", reason: "wave 3b moves the strategy features"},
	{function: "cmd/server.systemApiTools", reason: "wave 3a moves the market features"},
	{function: "cmd/server.telegramDeliveryApiTools", reason: "wave 3c moves the journals and settings"},
	{function: "cmd/server.tradeJournalApiTools", reason: "wave 3c moves the journals and settings"},
	{function: "cmd/server.tradingStrategyApiTools", reason: "wave 3b moves the strategy features"},
	{function: "cmd/server.tradingSymbolApiTools", reason: "wave 3a moves the market features"},
	{function: "internal/controller.ApiToolController.handle", reason: "wave 2 builds the engine: apitool, authorization"},
	{function: "internal/controller.ApiToolController.toMcpTool", reason: "wave 2 builds the engine: apitool, authorization"},
	{function: "internal/controller.ConnectorAuthorizationController.verify", reason: "wave 1 splits the long functions in place"},
	{function: "internal/controller.callerOn", reason: "wave 2 builds the engine: apitool, authorization"},
	{function: "internal/controller.recordAttempt", reason: "wave 2 builds the engine: apitool, authorization"},
	{function: "internal/domain/models/domains.ApiToolDomain.firstMissingRequiredName", reason: "wave 2 builds the engine: apitool, authorization"},
	{function: "internal/infrastructure/tradingservice.TradingServiceProxy.peekLiveUpdates", reason: "wave 1 splits the long functions in place"},
}
