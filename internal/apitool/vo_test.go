package apitool

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestToMCPToolTellsTheAssistantEverythingItHasToKnowToChoose(t *testing.T) {
	testCases := []struct {
		name           string
		parameters     []ToolParameterVo
		expectedSchema string
	}{
		{
			name: "one parameter that has to be given and one that may be left out",
			parameters: []ToolParameterVo{
				NewRequiredBodyParameterVo("symbol", ToolParameterKindString, "代號"),
				NewOptionalBodyParameterVo("market", ToolParameterKindInteger, "市場"),
			},
			expectedSchema: `{"type":"object","properties":{` +
				`"symbol":{"type":"string","description":"代號"},` +
				`"market":{"type":"integer","description":"市場"}},"required":["symbol"]}`,
		},
		{
			name:           "no parameters: an empty list, never null",
			expectedSchema: `{"type":"object","properties":{},"required":[]}`,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			mcpTool := ApiToolVo{
				Name: "trading_add_to_watchlist", Description: "加進觀察清單", Parameters: testCase.parameters,
			}.ToMCPTool()

			assert.Equal(t, "trading_add_to_watchlist", mcpTool.Name)
			assert.Equal(t, "加進觀察清單", mcpTool.Description)
			encodedSchema, encodeError := json.Marshal(mcpTool.InputSchema)
			require.NoError(t, encodeError)
			assert.JSONEq(t, testCase.expectedSchema, string(encodedSchema))
		})
	}
}

func TestEachParameterConstructorSaysWhereTheValueGoesAndWhetherItHasToBeGiven(t *testing.T) {
	testCases := []struct {
		name             string
		parameter        ToolParameterVo
		expectedLocation ToolParameterLocation
		expectedRequired bool
	}{
		{"path", NewPathParameterVo("id", "哪一個"), ToolParameterInPath, true},
		{"required query", NewRequiredQueryParameterVo("id", ToolParameterKindString, "哪一個"), ToolParameterInQuery, true},
		{"optional query", NewOptionalQueryParameterVo("id", ToolParameterKindString, "哪一個"), ToolParameterInQuery, false},
		{"required body", NewRequiredBodyParameterVo("id", ToolParameterKindString, "哪一個"), ToolParameterInBody, true},
		{"optional body", NewOptionalBodyParameterVo("id", ToolParameterKindString, "哪一個"), ToolParameterInBody, false},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			assert.Equal(t, ToolParameterVo{
				Name: "id", Kind: ToolParameterKindString, Description: "哪一個",
				IsRequired: testCase.expectedRequired, Location: testCase.expectedLocation,
			}, testCase.parameter)
		})
	}
}

func TestEachWaitTierWaitsAsLongAsTheConnectorWasSetUpTo(t *testing.T) {
	waitLimits := WaitLimitsVo{Long: 210 * time.Second, Backtest: 300 * time.Second, LiveUpdate: 10 * time.Second}
	testCases := []struct {
		name                   string
		waitTier               WaitTier
		expectedResponseWait   time.Duration
		expectedLiveUpdateWait time.Duration
	}{
		{"nothing said", WaitTierUsual, 0, 0},
		{"long", WaitTierLong, 210 * time.Second, 0},
		{"backtest", WaitTierBacktest, 300 * time.Second, 0},
		{"live update", WaitTierLiveUpdate, 0, 10 * time.Second},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			apiTool := ApiToolVo{Name: "a", Path: "/a", WaitTier: testCase.waitTier}.ToDomain(waitLimits)

			request, buildError := apiTool.BuildRequest(NewToolArgumentsDomain(nil))

			require.NoError(t, buildError)
			assert.Equal(t, testCase.expectedResponseWait, request.ResponseWaitLimit)
			assert.Equal(t, testCase.expectedLiveUpdateWait, request.LiveUpdateWaitLimit)
		})
	}
}
