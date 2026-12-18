package main

import (
	"encoding/json"
	"testing"

	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/domains"
	"github.com/CodeMachine0121/go-trading-mcp/internal/domain/models/vo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A contract script replay goes to the contract replay with the contract conditions
// the assistant filled in, and only those.
func TestTheContractScriptReplayForwardsTheContractConditions(t *testing.T) {
	request, buildError := apiToolNamed(t, "trading_backtest_contract_strategy_script").
		BuildRequest(domains.NewToolArgumentsDomain(map[string]json.RawMessage{
			"strategyScriptId":    json.RawMessage(`21`),
			"symbol":              json.RawMessage(`"BTCUSDT"`),
			"aggregationInterval": json.RawMessage(`"1h"`),
			"startTime":           json.RawMessage(`"2026-08-01T00:00:00Z"`),
			"endTime":             json.RawMessage(`"2026-09-01T00:00:00Z"`),
			"initialCapital":      json.RawMessage(`"10000"`),
			"leverage":            json.RawMessage(`"5"`),
			"tradingMode":         json.RawMessage(`"shortOnly"`),
			"slippagePercentage":  json.RawMessage(`"0.05"`),
		}))

	require.NoError(t, buildError)
	assert.Equal(t, vo.RequestVerbSubmit, request.Verb)
	assert.Equal(t, "/contract-backtests", request.Path)
	body := string(request.Body)
	for _, sent := range []string{
		`"leverage":"5"`, `"tradingMode":"shortOnly"`, `"slippagePercentage":"0.05"`,
		`"symbol":"BTCUSDT"`, `"strategyScriptId":21`, `"aggregationInterval":"1h"`,
	} {
		assert.Contains(t, body, sent)
	}
}

// What the assistant left blank never leaves as a value: the trading service's own
// defaults decide — one times, long and short, no slippage.
func TestTheContractScriptReplaySendsNothingForWhatWasLeftBlank(t *testing.T) {
	request, buildError := apiToolNamed(t, "trading_backtest_contract_strategy_script").
		BuildRequest(domains.NewToolArgumentsDomain(map[string]json.RawMessage{
			"script":         json.RawMessage(`"package main"`),
			"symbol":         json.RawMessage(`"BTCUSDT"`),
			"startTime":      json.RawMessage(`"2026-08-01T00:00:00Z"`),
			"endTime":        json.RawMessage(`"2026-09-01T00:00:00Z"`),
			"initialCapital": json.RawMessage(`"10000"`),
		}))

	require.NoError(t, buildError)
	for _, blank := range []string{"leverage", "tradingMode", "slippagePercentage"} {
		assert.NotContains(t, string(request.Body), blank)
	}
}

// A replay without its symbol is held back before it is sent, naming the box.
func TestTheContractReplaysHoldBackAMissingSymbol(t *testing.T) {
	for _, abilityName := range []string{
		"trading_backtest_contract_strategy_script",
		"trading_backtest_contract_trading_strategy",
	} {
		t.Run(abilityName, func(t *testing.T) {
			_, buildError := apiToolNamed(t, abilityName).
				BuildRequest(domains.NewToolArgumentsDomain(map[string]json.RawMessage{
					"id":             json.RawMessage(`"11"`),
					"startTime":      json.RawMessage(`"2026-08-01T00:00:00Z"`),
					"endTime":        json.RawMessage(`"2026-09-01T00:00:00Z"`),
					"initialCapital": json.RawMessage(`"10000"`),
				}))

			require.ErrorIs(t, buildError, domains.ErrRequiredArgumentMissing)
			assert.ErrorContains(t, buildError, "symbol")
		})
	}
}

// A contract trading strategy replay goes under the trading strategy it replays, and is
// told its trading mode by the run: a trading strategy no longer says its own direction.
func TestTheContractTradingStrategyReplayIsToldItsTradingModeByTheRun(t *testing.T) {
	ability := abilityNamed(t, "trading_backtest_contract_trading_strategy")
	_, isDeclared := boxNamed(ability, "tradingMode")
	assert.True(t, isDeclared)
	for _, phrase := range []string{
		"交易方向不在交易策略身上，由這一次說", "**交易模式（tradingMode）由這一次說**",
		"longShort（不給即是，多空反手）", "成績單記著這一次用的交易模式",
	} {
		assert.Contains(t, ability.Description, phrase)
	}
	assert.NotContains(t, ability.Description, "沒有 tradingMode 那一格")
	assert.NotContains(t, ability.Description, "要換交易模式請用 trading_update_trading_strategy")

	form := map[string]json.RawMessage{
		"id":             json.RawMessage(`"11"`),
		"symbol":         json.RawMessage(`"BTCUSDT"`),
		"startTime":      json.RawMessage(`"2026-08-01T00:00:00Z"`),
		"endTime":        json.RawMessage(`"2026-09-01T00:00:00Z"`),
		"initialCapital": json.RawMessage(`"10000"`),
		"leverage":       json.RawMessage(`"3"`),
	}
	leftOutRequest, leftOutError := apiToolNamed(t, "trading_backtest_contract_trading_strategy").
		BuildRequest(domains.NewToolArgumentsDomain(form))
	require.NoError(t, leftOutError)
	assert.Equal(t, "/trading-strategies/11/contract-backtests", leftOutRequest.Path)
	assert.Contains(t, string(leftOutRequest.Body), `"leverage":"3"`)
	// Left out, the trading service replays long and short; the connector fills nothing in.
	assert.NotContains(t, string(leftOutRequest.Body), "tradingMode")

	form["tradingMode"] = json.RawMessage(`"shortOnly"`)
	givenRequest, givenError := apiToolNamed(t, "trading_backtest_contract_trading_strategy").
		BuildRequest(domains.NewToolArgumentsDomain(form))
	require.NoError(t, givenError)
	assert.Contains(t, string(givenRequest.Body), `"tradingMode":"shortOnly"`)
}

// Both contract replays' trading mode names all three spellings and says spot is not one.
func TestBothContractReplaysOfferTheThreeTradingModes(t *testing.T) {
	for _, abilityName := range []string{
		"trading_backtest_contract_strategy_script",
		"trading_backtest_contract_trading_strategy",
	} {
		t.Run(abilityName, func(t *testing.T) {
			tradingMode, isDeclared := boxNamed(abilityNamed(t, abilityName), "tradingMode")
			require.True(t, isDeclared)
			assert.False(t, tradingMode.IsRequired)

			for _, spelling := range []string{"longShort", "longOnly", "shortOnly", "spot"} {
				assert.Contains(t, tradingMode.Description, spelling)
			}
		})
	}
}

// Both contract replays read the account rules out of one list, and that list is the
// spot one extended — word for word — with the leverage and the slippage.
func TestBothContractReplaysShareOneListExtendingTheSpotOne(t *testing.T) {
	scriptReplay := abilityNamed(t, "trading_backtest_contract_strategy_script")
	strategyReplay := abilityNamed(t, "trading_backtest_contract_trading_strategy")
	spotReplay := abilityNamed(t, "trading_backtest_trading_strategy")

	for _, strategyReplayBox := range strategyReplay.Parameters {
		if strategyReplayBox.Name == "id" {
			continue
		}
		scriptReplayBox, isDeclared := boxNamed(scriptReplay, strategyReplayBox.Name)
		require.Truef(t, isDeclared, "兩支合約重演都要這一格：%s", strategyReplayBox.Name)
		assert.Equal(t, strategyReplayBox, scriptReplayBox)
	}

	for _, spotBox := range spotReplay.Parameters {
		if spotBox.Name == "id" {
			continue
		}
		contractBox, isDeclared := boxNamed(strategyReplay, spotBox.Name)
		require.Truef(t, isDeclared, "合約重演少了現貨那一格：%s", spotBox.Name)
		assert.Equal(t, spotBox, contractBox)
	}

	for _, contractOnlyBox := range []string{"leverage", "tradingMode"} {
		box, isDeclared := boxNamed(strategyReplay, contractOnlyBox)
		require.Truef(t, isDeclared, "合約重演要有這一格：%s", contractOnlyBox)
		assert.NotEmpty(t, box.Description)
	}
}

// Both contract replays say how a contract account is replayed, word for word, and say
// the figures an assistant would otherwise misread.
func TestBothContractReplaysSayHowTheContractAccountIsReplayed(t *testing.T) {
	assert.Contains(t, abilityNamed(t, "trading_backtest_contract_strategy_script").Description, contractAccountReplayNote)

	strategyReplay := abilityNamed(t, "trading_backtest_contract_trading_strategy").Description
	for _, phrase := range []string{
		"逐倉合約帳戶規則", "成本照名目", "標記價強平", "資金費率",
		"maintenanceMarginBasis", "liquidationExitCount", "blockedOpeningCount",
		"trading_backtest_contract_strategy_script",
	} {
		assert.Contains(t, strategyReplay, phrase)
	}

	for _, phrase := range []string{
		"逐倉", "交易成本在這裡照名目收", "強制平倉看標記價格", "資金費率一律計入", "強平價會往進場價靠近", "離進場價近的先到",
		"liquidationExitCount", "totalFundingFee", "shortWinRate", "blockedOpeningCount", "maintenanceMarginBasis",
		"還沒有交易規格", "maintenanceMarginRate", "多空反手一旦進場就一直在場內",
	} {
		assert.Contains(t, contractAccountReplayNote, phrase)
	}
}

// The spot replays still take no leverage; slippage is shared with them, so it is no longer a contract box.
func TestTheSpotReplaysTakeNoneOfTheContractBoxes(t *testing.T) {
	for _, abilityName := range []string{
		"trading_backtest_strategy_script",
		"trading_backtest_trading_strategy",
	} {
		t.Run(abilityName, func(t *testing.T) {
			_, isDeclared := boxNamed(abilityNamed(t, abilityName), "leverage")
			assert.False(t, isDeclared)
		})
	}
}

// Slippage is one box, declared once and shared word for word by every replay, spot and contract.
func TestEveryReplayDeclaresTheSameSingleSlippageBox(t *testing.T) {
	spotBox, isDeclared := boxNamed(abilityNamed(t, "trading_backtest_strategy_script"), "slippagePercentage")
	require.True(t, isDeclared)

	for _, abilityName := range []string{
		"trading_backtest_trading_strategy",
		"trading_backtest_contract_strategy_script",
		"trading_backtest_contract_trading_strategy",
	} {
		t.Run(abilityName, func(t *testing.T) {
			declaredCount := 0
			for _, parameter := range abilityNamed(t, abilityName).Parameters {
				if parameter.Name == "slippagePercentage" {
					declaredCount++
					assert.Equal(t, spotBox, parameter)
				}
			}
			assert.Equal(t, 1, declaredCount)
		})
	}
}

// Writing a trading strategy says which market it eats and offers no trading mode: the
// trading service refuses a whole write that carries one, so a mode the assistant sends
// anyway is dropped rather than forwarded to be refused.
func TestWritingATradingStrategySaysItsKindAndOffersNoTradingMode(t *testing.T) {
	for _, abilityName := range []string{
		"trading_create_trading_strategy",
		"trading_update_trading_strategy",
	} {
		t.Run(abilityName, func(t *testing.T) {
			ability := abilityNamed(t, abilityName)

			marketDataKind, isDeclared := boxNamed(ability, "marketDataKind")
			require.True(t, isDeclared)
			for _, phrase := range []string{"kCandle", "contractKCandle", "建立後不得更換", "修改時不給就是保留原本的", "都要吃同一種行情"} {
				assert.Contains(t, marketDataKind.Description, phrase)
			}

			_, isDeclared = boxNamed(ability, "tradingMode")
			assert.False(t, isDeclared, "交易策略不再有交易模式，這一格在助理就會填")
		})
	}

	request, buildError := apiToolNamed(t, "trading_update_trading_strategy").
		BuildRequest(domains.NewToolArgumentsDomain(map[string]json.RawMessage{
			"id":            json.RawMessage(`"11"`),
			"name":          json.RawMessage(`"合約黃金交叉"`),
			"signalSources": json.RawMessage(`[]`),
			"buyCondition":  json.RawMessage(`{}`),
			"sellCondition": json.RawMessage(`{}`),
			"tradingMode":   json.RawMessage(`"longOnly"`),
		}))
	require.NoError(t, buildError)
	assert.NotContains(t, string(request.Body), "tradingMode")
	assert.NotContains(t, string(request.Body), "marketDataKind")
}

// Each contract replay says which kind of script or trading strategy gets it refused,
// and where that one goes instead.
func TestTheContractReplaysSayWhatTheyRefuseAndWhereItGoes(t *testing.T) {
	scriptReplay := abilityNamed(t, "trading_backtest_contract_strategy_script").Description
	assert.Contains(t, scriptReplay, "吃 K 線的會被拒絕，那一支要用 trading_backtest_strategy_script")
	assert.Contains(t, scriptReplay, "沒有 spot 這一種")

	strategyReplay := abilityNamed(t, "trading_backtest_contract_trading_strategy").Description
	assert.Contains(t, strategyReplay, "吃 K 線的交易策略會被拒絕，那一份要用 trading_backtest_trading_strategy")
}

// A rewrite keeps only the market kind when it is left out; the trading mode is no longer
// one of the exceptions, because it is no longer there at all.
func TestRewritingATradingStrategySaysOnlyTheKindIsKept(t *testing.T) {
	description := abilityNamed(t, "trading_update_trading_strategy").Description

	assert.Contains(t, description, "例外是 marketDataKind**：不給就是保留原本的")
	assert.NotContains(t, description, "與 tradingMode")
	assert.NotContains(t, description, "可以換交易模式")
}

// Sources may read different intervals, and an assistant reading the replay's interval or warm-up
// must know it is the finest one and that coarser sources only hear finished bars.
func TestTradingStrategyToolsExplainSourcesOnDifferentIntervals(t *testing.T) {
	for _, abilityName := range []string{"trading_backtest_trading_strategy", "trading_backtest_contract_trading_strategy"} {
		description := abilityNamed(t, abilityName).Description

		for _, phrase := range []string{
			"**信號來源可以各用不同的彙總刻度**：重演以最細的那一種為步調逐格往前走",
			"回覆與回測輪次的 interval 就是它",
			"每一格只聽它**已經走完的最後一根**",
			"一根都還沒走完時算持平",
			"暖機照每個來源自己的刻度換算",
		} {
			assert.Contains(t, description, phrase, abilityName)
		}
	}

	for _, abilityName := range []string{"trading_backtest_strategy_script", "trading_backtest_contract_strategy_script"} {
		assert.NotContains(t, abilityNamed(t, abilityName).Description, "信號來源可以各用不同的彙總刻度", abilityName)
	}

	for _, abilityName := range []string{"trading_create_trading_strategy", "trading_update_trading_strategy"} {
		signalSources, declared := boxNamed(abilityNamed(t, abilityName), "signalSources")

		require.True(t, declared, abilityName)
		assert.Contains(t, signalSources.Description, "**每個來源的 aggregationInterval 可以各不相同**", abilityName)
		assert.Contains(t, signalSources.Description, "重演以最細的那一種為步調", abilityName)
	}
}

func TestReplayToolsSayEachRunSeesOnlyItsLookback(t *testing.T) {
	assert.Contains(t, abilityNamed(t, "trading_backtest_strategy_script").Description, "**重演裡每一格只看得到它自己的回看根數**")
	for _, abilityName := range []string{
		"trading_backtest_strategy_script",
		"trading_backtest_trading_strategy",
		"trading_backtest_contract_strategy_script",
		"trading_backtest_contract_trading_strategy",
	} {
		description := abilityNamed(t, abilityName).Description

		assert.Contains(t, description, "每一格只看得到它自己的回看根數", abilityName)
		assert.Contains(t, description, "與機器人每一輪讀的一樣", abilityName)
	}
}
