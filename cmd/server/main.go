package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
)

// shutdownDrainLimit is how long already-accepted requests get to finish once a stop
// is asked for.
//
// Long enough for an ordinary ask to the trading service, short enough that a stop is
// still a stop. An ability that watches has its own, shorter, wait limit, so nothing
// here waits on a line that could stay open indefinitely.
const shutdownDrainLimit = 15 * time.Second

// buildHttpServer is the listener with the guards a public-facing process needs.
//
// ReadHeaderTimeout and IdleTimeout protect against slow-header and abandoned
// connections. There is deliberately NO WriteTimeout: it is a deadline on the whole
// response, so it would cut off Streamable HTTP SSE replies and the 210–300 second
// abilities mid-answer. How long an ask may take is bounded per ask by the proxy's
// own wait limits, not by the listener.
func buildHttpServer(applicationConfig ApplicationConfig) *http.Server {
	return &http.Server{
		Addr:              applicationConfig.ServerBindAddress + ":" + applicationConfig.ServerPort,
		Handler:           buildHttpHandler(applicationConfig),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
}

func main() {
	_ = godotenv.Load()

	applicationConfig := loadApplicationConfig()
	httpServer := buildHttpServer(applicationConfig)

	stopSignalled, stopListening := signal.NotifyContext(
		context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stopListening()

	go func() {
		log.Printf("交易助理外掛啟動於 %s:%s%s（對外 %s），交易服務為 %s，外掛授權向 %s 取得",
			applicationConfig.ServerBindAddress, applicationConfig.ServerPort,
			applicationConfig.McpPath, applicationConfig.ProtectedResourceUrl(),
			applicationConfig.TradingServiceBaseUrl, applicationConfig.TradingServicePublicUrl)

		if serveError := httpServer.ListenAndServe(); !errors.Is(serveError, http.ErrServerClosed) {
			log.Fatalf("外掛停止服務：%v", serveError)
		}
	}()

	<-stopSignalled.Done()
	log.Println("收到關機訊號，等已經收下的請求回答完")

	drainCtx, stopDraining := context.WithTimeout(context.Background(), shutdownDrainLimit)
	defer stopDraining()

	if shutdownError := httpServer.Shutdown(drainCtx); shutdownError != nil {
		log.Printf("關機時還有請求沒排空：%v", shutdownError)
	}

	log.Println("已關機。")
}
