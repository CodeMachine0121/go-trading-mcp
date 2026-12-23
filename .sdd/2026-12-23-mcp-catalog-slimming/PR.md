<!-- Title (one line, Conventional Commit style, English):
perf(catalog): slim the MCP tool catalog and cap its growth
-->

## Risk: High

- Touches a Sensitive path — `cmd/server/tool_catalog_binance_trading_key.go` (+1 / −20 lines; remains read-only with web-only and never-paste-key warnings preserved)
- More than 800 changed lines — 3,228 changed lines outside Ignore paths (+1,662 / −1,566 across 48 files)
- MCP tool catalog changed (`cmd/server/tool_catalog*.go`) — `cmd/server/tool_catalog.go`, `cmd/server/tool_catalog_automation.go`, `cmd/server/tool_catalog_binance_trading_key.go`, `cmd/server/tool_catalog_chart_drawing.go`, `cmd/server/tool_catalog_contract.go`, `cmd/server/tool_catalog_market.go`, `cmd/server/tool_catalog_spot_trade_journal.go`, `cmd/server/tool_catalog_strategy.go`, `cmd/server/tool_catalog_symbol_screening.go`, `cmd/server/tool_catalog_trade_journal.go` (wording and `readingHint` wiring only; independent schema diff confirmed 0 diffs across all 114 tool names, parameters, types, required lists, HTTP verbs, paths, and wait tiers)
- Owners required: none found
- Warning: sensitive path `cmd/server/tool_catalog_binance_trading_key.go` has no `CODEOWNERS` rule, so the platform will not automatically require an owner's approval
- Note on contract gate (`CONTRACT.md`): static audit shows 21/29 clauses ✅ conforming, 0 gaps, 0 orphans, and 0 real code violations against the PRD. Four automated low-confidence Jev flags (`AC-21` 🔴 violation 0.45/0.40, `NFR-1` 🔴 violation 0.33/0.23, `AC-1` 🟠 mis-asserted 0.57/0.13, `NFR-2` 🟠 mis-asserted 0.28/0.68) were manually re-verified compliant in `CONTRACT.md` Recheck & Escalation Notes (live-catalog check vs synthetic fixture, truncated hint test ref, ongoing limit vs one-time target, and manual Traditional Chinese verification). Proceeding to PR per explicit user instruction.

## Summary

Assistants now load a substantially smaller MCP ability list (`tools/list` drops from 131,604 to 76,161 raw bytes [−42.1%], 35,695 to 18,521 gzip bytes [−48.1%], and 38,911 to 21,610 approximate tokens [−44.5%]; largest single ability drops from 8,047 to 3,685 bytes [−54.2%]; general instructions drop from 2,576 to 1,344 characters [−47.8%]) while keeping all 114 abilities, request formats, real-money/credential warnings, and verbatim refusal relay unchanged. Reading guidance now arrives on demand inside `readingHint` on finished backtest, contract backtest, parameter sweep, walk-forward validation, and symbol screening replies as well as strategy bot replies, leaving in-progress runs, unrecognised payloads, plain arrays, and refusals untouched. Tighter automated catalog budgets (96 KiB raw, 24 KiB gzip, 5 KiB per ability, 2,048 instruction characters, 1,000-character hint cap, and a cross-ability repetition guard) plus a documented placement convention ensure future features such as Smart DCA and portfolio backtests fit without bloating `tools/list`.

## Changes

| Area | What changed | Lines |
|---|---|---|
| Ability catalog (`cmd/server/tool_catalog*.go`) | Rewrote ability and parameter descriptions to "how to ask" only, marked admin-only abilities with `【管理員】`, dropped redundant refusal-discoverable prose, and wired `ExplainedBy` / `ExplainedOnceFinishedBy` on strategy bot and symbol screening entries | +275 / −563 |
| Server instructions (`cmd/server/dependencies.go`) | Consolidated shared field formats, admin refusal rules, reading-hint rules, and plain-sight money/credential warnings once into `connectorInstructions` (`ServerOptions.Instructions`) | +29 / −33 |
| Reading hints & relay (`internal/domain/models/domains/`) | Added `ReadingHintDomain` and `ReplayReadingHintDomain`; wired `ReplayResultDomain` to attach `readingHint` inside finished replay `result` objects and `ApiToolDomain.Relayed` to attach top-level `readingHint` via `ExplainedBy` / `ExplainedOnceFinishedBy` | +216 / −21 |
| Catalog budget & behavior tests (`cmd/server/*_test.go`, `internal/domain/models/domains/tests/`) | Added `tool_catalog_budget_test.go`, `tool_catalog_reading_hint_test.go`, `reading_hint_domain_test.go`, and `replay_reading_hint_domain_test.go`; tightened payload budget assertions and updated wording assertions to follow moved text and relayed refusals | +1,109 / −939 |
| Documentation (`README.md`) | Documented the 4-question explanation placement convention, budget table (including the 3,000-byte per-feature allowance), and updated bot/backtest `readingHint` references | +33 / −10 |

