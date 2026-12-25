package chartdrawing

import (
	"fmt"
	"strings"
	"testing"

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

const horizontalLineSnappedToLow = `{"kind":"horizontalLine","anchors":[{"openTime":"2026-10-19T08:00:00Z","snapTo":"low"}],` +
	`"color":"red","lineWidth":2,"lineStyle":"dashed"}`

func TestTools_EveryChartDrawingToolAsksTheRightBoard(t *testing.T) {
	assistant := newAssistant(t)
	testCases := []struct {
		toolName      string
		arguments     map[string]string
		expectedVerb  apitool.RequestVerb
		expectedPath  string
		expectedQuery map[string]string
	}{
		{"trading_get_chart_drawings", map[string]string{"market": `"contract"`, "symbol": `"btcusdt"`},
			apitool.RequestVerbRead, "/users/me/chart-drawings/contract/btcusdt", map[string]string{}},
		{"trading_get_chart_drawings", map[string]string{"market": `"spot"`, "symbol": `"ETHUSDT"`},
			apitool.RequestVerbRead, "/users/me/chart-drawings/spot/ETHUSDT", map[string]string{}},
		{"trading_get_chart_drawings", map[string]string{"market": `"期貨"`, "symbol": `"BTCUSDT"`},
			apitool.RequestVerbRead, "/users/me/chart-drawings/%E6%9C%9F%E8%B2%A8/BTCUSDT", map[string]string{}},
		{"trading_add_chart_drawings",
			map[string]string{"market": `"contract"`, "symbol": `"BTCUSDT"`, "interval": `"1h"`,
				"drawings": "[" + horizontalLineSnappedToLow + "]"},
			apitool.RequestVerbSubmit, "/users/me/chart-drawings/contract/BTCUSDT/assistant-drawings", map[string]string{}},
		{"trading_remove_chart_drawings",
			map[string]string{"market": `"contract"`, "symbol": `"BTCUSDT"`, "ids": `"12"`},
			apitool.RequestVerbRemove, "/users/me/chart-drawings/contract/BTCUSDT/assistant-drawings",
			map[string]string{"ids": "12"}},
		{"trading_remove_chart_drawings",
			map[string]string{"market": `"spot"`, "symbol": `"BTCUSDT"`, "ids": `"12,15"`},
			apitool.RequestVerbRemove, "/users/me/chart-drawings/spot/BTCUSDT/assistant-drawings",
			map[string]string{"ids": "12,15"}},
		{"trading_remove_chart_drawings",
			map[string]string{"market": `"spot"`, "symbol": `"BTCUSDT"`},
			apitool.RequestVerbRemove, "/users/me/chart-drawings/spot/BTCUSDT/assistant-drawings", map[string]string{}},
	}

	for _, testCase := range testCases {
		t.Run(testCase.toolName+" "+testCase.expectedPath, func(t *testing.T) {
			request, err := assistant.RequestOf(t, testCase.toolName, apitooltest.Arguments(testCase.arguments))

			require.NoError(t, err)
			assert.Equal(t, testCase.expectedVerb, request.Verb)
			assert.Equal(t, testCase.expectedPath, request.Path)
			assert.Equal(t, testCase.expectedQuery, request.Query)
		})
	}
}

func TestTools_ReadingOrRemovingSendsNothingInTheContents(t *testing.T) {
	assistant := newAssistant(t)
	testCases := []struct {
		toolName  string
		arguments map[string]string
	}{
		{"trading_get_chart_drawings", map[string]string{"market": `"spot"`, "symbol": `"BTCUSDT"`}},
		{"trading_remove_chart_drawings", map[string]string{"market": `"spot"`, "symbol": `"BTCUSDT"`, "ids": `"12"`}},
	}

	for _, testCase := range testCases {
		t.Run(testCase.toolName, func(t *testing.T) {
			request, err := assistant.RequestOf(t, testCase.toolName, apitooltest.Arguments(testCase.arguments))

			require.NoError(t, err)
			assert.Nil(t, request.Body)
		})
	}
}

func TestTools_AddingDrawingsHandsTheIntervalAndEveryDrawingOverUntouched(t *testing.T) {
	assistant := newAssistant(t)
	twentyDrawings := make([]string, 0, 20)
	for index := range 20 {
		twentyDrawings = append(twentyDrawings, fmt.Sprintf(
			`{"kind":"verticalLine","anchors":[{"openTime":"2026-10-19T%02d:00:00Z","price":"61200.5"}]}`, index))
	}
	testCases := []struct {
		name     string
		interval string
		drawings string
	}{
		{name: "a horizontal line snapped to the low", interval: `"1h"`, drawings: "[" + horizontalLineSnappedToLow + "]"},
		{name: "twenty drawings at once", interval: `"1h"`, drawings: "[" + strings.Join(twentyDrawings, ",") + "]"},
		{name: "an anchor off the candle start the trading service will refuse", interval: `"1h"`,
			drawings: `[{"kind":"horizontalLine","anchors":[{"openTime":"2026-10-19T08:30:00Z","snapTo":"low"}]}]`},
		{name: "a brush the trading service will refuse", interval: `"1h"`,
			drawings: `[{"kind":"brush","anchors":[{"openTime":"2026-10-19T08:37:12Z","price":"61200.5"},` +
				`{"openTime":"2026-10-19T08:41:05Z","price":"61250"}]}]`},
		{name: "a trend line priced by number", interval: `"4h"`,
			drawings: `[{"kind":"trendLine","anchors":[{"openTime":"2026-10-18T00:00:00Z","price":60000},` +
				`{"openTime":"2026-10-19T04:00:00Z","price":"63000"}]}]`},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			request, err := assistant.RequestOf(t, "trading_add_chart_drawings", apitooltest.Arguments(
				map[string]string{"market": `"contract"`, "symbol": `"BTCUSDT"`,
					"interval": testCase.interval, "drawings": testCase.drawings}))

			require.NoError(t, err)
			assert.JSONEq(t, `{"interval":`+testCase.interval+`,"drawings":`+testCase.drawings+`}`, string(request.Body))
		})
	}
}

