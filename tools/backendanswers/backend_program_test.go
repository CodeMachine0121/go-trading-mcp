package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// standInSetting makes this test program play the trading service instead of running the tests.
const standInSetting = "STAND_IN_TRADING_SERVICE=not-ready-at-first"

func TestMain(m *testing.M) {
	if os.Getenv("STAND_IN_TRADING_SERVICE") == "" {
		os.Exit(m.Run())
	}

	var askedCount atomic.Int32
	_ = http.ListenAndServe("127.0.0.1:"+os.Getenv("SERVER_PORT"), http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			if askedCount.Add(1) <= 2 {
				w.WriteHeader(http.StatusServiceUnavailable)
			}
		}))
	os.Exit(1)
}

func TestBackendProgram_StartWaitsUntilTheServiceIsHealthy(t *testing.T) {
	testProgram, err := os.Executable()
	require.NoError(t, err)
	folder := t.TempDir()
	require.NoError(t, os.Symlink(testProgram, filepath.Join(folder, "server")))
	program := newBackendProgram(folder)

	require.NoError(t, program.Start(context.Background(), standInSetting))
	t.Cleanup(func() { assert.NoError(t, program.Stop()) })

	response, err := http.Get(program.URL + "/health")
	require.NoError(t, err)
	require.NoError(t, response.Body.Close())
	assert.Equal(t, http.StatusOK, response.StatusCode, "Start returned before the service was healthy")
}

// The process here is gone, so it can no longer be signalled, while a child of it still holds its output open.
func TestBackendProgram_LastOutputWaitsForTheEndWhenTheSignalFails(t *testing.T) {
	program := newBackendProgram(t.TempDir())
	command := exec.Command("sh", "-c", "(sleep 1; echo last words) &")
	command.Stdout = &program.output
	require.NoError(t, command.Start())
	program.running, program.ended = command, make(chan struct{})
	ended := program.ended
	go func() {
		program.endError = command.Wait()
		close(ended)
	}()
	t.Cleanup(func() { <-ended })
	require.Eventually(t, func() bool {
		return errors.Is(command.Process.Signal(syscall.Signal(0)), os.ErrProcessDone)
	}, 10*time.Second, time.Millisecond)

	assert.Equal(t, "last words\n", program.LastOutput())
}
