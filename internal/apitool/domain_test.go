package apitool

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func argumentsOf(t *testing.T, filledIn map[string]any) ToolArgumentsDomain {
	t.Helper()

	values := map[string]json.RawMessage{}
	for name, value := range filledIn {
		encodedValue, encodeError := json.Marshal(value)
		require.NoError(t, encodeError)
		values[name] = encodedValue
	}

	return NewToolArgumentsDomain(values)
}

func TestBuildRequestPlacesEachValueWhereItsDeclarationSays(t *testing.T) {
	apiTool := NewApiToolDomain(
		"trading_update_k_candle", "改一根 K 線", RequestVerbReplace,
		"/k-candles/{symbol}/{openTime}",
		NewToolParameterVo("symbol", ToolParameterKindString, "交易標的", true, ToolParameterInPath),
		NewToolParameterVo("openTime", ToolParameterKindString, "起始時間", true, ToolParameterInPath),
		NewToolParameterVo("interval", ToolParameterKindString, "刻度", false, ToolParameterInQuery),
		NewToolParameterVo("close", ToolParameterKindString, "收盤價", true, ToolParameterInBody),
	)

	request, buildError := apiTool.BuildRequest(argumentsOf(t, map[string]any{
		"symbol":   "BTCUSDT",
		"openTime": "2026-08-28T09:00:00Z",
		"interval": "1h",
		"close":    "110",
	}))

	require.NoError(t, buildError)
	assert.Equal(t, RequestVerbReplace, request.Verb)
	assert.Equal(t, "/k-candles/BTCUSDT/2026-08-28T09:00:00Z", request.Path)
	assert.Equal(t, map[string]string{"interval": "1h"}, request.Query)
	assert.JSONEq(t, `{"close":"110"}`, string(request.Body))
}

func TestBuildRequestEscapesAValueThatWouldOtherwiseNameSomethingElse(t *testing.T) {
	apiTool := NewApiToolDomain(
		"trading_remove_from_watchlist", "移出觀察清單", RequestVerbRemove, "/watchlist/{symbol}",
		NewToolParameterVo("symbol", ToolParameterKindString, "代號", true, ToolParameterInPath),
	)

	tests := []struct {
		name     string
		symbol   string
		wantPath string
	}{
		{name: "Success: a query and a fragment mark", symbol: "a?b#c", wantPath: "/watchlist/a%3Fb%23c"},
		{name: "Success: an escaped slash stays the text it is", symbol: "a%2Fb", wantPath: "/watchlist/a%252Fb"},
		{name: "Success: dots inside a value", symbol: "BRK.B", wantPath: "/watchlist/BRK.B"},
		{name: "Success: more dots than a parent folder", symbol: "...", wantPath: "/watchlist/..."},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request, buildError := apiTool.BuildRequest(argumentsOf(t, map[string]any{"symbol": tt.symbol}))

			require.NoError(t, buildError)
			assert.Equal(t, tt.wantPath, request.Path)
		})
	}
}

func TestBuildRequestRefusesAPathValueThatWouldNameSomethingElse(t *testing.T) {
	apiTool := NewApiToolDomain(
		"trading_delete_strategy_script", "刪策略腳本", RequestVerbRemove, "/strategy-scripts/{id}",
		NewToolParameterVo("id", ToolParameterKindString, "識別碼", true, ToolParameterInPath),
	)
	for _, id := range []string{".", "..", "/", "a/b", "../watchlist"} {
		t.Run("Failure: "+id, func(t *testing.T) {
			_, buildError := apiTool.BuildRequest(argumentsOf(t, map[string]any{"id": id}))

			require.ErrorIs(t, buildError, ErrPathValueNotAllowed)
			assert.EqualError(t, buildError, "放進網址的欄位不能是「.」或「..」，也不能含有「/」：id")
		})
	}
}

func TestBuildRequestLeavesOutBoxesThatWereNotFilledIn(t *testing.T) {
	apiTool := NewApiToolDomain(
		"trading_list_k_candles", "查 K 線", RequestVerbRead, "/k-candles",
		NewToolParameterVo("symbol", ToolParameterKindString, "交易標的", true, ToolParameterInQuery),
		NewToolParameterVo("interval", ToolParameterKindString, "刻度", false, ToolParameterInQuery),
	)

	request, buildError := apiTool.BuildRequest(argumentsOf(t, map[string]any{"symbol": "BTCUSDT"}))

	require.NoError(t, buildError)
	assert.Equal(t, map[string]string{"symbol": "BTCUSDT"}, request.Query)
}

func TestBuildRequestSendsNoContentsWhenNothingBelongsInside(t *testing.T) {
	apiTool := NewApiToolDomain(
		"trading_list_trading_symbols", "列出交易標的", RequestVerbRead, "/trading-symbols",
	)

	request, buildError := apiTool.BuildRequest(argumentsOf(t, map[string]any{}))

	require.NoError(t, buildError)
	assert.Nil(t, request.Body)
}

func TestBuildRequestNamesTheRequiredBoxThatWasLeftEmpty(t *testing.T) {
	apiTool := NewApiToolDomain(
		"trading_sync_k_candle_history", "同步歷史", RequestVerbSubmit, "/k-candles/history",
		NewToolParameterVo("symbol", ToolParameterKindString, "標的", true, ToolParameterInBody),
		NewToolParameterVo("lookbackDays", ToolParameterKindInteger, "天數", true, ToolParameterInBody),
	)

	_, buildError := apiTool.BuildRequest(argumentsOf(t, map[string]any{"symbol": "BTCUSDT"}))

	require.ErrorIs(t, buildError, ErrRequiredArgumentMissing)
	assert.Contains(t, buildError.Error(), "lookbackDays")
}

