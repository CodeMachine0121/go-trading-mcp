package backtest

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

// aBacktestResultWith is a backtest result with that many equity points and trades, point
// and trade n carrying n so a test can see which ones were kept.
func aBacktestResultWith(equityPointCount int, closedTradeCount int, extraFields string) string {
	equityPoints := make([]string, 0, equityPointCount)
	for pointIndex := range equityPointCount {
		equityPoints = append(equityPoints, fmt.Sprintf(`{"openTime":"t%d","equity":"%d"}`, pointIndex, pointIndex))
	}

	closedTrades := make([]string, 0, closedTradeCount)
	for tradeIndex := range closedTradeCount {
		closedTrades = append(closedTrades, fmt.Sprintf(`{"profit":"%d"}`, tradeIndex))
	}

	return `{"symbol":"BTCUSDT","summary":{"finalEquity":"10123.456789012345678901","profitFactor":2.5}` +
		`,"closedTrades":[` + strings.Join(closedTrades, ",") + `]` +
		`,"equityCurve":[` + strings.Join(equityPoints, ",") + `]` + extraFields + `}`
}

type condensedBacktest struct {
	Summary                    json.RawMessage    `json:"summary"`
	EquityCurve                []json.RawMessage  `json:"equityCurve"`
	EquityCurvePointTotalCount *int               `json:"equityCurvePointTotalCount"`
	ClosedTrades               []json.RawMessage  `json:"closedTrades"`
	ClosedTradeTotalCount      *int               `json:"closedTradeTotalCount"`
	InSample                   *condensedBacktest `json:"inSample"`
	Validation                 *condensedBacktest `json:"validation"`
}

func condensedOf(t *testing.T, content string) condensedBacktest {
	t.Helper()

	condensed := condensedBacktest{}
	require.NoError(t, json.Unmarshal(
		[]byte(NewBacktestResultDomain(content).Condense()), &condensed))

	return condensed
}

func TestBacktestResultDomain_ALongEquityCurveIsSampledKeepingBothEnds(t *testing.T) {
	condensed := condensedOf(t, aBacktestResultWith(5000, 0, ""))

	require.Len(t, condensed.EquityCurve, 200)
	assert.JSONEq(t, `{"openTime":"t0","equity":"0"}`, string(condensed.EquityCurve[0]))
	assert.JSONEq(t, `{"openTime":"t4999","equity":"4999"}`, string(condensed.EquityCurve[199]))
	require.NotNil(t, condensed.EquityCurvePointTotalCount)
	assert.Equal(t, 5000, *condensed.EquityCurvePointTotalCount)
}

func TestBacktestResultDomain_AShortBacktestResultIsHandedOnExactlyAsItArrived(t *testing.T) {
	for _, content := range []string{
		aBacktestResultWith(200, 100, ""),
		aBacktestResultWith(3, 1, ""),
	} {
		assert.Equal(t, content, NewBacktestResultDomain(content).Condense())
	}
}

func TestBacktestResultDomain_OnlyTheMostRecentTradesAreKeptAndTheTotalIsSaid(t *testing.T) {
	condensed := condensedOf(t, aBacktestResultWith(10, 350, ""))

	require.Len(t, condensed.ClosedTrades, 100)
	assert.JSONEq(t, `{"profit":"250"}`, string(condensed.ClosedTrades[0]))
	assert.JSONEq(t, `{"profit":"349"}`, string(condensed.ClosedTrades[99]))
	require.NotNil(t, condensed.ClosedTradeTotalCount)
	assert.Equal(t, 350, *condensed.ClosedTradeTotalCount)
	assert.Nil(t, condensed.EquityCurvePointTotalCount)
}

// recordsNumbered is a list of that many deposits or purchases, each carrying its number and
// an exact decimal that a decoded figure would lose.
func recordsNumbered(count int) []string {
	records := make([]string, 0, count)
	for number := 1; number <= count; number++ {
		records = append(records, fmt.Sprintf(`{"number":%d,"amount":"5000.123456789012345678901"}`, number))
	}

	return records
}

