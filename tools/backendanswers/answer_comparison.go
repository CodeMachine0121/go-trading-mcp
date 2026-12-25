package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
)

// differenceContext is how many bytes are shown on each side of the first difference.
const differenceContext = 80

// changingField is a field whose value depends on when the answer was recorded or on the order of the database's ids.
var changingField = regexp.MustCompile(
	`"(id|strategyScriptId|tradingStrategyId|submittedAt|startedAt|finishedAt|createdAt|updatedAt)":("[^"]*"|\d+)`)

// DifferenceTo says where the other answer differs, leaving the changing fields out.
func (a recordedAnswerDto) DifferenceTo(other recordedAnswerDto) (string, bool) {
	if a.Status != other.Status {
		return fmt.Sprintf("%s: status %d became %d", a.File, a.Status, other.Status), true
	}
	expected := changingField.ReplaceAll(a.content, []byte(`"$1":"masked"`))
	actual := changingField.ReplaceAll(other.content, []byte(`"$1":"masked"`))
	if bytes.Equal(expected, actual) {
		return "", false
	}

	offset, shorter := 0, min(len(expected), len(actual))
	for offset < shorter && expected[offset] == actual[offset] {
		offset++
	}
	from := max(0, offset-differenceContext)

	return fmt.Sprintf("%s: first difference at byte %d\n  kept: …%q…\n  now:  …%q…", a.File, offset,
		expected[from:min(len(expected), offset+differenceContext)], actual[from:min(len(actual), offset+differenceContext)]), true
}

// DifferencesTo says, one line for each answer, what is no longer as it was kept in the folder.
func (d manifestDto) DifferencesTo(recorded manifestDto, folder string) ([]string, error) {
	differences := []string{}
	missing := slices.Clone(d.Answers)
	for _, answer := range recorded.Answers {
		index := slices.IndexFunc(missing, func(kept recordedAnswerDto) bool { return kept.File == answer.File })
		if index < 0 {
			differences = append(differences, answer.File+": not recorded yet")
			continue
		}
		kept := missing[index]
		missing = slices.Delete(missing, index, index+1)
		content, err := os.ReadFile(filepath.Join(folder, kept.File))
		if err != nil {
			return nil, err
		}
		kept.content = content
		if difference, isDifferent := kept.DifferenceTo(answer); isDifferent {
			differences = append(differences, difference)
		}
	}
	for _, answer := range missing {
		differences = append(differences, answer.File+": no longer recorded")
	}

	return differences, nil
}
