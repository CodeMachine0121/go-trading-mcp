# Review Report — 2026-12-23-mcp-catalog-slimming

Rules: `.sdd/REVIEW.md` (last updated 2026-12-18)
Design: `.sdd/2026-12-23-mcp-catalog-slimming/ARCH.md`
Base branch: `main`

Rounds are appended in order. Never edit a past round; record fixes and dismissals in
later rounds and in the Dismissals table.

---

## Round 1 — BLOCKED

- Date: 2026-12-23
- Reviewer: Gemini (Antigravity CLI) — fresh context: yes
- Reviewed: `d822477..f5752a1` · working tree clean
- Files reviewed: 48 (ignored: 8 — `.sdd/**`)
- Scanners: builtin secrets ran (0) · semgrep missing · osv-scanner missing · trivy missing · gitleaks missing · KEV data: fresh 2026-12-23
- Ceiling: no external SAST/SCA scanner installed (`semgrep`, `osv-scanner`, `trivy`, `gitleaks` missing); manual security pass covered all 48 diff files (no `go.mod` or dependency changes); 0 outside-diff candidates; trading service (`go-trading`) wire DTOs live outside this repository and were not inspected directly
- Actively exploited (KEV), anywhere in the repo: none

### Findings

| ID | Grade | Tags | Location | Failing scenario | Status |
|----|-------|------|----------|------------------|--------|
| R1-1 | Important | | `internal/domain/models/domains/reading_hint_domain.go:35-38`, `cmd/server/tool_catalog_automation.go:56,69,79,113` | `ExplainsFinishedReplyWith` unconditionally returns `false` whenever top-level `"status"` is `"queued"` or `"running"`, and `ApiToolDomain.Relayed` runs it for strategy bot tools (`trading_get_strategy_bot`, `trading_run_strategy_bot_now`, `_create_`, `_update_`) as well as async runs. Given a running strategy bot reply carrying `"status":"running"` (e.g. `{"id":7,"status":"running","watchedSymbols":[{"symbol":"BTCUSDT","haltReason":"scriptFailed"}],"autoOrderEnabled":true}`), `Relayed` strips `readingHint` completely — omitting the `haltReason` guide and `autoOrderEnabled` real-money warning even though `trading_get_strategy_bot`'s description tells the assistant to read them from `readingHint`. `aStrategyBotReply` in `cmd/server/tool_catalog_reading_hint_test.go:16` omits the bot's status field, so tests never exercise a running bot. (If the trading service serializes bot running state as a boolean rather than `"status":"running"`, this cannot trigger today and can be dismissed by a human after verifying the backend DTO — or decoupled so only async run endpoints skip `queued`/`running`.) | open |
| R1-2 | Nit | | `README.md:274,288` | README still says `"回覆機器人的七件能力說明 watchedSymbols"` and `"回覆機器人的七件能力說明每個監聽標的上的 allocationPercentage"`, contradicting `README.md:319` (`"建立、讀取、修改、立刻跑一輪這四件的回覆帶 readingHint"`) and the implementation where only those 4 abilities attach `readingHint` (`trading_list_strategy_bots` points to `trading_get_strategy_bot`, and `trading_start_strategy_bot` / `trading_stop_strategy_bot` carry neither) | open |
| R1-3 | Nit | | `cmd/server/tool_catalog_symbol_screening_test.go:118-120` | `TestSubmittingAScreeningNeedsAProfileAndSymbols` dropped its assertion for `"照使用者貼的原樣"` when that text moved from the tool description to the `symbols` parameter box (`cmd/server/tool_catalog_symbol_screening.go:69`) → removing that instruction from the `symbols` box would no longer fail any test | open |
| R1-4 | Nit | | `cmd/server/tool_catalog_spot_trade_journal_test.go:216-220` | `TestASpotStrategyBoxSaysOnlyASpotStrategyFits` dropped `"合約交易策略會被拒絕"` when shortening `tradingStrategyId` without adding `assertRefusalReaches` (unlike its contract counterpart `cmd/server/tool_catalog_trade_journal_test.go:162`); similarly `cmd/server/tool_catalog_backtest_run_test.go:125` dropped `"預設 20"` / `"最多 200"` from the description assertion without asserting them on the `limit` query box | open |
| R1-5 | Nit | | `cmd/server/tool_catalog_multi_symbol_strategy_bot_test.go:150-158`, `cmd/server/tool_catalog_trade_journal_test.go:318-323` | Two test names no longer match what they assert after wording drops (`TestReadingABotsRoundsSaysEachRecordNamesItsSymbol` no longer checks `symbol` in the description; `TestRecordingATradeSaysAnUnlabelledFirstRecordOpensThePosition` only checks `"kind":"entry"` in the example and required fields) | open |

