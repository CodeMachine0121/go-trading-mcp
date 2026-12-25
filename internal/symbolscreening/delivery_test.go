package symbolscreening

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool/apitooltest"
)

// newAssistant is offered the tools of this feature.
func newAssistant(t *testing.T) *apitooltest.Assistant {
	t.Helper()

	return apitooltest.NewAssistant(t, apitooltest.WaitLimits, func(server *mcp.Server, toolHandler *apitool.Handler) {
		Register(server, Deps{ToolHandler: toolHandler})
	})
}

// Screening profiles say their own trading mode, unchanged by trading strategies losing theirs.
func TestTools_AScreeningProfileStillSaysItsOwnTradingMode(t *testing.T) {
	assistant := newAssistant(t)
	for _, toolName := range []string{
		"trading_create_symbol_screening_profile", "trading_update_symbol_screening_profile",
	} {
		t.Run(toolName, func(t *testing.T) {
			tradingMode, isDeclared := assistant.Tool(t, toolName).Parameter("tradingMode")

			require.True(t, isDeclared)
			assert.Contains(t, tradingMode.Description, "longShort／longOnly／shortOnly")
		})
	}
}

func TestTools_BothScreeningProfileWritesSayTheScriptMustBeACalculationOne(t *testing.T) {
	assistant := newAssistant(t)
	for _, toolName := range []string{"trading_create_symbol_screening_profile", "trading_update_symbol_screening_profile"} {
		t.Run(toolName, func(t *testing.T) {
			strategyScriptID, _ := assistant.Tool(t, toolName).Parameter("strategyScriptId")

			assert.Contains(t, strategyScriptID.Description, "計算用策略腳本")
		})
	}
}

func TestTools_EveryScreeningToolAsksTheRightPlace(t *testing.T) {
	assistant := newAssistant(t)
	testCases := []struct {
		toolName     string
		arguments    map[string]string
		expectedVerb apitool.RequestVerb
		expectedPath string
	}{
		{"trading_list_symbol_screening_profiles", nil, apitool.RequestVerbRead, "/symbol-screening-profiles"},
		{"trading_get_symbol_screening_profile", map[string]string{"id": `"4"`}, apitool.RequestVerbRead,
			"/symbol-screening-profiles/4"},
		{"trading_create_symbol_screening_profile",
			map[string]string{"name": `"趨勢 V3"`, "strategyScriptId": `108`, "aggregationInterval": `"4h"`},
			apitool.RequestVerbSubmit, "/symbol-screening-profiles"},
		{"trading_update_symbol_screening_profile",
			map[string]string{"id": `"4"`, "name": `"趨勢 V3"`, "strategyScriptId": `108`, "aggregationInterval": `"4h"`},
			apitool.RequestVerbReplace, "/symbol-screening-profiles/4"},
		{"trading_delete_symbol_screening_profile", map[string]string{"id": `"4"`}, apitool.RequestVerbRemove,
			"/symbol-screening-profiles/4"},
		{"trading_submit_symbol_screening_run", map[string]string{"profileId": `4`, "symbols": `"XRPUSDT"`},
			apitool.RequestVerbSubmit, "/symbol-screening-runs"},
		{"trading_list_symbol_screening_runs", nil, apitool.RequestVerbRead, "/symbol-screening-runs"},
		{"trading_get_symbol_screening_run", map[string]string{"id": `"9"`}, apitool.RequestVerbRead,
			"/symbol-screening-runs/9"},
		{"trading_cancel_symbol_screening_run", map[string]string{"id": `"9"`}, apitool.RequestVerbSubmit,
			"/symbol-screening-runs/9/cancel"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.toolName, func(t *testing.T) {
			request, err := assistant.RequestOf(t, testCase.toolName, apitooltest.Arguments(testCase.arguments))

			require.NoError(t, err)
			assert.Equal(t, testCase.expectedVerb, request.Verb)
			assert.Equal(t, testCase.expectedPath, request.Path)
		})
	}
}

