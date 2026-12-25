package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// recordedAnswerDto is one answer and, for the manifest, the request that got it.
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

// createdDto is what the plan needs to know of something the trading service made: a record, or a session.
type createdDto struct {
	ID          uint   `json:"id"`
	AccessToken string `json:"accessToken"`
}

// Created reads the answer to a step that made something.
func (a recordedAnswerDto) Created() (createdDto, error) {
	created := createdDto{}
	if err := json.Unmarshal(a.content, &created); err != nil {
		return createdDto{}, fmt.Errorf("read the answer to %s %s: %w", a.Request.Method, a.Request.Route, err)
	}

	return created, nil
}

type requestDto struct {
	Method string          `json:"method"`
	Route  string          `json:"route"`
	Body   json.RawMessage `json:"body,omitempty"`
}

// Send sends the request to the trading service at the address, in the name of whoever the token belongs to; without a
// token, of nobody.
func (d requestDto) Send(ctx context.Context, client *http.Client, address, accessToken string) (recordedAnswerDto, error) {
	request, err := http.NewRequestWithContext(ctx, d.Method, address+d.Route, bytes.NewReader(d.Body))
	if err != nil {
		return recordedAnswerDto{}, err
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json")
	if accessToken != "" {
		request.Header.Set("Authorization", "Bearer "+accessToken)
	}

	response, err := client.Do(request)
	if err != nil {
		return recordedAnswerDto{}, err
	}
	defer func() { _ = response.Body.Close() }()
	content, err := io.ReadAll(response.Body)
	if err != nil {
		return recordedAnswerDto{}, fmt.Errorf("read the answer to %s %s: %w", d.Method, d.Route, err)
	}

	return recordedAnswerDto{Request: d, Status: response.StatusCode, content: content}, nil
}

// manifestDto says where the kept answers come from.
type manifestDto struct {
	BackendCommit string `json:"backendCommit"`
	// Architecture matters because arm64 fuses multiply and add: the last digits of a ratio can differ from amd64.
	Architecture string              `json:"goarch"`
	Answers      []recordedAnswerDto `json:"answers"`
}
