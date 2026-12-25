package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

const manifestName = "manifest.json"

// answerRecorder records the answers of one commit of the trading service, or compares them with the kept ones.
type answerRecorder struct {
	backend  string
	commit   string
	folder   string
	progress io.Writer
}

// Record replaces every kept answer and the manifest.
func (r answerRecorder) Record(ctx context.Context) error {
	recorded, err := r.answers(ctx)
	if err != nil {
		return err
	}
	if err := os.RemoveAll(r.folder); err != nil {
		return err
	}
	if err := os.MkdirAll(r.folder, 0o755); err != nil {
		return err
	}
	for _, answer := range recorded.Answers {
		if err := os.WriteFile(filepath.Join(r.folder, answer.File), answer.content, 0o644); err != nil {
			return err
		}
	}
	manifest, err := json.MarshalIndent(recorded, "", "  ")
	if err != nil {
		return err
	}
	_, _ = fmt.Fprintf(r.progress, "recorded %d answers of %s in %s\n", len(recorded.Answers), recorded.BackendCommit, r.folder)

	return os.WriteFile(filepath.Join(r.folder, manifestName), append(manifest, '\n'), 0o644)
}

// Check fails when an answer differs from the kept one in anything but ids and the times of the run.
func (r answerRecorder) Check(ctx context.Context) error {
	content, err := os.ReadFile(filepath.Join(r.folder, manifestName))
	if err != nil {
		return err
	}
	kept := manifestDto{}
	if err := json.Unmarshal(content, &kept); err != nil {
		return fmt.Errorf("read %s: %w", manifestName, err)
	}
	if kept.Architecture != runtime.GOARCH {
		return fmt.Errorf("the answers were recorded on %s and this is %s: the last digits of a ratio may differ, so nothing is compared",
			kept.Architecture, runtime.GOARCH)
	}
	recorded, err := r.answers(ctx)
	if err != nil {
		return err
	}
	differences, err := kept.DifferencesTo(recorded, r.folder)
	if err != nil {
		return err
	}
	if len(differences) > 0 {
		return fmt.Errorf("%d answers differ from those of %s:\n%s", len(differences), kept.BackendCommit, strings.Join(differences, "\n"))
	}
	_, _ = fmt.Fprintf(r.progress, "all %d answers of %s equal those of %s\n", len(recorded.Answers), recorded.BackendCommit, kept.BackendCommit)

	return nil
}

// answers runs the whole plan against a fresh service and database, and leaves neither behind.
func (r answerRecorder) answers(ctx context.Context) (recorded manifestDto, err error) {
	if r.commit == "" {
		return manifestDto{}, errors.New("-commit is needed")
	}
	resolved, err := exec.CommandContext(ctx, "git", "-C", r.backend, "rev-parse", "--verify", r.commit+"^{commit}").Output()
	if err != nil {
		return manifestDto{}, fmt.Errorf("find commit %s in %s: %w", r.commit, r.backend, err)
	}
	recorded = manifestDto{BackendCommit: strings.TrimSpace(string(resolved)), Architecture: runtime.GOARCH}

	backend, err := newThrowawayBackend()
	if err != nil {
		return manifestDto{}, err
	}
	defer func() { err = errors.Join(err, backend.Remove()) }()
	_, _ = fmt.Fprintf(r.progress, "building the trading service of %s\n", recorded.BackendCommit)
	if err := backend.Start(ctx, r.backend, recorded.BackendCommit); err != nil {
		return manifestDto{}, err
	}

	walk := newPlanWalk(backend, r.progress)
	for _, step := range recordingPlan {
		if err := walk.Take(ctx, step); err != nil {
			return manifestDto{}, fmt.Errorf("%w\noutput of the trading service:\n%s", err, backend.program.LastOutput())
		}
	}
	recorded.Answers = walk.Answers()

	return recorded, nil
}