func TestTools_SubmittingAScreeningSendsThePastedListUntouched(t *testing.T) {
	assistant := newAssistant(t)
	twentySymbols := make([]string, 0, 20)
	for index := range 20 {
		twentySymbols = append(twentySymbols, fmt.Sprintf("COIN%dUSDT", index))
	}
	testCases := []struct {
		name   string
		pasted string
	}{
		{name: "case and a full-width comma", pasted: "xrpusdt，LINKUSDT"},
		{name: "exactly twenty", pasted: strings.Join(twentySymbols, ",")},
		{name: "a character the trading service refuses", pasted: "BTC-USDT"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			pastedJSON, _ := json.Marshal(testCase.pasted)

			request, err := assistant.RequestOf(t, "trading_submit_symbol_screening_run", apitooltest.Arguments(map[string]string{"profileId": `4`, "symbols": string(pastedJSON)}))

			require.NoError(t, err)
			sent := map[string]json.RawMessage{}
			require.NoError(t, json.Unmarshal(request.Body, &sent))
			sentSymbols := ""
			require.NoError(t, json.Unmarshal(sent["symbols"], &sentSymbols))
			assert.Equal(t, testCase.pasted, sentSymbols)
			assert.JSONEq(t, `4`, string(sent["profileId"]))
		})
	}
}

func TestTools_SubmittingAScreeningNeedsAProfileAndSymbols(t *testing.T) {
	assistant := newAssistant(t)
	tool := assistant.Tool(t, "trading_submit_symbol_screening_run")

	for _, requiredName := range []string{"profileId", "symbols"} {
		parameter, isDeclared := tool.Parameter(requiredName)
		require.True(t, isDeclared, requiredName)
		assert.True(t, parameter.IsRequired, requiredName)
	}
	for _, taught := range []string{"立刻回編號：說給使用者", "不要重送", "trading_get_symbol_screening_run"} {
		assert.Contains(t, tool.Description, taught)
	}
	assert.Contains(t, assistant.ParameterDescription(t, "trading_submit_symbol_screening_run", "symbols"), "照使用者貼的原樣")
}

func TestTools_LookingAtAScreeningCanWaitAWhile(t *testing.T) {
	assistant := newAssistant(t)
	testCases := []struct {
		name          string
		arguments     map[string]string
		expectedQuery map[string]string
	}{
		{name: "told to wait", arguments: map[string]string{"id": `"9"`, "waitSeconds": `30`},
			expectedQuery: map[string]string{"waitSeconds": "30"}},
		{name: "not told to wait", arguments: map[string]string{"id": `"9"`}, expectedQuery: map[string]string{}},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			request, err := assistant.RequestOf(t, "trading_get_symbol_screening_run", apitooltest.Arguments(testCase.arguments))

			require.NoError(t, err)
			assert.Equal(t, "/symbol-screening-runs/9", request.Path)
			if len(testCase.expectedQuery) == 0 {
				assert.Empty(t, request.Query)
			} else {
				assert.Equal(t, testCase.expectedQuery, request.Query)
			}
			assert.Equal(t, 300*time.Second, request.ResponseWaitLimit)
		})
	}
}

func TestTools_CreatingAProfileSendsOnlyWhatTheUserSaid(t *testing.T) {
	assistant := newAssistant(t)
	testCases := []struct {
		name                string
		arguments           map[string]string
		expectedFields      []string
		expectedHistoryDays string
	}{
		{name: "only the essentials",
			arguments:      map[string]string{"name": `"趨勢 V3"`, "strategyScriptId": `108`, "aggregationInterval": `"4h"`},
			expectedFields: []string{"aggregationInterval", "name", "strategyScriptId"}},
		{name: "history days equal to the default are still sent",
			expectedHistoryDays: `730`,
			arguments: map[string]string{"name": `"趨勢 V3"`, "strategyScriptId": `108`, "aggregationInterval": `"4h"`,
				"historyDays": `730`},
			expectedFields: []string{"aggregationInterval", "historyDays", "name", "strategyScriptId"}},
		{name: "a fifteen-minute interval is left for the trading service to refuse",
			arguments:      map[string]string{"name": `"太細"`, "strategyScriptId": `108`, "aggregationInterval": `"15m"`},
			expectedFields: []string{"aggregationInterval", "name", "strategyScriptId"}},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			request, err := assistant.RequestOf(t, "trading_create_symbol_screening_profile", apitooltest.Arguments(testCase.arguments))

			require.NoError(t, err)
			sent := map[string]json.RawMessage{}
			require.NoError(t, json.Unmarshal(request.Body, &sent))
			sentFields := []string{}
			for field := range sent {
				sentFields = append(sentFields, field)
			}
			assert.ElementsMatch(t, testCase.expectedFields, sentFields)
			if testCase.expectedHistoryDays != "" {
				assert.JSONEq(t, testCase.expectedHistoryDays, string(sent["historyDays"]))
			}
		})
	}
}

