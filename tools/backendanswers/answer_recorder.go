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
	"slices"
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

// recordedAnswerDto is one answer and, for the manifest, how it was asked for.
type recordedAnswerDto struct {
	File string `json:"file"`
	// Submission is the request that caused what the answer tells about; empty when there was none.
	Submission *requestDto `json:"submission,omitempty"`
	Request    requestDto  `json:"request"`
	Status     int         `json:"status"`
	// Note says what in the answer the trading service did not work out itself.
	Note string `json:"note,omitempty"`

	content []byte
}

type requestDto struct {
	Method string          `json:"method"`
	Route  string          `json:"route"`
	Body   json.RawMessage `json:"body,omitempty"`
}

// manifestDto says where the kept answers come from.
type manifestDto struct {
	BackendCommit string `json:"backendCommit"`
	// Architecture matters because arm64 fuses multiply and add: the last digits of a ratio can differ from amd64.
	Architecture string              `json:"goarch"`
	Answers      []recordedAnswerDto `json:"answers"`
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

	differences := []string{}
	for _, answer := range recorded.Answers {
		index := slices.IndexFunc(kept.Answers, func(candidate recordedAnswerDto) bool { return candidate.File == answer.File })
		if index < 0 {
			differences = append(differences, answer.File+": not recorded yet")
			continue
		}
		expected := kept.Answers[index]
		kept.Answers = slices.Delete(kept.Answers, index, index+1)
		if expected.content, err = os.ReadFile(filepath.Join(r.folder, expected.File)); err != nil {
			return err
		}
		if difference, isDifferent := expected.DifferenceTo(answer); isDifferent {
			differences = append(differences, difference)
		}
	}
	for _, answer := range kept.Answers {
		differences = append(differences, answer.File+": no longer recorded")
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

	workFolder, err := os.MkdirTemp("", "backendanswers-")
	if err != nil {
		return manifestDto{}, err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(workFolder)) }()

	_, _ = fmt.Fprintf(r.progress, "building the trading service of %s\n", recorded.BackendCommit)
	program := newBackendProgram(workFolder)
	if err := program.Build(ctx, r.backend, recorded.BackendCommit); err != nil {
		return manifestDto{}, err
	}
	database, err := newThrowawayDatabase(ctx)
	if err != nil {
		return manifestDto{}, err
	}
	defer func() { err = errors.Join(err, database.Remove()) }()
	if err := program.Migrate(ctx, database); err != nil {
		return manifestDto{}, err
	}
	if err := database.Execute(ctx, seedSQL); err != nil {
		return manifestDto{}, fmt.Errorf("seed the database: %w", err)
	}
	if err := program.Start(ctx, withBackgroundJobs); err != nil {
		return manifestDto{}, err
	}
	defer func() { err = errors.Join(err, program.Stop()) }()

	walk := newPlanWalk(program, database, r.progress)
	for _, step := range recordingPlan {
		if err := walk.Take(ctx, step); err != nil {
			return manifestDto{}, fmt.Errorf("%w\noutput of the trading service:\n%s", err, program.LastOutput())
		}
	}
	recorded.Answers = walk.Answers()

	return recorded, nil
}
