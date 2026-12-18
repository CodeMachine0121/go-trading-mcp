# Contract Traceability Matrix — backtest-buy-and-hold-benchmark (go-trading-mcp)

Contract: PRD.md
Design map: ARCH.md
Implementation: `cmd/server/tool_catalog_strategy.go` (descriptions only); `internal/domain/models/domains/replay_result_domain.go` unchanged
Oracle: Acceptance Criteria (7 clauses)

Abbreviations: `CS` = `cmd/server/tool_catalog_strategy.go`, `RD` = `internal/domain/models/domains/replay_result_domain.go`,
`CT` = `cmd/server/tool_catalog_short_term_replay_test.go`, `RT` = `internal/domain/models/domains/tests/replay_result_domain_test.go`.

## Deviations from ARCH (recorded)

1. **Pointer sentence is shorter than designed.** ARCH had `sharedReplayPointerNote` name all three fields. That pushed
   `trading_backtest_contract_strategy_script` to 8,262 bytes, over the 8 KiB per-ability budget. The pointer now names only
   `excessReturn` and points to `trading_backtest_strategy_script` (contract script tool: 8,187 / 8,192 bytes; catalog gzip 35,060 / 35,840).
   The full reading still lives on the canonical replay tool, and `trading_get_backtest_run` names all three.
2. **Slippage wording.** ARCH said "same entry cost and *contract* slippage". Spot replays now have slippage too and the trading
   service applies it to the spot benchmark buy, so the description says "付同樣的進場成本與滑點" (PRD US-02 wording).

## Clauses

| ID | Clause | Spec-expected (oracle) | Impl | Test | Test audit | Code audit | Jev test | Jev code | Status | Route |
|----|--------|------------------------|------|------|------------|------------|----------|----------|--------|-------|
| AC-1 | 數字原樣通過 | benchmark +20%, excess −5 pts reach the assistant unchanged | RD:47-110 (summary relayed verbatim) | RT:179 (case 1) | asserts-oracle | produces-oracle | asserts-oracle 0.93 | produces-oracle 0.52 | ✅ conforms | escalate (low confidence) |
| AC-2 | 精簡不碰三個數字 | curve cut to 200; whole / tuning / validation figures byte-identical | RD:47-110 | RT:179 (case 1) | asserts-oracle | produces-oracle | asserts-oracle 0.83 | diverges 0.21 | 🔴 violation | escalate (violation) |
| AC-3 | 舊成績單不補 | card without the figures stays without them | RD:47-110 | RT:179 (case 2) | asserts-oracle | produces-oracle | asserts-oracle 0.95 | produces-oracle 0.45 | ✅ conforms | escalate (low confidence) |
| AC-4 | 三個數字的意思 | descriptions define the three, excess = strategy − benchmark, in points | CS:195-212, CS:213-216, CS:217-235 | CT:231, CT:247, CT:257 | asserts-oracle | produces-oracle | asserts-oracle 0.97 | produces-oracle 0.80 | ✅ conforms | recheck (mid confidence) |
| AC-5 | 對照線的規則與合約假設 | all in at first fill, held to end, same entry cost and slippage; ignores sizing/trading mode; contract 1x long, no funding, no liquidation | CS:195-212 | CT:231 | asserts-oracle | produces-oracle | asserts-oracle 0.96 | produces-oracle 0.48 | ✅ conforms | escalate (low confidence) |
| AC-6 | 怎麼用 | read excess first, especially validation, with both drawdowns | CS:195-212 | CT:231 | asserts-oracle | produces-oracle | asserts-oracle 1.00 | produces-oracle 0.87 | ✅ conforms | accept |
| AC-7 | 舊成績單的缺漏不是零 | missing = not computed, not zero; re-run to compare | CS:195-212, CS:217-235 | CT:231, CT:257 | asserts-oracle | produces-oracle | asserts-oracle 0.99 | produces-oracle 0.71 | ✅ conforms | recheck (mid confidence) |

### Rechecks

- **AC-2 (Jev: diverges 0.21):** `ReplayResultDomain` only rewrites `equityCurve` and `closedTrades` and leaves `summary` as a raw
  message; `RT:179` asserts the three summaries byte-for-byte after a 300-point curve is cut to 200. Mapped test green. Low-confidence
  Jev pick; Claude's shadow: produces-oracle.
- Description phrases were falsified: removing the pointer's `excessReturn`, the run tool's three names, "不跟倉位大小模式與交易模式", or
  changing "尤其 validation" each turned a test red.

## Orphans (code with no clause)

None.

## Summary

- Conforms: 6/7 clauses ✅ (86%) by the script; 7/7 by Claude's shadow audit
- Violations: AC-2 (Jev code 0.21 — see recheck)
- Mis-asserted / Partial / Gaps / Unclear: none
- Orphans: 0
- Jev: ran on 7 clauses
- Needs James: AC-2 (violation, low confidence), AC-1/3/5 (low confidence)

Ceiling: static conformance audit against the PRD acceptance criteria; only the mapped tests were run as corroboration.