func TestTools_EveryChartDrawingToolNeedsItsRequiredParameters(t *testing.T) {
	assistant := newAssistant(t)
	testCases := []struct {
		toolName    string
		arguments   map[string]string
		missingName string
	}{
		{"trading_get_chart_drawings", map[string]string{"symbol": `"BTCUSDT"`}, "market"},
		{"trading_get_chart_drawings", map[string]string{"market": `"spot"`}, "symbol"},
		{"trading_add_chart_drawings",
			map[string]string{"market": `"spot"`, "symbol": `"BTCUSDT"`, "drawings": "[" + horizontalLineSnappedToLow + "]"},
			"interval"},
		{"trading_add_chart_drawings",
			map[string]string{"market": `"spot"`, "symbol": `"BTCUSDT"`, "interval": `"1h"`}, "drawings"},
		{"trading_remove_chart_drawings", map[string]string{"symbol": `"BTCUSDT"`}, "market"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.toolName+" without "+testCase.missingName, func(t *testing.T) {
			_, err := assistant.RequestOf(t, testCase.toolName, apitooltest.Arguments(testCase.arguments))

			require.ErrorIs(t, err, apitool.ErrRequiredArgumentMissing)
			assert.Contains(t, err.Error(), testCase.missingName)
		})
	}
}

func TestTools_RemovingNamesWhichDrawingsAsOptionalText(t *testing.T) {
	parameter, isDeclared := newAssistant(t).Tool(t, "trading_remove_chart_drawings").Parameter("ids")

	require.True(t, isDeclared)
	assert.False(t, parameter.IsRequired)
	assert.Equal(t, string(apitool.ToolParameterKindString), parameter.Kind)
	assert.Contains(t, parameter.Description, "逗號分隔")
}