func TestBacktestResultDomain_OnlyTheMostRecentDepositsAndPurchasesAreKeptAndTheTotalIsSaid(t *testing.T) {
	testCases := []struct {
		name             string
		depositCount     int
		orderCount       int
		firstKeptDeposit int
		firstKeptOrder   int
		addedTotals      map[string]string
	}{
		{name: "many purchases and few deposits", depositCount: 60, orderCount: 130,
			firstKeptDeposit: 1, firstKeptOrder: 31, addedTotals: map[string]string{"orderTotalCount": "130"}},
		{name: "exactly as many purchases as are kept", depositCount: 1, orderCount: 100,
			firstKeptDeposit: 1, firstKeptOrder: 1, addedTotals: map[string]string{}},
		{name: "many deposits", depositCount: 130, orderCount: 0,
			firstKeptDeposit: 31, firstKeptOrder: 1, addedTotals: map[string]string{"depositTotalCount": "130"}},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			deposits, orders := recordsNumbered(testCase.depositCount), recordsNumbered(testCase.orderCount)
			detail := struct {
				Result map[string]json.RawMessage `json:"result"`
			}{}
			require.NoError(t, json.Unmarshal([]byte(NewBacktestResultDomain(
				`{"id":40,"status":"succeeded","result":{"twr":0.1425,"deposits":[`+strings.Join(deposits, ",")+
					`],"orders":[`+strings.Join(orders, ",")+`]}}`).Condense()), &detail))

			assert.Equal(t, `[`+strings.Join(deposits[testCase.firstKeptDeposit-1:], ",")+`]`, string(detail.Result["deposits"]))
			assert.Equal(t, `[`+strings.Join(orders[testCase.firstKeptOrder-1:], ",")+`]`, string(detail.Result["orders"]))
			addedTotals := map[string]string{}
			for _, totalName := range []string{"depositTotalCount", "orderTotalCount", "closedTradeTotalCount"} {
				if total, isSaid := detail.Result[totalName]; isSaid {
					addedTotals[totalName] = string(total)
				}
			}
			assert.Equal(t, testCase.addedTotals, addedTotals)
		})
	}
}

func TestBacktestResultDomain_TheInSampleAndValidationPartsAreCondensedByTheSameRules(t *testing.T) {
	condensed := condensedOf(t, aBacktestResultWith(10, 1,
		`,"inSample":`+aBacktestResultWith(50, 1, "")+`,"validation":`+aBacktestResultWith(1000, 120, "")))

	require.NotNil(t, condensed.Validation)
	assert.Len(t, condensed.Validation.EquityCurve, 200)
	assert.Len(t, condensed.Validation.ClosedTrades, 100)
	require.NotNil(t, condensed.InSample)
	assert.Len(t, condensed.InSample.EquityCurve, 50)
	assert.Nil(t, condensed.InSample.EquityCurvePointTotalCount)
}

func TestBacktestResultDomain_TheReportCardIsNeverTouched(t *testing.T) {
	condensed := condensedOf(t, aBacktestResultWith(5000, 350, ""))

	assert.Equal(t, `{"finalEquity":"10123.456789012345678901","profitFactor":2.5}`, string(condensed.Summary))
}

func TestBacktestResultDomain_WhatIsNotABacktestResultIsHandedOnUntouched(t *testing.T) {
	for _, content := range []string{"已完成（交易服務沒有回傳內容）", "[1,2,3]", `{"message":"驗證起點必須落在期間之內"}`} {
		assert.Equal(t, content, NewBacktestResultDomain(content).Condense())
	}
}

func TestBacktestResultDomain_CondensingDoesNotEscapeWhatTheTradingServiceWrote(t *testing.T) {
	content := NewBacktestResultDomain(
		aBacktestResultWith(300, 0, `,"note":"<短線> & 合約"`)).Condense()

	assert.Contains(t, content, `"note":"<短線> & 合約"`)
}

