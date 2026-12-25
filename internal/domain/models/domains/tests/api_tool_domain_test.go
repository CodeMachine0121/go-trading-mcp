package domains_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/domains"
	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/vo"
)

func argumentsOf(t *testing.T, filledIn map[string]any) domains.ToolArgumentsDomain {
	t.Helper()

	values := map[string]json.RawMessage{}
	for name, value := range filledIn {
		encodedValue, encodeError := json.Marshal(value)
		require.NoError(t, encodeError)
		values[name] = encodedValue
	}

	return domains.NewToolArgumentsDomain(values)
}

func TestBuildRequestPlacesEachValueWhereItsDeclarationSays(t *testing.T) {
	apiTool := domains.NewApiToolDomain(
		"trading_update_k_candle", "改一根 K 線", vo.RequestVerbReplace,
		"/k-candles/{symbol}/{openTime}",
		vo.NewToolParameterVo("symbol", vo.ToolParameterKindString, "交易標的", true, vo.ToolParameterInPath),
		vo.NewToolParameterVo("openTime", vo.ToolParameterKindString, "起始時間", true, vo.ToolParameterInPath),
		vo.NewToolParameterVo("interval", vo.ToolParameterKindString, "刻度", false, vo.ToolParameterInQuery),
		vo.NewToolParameterVo("close", vo.ToolParameterKindString, "收盤價", true, vo.ToolParameterInBody),
	)

	request, buildError := apiTool.BuildRequest(argumentsOf(t, map[string]any{
		"symbol":   "BTCUSDT",
		"openTime": "2026-08-28T09:00:00Z",
		"interval": "1h",
		"close":    "110",
	}))

	require.NoError(t, buildError)
	assert.Equal(t, vo.RequestVerbReplace, request.Verb)
	assert.Equal(t, "/k-candles/BTCUSDT/2026-08-28T09:00:00Z", request.Path)
	assert.Equal(t, map[string]string{"interval": "1h"}, request.Query)
	assert.JSONEq(t, `{"close":"110"}`, string(request.Body))
}

