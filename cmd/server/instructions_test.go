package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func serverInstructions(t *testing.T) string {
	t.Helper()

	return assistantSessionOn(t, assembledConnector(t)).InitializeResult().Instructions
}

func TestTheConnectorInstructionsKeepBinanceTradingKeysAndAutoOrderOnTheWeb(t *testing.T) {
	assistantSession := assistantSessionOn(t, assembledConnector(t))

	instructions := assistantSession.InitializeResult().Instructions
	for _, phrase := range []string{
		"幣安金鑰與自動下單開關**只能由使用者自己在網頁上做**",
		"**絕不要請使用者把 API Key 或 Secret Key 貼進對話**，他貼了也不要複述、不要轉送",
		"合約機器人開著自動下單時，**會真的在使用者的幣安帳戶上開倉與平倉**",
	} {
		assert.Contains(t, instructions, phrase)
	}
	assert.NotContains(t, instructions, "還不會下單")
}

func TestTheConnectorInstructionsSayItDrawsOnlyAssistantLines(t *testing.T) {
	assistantSession := assistantSessionOn(t, assembledConnector(t))

	instructions := assistantSession.InitializeResult().Instructions
	for _, phrase := range []string{
		"在使用者的 K 線圖上畫線",
		"只能動助手畫的",
		"使用者手畫的動不了",
	} {
		assert.Contains(t, instructions, phrase)
	}
}

func TestTheConnectorInstructionsNeverTellAnAssistantToBlindlyResendATimedOutAsk(t *testing.T) {
	assistantSession := assistantSessionOn(t, assembledConnector(t))

	instructions := assistantSession.InitializeResult().Instructions
	for _, phrase := range []string{
		"等待交易服務回覆逾時",
		"可能仍在處理",
		"絕不要原樣重送",
		"先用讀取類能力確認目前的狀態",
		"連不到交易服務",
		"請求根本沒有送達",
	} {
		assert.Contains(t, instructions, phrase)
	}
}

// The kind decides which calculation a script can be handed to, so what it means is said
// before any script is read.
func TestEveryStrategyScriptReadSaysItCarriesTheKind(t *testing.T) {
	// The answers carry marketDataKind on every script, so the word is explained once.
	assert.Contains(t, serverInstructions(t), "marketDataKind：kCandle（現貨 K 線，建立時的預設）或 contractKCandle（永續合約）")
}

func TestEveryAbilityAboutAScriptsUsageSaysWhereEachUsageGoes(t *testing.T) {
	instructions := serverInstructions(t)
	for _, phrase := range []string{
		"chart（圖表用，網頁指標選單只列這種）",
		"calculation（計算用；只有它能當信號來源、篩選腳本或直接回測）",
		"圖表上找不到指標時，徵得同意後用 trading_switch_strategy_script_usage 切換",
	} {
		assert.Contains(t, instructions, phrase)
	}
}

func TestJournalAbilitiesThatNameASymbolAskWhichJournalFirst(t *testing.T) {
	assert.Contains(t, serverInstructions(t), "同一代號可能有現貨與合約，沒說是哪一本時先問，得到回答前不要送出")
}

// Each phrase is said once here instead of in the description of every tool that relies on it.
func TestTheInstructionsSayOnceWhatSeveralToolsRelyOn(t *testing.T) {
	testCases := []struct {
		reliedOnBy string
		phrases    []string
	}{
		{"the tools that answer with a strategy bot", []string{
			"**會真的在使用者的幣安帳戶上開倉與平倉**；現貨機器人不下單",
			"自動下單開關**只能由使用者自己在網頁上做**",
		}},
		{"the tools that write a strategy bot", []string{
			"幣安金鑰與自動下單開關**只能由使用者自己在網頁上做**",
			"絕不要請使用者把 API Key 或 Secret Key 貼進對話",
			"不要複述、不要轉送",
			"字串精確小數；*Percentage 是百分點",
		}},
		{"the tools about chart drawings", []string{"只能動助手畫的，使用者手畫的動不了"}},
		{"the tools about scripts, trading strategies and bots of either market", []string{
			"marketDataKind：kCandle（現貨 K 線，建立時的預設）或 contractKCandle（永續合約）",
		}},
		{"the tools that rewrite something whole", []string{
			"「整份改寫」「整組取代」：沒帶到的會變空，先讀出原樣帶回再改",
		}},
		{"every tool that can be refused", []string{
			"被拒絕是交易服務自己的說法，照它說的改一改再試，不要重送一樣的",
		}},
		{"the tools of both trade journals", []string{
			"同一代號可能有現貨與合約，沒說是哪一本時先問，得到回答前不要送出",
			"價格必須是使用者說的實際價，機器人的參考價不是",
			"時間是 RFC3339 世界標準時間；交易日誌的 filledAt 帶使用者時區",
		}},
		{"the tool that creates a strategy script", []string{"用 trading_switch_strategy_script_usage 切換"}},
	}
	instructions := serverInstructions(t)

	for _, testCase := range testCases {
		t.Run(testCase.reliedOnBy, func(t *testing.T) {
			for _, phrase := range testCase.phrases {
				assert.Contains(t, instructions, phrase)
			}
		})
	}
}