type condensedRunDetail struct {
	ID     int                `json:"id"`
	Status string             `json:"status"`
	Result *condensedBacktest `json:"result"`
}

func condensedDetailOf(t *testing.T, content string) condensedRunDetail {
	t.Helper()

	detail := condensedRunDetail{}
	require.NoError(t, json.Unmarshal(
		[]byte(NewBacktestResultDomain(content).Condense()), &detail))

	return detail
}

func TestBacktestResultDomain_ABacktestRunDetailIsCondensedInsideItsResult(t *testing.T) {
	detail := condensedDetailOf(t, `{"id":40,"status":"succeeded","result":`+aBacktestResultWith(300, 1, "")+`}`)

	assert.Equal(t, 40, detail.ID)
	assert.Equal(t, "succeeded", detail.Status)
	require.NotNil(t, detail.Result)
	assert.Len(t, detail.Result.EquityCurve, 200)
	require.NotNil(t, detail.Result.EquityCurvePointTotalCount)
	assert.Equal(t, 300, *detail.Result.EquityCurvePointTotalCount)
}

func TestBacktestResultDomain_ABacktestRunDetailsPartsAreCondensedByTheSameRules(t *testing.T) {
	detail := condensedDetailOf(t, `{"id":40,"status":"succeeded","result":`+
		aBacktestResultWith(10, 1, `,"validation":`+aBacktestResultWith(1000, 1, ""))+`}`)

	require.NotNil(t, detail.Result)
	require.NotNil(t, detail.Result.Validation)
	assert.Len(t, detail.Result.Validation.EquityCurve, 200)
}

func TestBacktestResultDomain_ABacktestRunWithoutAResultIsHandedOnUntouched(t *testing.T) {
	for _, content := range []string{
		`{"id":40,"status":"running","progressPercent":40,"result":null}`,
		`{"id":41,"status":"queued"}`,
		`{"id":42,"status":"failed","failureReason":"超過時間上限","result":null}`,
	} {
		assert.Equal(t, content, NewBacktestResultDomain(content).Condense())
	}
}

func TestBacktestResultDomain_NestedBacktestResultCondensationPreservesExactDecimalsAndReturnsUntouchedWhenShort(t *testing.T) {
	shortNestedResult := aBacktestResultWith(50, 20,
		`,"inSample":`+aBacktestResultWith(30, 10, "")+`,"validation":`+aBacktestResultWith(40, 15, ""))
	shortNested := `{"id":40,"status":"succeeded","result":` + shortNestedResult + `}`
	content, hint := withoutReadingHint(t, NewBacktestResultDomain(shortNested).Condense())
	assert.NotEmpty(t, hint)
	assert.JSONEq(t, `{"id":40,"status":"succeeded"}`, content.runWithoutResult)
	assert.Equal(t, shortNestedResult, content.result)

	longNested := `{"id":41,"status":"succeeded","result":` +
		aBacktestResultWith(500, 200, `,"inSample":`+aBacktestResultWith(400, 150, "")+`,"validation":`+aBacktestResultWith(300, 120, "")) + `}`
	detail := condensedDetailOf(t, longNested)
	require.NotNil(t, detail.Result)
	assert.Len(t, detail.Result.EquityCurve, 200)
	assert.Len(t, detail.Result.ClosedTrades, 100)
	require.NotNil(t, detail.Result.InSample)
	assert.Len(t, detail.Result.InSample.EquityCurve, 200)
	assert.Len(t, detail.Result.InSample.ClosedTrades, 100)
	require.NotNil(t, detail.Result.Validation)
	assert.Len(t, detail.Result.Validation.EquityCurve, 200)
	assert.Len(t, detail.Result.Validation.ClosedTrades, 100)
	assert.Equal(t, `{"finalEquity":"10123.456789012345678901","profitFactor":2.5}`, string(detail.Result.Validation.Summary))
}

