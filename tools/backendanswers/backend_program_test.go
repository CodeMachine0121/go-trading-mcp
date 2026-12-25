package main

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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
