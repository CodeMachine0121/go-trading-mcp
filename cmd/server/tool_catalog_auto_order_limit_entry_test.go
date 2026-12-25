package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/vo"
)

const entrySlippageToleranceBox = "autoOrderEntrySlippageTolerancePercentage"

var bothStrategyBotWrites = []string{"trading_create_strategy_bot", "trading_update_strategy_bot"}

func TestWritingAStrategyBotOffersAnOptionalEntrySlippageTolerance(t *testing.T) {
	for _, abilityName := range bothStrategyBotWrites {
		t.Run(abilityName, func(t *testing.T) {
			box, isDeclared := boxNamed(abilityNamed(t, abilityName), entrySlippageToleranceBox)

			require.True(t, isDeclared)
			assert.False(t, box.IsRequired)
			assert.Equal(t, string(vo.ToolParameterKindString), box.Kind)
		})
	}
}

func TestAGivenEntrySlippageToleranceTravelsAsGiven(t *testing.T) {
	for _, abilityName := range bothStrategyBotWrites {
		for _, givenTolerance := range []string{`"0.05"`, `"0"`} {
			t.Run(abilityName+" "+givenTolerance, func(t *testing.T) {
				request, buildError := apiToolNamed(t, abilityName).BuildRequest(
					aBotWriteForm(map[string]json.RawMessage{entrySlippageToleranceBox: json.RawMessage(givenTolerance)}))

				require.NoError(t, buildError)
				assert.Contains(t, string(request.Body), `"`+entrySlippageToleranceBox+`":`+givenTolerance)
			})
		}
	}
}

func TestAnUngivenEntrySlippageToleranceIsNotSentSoTheTradingServiceDefaultsOrKeepsIt(t *testing.T) {
	for _, abilityName := range bothStrategyBotWrites {
		t.Run(abilityName, func(t *testing.T) {
			request, buildError := apiToolNamed(t, abilityName).BuildRequest(aBotWriteForm(nil))

			require.NoError(t, buildError)
			assert.NotContains(t, string(request.Body), entrySlippageToleranceBox)
		})
	}
}

func TestTheEntrySlippageToleranceSaysWhatItMeansBeforeAnythingIsSent(t *testing.T) {
	box, _ := boxNamed(abilityNamed(t, "trading_create_strategy_bot"), entrySlippageToleranceBox)

	for _, phrase := range []string{
		"進場滑價容忍度", "0 到 5", "建立時預設 0.1",
		"參考價 ×（1 ± 容忍度 ÷ 100）",
		"最多等一個觸發間隔", "沒成交就撤單",
		"0 可能常常不成交",
		"平倉一律市價",
		"現貨無作用",
		"部分成交的那一份在進場單收尾前還沒有止損",
	} {
		assert.Contains(t, box.Description, phrase)
	}
}

func TestRewritingAStrategyBotSaysTheEntrySlippageToleranceIsKeptWhenNotGiven(t *testing.T) {
	description := abilityNamed(t, "trading_update_strategy_bot").Description

	assert.Contains(t, description, "整份改寫")
	assert.Contains(t, description, "**已停止的**策略機器人")
	assert.Contains(t, description, "在跑的先用 trading_stop_strategy_bot 停掉")
	assert.Contains(t, keptWhenLeftOutOf(t, description), "autoOrderEntrySlippageTolerancePercentage")
}

// keptWhenLeftOutOf is the one sentence naming what a rewrite keeps when it is not given.
func keptWhenLeftOutOf(t *testing.T, description string) string {
	t.Helper()

	_, afterwards, isSaid := strings.Cut(description, "**不給就保留原本的**：")
	require.True(t, isSaid)
	sentence, _, _ := strings.Cut(afterwards, "。")

	return sentence
}

func TestReadingABotsRoundsSaysHowEachAutoOrderEntryWent(t *testing.T) {
	canonical := abilityNamed(t, "trading_list_strategy_bot_runs").Description
	for _, phrase := range []string{
		"autoOrder（下單結果）",
		"pending", "partiallyDone（平倉已成、新倉沒開成）",
		"unfilled（進場單沒成交已撤單，不是失敗）", "notPlaced", "abandoned（送出前放棄）",
		"entryStatus：working、filled、partiallyFilled（其餘已撤單）、unfilled",
		"entrySlippagePercentage 正數表示對使用者不利",
		"protectionMissing 表示部位沒有掛上該有的止損或止盈",
	} {
		assert.Contains(t, canonical, phrase)
	}

	assert.Contains(t, abilityNamed(t, "trading_run_strategy_bot_now").Description, "trading_list_strategy_bot_runs")
}

func TestDeletingABotSaysWhatToDoWhileItsEntryOrderStillRests(t *testing.T) {
	description := abilityNamed(t, "trading_delete_strategy_bot").Description

	for _, phrase := range []string{
		"autoOrderEntryOutstanding",
		"使用者自己到網頁關掉自動下單",
		"等進場單撤掉",
		"不要重送",
	} {
		assert.Contains(t, description, phrase)
	}
}