func TestBuildRequestRefusesARequiredPathValueThatWouldLeaveTheAddressUnfinished(t *testing.T) {
	apiTool := NewApiToolDomain(
		"trading_update_strategy_script", "改策略腳本", RequestVerbReplace, "/strategy-scripts/{id}",
		NewToolParameterVo("id", ToolParameterKindString, "識別碼", true, ToolParameterInPath),
		NewToolParameterVo("name", ToolParameterKindString, "名稱", true, ToolParameterInBody),
	)
	tests := []struct {
		name     string
		filledIn map[string]any
		wantPath string
		wantBody string
		wantErr  string
	}{
		{name: "Failure: a null path value", filledIn: map[string]any{"id": nil, "name": "a"}, wantErr: "必填欄位沒有填：id"},
		{name: "Failure: an empty path value", filledIn: map[string]any{"id": "", "name": "a"}, wantErr: "必填欄位沒有填：id"},
		{name: "Success: zero is a value", filledIn: map[string]any{"id": 0, "name": "a"},
			wantPath: "/strategy-scripts/0", wantBody: `{"name":"a"}`},
		{name: "Success: an empty value in the contents is for the trading service to judge", filledIn: map[string]any{"id": 7, "name": ""},
			wantPath: "/strategy-scripts/7", wantBody: `{"name":""}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request, buildError := apiTool.BuildRequest(argumentsOf(t, tt.filledIn))

			if tt.wantErr != "" {
				require.ErrorIs(t, buildError, ErrRequiredArgumentMissing)
				assert.Equal(t, tt.wantErr, buildError.Error())
				return
			}
			require.NoError(t, buildError)
			assert.Equal(t, tt.wantPath, request.Path)
			assert.Equal(t, tt.wantBody, string(request.Body))
		})
	}
}

func TestBuildRequestWritesNumbersAndTextIntoTheAddressTheSameWayTheyRead(t *testing.T) {
	apiTool := NewApiToolDomain(
		"trading_get_strategy_script", "讀策略腳本", RequestVerbRead, "/strategy-scripts/{id}",
		NewToolParameterVo("id", ToolParameterKindString, "識別碼", true, ToolParameterInPath),
	)

	fromNumber, _ := apiTool.BuildRequest(argumentsOf(t, map[string]any{"id": 7}))
	fromText, _ := apiTool.BuildRequest(argumentsOf(t, map[string]any{"id": "7"}))

	assert.Equal(t, "/strategy-scripts/7", fromNumber.Path)
	assert.Equal(t, "/strategy-scripts/7", fromText.Path)
}

func TestWatchingSetsHowLongToStayOnTheLine(t *testing.T) {
	apiTool := NewApiToolDomain(
		"trading_peek_live_k_candle", "看一眼", RequestVerbRead, "/k-candles/live",
	).Watching(7_000_000_000)

	request, buildError := apiTool.BuildRequest(argumentsOf(t, map[string]any{}))

	require.NoError(t, buildError)
	assert.EqualValues(t, 7_000_000_000, request.LiveUpdateWaitLimit)
}

func TestToDefinitionDtoTellsTheAssistantEverythingItHasToKnowToChoose(t *testing.T) {
	apiTool := NewApiToolDomain(
		"trading_add_to_watchlist", "加進觀察清單", RequestVerbSubmit, "/watchlist",
		NewToolParameterVo("symbol", ToolParameterKindString, "代號", true, ToolParameterInBody),
		NewToolParameterVo("market", ToolParameterKindString, "市場", false, ToolParameterInBody),
	)

	definitionDto := apiTool.ToDefinitionDto()

	assert.Equal(t, "trading_add_to_watchlist", definitionDto.Name)
	assert.Equal(t, "加進觀察清單", definitionDto.Description)
	assert.Len(t, definitionDto.Parameters, 2)
	assert.Equal(t, "symbol", definitionDto.Parameters[0].Name)
	assert.Equal(t, "string", definitionDto.Parameters[0].Kind)
	assert.Equal(t, "代號", definitionDto.Parameters[0].Description)
	assert.True(t, definitionDto.Parameters[0].IsRequired)
	assert.False(t, definitionDto.Parameters[1].IsRequired)
}

func TestAnAbilityAnsweringWithARunExplainsOnlyFinishedSuccessfulAnswers(t *testing.T) {
	explained := NewApiToolDomain("screening", "篩選", RequestVerbRead, "/s").
		ExplainedOnceFinishedBy("通過不是買賣建議", "candidates")
	testCases := []struct {
		name     string
		outcome  TradingServiceOutcome
		content  string
		expected string
	}{
		{name: "finished", outcome: TradingServiceSucceeded,
			content:  `{"status":"succeeded","candidates":[1]}`,
			expected: `{"status":"succeeded","candidates":[1],"readingHint":"通過不是買賣建議"}`},
		{name: "running", outcome: TradingServiceSucceeded,
			content: `{"status":"running","candidates":[1]}`, expected: `{"status":"running","candidates":[1]}`},
		{name: "not the shape it explains", outcome: TradingServiceSucceeded,
			content: `[{"candidates":[1]}]`, expected: `[{"candidates":[1]}]`},
		{name: "refused", outcome: TradingServiceRefused,
			content: `{"candidates":[1]}`, expected: `{"candidates":[1]}`},
		{name: "identity not recognised", outcome: TradingServiceIdentityNotRecognized,
			content: `{"candidates":[1]}`, expected: `{"candidates":[1]}`},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			relayed := explained.Relayed(TradingServiceResponseVo{Outcome: testCase.outcome, Content: testCase.content})

			assert.Equal(t, testCase.expected, relayed.Content)
		})
	}
}
