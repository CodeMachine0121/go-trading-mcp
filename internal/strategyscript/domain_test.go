package strategyscript

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

func TestStrategyScriptListOmitsNonEmptyScriptsAndAddsMetadata(t *testing.T) {
	scriptSource := "package main\n// <均線> & 訊號\nfunc Calculate() {}"
	raw := `{"mine":[` +
		`{"id":1,"name":"<均線> & 訊號","usage":"calculation","script":` + mustJsonQuote(t, scriptSource) + `,"parameters":[{"name":"期數","defaultValue":20.5}]},` +
		`{"id":2,"name":"空腳本","script":""}` +
		`],"adopted":[` +
		`{"id":3,"name":"市集副本","usage":"chart"},` +
		`{"id":4,"name":"罕見帶碼副本","script":"package main"}` +
		`]}`

	condensed := NewStrategyScriptListResponseDomain(raw).ToCondensedContent()

	assert.Contains(t, condensed, `"name":"<均線> & 訊號"`, "must not HTML-escape characters")

	decoded := struct {
		Mine             []map[string]json.RawMessage `json:"mine"`
		Adopted          []map[string]json.RawMessage `json:"adopted"`
		ScriptSourceHint string                       `json:"scriptSourceHint"`
	}{}
	require.NoError(t, json.Unmarshal([]byte(condensed), &decoded))

	assert.Equal(t,
		"清單已省略策略腳本原始碼，閱讀或修改完整算式請用 trading_get_strategy_script 依 id 讀取",
		decoded.ScriptSourceHint)

	require.Len(t, decoded.Mine, 2)
	assert.NotContains(t, decoded.Mine[0], "script")
	assert.JSONEq(t, `true`, string(decoded.Mine[0]["scriptOmitted"]))
	assert.Equal(t, len(scriptSource), mustInt(t, decoded.Mine[0]["scriptByteLength"]))
	assert.JSONEq(t, `[{"name":"期數","defaultValue":20.5}]`, string(decoded.Mine[0]["parameters"]))

	// Empty script string is left untouched.
	assert.JSONEq(t, `""`, string(decoded.Mine[1]["script"]))
	assert.NotContains(t, decoded.Mine[1], "scriptOmitted")

	require.Len(t, decoded.Adopted, 2)
	assert.NotContains(t, decoded.Adopted[0], "scriptOmitted")
	assert.NotContains(t, decoded.Adopted[1], "script")
	assert.JSONEq(t, `true`, string(decoded.Adopted[1]["scriptOmitted"]))
	assert.Equal(t, len("package main"), mustInt(t, decoded.Adopted[1]["scriptByteLength"]))
}

func TestStrategyScriptListHandsBackUntouchedWhenNothingToOmitOrUnrecognized(t *testing.T) {
	testCases := []struct {
		name    string
		content string
	}{
		{name: "empty lists", content: `{"mine":[],"adopted":[]}`},
		{name: "only empty or absent scripts", content: `{"mine":[{"id":1,"script":""}],"adopted":[{"id":2,"name":"市集副本"}]}`},
		{name: "null script", content: `{"mine":[{"id":1,"script":null}],"adopted":[]}`},
		{name: "entries that are not objects", content: `{"mine":[null,"package main",7],"adopted":[]}`},
		{name: "json array", content: `[{"id":1,"script":"package main"}]`},
		{name: "json null", content: `null`},
		{name: "plain text", content: `not json`},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			assert.Equal(t, testCase.content,
				NewStrategyScriptListResponseDomain(testCase.content).ToCondensedContent())
		})
	}
}

func mustJsonQuote(t *testing.T, text string) string {
	t.Helper()

	encoded, encodeError := json.Marshal(text)
	require.NoError(t, encodeError)

	return string(encoded)
}

func mustInt(t *testing.T, raw json.RawMessage) int {
	t.Helper()

	value := 0
	require.NoError(t, json.Unmarshal(raw, &value))

	return value
}

func TestStrategyScriptListIsCondensedOnlyWhenSucceeded(t *testing.T) {
	largePayload := `{"mine":[{"id":1,"script":"package main"}],"adopted":[]}`
	tool := apitool.ApiToolVo{
		Name: "scripts", Description: "清單",
		Verb: apitool.RequestVerbRead, Path: "/s",
		Condense: func(content string) string {
			return NewStrategyScriptListResponseDomain(content).ToCondensedContent()
		},
	}.ToDomain(apitool.WaitLimitsVo{})

	succeeded := tool.Relayed(apitool.TradingServiceResponseVo{
		Outcome: apitool.TradingServiceSucceeded, Content: largePayload})
	assert.Contains(t, succeeded.Content, `"scriptOmitted":true`)

	refused := tool.Relayed(apitool.TradingServiceResponseVo{
		Outcome: apitool.TradingServiceRefused, Content: largePayload})
	assert.Equal(t, largePayload, refused.Content)

	unrecognized := tool.Relayed(apitool.TradingServiceResponseVo{
		Outcome: apitool.TradingServiceIdentityNotRecognized, Content: largePayload})
	assert.Equal(t, largePayload, unrecognized.Content)
}
