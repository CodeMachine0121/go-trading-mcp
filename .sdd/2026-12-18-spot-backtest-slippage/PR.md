<!-- Title (one line, Conventional Commit style, English):
feat(backtest): expose optional slippage parameter on spot replay tools
-->

## Risk: Medium

- MCP tool catalog schema changed (`slippagePercentage` moved from contract-only parameters into shared replay parameters) — `cmd/server/tool_catalog.go`, `cmd/server/tool_catalog_strategy.go`
- Deployment ordering dependency: `go-trading` must be deployed first, otherwise spot replay endpoints silently ignore `slippagePercentage`
- Owners required: none found

## Summary

External AI assistants connected through the MCP server can now pass an optional `slippagePercentage` parameter when running either spot replay tool (`trading_backtest_strategy_script` or `trading_backtest_trading_strategy`). Moving `slippagePercentage` from `contractBacktestParameters()` into the shared `backtestParameters()` guarantees all four replay tools (two spot, two contract) expose a single identical parameter definition and description warning that omitting slippage leaves fills ideal and biases high-frequency strategies upward. The connector continues to forward provided values untouched, omit blank values, and relay trading-service validation refusals verbatim.

## Changes

| Area | What changed | Lines |
|---|---|---|
| Tool catalog (`cmd/server/`) | Moved optional `slippagePercentage` body parameter from `contractBacktestParameters()` into shared `backtestParameters()` with expanded bias/scope description | +3 / −2 |
| Tool catalog & relay tests (`cmd/server/`, `internal/application/tests/`) | Verified all four replay tools share one identical `slippagePercentage` declaration, checked forwarding/omission and refusal relay for both spot replay tools, and updated spot contract-box test to check `leverage` | +124 / −3 |
| Documentation (`README.md`) | Updated contract replay note to reflect that `slippagePercentage` is now shared with spot replays | +1 / −1 |

## Testing

- `go test ./... -count=1 -race` on `986e2c6`: 6/6 test packages passed
- `go vet ./...` on `986e2c6`: passed (0 diagnostics)
- Spec conformance: 7/8 clauses conform, 0 violations (`CONTRACT.md`; AC-3 marked unclear at low confidence by the static auditor while verified by `TestEveryReplayDeclaresTheSameSingleSlippageBox`)
- Independent review: 1 round, reviewer Gemini 4 Neon (High) / Google Antigravity (`REVIEW-REPORT.md`); 0 Important found, 0 fixed, 0 dismissed

## How to revert

No schema or data change; reverting the merge commit is safe.

## Where to look first

1. `cmd/server/tool_catalog.go:123-125` (~3 lines) — Check the shared `slippagePercentage` description wording and optional string parameter shape.
2. `cmd/server/tool_catalog_strategy.go:286-294` (~8 lines) — Confirm `contractBacktestParameters()` no longer declares a duplicate `slippagePercentage` and still inherits it once via `backtestParameters()`.

## Known issues (not introduced here)

None.
