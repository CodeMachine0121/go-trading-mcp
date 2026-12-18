<!-- Title (one line, Conventional Commit style, English):
feat(backtest-run): let assistants submit parameter sweeps and read condensed result matrices
-->

## Risk: Medium

- Changes tool catalog contract — `cmd/server/tool_catalog.go`, `cmd/server/tool_catalog_strategy.go`
- More than 300 changed lines (595 changed lines outside Ignore paths) — 7 files
- Owners required: none found

## Summary

Assistants can now attach an optional `parameterSweep` object to all four replay abilities (`trading_backtest_strategy_script`, `trading_backtest_trading_strategy`, `trading_backtest_contract_strategy_script`, and `trading_backtest_contract_trading_strategy`) to vary one or two parameters in a single backtest run, while requests without `parameterSweep` stay byte-identical. When `trading_get_backtest_run` returns a completed parameter sweep matrix, the connector rearranges it into one table per scalar summary figure (rows = first axis, columns = second axis, or a single row for one axis), exposing only `inSample` and `validation` segments when split, marking failed cells as `null` alongside `failedCells`, and passing unrecognized or unfinished responses through untouched. Tool descriptions instruct assistants to describe the matrix neutrally without declaring an optimal cell or plateau, and to check cell counts against the default 100-cell cap before submitting.

## Changes

| Area | What changed | Lines |
|---|---|---|
| Tool catalog (`cmd/server/tool_catalog*.go`) | Add optional `parameterSweep` object parameter to `backtestParameters()` (covering all four replay abilities) and document sweep rules and matrix reading on `trading_get_backtest_run` / `trading_list_backtest_runs`; add catalog tests | +98 / −0 |
| Replay result condensation (`internal/domain/models/domains/`) | Add `ParameterSweepResultDomain` to rearrange verified sweep matrices into per-figure tables and wire `ReplayResultDomain.condense` to dispatch finished sweep `result` payloads; add unit tests | +484 / −1 |
| Documentation (`README.md`) | Document parameter sweep submission and matrix condensation under backtest runs | +12 / −0 |

## Testing

- `go vet ./...` on `6390e14`: passed
- `go test ./... -count=1 -race` on `6390e14`: 356/356 top-level tests passed across 6/6 packages
- Spec conformance: 12/16 clauses initially green in `CONTRACT.md`, with AC-1/AC-2/NFR-1 test gaps closed in follow-up commit `756e5d3`, AC-4 Jev-only flag (`maintenanceMarginBasis` nested non-figure object omitted from scalar tables) recorded as known debt in `ARCH.md`, and NFR-2 covered by the existing catalog-wide authorization test
- Independent review: 1 round, reviewer Gemini 4 Neon (Antigravity); 0 Important found, 0 fixed, 0 dismissed by a human (verdict: PASS)

## How to revert

No schema, state, or configuration change; revert the merge commit. (Roll out after `go-trading` supports `parameterSweep` on all replicas.)

## Where to look first

1. `internal/domain/models/domains/parameter_sweep_result_domain.go:29-218` (~190 lines) — Check cell-position verification, scalar-only raw-JSON extraction, split-segment selection (`inSample`/`validation` vs `whole`), and `failedCells` assembly.
2. `internal/domain/models/domains/replay_result_domain.go:114-122` (~9 lines) — Confirm sweep matrices under `result` dispatch cleanly while unfinished runs and single-replay reports take the existing path unchanged.
3. `cmd/server/tool_catalog.go:123` & `cmd/server/tool_catalog_strategy.go:200-239` (~12 lines) — Verify the optional `parameterSweep` parameter shape and assistant rules align with `go-trading`'s API contract and stay within the per-ability description budget.

## Known issues (not introduced here)

- None