func TestBacktestResultDomain_CondensingLeavesEveryPartsBuyAndHoldBenchmarkAlone(t *testing.T) {
	benchmarked := func(totalReturnRate string, excessReturn string) string {
		return `{"symbol":"BTCUSDT","summary":{"totalReturnRate":0.15,"buyAndHoldTotalReturnRate":` + totalReturnRate +
			`,"buyAndHoldMaximumDrawdown":0.125,"excessReturn":` + excessReturn + `},"equityCurve":[` +
			strings.TrimSuffix(strings.Repeat(`{"equity":"1"},`, 300), ",") + `]`
	}
	testCases := []struct {
		name             string
		content          string
		expectedSummary  string
		expectedSegments []string
	}{
		{
			name: "a split backtest hands on the whole's, tuning part's and validation part's three figures exactly",
			content: benchmarked("0.2", "-0.05") +
				`,"inSample":` + benchmarked("0.1", "0.0333333333333333") + `}` +
				`,"validation":` + benchmarked("-0.25", "0.4") + `}}`,
			expectedSummary: `{"totalReturnRate":0.15,"buyAndHoldTotalReturnRate":0.2,"buyAndHoldMaximumDrawdown":0.125,"excessReturn":-0.05}`,
			expectedSegments: []string{
				`{"totalReturnRate":0.15,"buyAndHoldTotalReturnRate":0.1,"buyAndHoldMaximumDrawdown":0.125,"excessReturn":0.0333333333333333}`,
				`{"totalReturnRate":0.15,"buyAndHoldTotalReturnRate":-0.25,"buyAndHoldMaximumDrawdown":0.125,"excessReturn":0.4}`,
			},
		},
		{
			name:            "a report card stored before the benchmark is not given one",
			content:         aBacktestResultWith(300, 0, ""),
			expectedSummary: `{"finalEquity":"10123.456789012345678901","profitFactor":2.5}`,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			condensed := condensedOf(t, testCase.content)

			assert.Len(t, condensed.EquityCurve, 200)
			assert.Equal(t, testCase.expectedSummary, string(condensed.Summary))
			if len(testCase.expectedSegments) == 0 {
				assert.NotContains(t, string(condensed.Summary), "buyAndHold")
				assert.NotContains(t, string(condensed.Summary), "excessReturn")

				return
			}
			require.NotNil(t, condensed.InSample)
			require.NotNil(t, condensed.Validation)
			assert.Equal(t, testCase.expectedSegments[0], string(condensed.InSample.Summary))
			assert.Equal(t, testCase.expectedSegments[1], string(condensed.Validation.Summary))
		})
	}
}

func TestBacktestResultDomain_BacktestResultIsCondensedOnlyWhenSucceeded(t *testing.T) {
	largePayload := aBacktestResultWith(300, 0, "")
	tool := apitool.APIToolVo{
		Name: "backtest", Description: "重演",
		Verb: apitool.RequestVerbRead, Path: "/r",
		Condense: func(content string) string {
			return NewBacktestResultDomain(content).Condense()
		},
	}.ToDomain(apitool.WaitLimitsVo{})

	succeeded := tool.Relay(apitool.TradingServiceResponseVo{
		Outcome: apitool.TradingServiceSucceeded, Content: largePayload})
	assert.Contains(t, succeeded.Content, `"equityCurvePointTotalCount":300`)

	refused := tool.Relay(apitool.TradingServiceResponseVo{
		Outcome: apitool.TradingServiceRefused, Content: largePayload})
	assert.Equal(t, largePayload, refused.Content)

	unrecognized := tool.Relay(apitool.TradingServiceResponseVo{
		Outcome: apitool.TradingServiceIdentityNotRecognized, Content: largePayload})
	assert.Equal(t, largePayload, unrecognized.Content)
}
