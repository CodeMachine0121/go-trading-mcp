package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool/apitooltest"
)

var chartDrawingAbilityNames = []string{
	"trading_get_chart_drawings",
	"trading_add_chart_drawings",
	"trading_remove_chart_drawings",
}

const horizontalLineSnappedToLow = `{"kind":"horizontalLine","anchors":[{"openTime":"2026-10-19T08:00:00Z","snapTo":"low"}],` +
	`"color":"red","lineWidth":2,"lineStyle":"dashed"}`

func TestEveryChartDrawingAbilityAsksTheRightBoard(t *testing.T) {
	assistant := newAssistant(t)
	testCases := []struct {
		abilityName   string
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
		t.Run(testCase.abilityName+" "+testCase.expectedPath, func(t *testing.T) {
			request, err := assistant.RequestOf(t, testCase.abilityName, apitooltest.Arguments(testCase.arguments))

			require.NoError(t, err)
			assert.Equal(t, testCase.expectedVerb, request.Verb)
			assert.Equal(t, testCase.expectedPath, request.Path)
			assert.Equal(t, testCase.expectedQuery, request.Query)
		})
	}
}

func TestReadingOrRemovingSendsNothingInTheContents(t *testing.T) {
	assistant := newAssistant(t)
	testCases := []struct {
		abilityName string
		arguments   map[string]string
	}{
		{"trading_get_chart_drawings", map[string]string{"market": `"spot"`, "symbol": `"BTCUSDT"`}},
		{"trading_remove_chart_drawings", map[string]string{"market": `"spot"`, "symbol": `"BTCUSDT"`, "ids": `"12"`}},
	}

	for _, testCase := range testCases {
		t.Run(testCase.abilityName, func(t *testing.T) {
			request, err := assistant.RequestOf(t, testCase.abilityName, apitooltest.Arguments(testCase.arguments))

			require.NoError(t, err)
			assert.Nil(t, request.Body)
		})
	}
}

