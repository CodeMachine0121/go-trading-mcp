//go:build acceptance

package acceptance

import (
	"bytes"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	testdataFolder = "testdata"
	goldenFolder   = "golden"
	// differenceContext is how many bytes are shown on each side of the first difference.
	differenceContext = 80
)

var updateGoldens = flag.Bool("update", false, "write the goldens instead of comparing with them")

// usedTestdata remembers which files of testdata the tests read, so that a file nobody uses is noticed.
var usedTestdata sync.Map

// readTestdata returns the untouched bytes of one file, named by its path below testdata.
func readTestdata(t *testing.T, name string) []byte {
	t.Helper()
	usedTestdata.Store(name, true)
	content, err := os.ReadFile(filepath.Join(testdataFolder, name))
	require.NoError(t, err)

	return content
}

// assertGolden compares the bytes with a golden file and returns whether they are the same. Nothing is decoded, trimmed
// or added: one different byte is a difference an assistant could see.
func assertGolden(t *testing.T, name string, actual []byte) bool {
	t.Helper()
	name = filepath.Join(goldenFolder, name)
	if *updateGoldens {
		usedTestdata.Store(name, true)
		path := filepath.Join(testdataFolder, name)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, actual, 0o644))

		return true
	}

	expected := readTestdata(t, name)
	if bytes.Equal(expected, actual) {
		return true
	}
	offset := firstDifference(expected, actual)
	t.Errorf("%s differs: it has %d bytes, the answer has %d; the first difference is at byte %d\nexpected: …%q…\nactual:   …%q…",
		name, len(expected), len(actual), offset, bytesAround(expected, offset), bytesAround(actual, offset))

	return false
}

func firstDifference(expected, actual []byte) int {
	shorter := min(len(expected), len(actual))
	for index := range shorter {
		if expected[index] != actual[index] {
			return index
		}
	}

	return shorter
}

func bytesAround(content []byte, offset int) []byte {
	return content[max(0, offset-differenceContext):min(len(content), offset+differenceContext)]
}

// unusedTestdata lists the files below testdata that no test read. It only means something after a run of every test.
func unusedTestdata() ([]string, error) {
	unused := []string{}
	err := filepath.WalkDir(testdataFolder, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		name, err := filepath.Rel(testdataFolder, path)
		if _, isUsed := usedTestdata.Load(name); !isUsed {
			unused = append(unused, name)
		}
		return err
	})

	return unused, err
}

// ranEveryTest is false when a flag left tests out.
func ranEveryTest() bool {
	return !slices.ContainsFunc([]string{"test.run", "test.skip", "test.list"}, func(name string) bool {
		return flag.Lookup(name).Value.String() != ""
	})
}

// checkTestdataIsUsed fails a complete run that left a file unread, so that a deleted case takes its files with it.
func checkTestdataIsUsed() error {
	unused, err := unusedTestdata()
	if err != nil {
		return fmt.Errorf("list testdata: %w", err)
	}
	if len(unused) > 0 {
		return fmt.Errorf("no test uses these files below %s: %s", testdataFolder, strings.Join(unused, ", "))
	}

	return nil
}