func TestTools_ChartDrawingToolsTeachTheAssistantToDrawOnlyItsOwnLines(t *testing.T) {
	assistant := newAssistant(t)
	testCases := []struct {
		toolName string
		taught   []string
	}{
		{"trading_get_chart_drawings", []string{
			"畫線或移除前先讀一次", "assistant 的是助手畫的", "manual 的是使用者手畫的",
			"brush（奇異筆）是手畫曲線", "錨點時間不一定對得上 K 線",
		}},
		{"trading_add_chart_drawings", []string{
			"trading_get_k_candle_series", "trading_get_contract_k_candle_series", "以相同 interval 讀行情",
			"正好是已存在那根 K 線的起始時間", "價格優先用 snapTo",
			"一個不合就整批拒絕", "每板最多 200 個", "不必先問使用者", "回到網頁的看盤工作區",
			"奇異筆（brush）只能由使用者手畫",
		}},
		{"trading_remove_chart_drawings", []string{
			"不給就移除這份繪圖板上助手畫的全部", "整次拒絕", "使用者自己在網頁上刪",
		}},
	}

	for _, testCase := range testCases {
		t.Run(testCase.toolName, func(t *testing.T) {
			description := assistant.Tool(t, testCase.toolName).Description

			for _, phrase := range testCase.taught {
				assert.Contains(t, description, phrase)
			}
		})
	}
}

func TestTools_AddingDrawingsPointsOnlyAtSeriesThatHonourTheInterval(t *testing.T) {
	description := newAssistant(t).Tool(t, "trading_add_chart_drawings").Description

	for _, oneMinuteOnly := range []string{"trading_list_k_candles", "trading_list_contract_k_candles"} {
		assert.NotContains(t, description, oneMinuteOnly)
	}
}

func TestTools_AddingDrawingsSpellsOutEveryAllowedValue(t *testing.T) {
	tool := newAssistant(t).Tool(t, "trading_add_chart_drawings")
	intervalParameter, _ := tool.Parameter("interval")
	drawingsParameter, _ := tool.Parameter("drawings")

	for _, interval := range []string{"1m", "5m", "15m", "1h", "4h", "1d"} {
		assert.Contains(t, intervalParameter.Description, interval)
	}
	for _, allowed := range []string{
		"trendLine", "ray", "fibonacciRetracement", "rectangle", "dateAndPriceRange",
		"horizontalLine", "horizontalRay", "verticalLine", "各 2 個錨點", "各 1 個",
		"snapTo", "open／high／low／close", "price",
		"red", "orange", "yellow", "green", "teal", "cyan", "blue", "indigo", "purple", "pink", "gray", "silver",
		"1 到 4", "solid", "dashed", "dotted", "樣式可省略", "1 到 20 個",
	} {
		assert.Contains(t, drawingsParameter.Description, allowed)
	}
	assert.Equal(t, string(apitool.ToolParameterKindArray), drawingsParameter.Kind)
}

var chartDrawingToolNames = []string{
	"trading_get_chart_drawings",
	"trading_add_chart_drawings",
	"trading_remove_chart_drawings",
}

func TestTools_EveryChartDrawingToolNamesTheBoardByMarketAndSymbol(t *testing.T) {
	assistant := newAssistant(t)
	for _, toolName := range chartDrawingToolNames {
		t.Run(toolName, func(t *testing.T) {
			tool := assistant.Tool(t, toolName)

			for _, parameterName := range []string{"market", "symbol"} {
				parameter, isDeclared := tool.Parameter(parameterName)
				require.True(t, isDeclared, parameterName)
				assert.True(t, parameter.IsRequired, parameterName)
			}
			marketParameter, _ := tool.Parameter("market")
			assert.Contains(t, marketParameter.Description, "spot 或 contract")
		})
	}
}

func TestTools_ChartDrawingToolsWaitOnlyTheUsualTime(t *testing.T) {
	assistant := newAssistant(t)
	testCases := []struct {
		toolName  string
		arguments map[string]string
	}{
		{"trading_get_chart_drawings", map[string]string{"market": `"spot"`, "symbol": `"BTCUSDT"`}},
		{"trading_add_chart_drawings", map[string]string{"market": `"spot"`, "symbol": `"BTCUSDT"`,
			"interval": `"1h"`, "drawings": "[" + horizontalLineSnappedToLow + "]"}},
		{"trading_remove_chart_drawings", map[string]string{"market": `"spot"`, "symbol": `"BTCUSDT"`}},
	}

	for _, testCase := range testCases {
		t.Run(testCase.toolName, func(t *testing.T) {
			request, err := assistant.RequestOf(t, testCase.toolName, apitooltest.Arguments(testCase.arguments))

			require.NoError(t, err)
			assert.Zero(t, request.ResponseWaitLimit)
			assert.Zero(t, request.LiveUpdateWaitLimit)
		})
	}
}
