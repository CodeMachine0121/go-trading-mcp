# Before and After — Slimming the Ability List

Both sides come from the log of `TestTheCatalogStaysWithinPayloadSizeBudgets`. "Before" is the same log run in an isolated copy of `d822477`. Approximate tokens count one per Chinese or full-width character and one per four others; use them only to compare the two sides.

| | Before | After | Target | Met |
| :--- | ---: | ---: | ---: | :--- |
| Abilities | 114 | 114 | 114 | yes |
| `tools/list`, raw bytes | 131,604 | 76,161 | 79,000 | yes |
| `tools/list`, gzip bytes | 35,695 | 18,521 | 20,000 | yes |
| Approximate tokens (`tools/list`) | 38,911 | 21,610 | 23,000 | yes |
| Largest ability, bytes | 8,047 | 3,685 | 4,096 | yes |
| Instructions, characters | 2,576 | 1,344 | 2,048 | yes |
| 30+ character sentences on more than two abilities | 11 | 0 | 0 | yes |

## Ten largest abilities

| Before | Bytes | After | Bytes |
| :--- | ---: | :--- | ---: |
| `trading_create_strategy_bot` | 8,047 | `trading_backtest_contract_strategy_script` | 3,685 |
| `trading_backtest_contract_strategy_script` | 8,043 | `trading_backtest_strategy_script` | 3,072 |
| `trading_backtest_strategy_script` | 7,846 | `trading_update_strategy_bot` | 3,045 |
| `trading_update_strategy_bot` | 6,473 | `trading_create_strategy_bot` | 3,016 |
| `trading_backtest_contract_trading_strategy` | 5,285 | `trading_backtest_contract_trading_strategy` | 2,664 |
| `trading_backtest_trading_strategy` | 4,534 | `trading_backtest_trading_strategy` | 2,397 |
| `trading_create_strategy_script` | 4,261 | `trading_create_strategy_script` | 2,223 |
| `trading_get_backtest_run` | 4,153 | `trading_create_contract_k_candle` | 1,868 |
| `trading_list_strategy_bot_runs` | 2,559 | `trading_update_contract_k_candle` | 1,831 |
| `trading_calculate_contract_indicator` | 2,517 | `trading_get_backtest_run` | 1,704 |

## Same abilities

A one-off comparison of both `tools/list` answers, with every description removed, found all 114 names, parameters, types and required lists identical.

## Differences from the design

- Sweep and walk-forward results are recognised after they are laid out (`segments`, `windowCount`), not from the raw answer (`axes` with `cells`, `windows`). One that cannot be laid out therefore stays untouched and has no guide.
- Two strategy bot parameters differ from `WORDING.md`: `notifications` shows `{"buy":false}` instead of a full object, which would invite resetting every switch on a rewrite; `autoOrderEntrySlippageTolerancePercentage` says a partly filled entry has no stop loss until the entry order is finished.
- 22 wording tests were missing from the design's list; `ARCH.md` §8 now has them with their new targets.
- `TestTheOtherReplaysPointBackToTheBuyAndHoldBenchmarkRules` was removed: all four replays are read through the one report card, whose guide holds those rules.
- Four more tests were removed with their sentences: `TestWritingABotComparesTheStopWithTheEstimatedLiquidationPrice`, `TestWritingABotSaysALongThatCannotBeLiquidatedGetsNoPrice`, `TestWritingABotSaysTheWarningComparesTheUnroundedEstimate` and `TestWritingABotSaysWhatHappensWithoutATradingSpecification`. The bot's own message states the warning, the missing specification and the estimated liquidation price when they apply (PRD §4, question 1). How the warning is worked out (the unrounded comparison, the rough fallback) is no longer explained to the assistant.
- `17d6d5c` alone is red on 19 wording tests; `ab0c6d4`, kept separate on request, makes the suite green.
