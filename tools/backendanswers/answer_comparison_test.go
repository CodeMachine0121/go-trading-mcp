package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestManifestDto_DifferencesTo(t *testing.T) {
	folder := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(folder, "runs.json"), []byte(`{"id":1,"count":2}`), 0o600))
	kept := manifestDto{Answers: []recordedAnswerDto{{File: "runs.json", Status: 200}}}
	tests := []struct {
		name     string
		recorded []recordedAnswerDto
		want     []string
	}{
		{name: "another id is no difference", want: []string{},
			recorded: []recordedAnswerDto{{File: "runs.json", Status: 200, content: []byte(`{"id":7,"count":2}`)}}},
		{name: "another status is one", want: []string{"runs.json: status 200 became 404"},
			recorded: []recordedAnswerDto{{File: "runs.json", Status: 404, content: []byte(`{"id":1,"count":2}`)}}},
		{name: "a new answer and one that is gone are named", want: []string{"bots.json: not recorded yet", "runs.json: no longer recorded"},
			recorded: []recordedAnswerDto{{File: "bots.json", Status: 200}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			differences, err := kept.DifferencesTo(manifestDto{Answers: tt.recorded}, folder)

			require.NoError(t, err)
			assert.Equal(t, tt.want, differences)
		})
	}
}
