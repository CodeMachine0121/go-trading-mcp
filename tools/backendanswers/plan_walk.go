package main

import (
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

// CheckAnswer fails when the answer is not the one the plan goes on from.
func (s stepVo) CheckAnswer(answer recordedAnswerDto) error {
	if answer.Status/100 != 2 || !strings.Contains(string(answer.content), s.expects) {
		return fmt.Errorf("%s %s answered %d without %q: %s",
			answer.Request.Method, answer.Request.Route, answer.Status, s.expects, answer.content)
	}

	return nil
}

// planWalk takes the steps of the plan and keeps what they leave behind.
type planWalk struct {
	backend  *throwawayBackend
	progress io.Writer

	client http.Client
	tokens map[string]string
	ids    map[string]string
	// last is the request of the step before.
	last    requestDto
	answers []recordedAnswerDto
}

func newPlanWalk(backend *throwawayBackend, progress io.Writer) *planWalk {
	return &planWalk{
		backend: backend, progress: progress,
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
		return w.backend.database.Execute(ctx, w.filledIn(step.statements))
	case step.restartsWith != "":
		return w.backend.program.Restart(ctx, step.restartsWith)
	}

	asked := requestDto{Method: step.method, Route: w.filledIn(step.route), Body: json.RawMessage(w.filledIn(step.body))}
	answer, err := asked.Send(ctx, &w.client, w.backend.program.URL, w.tokens[step.user])
	if err != nil {
		return err
	}
	if err := step.CheckAnswer(answer); err != nil {
		return err
	}

	if step.remembersID != "" || step.remembersToken != "" {
		created, err := answer.Created()
		if err != nil {
			return err
		}
		if step.remembersID != "" {
			w.ids[step.remembersID] = strconv.FormatUint(uint64(created.ID), 10)
		}
		if step.remembersToken != "" {
			w.tokens[step.remembersToken] = created.AccessToken
		}
	}

	if step.keepsAs != "" {
		answer.File, answer.Note = step.keepsAs, step.note
		if step.isAboutLastStep {
			submission := w.last
			answer.Submission = &submission
		}
		w.answers = append(w.answers, answer)
		_, _ = fmt.Fprintf(w.progress, "%-36s %7d bytes\n", answer.File, len(answer.content))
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
