package main

import (
	"embed"
	"encoding/json"
	"path"
)

//go:embed scripts
var scriptFiles embed.FS

// scriptedStrategyDto is the body that creates a strategy script. Every script of the plan gives a signal; those that
// read a number read "n".
type scriptedStrategyDto struct {
	Name           string               `json:"name"`
	Description    string               `json:"description"`
	Script         string               `json:"script"`
	ResultType     string               `json:"resultType"`
	MarketDataKind string               `json:"marketDataKind"`
	Usage          string               `json:"usage"`
	Parameters     []scriptParameterDto `json:"parameters"`

	file string
	// user creates it; its id is remembered under remembersID.
	user        string
	remembersID string
}

type scriptParameterDto struct {
	Name         string `json:"name"`
	Kind         string `json:"kind"`
	DefaultValue int    `json:"defaultValue"`
}

// Step creates the script.
func (d scriptedStrategyDto) Step() stepVo {
	// Both calls can only fail when this program itself is wrong: the files are built in, and the body is plain text.
	source, err := scriptFiles.ReadFile(path.Join("scripts", d.file))
	if err != nil {
		panic(err)
	}
	d.Script, d.ResultType, d.Usage = string(source), "signal", "calculation"
	body, err := json.Marshal(d)
	if err != nil {
		panic(err)
	}

	return stepVo{user: d.user, method: "POST", route: "/strategy-scripts", body: string(body), remembersID: d.remembersID}
}
