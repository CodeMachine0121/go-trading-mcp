<!-- Title (one line, Conventional Commit style, English):
feat(backtest): document buy-and-hold benchmark metrics in assistant replay tools
-->

## Risk: Medium

- MCP tool catalog schema (`cmd/server/tool_catalog*.go`) changed — `cmd/server/tool_catalog_strategy.go`, `cmd/server/tool_catalog_short_term_replay_test.go`
- Owners required: none found
- Contract audit note: `CONTRACT.md` records 7/7 conformance by shadow audit (6/7 by automated Jev script, which flagged `AC-2` at 0.21 confidence; rechecked directly against `ReplayResultDomain`, which leaves `summary` untouched as raw JSON, and verified by passing condensation tests). Accepted deviation from ARCH: `sharedReplayPointerNote` names only `excessReturn` to keep `trading_backtest_contract_strategy_script` within the 8 KiB per-ability description budget.

## Summary

The assistant's replay and backtest-run tools now explain how to read the three buy-and-hold benchmark figures (`buyAndHoldTotalReturnRate`, `buyAndHoldMaximumDrawdown`, and `excessReturn`) returned on every report card. The canonical description on `trading_backtest_strategy_script` documents the benchmark rules (full-capital long at the first fill moment held to the end, same entry cost and slippage without exit cost, ignoring sizing/trading mode, and 1× long contracts without funding or liquidation), clarifies that `excessReturn` uses the same ratio unit as `totalReturnRate` (`-0.05` = 5 percentage points behind), guides the assistant to check `excessReturn` (especially on `validation`) alongside both drawdowns, and states that missing keys on older runs mean not computed rather than zero. The other three replay tools point back to it, `trading_get_backtest_run` confirms the three figures pass through condensation untouched, and no tool names, parameters, or wire payloads change.

## Changes

| Area | What changed | Lines |
|---|---|---|
| MCP replay tool catalog (`cmd/server/tool_catalog_strategy.go`) | Added canonical buy-and-hold benchmark reading rules to `shortTermReplayNote`, pointer wording to `sharedReplayPointerNote`, and missing-vs-zero note to `trading_get_backtest_run` | +7 / −2 |
| Tool catalog & replay condensation tests (`cmd/server/tool_catalog_short_term_replay_test.go`, `internal/domain/models/domains/tests/replay_result_domain_test.go`) | Verified canonical, pointer, and backtest-run descriptions, and confirmed condensation preserves whole/in-sample/validation benchmark figures verbatim without backfilling legacy summaries | +87 / −0 |

## Testing

- `go vet ./... && go test -race ./...` on `7b0d9f2`: 6/6 test packages passed (`go vet` clean, 0 failures)
- Spec conformance (`.sdd/2026-12-18-backtest-buy-and-hold-benchmark/CONTRACT.md`): 7/7 clauses conform by shadow audit (6/7 by automated Jev script; `AC-2` rechecked and verified green)
- Independent review (`.sdd/2026-12-18-backtest-buy-and-hold-benchmark/REVIEW-REPORT.md`): 1 round, reviewer Google Gemini (Antigravity); PASS in round 1; 0 Important found, 0 fixed, 0 dismissed by a human, 0 security findings

## How to revert

Revert the merge commit. Only MCP tool description strings and unit tests changed; there are no schema, configuration, or wire-format changes.

## Where to look first

1. `cmd/server/tool_catalog_strategy.go:203-215` (~13 lines) — Verify the canonical buy-and-hold benchmark rules and unit example in `shortTermReplayNote` and the concise `excessReturn` pointer in `sharedReplayPointerNote` (keeping per-tool descriptions under the 8 KiB budget).
2. `cmd/server/tool_catalog_strategy.go:228` (~1 line) — Verify `trading_get_backtest_run` lists all three benchmark keys as untouched by condensation and notes that missing keys on older summaries mean not computed rather than zero.

## Known issues (not introduced here)

None.
