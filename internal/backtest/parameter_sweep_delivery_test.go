package backtest

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

const aTwoAxisSweep = `{"axes":[{"field":"strategyScriptParameter","strategyScriptParameterName":"均線週期","from":"10","to":"30","step":"10"},` +
	`{"field":"stopLossPercentage","values":["1","2"]}]}`

func TestTools_EveryBacktestCanSendAParameterSweep(t *testing.T) {
	assistant := newAssistant(t)
	for _, toolName := range backtestToolNames {
		t.Run(toolName, func(t *testing.T) {
			parameter, isDeclared := assistant.Tool(t, toolName).Parameter("parameterSweep")
			require.True(t, isDeclared)
			assert.False(t, parameter.IsRequired)
			assert.Equal(t, string(apitool.ToolParameterKindObject), parameter.Kind)
			assert.Contains(t, parameter.Description, "trading_get_backtest_run")

			swept, sweptError := assistant.RequestOf(t, toolName, backtestArgumentsWith(map[string]json.RawMessage{"parameterSweep": json.RawMessage(aTwoAxisSweep)}))
			single, singleError := assistant.RequestOf(t, toolName, backtestArgumentsWith(nil))

			require.NoError(t, sweptError)
			require.NoError(t, singleError)
			sent := map[string]json.RawMessage{}
			require.NoError(t, json.Unmarshal(swept.Body, &sent))
			assert.JSONEq(t, aTwoAxisSweep, string(sent["parameterSweep"]))
			assert.NotContains(t, string(single.Body), "parameterSweep")
			// Without a sweep the body carries exactly what the arguments gave, as before.
			sentSingle := map[string]json.RawMessage{}
			require.NoError(t, json.Unmarshal(single.Body, &sentSingle))
			delete(sent, "parameterSweep")
			assert.Equal(t, sent, sentSingle)
		})
	}
}

const aFinishedSweepReply = `{"id":42,"status":"succeeded","result":{"axes":[{"label":"槓桿","values":["2"]}],"cells":[{"values":["2"],"summary":{"winRate":0.5}}]}}`

func TestTools_LookingAtABacktestRunTeachesReadingASweepWithoutClaimingABest(t *testing.T) {
	assistant := newAssistant(t)
	hint := assistant.ReadingHintOf(t, "trading_get_backtest_run", aFinishedSweepReply)
	for _, taught := range []string{
		"系統只交矩陣，不挑最佳一組、不標高原", "描述哪一片附近的數字都還好",
		"只拿調參段挑參數、只拿驗證段判斷好壞",
		"矩陣沒有交易明細，要看完整成績單就用那組值單獨回測",
		"failedCells", "每種數字一張表", "表示當時還沒算，不是 0",
	} {
		assert.Contains(t, hint, taught)
	}

	description := assistant.Tool(t, "trading_get_backtest_run").Description
	for _, taught := range []string{
		"最多兩軸、預設 100 格，**送出前先算格數**",
		"stopLossPercentage", "takeProfitPercentage", "entryCostPercentage", "exitCostPercentage",
		"strategyScriptParameter", "signalSourceLabel", "leverage 與 slippagePercentage 只限合約",
	} {
		assert.Contains(t, description, taught)
	}

	listing := assistant.Tool(t, "trading_list_backtest_runs").Description
	assert.Contains(t, listing, "改看 parameterSweep")
}

func TestTools_ARefusedSweepReachesTheAssistantInTheTradingServicesOwnWords(t *testing.T) {
	assistant := newAssistant(t)
	refusal := `{"message":"parameter sweep invalid: 一次參數掃描最多 100 格，這次是 110 格"}`

	for _, toolName := range backtestToolNames {
		relayed := assistant.ReplyOf(t, toolName, apitool.TradingServiceResponseVo{
			Outcome: apitool.TradingServiceRefused, Content: refusal,
		})

		assert.Equal(t, refusal, relayed.Content, toolName)
	}
}

func TestTools_AnAcceptedSweepRunReachesTheAssistantAsTheTradingServiceAnswered(t *testing.T) {
	assistant := newAssistant(t)
	accepted := `{"id":40,"kind":"spotScript","status":"queued","parameterSweep":{"axes":[{"label":"均線週期","values":["10","20","30"]},` +
		`{"label":"回測止損距離","values":["1","2"]}],"cellCount":6}}`

	for _, toolName := range backtestToolNames {
		relayed := assistant.ReplyOf(t, toolName, apitool.TradingServiceResponseVo{
			Outcome: apitool.TradingServiceSucceeded, Content: accepted,
		})

		assert.Equal(t, accepted, relayed.Content, toolName)
	}
}
