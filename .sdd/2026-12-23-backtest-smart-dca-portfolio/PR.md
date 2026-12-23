<!-- Title (one line, Conventional Commit style, English):
feat(backtest-run): relay smart DCA and portfolio backtests
-->

## Risk: Medium

- **Release ordering requirement:** **Must be released after `go-trading` backend PR #132.** An older trading service ignores unknown JSON fields (so a portfolio request that also carries `initialCapital` could run as an ordinary single-symbol backtest), and because `symbol` and `initialCapital` are no longer marked required client-side on spot replays, missing values rely on the updated backend to refuse them.
- MCP tool catalog schema changed (`cmd/server/tool_catalog*.go`) — `cmd/server/tool_catalog.go`, `cmd/server/tool_catalog_strategy.go` (plus tests `cmd/server/tool_catalog_backtest_run_test.go`, `cmd/server/tool_catalog_contract_backtest_test.go`, `cmd/server/tool_catalog_smart_dca_portfolio_test.go`)
- More than 300 changed lines — 469 changed lines outside Ignore paths (+436 / −33 across 10 files)
- Sensitive paths touched: none
- Owners required: none found
- Note on contract gate (`CONTRACT.md`): static audit shows 19/27 clauses ✅ conforming per Jev's untouched rule table (shadow audit: 26/27 conforming, 1 shallow test on AC-21's per-feature 3,000-byte delta; 0 orphans; 0 real code failures). The four automated low-confidence Jev flags (`AC-7` 🔴 violation at 0.23, `AC-4` ❌ gap at 0.36, `AC-11` and `BR-2` 🟠 mis-asserted) and four `unclear` clauses (`AC-9`, `AC-12`, `AC-13`, `BR-3`) were re-checked and corroborated passing in `CONTRACT.md` Recheck & Corroboration Notes. Proceeding to PR per explicit user instruction.

## Summary

