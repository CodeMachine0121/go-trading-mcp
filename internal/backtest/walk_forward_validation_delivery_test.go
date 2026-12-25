package backtest

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

const aWalkForwardValidation = `{"tuningStretchDays":180,"validationStretchDays":30,"selectionMetric":"maximumDrawdown"}`

func TestEveryBacktestCanSendAWalkForwardValidation(t *testing.T) {
	assistant := newAssistant(t)
	for _, abilityName := range backtestAbilityNames {
		t.Run(abilityName, func(t *testing.T) {
			box, isDeclared := assistant.Tool(t, abilityName).Parameter("walkForwardValidation")
			require.True(t, isDeclared)
			assert.False(t, box.IsRequired)
			assert.Equal(t, string(apitool.ToolParameterKindObject), box.Kind)
			assert.Contains(t, box.Description, "trading_get_backtest_run")

			walking, err := assistant.RequestOf(t, abilityName, backtestArgumentsWith(map[string]json.RawMessage{
				"parameterSweep":        json.RawMessage(aTwoAxisSweep),
				"walkForwardValidation": json.RawMessage(aWalkForwardValidation),
			}))

			require.NoError(t, err)
			sent := map[string]json.RawMessage{}
			require.NoError(t, json.Unmarshal(walking.Body, &sent))
			assert.JSONEq(t, aWalkForwardValidation, string(sent["walkForwardValidation"]))
			assert.JSONEq(t, aTwoAxisSweep, string(sent["parameterSweep"]))
		})
	}
}

const aWalkForwardReply = `{"id":43,"status":"succeeded","result":{"axes":[{"label":"槓桿"}],"windows":[]}}`

func TestLookingAtABacktestRunTeachesWalkForwardValidation(t *testing.T) {
	assistant := newAssistant(t)
	description := assistant.Tool(t, "trading_get_backtest_run").Description
	for _, taught := range []string{
		"須搭 parameterSweep", "不可給 validationStartTime",
		"tuningStretchDays", "validationStretchDays", "totalReturnRate", "maximumDrawdown", "winRate",
		"最多 24 窗格", "窗格數 × 格數也受掃描上限限制", "沒說兩段長度就先問",
	} {
		assert.Contains(t, description, taught)
	}

	hint := assistant.ReadingHintOf(t, "trading_get_backtest_run", aWalkForwardReply)
	assert.Contains(t, hint, "**回覆先講 walkForwardEfficiency 與 combinedValidationReturnRate**")
	assert.Contains(t, hint, "「無法計算」照實說")

	listing := assistant.Tool(t, "trading_list_backtest_runs").Description
	assert.Contains(t, listing, "walkForwardValidation")
}

func TestARefusedWalkForwardValidationReachesTheAssistantInTheTradingServicesOwnWords(t *testing.T) {
	assistant := newAssistant(t)
	refusal := `{"message":"walk-forward validation invalid: 滾動驗證最多 24 個窗格，這次是 25 個"}`

	for _, abilityName := range backtestAbilityNames {
		relayed := assistant.ReplyOf(t, abilityName, apitool.TradingServiceResponseVo{
			Outcome: apitool.TradingServiceRefused, Content: refusal,
		})

		assert.Equal(t, refusal, relayed.Content, abilityName)
	}
}

func TestAnAcceptedWalkForwardValidationRunReachesTheAssistantAsTheTradingServiceAnswered(t *testing.T) {
	assistant := newAssistant(t)
	accepted := `{"id":41,"kind":"spotScript","status":"queued","parameterSweep":{"axes":[{"label":"回測止損距離","values":["1","2"]}],"cellCount":2},` +
		`"walkForwardValidation":{"tuningStretchDays":180,"validationStretchDays":30,"selectionMetric":"totalReturnRate","windowCount":6,` +
		`"walkForwardEfficiency":null,"combinedValidationReturnRate":null}}`

	for _, abilityName := range backtestAbilityNames {
		relayed := assistant.ReplyOf(t, abilityName, apitool.TradingServiceResponseVo{
			Outcome: apitool.TradingServiceSucceeded, Content: accepted,
		})

		assert.Equal(t, accepted, relayed.Content, abilityName)
	}
}
