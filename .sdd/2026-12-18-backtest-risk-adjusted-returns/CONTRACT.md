# Contract Traceability Matrix — backtest-risk-adjusted-returns (go-trading-mcp)

Contract: PRD.md
Design map: ARCH.md
Implementation: `cmd/server/tool_catalog_strategy.go` (descriptions); `ReplayResultDomain` untouched
Oracle: Acceptance Criteria (6 scenarios) + edge cases + NFR (1)

## Clauses

T = `cmd/server/tool_catalog_short_term_replay_test.go`, C = `cmd/server/tool_catalog_strategy.go`.

| ID | Clause | Spec-expected (oracle) | Impl | Test | Test audit | Code audit | Jev test | Jev code | Status | Route |
|----|--------|------------------------|------|------|------------|------------|----------|----------|--------|-------|
| AC-1 | 現貨策略腳本重演的說明寫出完整讀法 | the spot-script description names the three ratios, the daily-return basis, 252/365, risk-free 0, null ≠ 0, < 2 days → all null, short periods unreliable, compare on validation | C:199-202 | T:157 | asserts-oracle | produces-oracle | asserts-oracle 0.92 | produces-oracle 0.87 | ✅ conforms | accept |
| AC-2 | 其他三件重演指回完整讀法 | the other three descriptions name the ratios and point to the spot-script replay | C:209-212 | T:171 | asserts-oracle | produces-oracle | asserts-oracle 0.67 | produces-oracle 0.21 | ✅ conforms | escalate (low confidence) |
| AC-3 | 不適用就說不適用 | when Sortino is null the assistant says 「不適用」, not 「0」 | C:201 | T:157 | asserts-oracle | produces-oracle | asserts-oracle 0.96 | not-implemented 0.33 | ❌ gap | escalate (disagree) |
| AC-4 | 看一筆回測輪次的說明叫助理不要自己估 | the run description says the ratios come from the full curve and not to estimate from the condensed one | C:223 | T:183 | asserts-oracle | produces-oracle | asserts-oracle 0.97 | unclear 0.31 | ❔ unclear | escalate (disagree) |
| AC-5 | 精簡不動三格 | 50,000-point curve → 200 points; Sharpe still 1.2345678 | api_tool_domain.go:90, 132 (unchanged) | T:190 | asserts-oracle | produces-oracle | asserts-oracle 0.93 | produces-oracle 0.73 | ✅ conforms | recheck |
| AC-6 | 舊的成績單原樣轉交 | old summary without the ratios is relayed as is, nothing added | api_tool_domain.go:90, 132 (unchanged) | T:190 | asserts-oracle | produces-oracle | asserts-oracle 0.97 | produces-oracle 0.93 | ✅ conforms | accept |
| EC-1 | 舊成績單沒有三格 → 照原樣 | as AC-6 | as AC-6 | T:190 | asserts-oracle | produces-oracle | not run | not run | ✅ conforms | — |
| EC-2 | 三格為不適用 → 照原樣 | null ratios relayed as null | api_tool_domain.go (unchanged) | T:190 (sortinoRatio null case) | asserts-oracle | produces-oracle | not run | not run | ✅ conforms | — |
| NFR-1 | 完整讀法只寫一次，其他三件一句話指路 | full rules only on the spot-script replay; one pointer sentence elsewhere | C:199-202, C:211-212 | T:157, T:171 | asserts-oracle | produces-oracle | not run | not run | ✅ conforms | — |

Notes:
- **AC-3** is a runtime behaviour of the assistant (a language model). The connector can only instruct it: the canonical description says 「**null 是不適用、不是 0**，向使用者要說「不適用」、不要說 0」, and T:157 pins that sentence (removing it fails the test, mutation-checked). Jev reads "the assistant says 不適用" as unimplemented because no code makes the model say it. My verdict is that the instruction is everything this repository can do here.
- **AC-4** was rechecked by running T:183 (green). The sentence is at C:223, inside the `trading_get_backtest_run` description; removing it fails the test (mutation-checked). Jev's `unclear 0.31` is a low-confidence pick, not a contrary finding.
- AC-2 and AC-5 rechecked by running their tests: green.

## Orphans (code with no clause)

| Code | Description | Verdict |
|------|-------------|---------|
| C:223 | "舊的成績單沒有這三格時就是不適用，不要自己補算" on the run description | undocumented in this PRD's text, but it follows the trading-service PRD's AC-06.2 and this PRD's out-of-scope "外掛不補算"; not out of scope |

## Summary

- Conforms: 7/9 clauses ✅ (78%) by Jev's routing; 9/9 by the shadow verdict
- Violations: none
- Mis-asserted: none
- Partial: none
- Gaps: AC-3 (Jev, disagree: the clause is the model's runtime behaviour; the instruction is present and tested)
- Unclear: AC-4 (Jev low confidence; mapped test green, mutation-checked)
- Orphans: 1
- Jev: ran on 6 AC clauses
- Needs James: AC-3 (disagree), AC-4 (disagree), AC-2 (low confidence)

Ceiling: static conformance audit. Verdicts come from comparing tests and code against the PRD oracle, not from running the whole suite.
