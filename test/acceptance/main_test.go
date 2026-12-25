//go:build acceptance

package acceptance

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// serverBinaryPath is the program every test starts, built once for the whole run.
var serverBinaryPath string

func TestMain(m *testing.M) {
	os.Exit(run(m))
}

func run(m *testing.M) int {
	folder, err := os.MkdirTemp("", "go-trading-mcp-acceptance-")
	if err != nil {
		fmt.Fprintln(os.Stderr, "make build folder:", err)
		return 1
	}
	defer func() { _ = os.RemoveAll(folder) }()

	serverBinaryPath = filepath.Join(folder, "server")
	build := exec.Command("go", "build", "-o", serverBinaryPath, "./cmd/server")
	build.Dir = "../.."
	if output, err := build.CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "build the server: %v\n%s", err, output)
		return 1
	}

	return m.Run()
}
