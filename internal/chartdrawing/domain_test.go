package chartdrawing

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

func aBrushDrawingWith(id int, anchorCount int) string {
	anchors := make([]string, 0, anchorCount)
	for index := range anchorCount {
		anchors = append(anchors, fmt.Sprintf(`{"openTime":"t%d","price":"60000.%06d"}`, index, index))
	}

	return fmt.Sprintf(
		`{"id":%d,"kind":"brush","source":"manual","color":"blue","lineWidth":2,"lineStyle":"solid","locked":false,"visible":true,"label":"<手畫> & 筆跡","anchors":[%s]}`,
		id, strings.Join(anchors, ","))
}

func TestChartDrawingBoardResponseDomain_SamplesOversizedBrushAndLeavesOtherDrawingsUntouched(t *testing.T) {
	trendLine := `{"id":1,"kind":"trendLine","source":"assistant","color":"red","anchors":[{"openTime":"t0","price":"61234.567890123456"},{"openTime":"t9","price":"65000"}]}`
	shortBrush := aBrushDrawingWith(2, 20)
	longBrush := aBrushDrawingWith(3, 150)

	raw := `{"market":"contract","symbol":"BTCUSDT","revision":7,"drawings":[` +
		trendLine + `,` + shortBrush + `,` + longBrush + `]}`

	condensed := NewChartDrawingBoardResponseDomain(raw).Condense()

	assert.Contains(t, condensed, `"label":"<手畫> & 筆跡"`, "must not HTML-escape")

	decoded := struct {
		Market   string `json:"market"`
		Symbol   string `json:"symbol"`
		Revision int    `json:"revision"`
		Drawings []struct {
			ID               int               `json:"id"`
			Kind             string            `json:"kind"`
			Source           string            `json:"source"`
			Color            string            `json:"color"`
			Anchors          []json.RawMessage `json:"anchors"`
			AnchorTotalCount *int              `json:"anchorTotalCount"`
		} `json:"drawings"`
	}{}
	require.NoError(t, json.Unmarshal([]byte(condensed), &decoded))

	assert.Equal(t, "contract", decoded.Market)
	assert.Equal(t, "BTCUSDT", decoded.Symbol)
	assert.Equal(t, 7, decoded.Revision)
	require.Len(t, decoded.Drawings, 3)

	// Trend line completely untouched.
	assert.Equal(t, 1, decoded.Drawings[0].ID)
	assert.Equal(t, "trendLine", decoded.Drawings[0].Kind)
	assert.Len(t, decoded.Drawings[0].Anchors, 2)
	assert.Nil(t, decoded.Drawings[0].AnchorTotalCount)
	assert.JSONEq(t, `{"openTime":"t0","price":"61234.567890123456"}`, string(decoded.Drawings[0].Anchors[0]))

	// Brush with 20 anchors untouched.
	assert.Equal(t, 2, decoded.Drawings[1].ID)
	assert.Len(t, decoded.Drawings[1].Anchors, 20)
	assert.Nil(t, decoded.Drawings[1].AnchorTotalCount)

	// Brush with 150 anchors sampled evenly to 20, first & last kept, metadata preserved.
	assert.Equal(t, 3, decoded.Drawings[2].ID)
	assert.Equal(t, "manual", decoded.Drawings[2].Source)
	assert.Equal(t, "blue", decoded.Drawings[2].Color)
	require.Len(t, decoded.Drawings[2].Anchors, 20)
	assert.JSONEq(t, `{"openTime":"t0","price":"60000.000000"}`, string(decoded.Drawings[2].Anchors[0]))
	assert.JSONEq(t, `{"openTime":"t149","price":"60000.000149"}`, string(decoded.Drawings[2].Anchors[19]))
	require.NotNil(t, decoded.Drawings[2].AnchorTotalCount)
	assert.Equal(t, 150, *decoded.Drawings[2].AnchorTotalCount)
}

func TestChartDrawingBoardResponseDomain_SamplesBrushAtLimitPlusOneKeepingBothEnds(t *testing.T) {
	raw := `{"market":"spot","symbol":"BTCUSDT","revision":2,"drawings":[` + aBrushDrawingWith(9, 21) + `]}`

	condensed := NewChartDrawingBoardResponseDomain(raw).Condense()

	decoded := struct {
		Drawings []struct {
			Anchors          []json.RawMessage `json:"anchors"`
			AnchorTotalCount *int              `json:"anchorTotalCount"`
		} `json:"drawings"`
	}{}
	require.NoError(t, json.Unmarshal([]byte(condensed), &decoded))
	require.Len(t, decoded.Drawings, 1)
	require.Len(t, decoded.Drawings[0].Anchors, 20)
	assert.JSONEq(t, `{"openTime":"t0","price":"60000.000000"}`, string(decoded.Drawings[0].Anchors[0]))
	assert.JSONEq(t, `{"openTime":"t20","price":"60000.000020"}`, string(decoded.Drawings[0].Anchors[19]))
	require.NotNil(t, decoded.Drawings[0].AnchorTotalCount)
	assert.Equal(t, 21, *decoded.Drawings[0].AnchorTotalCount)
}

func TestChartDrawingBoardResponseDomain_HandsBackUntouchedWhenNoBrushExceedsLimitOrUnrecognized(t *testing.T) {
	testCases := []struct {
		name    string
		content string
	}{
		{name: "empty board", content: `{"market":"spot","symbol":"BTCUSDT","revision":0,"drawings":[]}`},
		{name: "brush at exact limit", content: `{"market":"spot","symbol":"BTCUSDT","revision":1,"drawings":[` + aBrushDrawingWith(1, 20) + `]}`},
		{name: "non-brush with many anchors", content: `{"market":"spot","symbol":"BTCUSDT","revision":1,"drawings":[{"id":1,"kind":"rectangle","anchors":[1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21]}]}`},
		{name: "drawings that are not objects", content: `{"market":"spot","symbol":"BTCUSDT","revision":1,"drawings":[null,"brush",7]}`},
		{name: "missing drawings", content: `{"market":"spot","symbol":"BTCUSDT","revision":0}`},
		{name: "json array", content: `[]`},
		{name: "json null", content: `null`},
		{name: "plain text", content: `not json`},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			assert.Equal(t, testCase.content,
				NewChartDrawingBoardResponseDomain(testCase.content).Condense())
		})
	}
}

func TestChartDrawingBoardResponseDomain_IsCondensedOnlyWhenSucceeded(t *testing.T) {
	largePayload := `{"market":"spot","symbol":"BTCUSDT","revision":1,"drawings":[` + aBrushDrawingWith(1, 30) + `]}`
	tool := apitool.APIToolVo{
		Name: "board", Description: "繪圖板",
		Verb: apitool.RequestVerbRead, Path: "/d",
		Condense: func(content string) string {
			return NewChartDrawingBoardResponseDomain(content).Condense()
		},
	}.ToDomain(apitool.WaitLimitsVo{})

	succeeded := tool.Relay(apitool.TradingServiceResponseVo{
		Outcome: apitool.TradingServiceSucceeded, Content: largePayload})
	assert.Contains(t, succeeded.Content, `"anchorTotalCount":30`)

	refused := tool.Relay(apitool.TradingServiceResponseVo{
		Outcome: apitool.TradingServiceRefused, Content: largePayload})
	assert.Equal(t, largePayload, refused.Content)

	unrecognized := tool.Relay(apitool.TradingServiceResponseVo{
		Outcome: apitool.TradingServiceIdentityNotRecognized, Content: largePayload})
	assert.Equal(t, largePayload, unrecognized.Content)
}
