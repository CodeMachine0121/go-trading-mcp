// Command backendanswers records what the real trading service answers, for the goldens of the answer condensers. It
// builds the service from one commit, runs it on a throwaway database filled with made-up candles, and keeps the bytes
// of every answer as received.
//
// Run it from the root of the repository; it needs Docker:
//
//	go run ./tools/backendanswers -backend ../go-trading -commit 4065d8e          # record
//	go run ./tools/backendanswers -backend ../go-trading -commit <newer> -check   # compare only
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	recorder := answerRecorder{progress: os.Stderr}
	flag.StringVar(&recorder.backend, "backend", "../go-trading", "checkout of the trading service; it is only read")
	flag.StringVar(&recorder.commit, "commit", "", "commit of the trading service to run")
	flag.StringVar(&recorder.folder, "folder", "test/acceptance/testdata/backend", "where the answers are kept")
	isCheck := flag.Bool("check", false, "compare with the kept answers instead of replacing them")
	flag.Parse()

	// An interrupt cancels the context, so that the program and the container are still stopped.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	finish := recorder.Record
	if *isCheck {
		finish = recorder.Check
	}
	err := finish(ctx)
	stop()
	if err != nil {
		fmt.Fprintln(os.Stderr, "backendanswers:", err)
		os.Exit(1)
	}
}