### Pass Notes

- **`.sdd/REVIEW.md` Fail conditions:** All 9 checked explicitly across the 48 reviewed files — 0 hits (domain dependency direction intact; no entities touched; no float money; no `any`/`interface{}` in domain/application; no raw boundary errors leaked; pure value receivers / const hints with no concurrency hazards; mocks untouched; no new interfaces; all catalogue budgets lowered and how-to-read text moved into `readingHint`).
- **Sensitive path (`cmd/server/tool_catalog_binance_trading_key.go`):** Remains read-only (`GET /users/me/binance-trading-key/status`), retains the web-only and never-paste-key warnings on both the tool and `connectorInstructions`, and leaves auth/authorization middleware untouched.
- **No-behaviour-change check:** Independent schema diff of `tools/list` (descriptions stripped) between `d822477` and `f5752a1` confirmed all 114 tool names, parameter names/order/types/required lists are 100% identical, with zero changes to request verbs, paths, query/body routing, wait tiers, or condensation limits.
- **Security pass:** No secrets found; `ReadingHintDomain.ToExplainedContent` validates JSON object structure via `json.Unmarshal` before slicing at the closing brace and encodes `readingHint` via `json.NewEncoder` with `SetEscapeHTML(false)`, preventing JSON injection; `ApiToolDomain.Relayed` returns early on all non-`TradingServiceSucceeded` outcomes so refusals and auth errors are never altered.

### Spec gaps

- None (PRD US-03 "Not finished yet" already scopes the running-status omission to backtests and symbol screenings, not strategy bots; `R1-1` is an implementation/design over-generalization in `ARCH.md` §3 and `ReadingHintDomain.ExplainsFinishedReplyWith`).

---

## Round 2 — PASS

- Date: 2026-12-23
- Reviewer: Gemini (Antigravity CLI) — fresh context: yes
- Reviewed: `68da929..ab165bf` (round-2 delta) and full `d822477..ab165bf` (`main...HEAD`) · working tree clean
- Files reviewed: 12 in round-2 delta (ignored: 1 — `.sdd/**`); 48 across `main...HEAD` (ignored: 9 — `.sdd/**`)
- Scanners: builtin secrets ran (0) · semgrep missing · osv-scanner missing · trivy missing · gitleaks missing · KEV data: fresh 2026-12-23
- Ceiling: no external SAST/SCA scanner installed (`semgrep`, `osv-scanner`, `trivy`, `gitleaks` missing); manual security pass covered both the 12-file round-2 delta and all 48 diff files in `main...HEAD` (no `go.mod` or dependency changes); 0 outside-diff candidates
- Actively exploited (KEV), anywhere in the repo: none

### Findings

| ID | Grade | Tags | Location | Failing scenario | Status |
|----|-------|------|----------|------------------|--------|
| R2-1 | Nit | | `internal/domain/models/domains/api_tool_domain.go:187-190`, `internal/domain/models/domains/reading_hint_domain.go:52` | For an ability declared with `ExplainedOnceFinishedBy` (`trading_get_symbol_screening_run`), `Relayed` unconditionally invokes `ExplainsReplyWith` (1st `json.Unmarshal`), discards the boolean when `readingHintWaitsForFinish` is true to call `ExplainsFinishedReplyWith` (2nd `json.Unmarshal`), which delegates back to `ExplainsReplyWith` (3rd `json.Unmarshal`), before `ToExplainedContent` parses a 4th time. Using `if/else` in `Relayed` and checking `fields[fieldName]` directly in `ExplainsFinishedReplyWith` removes two redundant parses with identical behaviour. | open |

### Earlier findings re-checked this round

