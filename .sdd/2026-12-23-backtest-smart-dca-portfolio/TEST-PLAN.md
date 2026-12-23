# Test Plan — Smart DCA & Portfolio Backtest (assistant connector)

**Mode:** code-first. Expected outcomes pinned from `PRD.md` before any code was written.

| ID | Story | Case | Expected outcome | Status |
|----|-------|------|------------------|--------|
| C1 | US-01 | Smart DCA on both spot replays, no starting capital | body carries `executionMode`, `recurringDeposit`, `orderSizing`, `allowScaleIn` exactly as given; no `initialCapital`; same path as before | done |
| C2 | US-01 | The answer to a submit | the run (`id`, `status`) byte for byte, no guide | done |
| C3 | US-01 | Scale-in and fill timing left unsaid | neither name is in the body | done |
| C4 | US-01 | Ordinary backtest | body is exactly the arguments given, none of the five new names | done |
| C5 | US-01 | Amounts not given | the submission guide says to ask first about deposit, purchase size and weights | done |
| C6 | US-01 | Contract replays | none of the five new inputs; `symbol` and `initialCapital` required, and a request without either is held back | done |
| C7 | US-02 | Finished Smart DCA, twr 0.1425, xirr 0.168 | every figure byte for byte; guide leads with `twr`, `xirr`, `dcaBaselineComparison`; says not to divide `finalEquity` by `totalDepositedCapital` | done |
| C8 | US-02 | 130 purchases, 60 deposits | purchases 31 to 130, `orderTotalCount` 130; all 60 deposits, no `depositTotalCount` | done |
| C9 | US-02 | Exactly 100 purchases | all 100, no `orderTotalCount` | done |
| C10 | US-02 | 130 deposits | deposits 31 to 130, `depositTotalCount` 130 | done |
| C11 | US-02 | `xirr` null | stays null; guide says null is not 0 | done |
| C12 | US-02 | Splits and dividends | both new guides say splits are restored, cash dividends are not | done |
| C13 | US-02 | Ordinary report | figures identical; ordinary guide; names neither `twr` nor `symbolResults` | done |
| C14 | US-02 | Smart DCA still running | identical to the trading service's answer | done |
| C15 | US-02 | Run list | rows byte for byte, `executionMode` included; description says `dcaAccumulation` is a Smart DCA | done |
| C16 | US-03 | Portfolio 0050, 2330, 2454 at 0.5, 0.3, 0.2, no symbol | `portfolio` exactly as given; no `symbol` in the body | done |
| C17 | US-03 | Portfolio of Smart DCA | both groups in one body | done |
| C18 | US-03 | Finished portfolio | `totalTradeCount`, `symbolResults`, 3 by 3 matrix byte for byte; guide says the matrix follows `portfolio.symbols`, and carries the ordinary guide | done |
| C19 | US-03 | Finished portfolio of Smart DCA | guide says to read `dcaBaselineComparison` per symbol in `symbolResults` | done |
| C20 | US-03 | Portfolio in the run list | description says symbols are joined by commas | done |
| C21 | US-04 | Five refusals with a setting, one without | body byte for byte, no run id, no guide | done |
| C22 | US-05 | Size | 114 abilities; raw ≤ 98,304; gzip ≤ 24,576; one ability ≤ 5,120; at most 3,000 bytes above 76,161; no long sentence on three abilities | done |
| C23 | §4 | Guide length | every guide ≤ 1,000 characters | done |

## Result

- All tests pass. Every changed function has 100% statement coverage (`go test -coverpkg`; Go does not measure branches).
- 35 mutations made by hand in a separate copy; all were caught by a test.

| `tools/list` | Before | After | Added | Limit |
| :--- | ---: | ---: | ---: | ---: |
| Raw bytes | 76,161 | 78,900 | **2,739** | 98,304 (3,000 per feature) |
| Gzip bytes | 18,521 | 19,398 | 877 | 24,576 |
| Approximate tokens | 21,610 | 22,411 | 801 | — |
| Abilities | 114 | 114 | 0 | — |
| Instructions, characters | 1,344 | 1,344 | 0 | 2,048 |
| `trading_backtest_strategy_script` | 3,072 | 3,857 | 785 | 5,120 |
| `trading_backtest_trading_strategy` | 2,397 | 3,099 | 702 | 5,120 |
| `trading_get_backtest_run` | 1,704 | 2,809 | 1,105 | 5,120 |

Longest guides, in characters: Smart DCA 563, portfolio 790, portfolio of Smart DCA 807 (limit 1,000).
