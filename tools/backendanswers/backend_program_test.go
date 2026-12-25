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

// These settings make this test program play the trading service instead of running the tests.
const (
	standInSetting              = "STAND_IN_TRADING_SERVICE=not-ready-at-first"
	standInSilentAtFirstSetting = "STAND_IN_TRADING_SERVICE=silent-at-first"
	standInSilentSetting        = "STAND_IN_TRADING_SERVICE=silent"

	// askedFile is what a silent stand-in leaves in its folder once it was asked and does not answer.
	askedFile = "asked"
)

func TestMain(m *testing.M) {
	behaviour := os.Getenv("STAND_IN_TRADING_SERVICE")
	if behaviour == "" {
		os.Exit(m.Run())
	}

	// A failed test may leave a silent stand-in behind.
	time.AfterFunc(time.Minute, func() { os.Exit(1) })
	var askedCount atomic.Int32
	_ = http.ListenAndServe("127.0.0.1:"+os.Getenv("SERVER_PORT"), http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			count := askedCount.Add(1)
			switch {
			case behaviour == "silent", behaviour == "silent-at-first" && count == 1:
				_ = os.WriteFile(askedFile, nil, 0o600)
				select {}
			case behaviour == "not-ready-at-first" && count <= 2:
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

func TestBackendProgram_StartAsksAgainWhenTheServiceDoesNotAnswer(t *testing.T) {
	testProgram, err := os.Executable()
	require.NoError(t, err)
	folder := t.TempDir()
	require.NoError(t, os.Symlink(testProgram, filepath.Join(folder, "server")))
	program := newBackendProgram(folder)

	started := make(chan error, 1)
	go func() { started <- program.Start(context.Background(), standInSilentAtFirstSetting) }()

	select {
	case err := <-started:
		require.NoError(t, err)
		require.NoError(t, program.Stop())
	case <-time.After(15 * time.Second):
		require.FailNow(t, "Start still waits for the answer to its first question")
	}
}

func TestBackendProgram_StartEndsWithItsContextWhileAQuestionIsOpen(t *testing.T) {
	testProgram, err := os.Executable()
	require.NoError(t, err)
	folder := t.TempDir()
	require.NoError(t, os.Symlink(testProgram, filepath.Join(folder, "server")))
	program := newBackendProgram(folder)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	started := make(chan error, 1)
	go func() { started <- program.Start(ctx, standInSilentSetting) }()
	require.Eventually(t, func() bool {
		_, err := os.Stat(filepath.Join(folder, askedFile))
		return err == nil
	}, 15*time.Second, 5*time.Millisecond)
	cancel()

	select {
	case err := <-started:
		require.ErrorIs(t, err, context.Canceled)
	case <-time.After(15 * time.Second):
		require.FailNow(t, "Start still waits for an answer after its context ended")
	}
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