| ID | Was | Now | Evidence |
|----|-----|-----|----------|
| R1-1 | open | fixed | `058da76`: `ReadingHintDomain.ExplainsReplyWith` (`reading_hint_domain.go:29-37`) ignores `status`/`runState` and checks only that the reply is a JSON object with a non-null recognition field; `ApiToolDomain.ExplainedBy` (`api_tool_domain.go:139-146,185-194`) uses `ExplainsReplyWith` for all 4 strategy bot abilities (`tool_catalog_automation.go:56,69,79,113`), while `ExplainedOnceFinishedBy` (`api_tool_domain.go:151-158`) and `ReplayResultDomain` (`replay_result_domain.go:133`) keep `ExplainsFinishedReplyWith` (`reading_hint_domain.go:41-53`) for async runs (`trading_get_symbol_screening_run`, `trading_get_backtest_run`). Failing scenario (`{"id":7,"status":"running","watchedSymbols":[...],"autoOrderEnabled":true}` as well as `"runState":"running"`, `"runState":"stopped"`, `"status":"queued"`) now attaches `readingHint` containing both `haltReason` and `autoOrderEnabled`, pinned by `TestAStrategyBotIsExplainedWhateverStateItIsIn` (`cmd/server/tool_catalog_reading_hint_test.go:115-129`) and `TestAReplyThatIsNotARunIsExplainedInAnyState` (`internal/domain/models/domains/tests/reading_hint_domain_test.go:32-53`). |
| R1-2 | open | fixed | `ab165bf`: `README.md:273,287` updated from `"回覆機器人的七件能力"` to `"建立、讀取、修改、立刻跑一輪這四件的回覆帶 readingHint"` and `"同樣這四件的 readingHint"`, matching `README.md:319` and `tool_catalog_automation.go`. |
| R1-3 | open | fixed | `090551a`: `TestSubmittingAScreeningNeedsAProfileAndSymbols` (`cmd/server/tool_catalog_symbol_screening_test.go:121`) now asserts `"照使用者貼的原樣"` on `boxDescription(t, "trading_submit_symbol_screening_run", "symbols")`. |
| R1-4 | open | fixed | `090551a`: `TestASpotStrategyBoxSaysOnlyASpotStrategyFits` (`cmd/server/tool_catalog_spot_trade_journal_test.go:220`) adds `assertRefusalReaches(t, "trading_record_spot_trade", "只能指名 K 線（現貨）交易策略")`; `TestListingBacktestRunsFiltersOnlyWhatWasAsked` (`cmd/server/tool_catalog_backtest_run_test.go:128-130`) asserts `"預設 20"` and `"上限 200"` on `boxDescription(t, "trading_list_backtest_runs", "limit")`. |
| R1-5 | open | fixed | `090551a` & `ab165bf`: renamed to `TestReadingABotsRoundsSaysTheirOrderAndHowManyAreKept` (`cmd/server/tool_catalog_multi_symbol_strategy_bot_test.go:149`) and `TestRecordingATradeShowsAnEntryRecordAndItsRequiredFields` (`cmd/server/tool_catalog_trade_journal_test.go:318`), with `ARCH.md` §8 updated to match. |

### Pass Notes

- **`.sdd/REVIEW.md` Fail conditions:** All 9 re-checked across `main...HEAD` — 0 hits (domain imports stay within stdlib + domain `dto`/`vo`; no entities touched; no float money; no `any`/`interface{}` in domain/application; no raw boundary errors leaked; pure value receivers and `const` strings with no shared mutable state; mocks untouched; no new interfaces; all catalogue budgets tightened and how-to-read text moved to `readingHint`).
- **Budget & suite verification (`ab165bf`):** `go test -count=1 ./...` passes across all packages; `gofmt -l ./cmd ./internal` and `go vet ./...` are clean. `TestTheCatalogStaysWithinPayloadSizeBudgets` passes (`tools=114`, `raw=76161` ≤ `98304`, `gzip=18521` ≤ `24576`, `approximate tokens=21610`, `max single tool=3685` ≤ `5120`, `instructions=1344` ≤ `2048`), along with `TestTheAssembledConnectorServesJsonAndGzipOverTheWireWithinBudget` and `TestNoLongSentenceIsRepeatedAcrossAbilities` (`0` violations).
- **No-behaviour-change check (`d822477` vs `ab165bf`):** Independent probe comparing all 114 tools between `main` and `HEAD` verified `0` diffs across tool names, parameter names/order/kinds/required lists, HTTP verbs, path templates, query/body routing, wait tiers (`LiveUpdateWaitLimit`, `ResponseWaitLimit`), and refusal pass-through (all 114 tools return `TradingServiceRefused` verbatim without `readingHint`).
- **Security pass:** `sec_scan.py` reported 0 secret candidates and 0 KEV hits on both `68da929..HEAD` and `main...HEAD`. Manual pass confirmed `cmd/server/tool_catalog_binance_trading_key.go` remains read-only with web-only and never-paste-key warnings intact, auth/authorization paths are untouched, `ToExplainedContent` validates JSON object structure before insertion and JSON-encodes `readingHint` safely, and `Relayed` returns early on every non-`TradingServiceSucceeded` outcome.

### Spec gaps

- None.

---

## Dismissals

Human-only. A dismissed `Important` finding no longer blocks.

| ID | Dismissed by | Date | Reason |
|----|--------------|------|--------|
| | | | |

---

## Summary

- Current verdict: PASS (round 2 of max 3)
- Open Important: none
- Security findings, all rounds: 0 found · 0 fixed · 0 dismissed
- Pre-existing recorded: 0