func TestBuildRequestEscapesAValueThatWouldOtherwiseNameSomethingElse(t *testing.T) {
	apiTool := domains.NewApiToolDomain(
		"trading_remove_from_watchlist", "移出觀察清單", vo.RequestVerbRemove, "/watchlist/{symbol}",
		vo.NewToolParameterVo("symbol", vo.ToolParameterKindString, "代號", true, vo.ToolParameterInPath),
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
	apiTool := domains.NewApiToolDomain(
		"trading_delete_strategy_script", "刪策略腳本", vo.RequestVerbRemove, "/strategy-scripts/{id}",
		vo.NewToolParameterVo("id", vo.ToolParameterKindString, "識別碼", true, vo.ToolParameterInPath),
	)
	for _, id := range []string{".", "..", "/", "a/b", "../watchlist"} {
		t.Run("Failure: "+id, func(t *testing.T) {
			_, buildError := apiTool.BuildRequest(argumentsOf(t, map[string]any{"id": id}))

			require.ErrorIs(t, buildError, domains.ErrPathValueNotAllowed)
			assert.EqualError(t, buildError, "放進網址的欄位不能是「.」或「..」，也不能含有「/」：id")
		})
	}
}

func TestBuildRequestLeavesOutBoxesThatWereNotFilledIn(t *testing.T) {
	apiTool := domains.NewApiToolDomain(
		"trading_list_k_candles", "查 K 線", vo.RequestVerbRead, "/k-candles",
		vo.NewToolParameterVo("symbol", vo.ToolParameterKindString, "交易標的", true, vo.ToolParameterInQuery),
		vo.NewToolParameterVo("interval", vo.ToolParameterKindString, "刻度", false, vo.ToolParameterInQuery),
	)

	request, buildError := apiTool.BuildRequest(argumentsOf(t, map[string]any{"symbol": "BTCUSDT"}))

	require.NoError(t, buildError)
	assert.Equal(t, map[string]string{"symbol": "BTCUSDT"}, request.Query)
}

func TestBuildRequestSendsNoContentsWhenNothingBelongsInside(t *testing.T) {
	apiTool := domains.NewApiToolDomain(
		"trading_list_trading_symbols", "列出交易標的", vo.RequestVerbRead, "/trading-symbols",
	)

	request, buildError := apiTool.BuildRequest(argumentsOf(t, map[string]any{}))

	require.NoError(t, buildError)
	assert.Nil(t, request.Body)
}

func TestBuildRequestNamesTheRequiredBoxThatWasLeftEmpty(t *testing.T) {
	apiTool := domains.NewApiToolDomain(
		"trading_sync_k_candle_history", "同步歷史", vo.RequestVerbSubmit, "/k-candles/history",
		vo.NewToolParameterVo("symbol", vo.ToolParameterKindString, "標的", true, vo.ToolParameterInBody),
		vo.NewToolParameterVo("lookbackDays", vo.ToolParameterKindInteger, "天數", true, vo.ToolParameterInBody),
	)

	_, buildError := apiTool.BuildRequest(argumentsOf(t, map[string]any{"symbol": "BTCUSDT"}))

	require.ErrorIs(t, buildError, domains.ErrRequiredArgumentMissing)
	assert.Contains(t, buildError.Error(), "lookbackDays")
}

func TestBuildRequestRefusesARequiredPathValueThatWouldLeaveTheAddressUnfinished(t *testing.T) {
	apiTool := domains.NewApiToolDomain(
		"trading_update_strategy_script", "改策略腳本", vo.RequestVerbReplace, "/strategy-scripts/{id}",
		vo.NewToolParameterVo("id", vo.ToolParameterKindString, "識別碼", true, vo.ToolParameterInPath),
		vo.NewToolParameterVo("name", vo.ToolParameterKindString, "名稱", true, vo.ToolParameterInBody),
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
				require.ErrorIs(t, buildError, domains.ErrRequiredArgumentMissing)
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
	apiTool := domains.NewApiToolDomain(
		"trading_get_strategy_script", "讀策略腳本", vo.RequestVerbRead, "/strategy-scripts/{id}",
		vo.NewToolParameterVo("id", vo.ToolParameterKindString, "識別碼", true, vo.ToolParameterInPath),
	)

	fromNumber, _ := apiTool.BuildRequest(argumentsOf(t, map[string]any{"id": 7}))
	fromText, _ := apiTool.BuildRequest(argumentsOf(t, map[string]any{"id": "7"}))

	assert.Equal(t, "/strategy-scripts/7", fromNumber.Path)
	assert.Equal(t, "/strategy-scripts/7", fromText.Path)
}

func TestWatchingSetsHowLongToStayOnTheLine(t *testing.T) {
	apiTool := domains.NewApiToolDomain(
		"trading_peek_live_k_candle", "看一眼", vo.RequestVerbRead, "/k-candles/live",
	).Watching(7_000_000_000)

	request, buildError := apiTool.BuildRequest(argumentsOf(t, map[string]any{}))

	require.NoError(t, buildError)
	assert.EqualValues(t, 7_000_000_000, request.LiveUpdateWaitLimit)
}

func TestToDefinitionDtoTellsTheAssistantEverythingItHasToKnowToChoose(t *testing.T) {
	apiTool := domains.NewApiToolDomain(
		"trading_add_to_watchlist", "加進觀察清單", vo.RequestVerbSubmit, "/watchlist",
		vo.NewToolParameterVo("symbol", vo.ToolParameterKindString, "代號", true, vo.ToolParameterInBody),
		vo.NewToolParameterVo("market", vo.ToolParameterKindString, "市場", false, vo.ToolParameterInBody),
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

func TestAReplayAbilityWaitsLongerAndCondensesOnlyWhatSucceeded(t *testing.T) {
	longContent := aReplayResultWith(500, 0, "")
	replay := domains.NewApiToolDomain(
		"trading_backtest_strategy_script", "重演", vo.RequestVerbSubmit, "/backtests",
	).Waiting(120 * time.Second).CondensedBy(func(content string) string {
		return domains.NewReplayResultDomain(content).ToCondensedContent()
	})

	request, buildError := replay.BuildRequest(argumentsOf(t, map[string]any{}))
	require.NoError(t, buildError)
	assert.Equal(t, 120*time.Second, request.ResponseWaitLimit)

	succeeded := replay.Relayed(vo.TradingServiceResponseVo{Outcome: vo.TradingServiceSucceeded, Content: longContent})
	assert.NotEqual(t, longContent, succeeded.Content)
	assert.Contains(t, succeeded.Content, `"equityCurvePointTotalCount":500`)

	refused := replay.Relayed(vo.TradingServiceResponseVo{Outcome: vo.TradingServiceRefused, Content: longContent})
	assert.Equal(t, longContent, refused.Content)
}

func TestAnOrdinaryAbilityNeitherWaitsLongerNorCondenses(t *testing.T) {
	longContent := aReplayResultWith(500, 0, "")
	ordinary := domains.NewApiToolDomain("trading_list_k_candles", "查 K 線", vo.RequestVerbRead, "/k-candles")

	request, buildError := ordinary.BuildRequest(argumentsOf(t, map[string]any{}))
	require.NoError(t, buildError)
	assert.Zero(t, request.ResponseWaitLimit)

	relayed := ordinary.Relayed(vo.TradingServiceResponseVo{Outcome: vo.TradingServiceSucceeded, Content: longContent})
	assert.Equal(t, longContent, relayed.Content)
}

func TestEveryCondensationKindCondensesOnlyWhenSucceeded(t *testing.T) {
	testCases := []struct {
		name               string
		tool               domains.ApiToolDomain
		largePayload       string
		expectedMarkerJson string
	}{
		{
			name: "replay result",
			tool: domains.NewApiToolDomain("replay", "重演", vo.RequestVerbRead, "/r").CondensedBy(func(content string) string {
				return domains.NewReplayResultDomain(content).ToCondensedContent()
			}),
			largePayload:       aReplayResultWith(300, 0, ""),
			expectedMarkerJson: `"equityCurvePointTotalCount":300`,
		},
		{
			name: "strategy script list",
			tool: domains.NewApiToolDomain("scripts", "清單", vo.RequestVerbRead, "/s").CondensedBy(func(content string) string {
				return domains.NewStrategyScriptListResponseDomain(content).ToCondensedContent()
			}),
			largePayload:       `{"mine":[{"id":1,"script":"package main"}],"adopted":[]}`,
			expectedMarkerJson: `"scriptOmitted":true`,
		},
		{
			name: "strategy bot runs",
			tool: domains.NewApiToolDomain("runs", "紀錄", vo.RequestVerbRead, "/b").CondensedBy(func(content string) string {
				return domains.NewStrategyBotRunsResponseDomain(content).ToCondensedContent()
			}),
			largePayload:       aBotRunsArrayWith(55),
			expectedMarkerJson: `"totalCount":55`,
		},
		{
			name: "k candle series",
			tool: domains.NewApiToolDomain("series", "序列", vo.RequestVerbRead, "/k").CondensedBy(func(content string) string {
				return domains.NewKCandleSeriesResponseDomain(content).ToCondensedContent()
			}),
			largePayload:       aKCandleSeriesWith(250),
			expectedMarkerJson: `"kCandleTotalCount":250`,
		},
		{
			name: "chart drawing board",
			tool: domains.NewApiToolDomain("board", "繪圖板", vo.RequestVerbRead, "/d").CondensedBy(func(content string) string {
				return domains.NewChartDrawingBoardResponseDomain(content).ToCondensedContent()
			}),
			largePayload:       `{"market":"spot","symbol":"BTCUSDT","revision":1,"drawings":[` + aBrushDrawingWith(1, 30) + `]}`,
			expectedMarkerJson: `"anchorTotalCount":30`,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			succeeded := testCase.tool.Relayed(vo.TradingServiceResponseVo{
				Outcome: vo.TradingServiceSucceeded, Content: testCase.largePayload})
			assert.Contains(t, succeeded.Content, testCase.expectedMarkerJson)

			refused := testCase.tool.Relayed(vo.TradingServiceResponseVo{
				Outcome: vo.TradingServiceRefused, Content: testCase.largePayload})
			assert.Equal(t, testCase.largePayload, refused.Content)

			unrecognized := testCase.tool.Relayed(vo.TradingServiceResponseVo{
				Outcome: vo.TradingServiceIdentityNotRecognized, Content: testCase.largePayload})
			assert.Equal(t, testCase.largePayload, unrecognized.Content)
		})
	}
}

func TestAnAbilityAnsweringWithARunExplainsOnlyFinishedSuccessfulAnswers(t *testing.T) {
	explained := domains.NewApiToolDomain("screening", "篩選", vo.RequestVerbRead, "/s").
		ExplainedOnceFinishedBy("通過不是買賣建議", "candidates")
	testCases := []struct {
		name     string
		outcome  vo.TradingServiceOutcome
		content  string
		expected string
	}{
		{name: "finished", outcome: vo.TradingServiceSucceeded,
			content:  `{"status":"succeeded","candidates":[1]}`,
			expected: `{"status":"succeeded","candidates":[1],"readingHint":"通過不是買賣建議"}`},
		{name: "running", outcome: vo.TradingServiceSucceeded,
			content: `{"status":"running","candidates":[1]}`, expected: `{"status":"running","candidates":[1]}`},
		{name: "not the shape it explains", outcome: vo.TradingServiceSucceeded,
			content: `[{"candidates":[1]}]`, expected: `[{"candidates":[1]}]`},
		{name: "refused", outcome: vo.TradingServiceRefused,
			content: `{"candidates":[1]}`, expected: `{"candidates":[1]}`},
		{name: "identity not recognised", outcome: vo.TradingServiceIdentityNotRecognized,
			content: `{"candidates":[1]}`, expected: `{"candidates":[1]}`},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			relayed := explained.Relayed(vo.TradingServiceResponseVo{Outcome: testCase.outcome, Content: testCase.content})

			assert.Equal(t, testCase.expected, relayed.Content)
		})
	}
}
