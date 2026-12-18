<!-- Title (one line, Conventional Commit style, English):
feat(backtest): document risk-adjusted return ratios in assistant replay tools
-->

## Risk: Medium

- Public MCP tool contract changed — `cmd/server/tool_catalog_strategy.go`
- Owners required: none found
- Contract audit note: `CONTRACT.md` records 9/9 conformance by shadow verdict, while automated Jev routing marked AC-3 `❌ gap` (assistant runtime behavior; connector instruction and mutation-checked test are present) and AC-4 `❔ unclear` (`Needs James: AC-3, AC-4, AC-2`).

## Summary

The assistant's replay tools now explain how to read the three risk-adjusted return figures (`sharpeRatio`, `sortinoRatio`, `calmarRatio`) returned on backtest report cards: daily-return basis, 252 trading days per year for Taiwan stocks and 365 for crypto and contracts, zero risk-free rate, `null` meaning not applicable rather than `0`, instability over short periods, and comparing strategies on the `validation` segment. Looking up a backtest run (`trading_get_backtest_run`) also warns the assistant that these ratios are computed from the full, uncondensed equity curve and must not be re-estimated from the 200-point condensed curve or backfilled on older runs. Report-card numbers continue to be relayed verbatim without modification.

## Changes

| Area | What changed | Lines |
|---|---|---|
| MCP replay tool catalog (`cmd/server/tool_catalog_strategy.go`) | Add canonical risk-adjusted return guidance to `shortTermReplayNote`, pointer wording to `sharedReplayPointerNote`, and full-curve note to `trading_get_backtest_run` | +8 / −2 |
| Replay tool catalog tests (`cmd/server/tool_catalog_short_term_replay_test.go`) | Pin description rules across all four replay tools and `trading_get_backtest_run`, and verify condensation preserves `summary` ratios | +74 / −0 |

## Testing

- `go vet ./... && go test ./... -count=1 -race` on `6695d16`: 878/878 passed
- Spec conformance: 9/9 clauses conform by shadow verdict (7/9 by Jev routing; Jev escalation on AC-3/AC-4/AC-2 pending human confirmation)
- Independent review: 1 round, reviewer Google Gemini (Antigravity); 0 Important found, 0 fixed, 0 dismissed by a human

## How to revert

Revert the merge commit. Only tool descriptions and tests changed; there are no schema, configuration, or wire-format changes.

## Where to look first

1. `cmd/server/tool_catalog_strategy.go:195-212` (~18 lines) — Verify the canonical reading rules in `shortTermReplayNote` (annualization days, zero risk-free rate, `null` vs `0`, short-period caveat, `validation` comparison) and the pointer sentence in `sharedReplayPointerNote`.
2. `cmd/server/tool_catalog_strategy.go:220-224` (~5 lines) — Verify `trading_get_backtest_run` clearly warns against estimating ratios from the condensed `equityCurve` or backfilling older runs.

## Known issues (not introduced here)

- Open Nit (`cmd/server/tool_catalog_short_term_replay_test.go:216`): Condensation test passes top-level `{"summary":...,"equityCurve":...}` rather than the `{"result":{...}}` envelope returned by `GET /backtest-runs/{id}` (`ReplayResultDomain.condense` applies the same recursion to `"result"`).
