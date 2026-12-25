package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// answerLimit is longer than the wait a step may ask the trading service for.
const answerLimit = 90 * time.Second

// stepVo is one thing the plan does: a request, statements for the database, or a restart. In its texts "{name}" stands
// for an id a step before remembered under that name.
type stepVo struct {
	user   string
	method string
	route  string
	body   string
	// remembersID is the name the id, or with remembersToken the access token, in the answer gets.
	remembersID string
	// remembersToken signs the user of this name in for the steps that follow.
	remembersToken string
	// keepsAs is the file the answer is kept in, together with the request of the step before when isAboutLastStep.
	keepsAs         string
	isAboutLastStep bool
	note            string
	// expects is a text the answer must hold.
	expects string

	statements string
	// restartsWith is the setting the trading service is started again with.
	restartsWith string
}

// planWalk takes the steps of the plan and keeps what they leave behind.
type planWalk struct {
	program  *backendProgram
	database *throwawayDatabase
	progress io.Writer

	client http.Client
	tokens map[string]string
	ids    map[string]string
	// last is the request of the step before.
	last    requestDto
	answers []recordedAnswerDto
}

func newPlanWalk(program *backendProgram, database *throwawayDatabase, progress io.Writer) *planWalk {
	return &planWalk{
		program: program, database: database, progress: progress,
		client: http.Client{Timeout: answerLimit}, tokens: map[string]string{}, ids: map[string]string{},
	}
}

// Answers are the kept answers, in the order of the plan.
func (w *planWalk) Answers() []recordedAnswerDto {
	return w.answers
}

// Take does one step and fails when it did not end as the step expects.
func (w *planWalk) Take(ctx context.Context, step stepVo) error {
	switch {
	case step.statements != "":
		return w.database.Execute(ctx, w.filledIn(step.statements))
	case step.restartsWith != "":
		if err := w.program.Stop(); err != nil {
			return err
		}
		return w.program.Start(ctx, step.restartsWith)
	}

	asked := requestDto{Method: step.method, Route: w.filledIn(step.route), Body: json.RawMessage(w.filledIn(step.body))}
	request, err := http.NewRequestWithContext(ctx, asked.Method, w.program.URL+asked.Route, bytes.NewReader(asked.Body))
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json")
	if token := w.tokens[step.user]; token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	response, err := w.client.Do(request)
	if err != nil {
		return err
	}
	defer func() { _ = response.Body.Close() }()
	content, err := io.ReadAll(response.Body)
	if err != nil {
		return fmt.Errorf("read the answer to %s %s: %w", asked.Method, asked.Route, err)
	}
	if response.StatusCode/100 != 2 || !strings.Contains(string(content), step.expects) {
		return fmt.Errorf("%s %s answered %d without %q: %s", asked.Method, asked.Route, response.StatusCode, step.expects, content)
	}

	created := struct {
		ID          uint   `json:"id"`
		AccessToken string `json:"accessToken"`
	}{}
	if step.remembersID != "" || step.remembersToken != "" {
		if err := json.Unmarshal(content, &created); err != nil {
			return fmt.Errorf("read the answer to %s %s: %w", asked.Method, asked.Route, err)
		}
	}
	if step.remembersID != "" {
		w.ids[step.remembersID] = strconv.FormatUint(uint64(created.ID), 10)
	}
	if step.remembersToken != "" {
		w.tokens[step.remembersToken] = created.AccessToken
	}
	if step.keepsAs != "" {
		answer := recordedAnswerDto{File: step.keepsAs, Request: asked, Status: response.StatusCode, Note: step.note, content: content}
		if step.isAboutLastStep {
			submission := w.last
			answer.Submission = &submission
		}
		w.answers = append(w.answers, answer)
		_, _ = fmt.Fprintf(w.progress, "%-36s %7d bytes\n", step.keepsAs, len(content))
	}
	w.last = asked

	return nil
}

// filledIn puts the remembered ids in the place of their names.
func (w *planWalk) filledIn(text string) string {
	for name, id := range w.ids {
		text = strings.ReplaceAll(text, "{"+name+"}", id)
	}

	return text
}
