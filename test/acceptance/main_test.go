//go:build acceptance

package acceptance

import (
	"flag"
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
	flag.Parse()
	if *updateGoldens && os.Getenv("CI") != "" {
		fmt.Fprintln(os.Stderr, "-update is refused in CI: a golden only changes on purpose, on a developer's machine")
		return 1
	}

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

	if code := m.Run(); code != 0 || !ranEveryTest() {
		return code
	}
	if err := checkTestdataIsUsed(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}

	return 0
}
