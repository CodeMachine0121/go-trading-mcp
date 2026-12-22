<!-- Title (one line, Conventional Commit style, English):
feat(backtest-run): relay walk-forward validation submits and condense per-window results
-->

## Risk: Medium

- MCP tool catalog schema changed — `cmd/server/tool_catalog.go`, `cmd/server/tool_catalog_automation.go`, `cmd/server/tool_catalog_spot_trade_journal.go`, `cmd/server/tool_catalog_strategy.go`, `cmd/server/tool_catalog_symbol_screening.go`, `cmd/server/tool_catalog_trade_journal.go`
- More than 300 changed lines (469 changed lines outside Ignore paths: +443 / −26 across 11 files)
- Owners required: none found
- Note on contract gate (`CONTRACT.md`): static audit shows 9/15 clauses ✅ conforming, 0 violations, with two low-confidence automated disagreements (`AC-1` 🟠 mis-asserted at 0.15; `BR-4` ❌ gap at 0.37) flagged for human sign-off (`Needs James`). Both are confirmed implemented and pinned by tests in `CONTRACT.md` Rechecks (`tool_catalog_walk_forward_validation_test.go` and `tool_catalog_strategy.go:243`).

## Summary

Assistants can now submit walk-forward validations through all four backtest replay tools by passing `walkForwardValidation` alongside `parameterSweep`, receiving the queued/running backtest run or the trading service's verbatim refusal without local pre-checks. When inspecting a finished walk-forward run via `trading_get_backtest_run`, the connector rearranges `result` into a compact one-row-per-window table followed by `walkForwardEfficiency` and `combinedValidationReturnRate`, preserving raw JSON decimals and translating `null` figures to `"無法計算"` and unselectable windows to `"沒有可選的旋鈕值"`. Listing runs via `trading_list_backtest_runs` instructs assistants to read `walkForwardValidation` before `parameterSweep`.

## Changes

| Area | What changed | Lines |
|---|---|---|
| Tool catalog (`cmd/server/tool_catalog*.go`) | Added optional `walkForwardValidation` parameter to all four replay abilities, documented read/submit guidance on `trading_get_backtest_run` and `trading_list_backtest_runs`, and trimmed duplicated catalog prose (`e57400b`) to stay within the 35 KiB gzip budget | +35 / −24 |
| Condensed walk-forward result (`internal/domain/models/domains/`) | Added `WalkForwardValidationResultDomain` and wired it ahead of `ParameterSweepResultDomain` in `ReplayResultDomain.condense` | +148 / −2 |
| Tests (`cmd/server/`, `internal/domain/models/domains/tests/`) | Added catalog relay/description tests and table-driven condensation tests | +252 / −0 |
| Documentation (`README.md`) | Documented walk-forward validation under the backtest runs section | +12 / −0 |

## Testing

- `go test -race ./...` on `e57400b`: 6/6 packages passed (379/379 tests passed)
- Spec conformance (`CONTRACT.md`): 9/15 clauses conform (0 violations; `AC-1` mis-asserted and `BR-4` gap are low-confidence Jev disagreements verified present in Rechecks, awaiting human sign-off)
- Independent review: 1 round, reviewer Google Gemini (Antigravity); 0 Important found, 0 fixed, 0 dismissed

## How to revert

No schema, state, or configuration change; revert the merge commit.

## Where to look first

1. `internal/domain/models/domains/walk_forward_validation_result_domain.go:36-138` (~103 lines) — Confirm raw JSON fragment copying preserves exact decimals, `null` summary figures map to `"無法計算"`, and `remark` selects `"沒有可選的旋鈕值"` vs `failureReason`.
2. `internal/domain/models/domains/replay_result_domain.go:116-129` (~14 lines) — Verify `WalkForwardValidationResultDomain` handles `result` before `ParameterSweepResultDomain` without altering parameter sweeps or single replay reports.
3. `cmd/server/tool_catalog_strategy.go:208-260` & `cmd/server/tool_catalog.go:103-128` (~55 lines) — Check walk-forward instructions for assistants and confirm commit `e57400b` description trims retained all refusal, safety, and money rules.

## Known issues (not introduced here)

- None.
