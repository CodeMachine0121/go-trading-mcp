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

// shutdownDrainLimit is how long requests that were already accepted get to finish after a stop signal. It is long
// enough for an ordinary request to the trading service. A tool that waits longer, such as a backtest, is cut off.
const shutdownDrainLimit = 15 * time.Second

func main() {
	_ = godotenv.Load()

	settings := newServerSettings()
	httpServer := newConnector(settings)

	ctx, stopListening := signal.NotifyContext(
		context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stopListening()

	go func() {
		log.Printf("交易助理外掛啟動於 %s:%s%s（對外 %s），交易服務為 %s，外掛授權向 %s 取得",
			settings.ServerBindAddress, settings.ServerPort,
			settings.MCPPath, settings.ProtectedResourceURL(),
			settings.TradingServiceBaseURL, settings.TradingServicePublicURL)

		if err := httpServer.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("外掛停止服務：%v", err)
		}
	}()

	<-ctx.Done()
	log.Println("收到關機訊號，等已經收下的請求回答完")

	drainCtx, stopDraining := context.WithTimeout(context.Background(), shutdownDrainLimit)
	defer stopDraining()

	if err := httpServer.Shutdown(drainCtx); err != nil {
		log.Printf("關機時還有請求沒排空：%v", err)
	}

	log.Println("已關機。")
}
