package domains_test

import (
	"encoding/json"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/domains"
)

// explainedRun is a run's detail with its guide taken out: what is left must be what the
// trading service wrote.
type explainedRun struct {
	runWithoutResult string
	result           string
}

func withoutReadingHint(t *testing.T, content string) (explainedRun, string) {
	t.Helper()

	fields := map[string]json.RawMessage{}
	require.NoError(t, json.Unmarshal([]byte(content), &fields))
	result := string(fields["result"])
	delete(fields, "result")
	assert.NotContains(t, fields, "readingHint")
	runWithoutResult, encodeError := json.Marshal(fields)
	require.NoError(t, encodeError)

	explained := struct {
		ReadingHint string `json:"readingHint"`
	}{}
	require.NoError(t, json.Unmarshal([]byte(result), &explained))
	buffer, encodeError := json.Marshal(explained.ReadingHint)
	require.NoError(t, encodeError)
	hintSuffix := `,"readingHint":` + string(buffer) + `}`
	require.Truef(t, len(result) > len(hintSuffix) && result[len(result)-len(hintSuffix):] == hintSuffix,
		"讀法提示必須是成績單的最後一個欄位：%s", result)

	return explainedRun{
		runWithoutResult: string(runWithoutResult),
		result:           result[:len(result)-len(hintSuffix)] + "}",
	}, explained.ReadingHint
}

func TestEachKindOfReplayResultCarriesItsOwnGuide(t *testing.T) {
	testCases := []struct {
		name        string
		content     string
		contains    []string
		notContains []string
	}{
		{
			name:     "an ordinary spot report",
			content:  `{"summary":{"excessReturn":0.1}}`,
			contains: []string{"先看 excessReturn", "只拿 validation 判斷好壞", "**null 是不適用，不是 0**"},
			notContains: []string{"liquidationExitCount", "totalFundingFee", "blockedOpeningCount",
				"twr", "symbolResults", "現金股利"},
		},
		{
			name:    "a Smart DCA leads with the returns that leave deposits out",
			content: `{"summary":{"totalReturnRate":0.1425},"twr":0.1425,"xirr":null,"dcaBaselineComparison":{}}`,
			contains: []string{"**回覆先講 twr、xirr 與 dcaBaselineComparison**",
				"不要拿 finalEquity 除以 totalDepositedCapital", "**null 是算不出來，不是 0**",
				"costReductionPct", "excessShares", "forceDeployAtPeriodEnd",
				"股票分割已還原", "**現金股利沒有還原**"},
			notContains: []string{"symbolResults", "correlationMatrix", "stopLossExitCount"},
		},
		{
			name:    "a portfolio is an ordinary report about several symbols",
			content: `{"summary":{"excessReturn":0.1},"symbolResults":[{"symbol":"0050"}],"correlationMatrix":[[1]]}`,
			contains: []string{"先看 excessReturn", "**null 是不適用，不是 0**",
				"correlationMatrix 的列與欄照 portfolio.symbols 的順序", "各標的成績在 symbolResults", "totalTradeCount",
				"股票分割已還原", "**現金股利沒有還原**"},
			notContains: []string{"twr", "xirr", "dcaBaselineComparison"},
		},
		{
			name:    "a portfolio of Smart DCA compares the first day symbol by symbol",
			content: `{"summary":{"excessReturn":0.1},"twr":0.1,"dcaBaselineComparison":null,"symbolResults":[{"symbol":"0050"}]}`,
			contains: []string{"**回覆先講 twr、xirr 與 dcaBaselineComparison**",
				"correlationMatrix 的列與欄照 portfolio.symbols 的順序",
				"合計的 dcaBaselineComparison 一定是 null", "請逐標的讀 symbolResults 裡的那一份",
				"股票分割已還原", "**現金股利沒有還原**"},
			notContains: []string{"stopLossExitCount"},
		},
		{
			name:    "a contract report also explains its account",
			content: `{"summary":{"excessReturn":0.1,"liquidationExitCount":0}}`,
			contains: []string{"先看 excessReturn", "只拿 validation 判斷好壞", "**null 是不適用，不是 0**",
				"liquidationExitCount", "totalFundingFee", "blockedOpeningCount（被交易規格擋下的開倉）"},
		},
		{
			name:        "a laid-out parameter sweep",
			content:     `{"axes":[],"cellCount":1,"segments":{"whole":{}},"failedCells":[]}`,
			contains:    []string{"系統只交矩陣，不挑最佳一組", "描述哪一片附近的數字都還好", "null 是失敗格"},
			notContains: []string{"excessReturn", "walkForwardEfficiency"},
		},
		{
			name:        "a laid-out walk-forward validation",
			content:     `{"axes":[],"windowCount":0,"windows":[]}`,
			contains:    []string{"先講 walkForwardEfficiency 與 combinedValidationReturnRate", "不是 0"},
			notContains: []string{"excessReturn", "segments"},
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			hint, isRecognised := domains.NewReplayReadingHintDomain([]byte(testCase.content)).Hint()

			require.True(t, isRecognised)
			for _, expected := range testCase.contains {
				assert.Contains(t, hint, expected)
			}
			for _, unexpected := range testCase.notContains {
				assert.NotContains(t, hint, unexpected)
			}
			assert.LessOrEqual(t, utf8.RuneCountInString(hint), 1000)
		})
	}
}

func TestAResultItDoesNotRecogniseHasNoGuide(t *testing.T) {
	for _, content := range []string{
		`null`, `[]`, `"done"`, `not json`, `{"symbol":"BTCUSDT"}`, `{"summary":null}`,
		`{"axes":[],"cells":[]}`, `{"windows":"later"}`,
	} {
		_, isRecognised := domains.NewReplayReadingHintDomain([]byte(content)).Hint()

		assert.False(t, isRecognised, content)
	}
}

func TestABacktestRunThatIsNotFinishedOrNotRecognisedIsHandedOnWithoutAGuide(t *testing.T) {
	testCases := []struct {
		name    string
		content string
	}{
		{name: "still running with figures so far", content: `{"id":1,"status":"running","result":{"summary":{"excessReturn":0.1}}}`},
		{name: "still queued with figures", content: `{"id":1,"status":"queued","result":{"summary":{"excessReturn":0.1}}}`},
		{name: "a matrix that cannot be laid out", content: `{"id":1,"status":"succeeded","result":{"axes":[{"values":["1"]}],"cells":[]}}`},
		{name: "an unknown result", content: `{"id":1,"status":"succeeded","result":{"note":"新格式"}}`},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			assert.Equal(t, testCase.content, domains.NewReplayResultDomain(testCase.content).ToCondensedContent())
		})
	}
}

func TestOnlyTheWholeResultCarriesTheGuide(t *testing.T) {
	content := domains.NewReplayResultDomain(`{"id":1,"status":"succeeded","result":` +
		aReplayResultWith(500, 1, `,"inSample":`+aReplayResultWith(500, 1, "")+`,"validation":`+aReplayResultWith(500, 1, "")) + `}`).
		ToCondensedContent()

	detail := struct {
		Result map[string]json.RawMessage `json:"result"`
	}{}
	require.NoError(t, json.Unmarshal([]byte(content), &detail))
	assert.Contains(t, detail.Result, "readingHint")
	assert.NotContains(t, string(detail.Result["inSample"]), "readingHint")
	assert.NotContains(t, string(detail.Result["validation"]), "readingHint")
}
