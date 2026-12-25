package kcandle

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

func aKCandleSeriesWith(count int) string {
	candles := make([]string, 0, count)
	for index := range count {
		candles = append(candles, fmt.Sprintf(
			`{"openTime":"t%d","open":"100.123456789012345678","close":"%d","markClose":"%d.5","indexClose":null,"premiumIndexClose":null}`,
			index, index, index))
	}

	return `{"symbol":"BTCUSDT","interval":"1h","note":"<K線> & 合約","kCandles":[` + strings.Join(candles, ",") + `]}`
}

func TestKCandleSeriesResponseDomain_KeepsLatestTwoHundredContiguousCandles(t *testing.T) {
	for _, totalCount := range []int{201, 320} {
		t.Run(fmt.Sprintf("%d candles", totalCount), func(t *testing.T) {
			raw := aKCandleSeriesWith(totalCount)

			condensed := NewKCandleSeriesResponseDomain(raw).Condense()

			assert.Contains(t, condensed, `"note":"<K線> & 合約"`, "must not HTML-escape")
			assert.Contains(t, condensed, `"open":"100.123456789012345678"`)
			assert.Contains(t, condensed, `"indexClose":null`)

			decoded := struct {
				Symbol               string            `json:"symbol"`
				Interval             string            `json:"interval"`
				KCandles             []json.RawMessage `json:"kCandles"`
				KCandleTotalCount    int               `json:"kCandleTotalCount"`
				KCandleReturnedCount int               `json:"kCandleReturnedCount"`
				KCandlesTruncated    bool              `json:"kCandlesTruncated"`
				Hint                 string            `json:"hint"`
			}{}
			require.NoError(t, json.Unmarshal([]byte(condensed), &decoded))

			assert.Equal(t, "BTCUSDT", decoded.Symbol)
			assert.Equal(t, "1h", decoded.Interval)
			require.Len(t, decoded.KCandles, 200)
			assert.Equal(t, totalCount, decoded.KCandleTotalCount)
			assert.Equal(t, 200, decoded.KCandleReturnedCount)
			assert.True(t, decoded.KCandlesTruncated)
			assert.Equal(t,
				"K 線序列超過 200 根，僅保留最新 200 根；需要更早區間請縮小 startTime／endTime 或改用較粗的 interval",
				decoded.Hint)
			firstKept := totalCount - 200
			lastKept := totalCount - 1
			assert.JSONEq(t,
				fmt.Sprintf(`{"openTime":"t%d","open":"100.123456789012345678","close":"%d","markClose":"%d.5","indexClose":null,"premiumIndexClose":null}`, firstKept, firstKept, firstKept),
				string(decoded.KCandles[0]))
			assert.JSONEq(t,
				fmt.Sprintf(`{"openTime":"t%d","open":"100.123456789012345678","close":"%d","markClose":"%d.5","indexClose":null,"premiumIndexClose":null}`, lastKept, lastKept, lastKept),
				string(decoded.KCandles[199]))
		})
	}
}

func TestKCandleSeriesResponseDomain_HandsBackUntouchedWhenAtOrUnderLimitOrUnrecognized(t *testing.T) {
	testCases := []struct {
		name    string
		content string
	}{
		{name: "empty series", content: aKCandleSeriesWith(0)},
		{name: "exactly two hundred", content: aKCandleSeriesWith(200)},
		{name: "missing kCandles", content: `{"symbol":"BTCUSDT","interval":"1h"}`},
		{name: "non-array kCandles", content: `{"symbol":"BTCUSDT","kCandles":null}`},
		{name: "json array", content: `[1,2,3]`},
		{name: "json null", content: `null`},
		{name: "plain text", content: `not json`},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			assert.Equal(t, testCase.content,
				NewKCandleSeriesResponseDomain(testCase.content).Condense())
		})
	}
}

func TestKCandleSeriesResponseDomain_IsCondensedOnlyWhenSucceeded(t *testing.T) {
	largePayload := aKCandleSeriesWith(250)
	tool := apitool.APIToolVo{
		Name: "series", Description: "序列",
		Verb: apitool.RequestVerbRead, Path: "/k",
		Condense: func(content string) string {
			return NewKCandleSeriesResponseDomain(content).Condense()
		},
	}.ToDomain(apitool.WaitLimitsVo{})

	succeeded := tool.Relay(apitool.TradingServiceResponseVo{
		Outcome: apitool.TradingServiceSucceeded, Content: largePayload})
	assert.Contains(t, succeeded.Content, `"kCandleTotalCount":250`)

	refused := tool.Relay(apitool.TradingServiceResponseVo{
		Outcome: apitool.TradingServiceRefused, Content: largePayload})
	assert.Equal(t, largePayload, refused.Content)

	unrecognized := tool.Relay(apitool.TradingServiceResponseVo{
		Outcome: apitool.TradingServiceIdentityNotRecognized, Content: largePayload})
	assert.Equal(t, largePayload, unrecognized.Content)
}
