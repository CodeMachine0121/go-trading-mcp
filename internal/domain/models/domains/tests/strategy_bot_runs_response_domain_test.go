package domains_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/domains"
)

func aBotRunsArrayWith(count int) string {
	items := make([]string, 0, count)
	for index := range count {
		items = append(items, fmt.Sprintf(
			`{"runNumber":%d,"symbol":"BTCUSDT","suggestedStake":"100.123456789012345678","note":"<run> & %d"}`,
			count-index, index))
	}

	return "[" + strings.Join(items, ",") + "]"
}

func TestStrategyBotRunsCondensesArraysLongerThanFifty(t *testing.T) {
	for _, totalCount := range []int{51, 75} {
		t.Run(fmt.Sprintf("%d runs", totalCount), func(t *testing.T) {
			raw := aBotRunsArrayWith(totalCount)

			condensed := domains.NewStrategyBotRunsResponseDomain(raw).ToCondensedContent()

			assert.Contains(t, condensed, `"note":"<run> & 0"`, "must not HTML-escape raw entries")
			assert.Contains(t, condensed, `"suggestedStake":"100.123456789012345678"`)

			decoded := struct {
				Runs          []json.RawMessage `json:"runs"`
				TotalCount    int               `json:"totalCount"`
				ReturnedCount int               `json:"returnedCount"`
				Truncated     bool              `json:"truncated"`
				Hint          string            `json:"hint"`
			}{}
			require.NoError(t, json.Unmarshal([]byte(condensed), &decoded))

			require.Len(t, decoded.Runs, 50)
			assert.Equal(t, totalCount, decoded.TotalCount)
			assert.Equal(t, 50, decoded.ReturnedCount)
			assert.True(t, decoded.Truncated)
			assert.Equal(t, "僅回傳最新 50 筆執行紀錄；查看特定標的請帶 symbol 參數篩選", decoded.Hint)
			assert.Contains(t, string(decoded.Runs[0]), fmt.Sprintf(`"runNumber":%d`, totalCount))
			assert.Contains(t, string(decoded.Runs[49]), fmt.Sprintf(`"runNumber":%d`, totalCount-49))
		})
	}
}

func TestStrategyBotRunsHandsBackUntouchedWhenAtOrUnderLimitOrUnrecognized(t *testing.T) {
	testCases := []struct {
		name    string
		content string
	}{
		{name: "empty array", content: `[]`},
		{name: "single run", content: aBotRunsArrayWith(1)},
		{name: "exactly fifty runs", content: aBotRunsArrayWith(50)},
		{name: "json object", content: `{"runs":[]}`},
		{name: "json null", content: `null`},
		{name: "plain text", content: `not json`},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			assert.Equal(t, testCase.content,
				domains.NewStrategyBotRunsResponseDomain(testCase.content).ToCondensedContent())
		})
	}
}

func TestStrategyBotRunsAreCondensedOnlyWhenSucceeded(t *testing.T) {
	largePayload := aBotRunsArrayWith(55)
	tool := apitool.ApiToolVo{
		Name: "runs", Description: "紀錄",
		Verb: apitool.RequestVerbRead, Path: "/b",
		Condense: func(content string) string {
			return domains.NewStrategyBotRunsResponseDomain(content).ToCondensedContent()
		},
	}.ToDomain(apitool.WaitLimitsVo{})

	succeeded := tool.Relayed(apitool.TradingServiceResponseVo{
		Outcome: apitool.TradingServiceSucceeded, Content: largePayload})
	assert.Contains(t, succeeded.Content, `"totalCount":55`)

	refused := tool.Relayed(apitool.TradingServiceResponseVo{
		Outcome: apitool.TradingServiceRefused, Content: largePayload})
	assert.Equal(t, largePayload, refused.Content)

	unrecognized := tool.Relayed(apitool.TradingServiceResponseVo{
		Outcome: apitool.TradingServiceIdentityNotRecognized, Content: largePayload})
	assert.Equal(t, largePayload, unrecognized.Content)
}
