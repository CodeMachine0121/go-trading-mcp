# Test Plan — 現貨回測的滑點（go-trading-mcp）

**Mode:** code-first

| ID | Story | Case | Expected outcome | Status |
|----|-------|------|------------------|--------|
| C1 | US-01 | Spot script replay declares slippage | `slippagePercentage` present, optional, string | done |
| C2 | US-01 | Spot trading-strategy replay declares the same box | identical box to C1 | done |
| C3 | US-01 | Spot and contract boxes identical, one each | all four replays declare exactly one `slippagePercentage`, equal to the spot one | done |
| C4 | US-01 | Given 0.05 | body carries `"slippagePercentage":"0.05"` on `/backtests` and `/trading-strategies/{id}/backtests` | done |
| C5 | US-01 | Left blank | body carries no `slippagePercentage` | done |
| C6 | US-01 | Refusal relayed verbatim | generic refusal relay, unchanged (existing tests) | done |
| C7 | US-02 | Description names the cost of leaving it blank | contains 「不給就是完全不計」「與交易次數成正比」 | done |
| C8 | US-02 | Description names which fills move and what is refused | contains 「信號／止損／止盈皆算」「強平不算」「負值或 >100 拒絕」「正好 100 可以」 | done |
| C9 | — | Spot replays still take no leverage | `leverage` not declared on spot replays | done |