Signed-in users can now ask an assistant to submit **Smart DCA** (定期定額累積) and **portfolio** (投資組合回測) spot backtests — separately or combined in one run — through the existing spot replay abilities (`trading_backtest_strategy_script` and `trading_backtest_trading_strategy`) without adding any new tool. Settings, missing-field refusals (including the backend's `field` name), and all finished report figures are relayed verbatim without client-side validation or default-filling, while contract replay abilities remain unchanged and still require `symbol` and `initialCapital`. When reading a finished run via `trading_get_backtest_run`, long `deposits` and `orders` lists are capped to the latest 100 entries (with `depositTotalCount` / `orderTotalCount` added only when shortened) and the report receives a tailored `readingHint` that leads with `twr`, `xirr`, and `dcaBaselineComparison`, warns not to count deposits as profit or treat `null` as `0`, explains portfolio `correlationMatrix` ordering and per-symbol `dcaBaselineComparison`, and notes that Taiwan stock splits are restored while cash dividends are not.

## Changes

| Area | What changed | Lines |
|---|---|---|
| Ability catalog (`cmd/server/tool_catalog.go`, `cmd/server/tool_catalog_strategy.go`) | Split `symbol` and `initialCapital` out of shared `backtestParameters()` into optional `spotBacktestParameters()` (adding `executionMode`, `recurringDeposit`, `orderSizing`, `allowScaleIn`, `portfolio`) and required `contractBacktestParameters()`; added Smart DCA / portfolio submission guide on `trading_get_backtest_run` and run-list hints on `trading_list_backtest_runs` | +37 / −10 |
| Replay condensing & reading hints (`internal/domain/models/domains/replay_reading_hint_domain.go`, `replay_result_domain.go`) | Added Smart DCA, portfolio, combined Smart DCA + portfolio, and Taiwan price-adjustment reading hints checked ahead of the ordinary `summary` case; generalized the 100-item tail-capping loop to cover `closedTrades`, `deposits`, and `orders` | +50 / −13 |
| Tests (`cmd/server/tool_catalog_*_test.go`, `internal/domain/models/domains/tests/*_test.go`) | Added `tool_catalog_smart_dca_portfolio_test.go` covering spot relay, omitted defaults, contract exclusion, guide wording, unfinished runs, and verbatim refusals; updated replay hint, deposit/order capping, and existing catalog tests | +333 / −7 |
| Documentation (`README.md`) | Documented Smart DCA and portfolio spot backtest usage, `deposits`/`orders` condensation, and `trading_list_backtest_runs` behavior | +16 / −3 |

*(Excludes `.sdd/**` specification, architecture, test-plan, contract, review, and glossary documents: 7 files, +709 / −2.)*

## Testing

- `go build ./...`, `go vet ./...`, and `gofmt -l ./cmd ./internal` on `89b4fc9`: clean (0 issues)
- `go test -race -count=1 ./...` on `89b4fc9`: 6/6 packages passed (395/395 top-level tests, 635 subtests passed)
  - `TestTheCatalogStaysWithinPayloadSizeBudgets`: `tools=114`, `raw=78900` bytes (+2,739 vs 76,161 baseline, ≤ 3,000 per-feature allowance and ≤ 98,304 total), `gzip=19398` bytes (≤ 24,576), `approximate tokens=22411`, `max single tool=3857` bytes (≤ 5,120), `instructions=1344` chars (≤ 2,048); `TestNoLongSentenceIsRepeatedAcrossAbilities`: 0 violations
  - Reading hint lengths: Smart DCA 563 chars, portfolio 790 chars, portfolio of Smart DCA 807 chars (limit ≤ 1,000 chars)
- End-to-end acceptance tests: none for this feature (no `AC-PLAN.md`)
- Spec conformance (`CONTRACT.md`): 19/27 clauses conform per Jev untouched rule table (shadow audit: 26/27 conform, 1 shallow test on AC-21's per-feature delta; 0 orphans; all mapped corroboration tests pass — see Risk note)
- Independent review (`REVIEW-REPORT.md`): 1 round (`PASS`), reviewer Gemini (Antigravity review agent, fresh context); 0 Important found, 0 fixed, 0 dismissed; 0 security findings across all rounds (built-in secret scan clean; external SARIF scanners `semgrep`/`gosec`/`govulncheck`/`trivy` not installed locally)

## How to revert

No database schema, persisted state, or runtime configuration change; revert the merge commit.

## Where to look first

1. `cmd/server/tool_catalog_strategy.go:129-227` (~99 lines) — Confirm `spotBacktestParameters()` loosens `symbol` / `initialCapital` and adds the 5 optional Smart DCA and portfolio parameters exclusively on the two spot replay abilities, `contractBacktestParameters()` keeps `symbol` / `initialCapital` required without the new parameters, and `trading_get_backtest_run` / `trading_list_backtest_runs` descriptions state the submission, ask-first, and run-list rules.
2. `internal/domain/models/domains/replay_reading_hint_domain.go:20-81` (~62 lines) — Confirm `twr` (Smart DCA) and `symbolResults` (portfolio) detection runs ahead of the ordinary `summary` branch, composes all three new report variants with the Taiwan split/dividend note, and leaves ordinary single-position hints untouched (note open Nit `R1-1` on lines 59–67).
3. `internal/domain/models/domains/replay_result_domain.go:19-28` and `internal/domain/models/domains/replay_result_domain.go:92-98` (~17 lines) — Confirm the shared `condensedRecordLists` loop caps `closedTrades`, `deposits`, and `orders` to the latest 100 raw JSON elements and adds `depositTotalCount` / `orderTotalCount` only when truncated, leaving all numeric figures and unfinished runs untouched.

## Known issues (not introduced here)

- Open Nit `R1-1` (`internal/domain/models/domains/replay_reading_hint_domain.go:59-67`): if a result JSON explicitly contains `"twr":null` or `"symbolResults":null`, `json.RawMessage` is populated with `[]byte("null")` (`!= nil`), so `Hint()` treats it as present rather than absent. Current `go-trading` omits these keys via nil embedded pointers, so it does not trigger against today's backend.
- Pre-existing findings: none recorded.