*(Excludes `.sdd/**` planning, contract, review, and glossary documents: 9 files, +1,767 / −2.)*

## Testing

- `go test -race -count=1 ./...` on `15251d8`: 6/6 packages passed (386/386 top-level tests, 593 subtests passed)
  - `TestTheCatalogStaysWithinPayloadSizeBudgets`: `tools=114`, `raw=76161` bytes (≤ 98,304), `gzip=18521` bytes (≤ 24,576), `approximate tokens=21610`, `max single tool=3685` bytes (≤ 5,120), `instructions=1344` chars (≤ 2,048); `TestNoLongSentenceIsRepeatedAcrossAbilities`: 0 violations
- `gofmt -l ./cmd ./internal` and `go vet ./...` on `15251d8`: clean (0 issues)
- Spec conformance (`CONTRACT.md`): 21/29 acceptance clauses conform per Jev (0 real code violations, 0 gaps, 0 orphans; remaining 8 clauses verified compliant in `CONTRACT.md` Recheck & Escalation Notes and independent `d822477` vs `ab165bf` schema/routing parity check)
- Independent review (`REVIEW-REPORT.md`): 2 rounds, reviewer Gemini (Antigravity CLI); 1 Important found (`R1-1`), 1 fixed (`058da76`), 0 dismissed; 0 security findings across all rounds (built-in secret scan clean; external SAST/SCA scanners `semgrep`/`osv-scanner`/`trivy`/`gitleaks` not installed locally)

## How to revert

No database schema, persisted state, or runtime configuration changes; revert the merge commit. (Merge this branch before Smart DCA & portfolio backtests, which touch the same catalog entries.)

## Where to look first

1. `internal/domain/models/domains/reading_hint_domain.go:27-79` and `internal/domain/models/domains/api_tool_domain.go:139-197` (~112 lines) — Confirm the Round 1 `R1-1` fix: `ExplainsReplyWith` / `ExplainedBy` attaches `readingHint` to strategy bots in any state while `ExplainsFinishedReplyWith` / `ExplainedOnceFinishedBy` keeps `queued`/`running` runs hint-free, `ToExplainedContent` preserves all original JSON bytes verbatim, and `Relayed` returns early on every refusal/non-success outcome.
2. `cmd/server/tool_catalog_binance_trading_key.go:9-17` (~9 lines) — Sensitive path: confirm `trading_get_binance_trading_key_status` remains read-only (`GET /users/me/binance-trading-key/status`) and preserves the web-only setup and never-paste-API-key warnings.
3. `internal/domain/models/domains/replay_reading_hint_domain.go:41-66` and `internal/domain/models/domains/replay_result_domain.go:118-140` (~49 lines) — Confirm replay hint selection (`windowCount` → walk-forward, `segments` → sweep, `summary.liquidationExitCount` → contract + ordinary, `summary` → ordinary) runs after condensation/layout and inserts `readingHint` once inside `result` only when finished.

## Known issues (not introduced here)

- Open Nit `R2-1` (`internal/domain/models/domains/api_tool_domain.go:187-190`, `internal/domain/models/domains/reading_hint_domain.go:52`): for `ExplainedOnceFinishedBy` abilities (`trading_get_symbol_screening_run`), `Relayed` calls `ExplainsReplyWith` before `ExplainsFinishedReplyWith`, resulting in two redundant `json.Unmarshal` parses with identical behavior.
- Pre-existing findings: none recorded.