func TestTools_BothProfileWritesTakeTheSameParameters(t *testing.T) {
	assistant := newAssistant(t)
	createParameters := assistant.Tool(t, "trading_create_symbol_screening_profile").Parameters
	updateTool := assistant.Tool(t, "trading_update_symbol_screening_profile")

	for _, createParameter := range createParameters {
		updateParameter, isDeclared := updateTool.Parameter(createParameter.Name)
		require.True(t, isDeclared, createParameter.Name)
		assert.Equal(t, createParameter.IsRequired, updateParameter.IsRequired, createParameter.Name)
	}
	assert.Len(t, updateTool.Parameters, len(createParameters)+1)
	assert.Contains(t, updateTool.Description, "整份改寫")
}

const aFinishedScreeningReply = `{"id":9,"status":"succeeded","candidates":[{"symbol":"BTCUSDT","status":"passed"}]}`

func TestTools_LookingAtAScreeningTeachesHowToReadTheVerdicts(t *testing.T) {
	hint := newAssistant(t).ReadingHintOf(t, "trading_get_symbol_screening_run", aFinishedScreeningReply)

	for _, taught := range []string{
		"passed", "rejected", "unfinished", "cancelled", "basicCondition", "portability",
		"gapReductionDays", "最長空窗縮短了幾天", "recommendationRank 1 最值得考慮", "不是買賣建議", "無法完成，不是標的不好",
	} {
		assert.Contains(t, hint, taught)
	}
}

var symbolScreeningToolNames = []string{
	"trading_list_symbol_screening_profiles",
	"trading_get_symbol_screening_profile",
	"trading_create_symbol_screening_profile",
	"trading_update_symbol_screening_profile",
	"trading_delete_symbol_screening_profile",
	"trading_submit_symbol_screening_run",
	"trading_list_symbol_screening_runs",
	"trading_get_symbol_screening_run",
	"trading_cancel_symbol_screening_run",
}

func TestTools_EveryScreeningToolHandsBackWhatTheTradingServiceSaidWordForWord(t *testing.T) {
	assistant := newAssistant(t)
	testCases := []struct {
		name     string
		response apitool.TradingServiceResponseVo
	}{
		{name: "not an administrator", response: apitool.TradingServiceResponseVo{
			Outcome: apitool.TradingServiceRefused, Content: `{"message":"這是管理員功能"}`}},
		{name: "a symbol it cannot read", response: apitool.TradingServiceResponseVo{
			Outcome: apitool.TradingServiceRefused, Content: `{"message":"篩選的要求不正確: BTC-USDT 只能有英文字母與數字"}`}},
		{name: "an interval it cannot screen", response: apitool.TradingServiceResponseVo{
			Outcome: apitool.TradingServiceRefused, Content: `{"message":"篩選的要求不正確: 看盤間隔只能是每 4 小時或每天"}`}},
		{name: "a queued run", response: apitool.TradingServiceResponseVo{
			Outcome: apitool.TradingServiceSucceeded, Content: `{"id":9,"status":"queued","candidateCount":2}`}},
	}

	for _, toolName := range symbolScreeningToolNames {
		for _, testCase := range testCases {
			t.Run(toolName+" "+testCase.name, func(t *testing.T) {
				wanted := apitooltest.Reply{
					Content: testCase.response.Content, IsError: testCase.response.Outcome != apitool.TradingServiceSucceeded}

				assert.Equal(t, wanted, assistant.ReplyOf(t, toolName, testCase.response))
			})
		}
	}
}