func TestAddingDrawingsHandsTheIntervalAndEveryDrawingOverUntouched(t *testing.T) {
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

func TestEveryChartDrawingAbilityNeedsItsBoxesFilledIn(t *testing.T) {
	assistant := newAssistant(t)
	testCases := []struct {
		abilityName string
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
		t.Run(testCase.abilityName+" without "+testCase.missingName, func(t *testing.T) {
			_, err := assistant.RequestOf(t, testCase.abilityName, apitooltest.Arguments(testCase.arguments))

			require.ErrorIs(t, err, apitool.ErrRequiredArgumentMissing)
			assert.Contains(t, err.Error(), testCase.missingName)
		})
	}
}

func TestRemovingNamesWhichDrawingsAsOptionalText(t *testing.T) {
	box, isDeclared := newAssistant(t).Tool(t, "trading_remove_chart_drawings").Parameter("ids")

	require.True(t, isDeclared)
	assert.False(t, box.IsRequired)
	assert.Equal(t, string(apitool.ToolParameterKindString), box.Kind)
	assert.Contains(t, box.Description, "逗號分隔")
}

func TestNoAbilityCanRewriteAWholeChartDrawingBoard(t *testing.T) {
	for _, apiTool := range newAssistant(t).Tools() {
		arguments := map[string]string{}
		for _, parameter := range apiTool.Parameters {
			arguments[parameter.Name] = `"filled"`
		}

		request, err := apiTool.RequestFrom(t, apitooltest.Arguments(arguments))
		require.NoError(t, err, apiTool.Name)
		if !strings.HasPrefix(request.Path, "/users/me/chart-drawings/") {
			continue
		}

		isReadingTheBoard := request.Verb == apitool.RequestVerbRead && !strings.HasSuffix(request.Path, "/assistant-drawings")
		isTouchingAssistantDrawings := (request.Verb == apitool.RequestVerbSubmit || request.Verb == apitool.RequestVerbRemove) &&
			strings.HasSuffix(request.Path, "/assistant-drawings")
		assert.True(t, isReadingTheBoard || isTouchingAssistantDrawings,
			"外掛只能讀繪圖板、新增與移除助手繪圖：%s", apiTool.Name)
	}
}

func TestChartDrawingAbilitiesTeachTheAssistantToDrawOnlyItsOwnLines(t *testing.T) {
	assistant := newAssistant(t)
	testCases := []struct {
		abilityName string
		taught      []string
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
	assert.Contains(t, serverInstructions(t), "只能動助手畫的，使用者手畫的動不了")

	for _, testCase := range testCases {
		t.Run(testCase.abilityName, func(t *testing.T) {
			description := assistant.Tool(t, testCase.abilityName).Description

			for _, phrase := range testCase.taught {
				assert.Contains(t, description, phrase)
			}
		})
	}
}

func TestAddingDrawingsPointsOnlyAtSeriesThatHonourTheInterval(t *testing.T) {
	description := newAssistant(t).Tool(t, "trading_add_chart_drawings").Description

	for _, oneMinuteOnly := range []string{"trading_list_k_candles", "trading_list_contract_k_candles"} {
		assert.NotContains(t, description, oneMinuteOnly)
	}
}

func TestAddingDrawingsSpellsOutEveryAllowedValue(t *testing.T) {
	ability := newAssistant(t).Tool(t, "trading_add_chart_drawings")
	intervalBox, _ := ability.Parameter("interval")
	drawingsBox, _ := ability.Parameter("drawings")

	for _, interval := range []string{"1m", "5m", "15m", "1h", "4h", "1d"} {
		assert.Contains(t, intervalBox.Description, interval)
	}
	for _, allowed := range []string{
		"trendLine", "ray", "fibonacciRetracement", "rectangle", "dateAndPriceRange",
		"horizontalLine", "horizontalRay", "verticalLine", "各 2 個錨點", "各 1 個",
		"snapTo", "open／high／low／close", "price",
		"red", "orange", "yellow", "green", "teal", "cyan", "blue", "indigo", "purple", "pink", "gray", "silver",
		"1 到 4", "solid", "dashed", "dotted", "樣式可省略", "1 到 20 個",
	} {
		assert.Contains(t, drawingsBox.Description, allowed)
	}
	assert.Equal(t, string(apitool.ToolParameterKindArray), drawingsBox.Kind)
}

func TestEveryChartDrawingAbilityNamesTheBoardByMarketAndSymbol(t *testing.T) {
	assistant := newAssistant(t)
	for _, abilityName := range chartDrawingAbilityNames {
		t.Run(abilityName, func(t *testing.T) {
			ability := assistant.Tool(t, abilityName)

			for _, boxName := range []string{"market", "symbol"} {
				box, isDeclared := ability.Parameter(boxName)
				require.True(t, isDeclared, boxName)
				assert.True(t, box.IsRequired, boxName)
			}
			marketBox, _ := ability.Parameter("market")
			assert.Contains(t, marketBox.Description, "spot 或 contract")
		})
	}
}

func TestChartDrawingAbilitiesWaitOnlyTheUsualTime(t *testing.T) {
	assistant := newAssistant(t)
	testCases := []struct {
		abilityName string
		arguments   map[string]string
	}{
		{"trading_get_chart_drawings", map[string]string{"market": `"spot"`, "symbol": `"BTCUSDT"`}},
		{"trading_add_chart_drawings", map[string]string{"market": `"spot"`, "symbol": `"BTCUSDT"`,
			"interval": `"1h"`, "drawings": "[" + horizontalLineSnappedToLow + "]"}},
		{"trading_remove_chart_drawings", map[string]string{"market": `"spot"`, "symbol": `"BTCUSDT"`}},
	}

	for _, testCase := range testCases {
		t.Run(testCase.abilityName, func(t *testing.T) {
			request, err := assistant.RequestOf(t, testCase.abilityName, apitooltest.Arguments(testCase.arguments))

			require.NoError(t, err)
			assert.Zero(t, request.ResponseWaitLimit)
			assert.Zero(t, request.LiveUpdateWaitLimit)
		})
	}
}
