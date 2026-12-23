# Test Plan — Smart DCA & Portfolio Backtest (assistant connector)

**Mode:** code-first. Expected outcomes pinned from `PRD.md` before any code was written.

| ID | Story | Case | Expected outcome | Status |
|----|-------|------|------------------|--------|
| C1 | US-01 | Smart DCA on both spot replays, no starting capital | body carries `executionMode`, `recurringDeposit`, `orderSizing`, `allowScaleIn` exactly as given; no `initialCapital`; same path as before | pending |
| C2 | US-01 | The answer to a submit | the run (`id`, `status`) byte for byte, no guide | pending |
| C3 | US-01 | Scale-in and fill timing left unsaid | neither name is in the body | pending |
| C4 | US-01 | Ordinary backtest | body is exactly the arguments given, none of the five new names | pending |
| C5 | US-01 | Amounts not given | the submission guide says to ask first about deposit, purchase size and weights | pending |
| C6 | US-01 | Contract replays | none of the five new inputs; `symbol` and `initialCapital` required, and a request without either is held back | pending |
| C7 | US-02 | Finished Smart DCA, twr 0.1425, xirr 0.168 | every figure byte for byte; guide leads with `twr`, `xirr`, `dcaBaselineComparison`; says not to divide `finalEquity` by `totalDepositedCapital` | pending |
| C8 | US-02 | 130 purchases, 60 deposits | purchases 31 to 130, `orderTotalCount` 130; all 60 deposits, no `depositTotalCount` | pending |
| C9 | US-02 | Exactly 100 purchases | all 100, no `orderTotalCount` | pending |
| C10 | US-02 | 130 deposits | deposits 31 to 130, `depositTotalCount` 130 | pending |
| C11 | US-02 | `xirr` null | stays null; guide says null is not 0 | pending |
| C12 | US-02 | Splits and dividends | both new guides say splits are restored, cash dividends are not | pending |
| C13 | US-02 | Ordinary report | figures identical; ordinary guide; names neither `twr` nor `symbolResults` | pending |
| C14 | US-02 | Smart DCA still running | identical to the trading service's answer | pending |
| C15 | US-02 | Run list | rows byte for byte, `executionMode` included; description says `dcaAccumulation` is a Smart DCA | pending |
| C16 | US-03 | Portfolio 0050, 2330, 2454 at 0.5, 0.3, 0.2, no symbol | `portfolio` exactly as given; no `symbol` in the body | pending |
| C17 | US-03 | Portfolio of Smart DCA | both groups in one body | pending |
| C18 | US-03 | Finished portfolio | `totalTradeCount`, `symbolResults`, 3 by 3 matrix byte for byte; guide says the matrix follows `portfolio.symbols`, and carries the ordinary guide | pending |
| C19 | US-03 | Finished portfolio of Smart DCA | guide says to read `dcaBaselineComparison` per symbol in `symbolResults` | pending |
| C20 | US-03 | Portfolio in the run list | description says symbols are joined by commas | pending |
| C21 | US-04 | Five refusals with a setting, one without | body byte for byte, no run id, no guide | pending |
| C22 | US-05 | Size | 114 abilities; raw ≤ 98,304; gzip ≤ 24,576; one ability ≤ 5,120; at most 3,000 bytes above 76,161; no long sentence on three abilities | pending |
| C23 | §4 | Guide length | every guide ≤ 1,000 characters | pending |
