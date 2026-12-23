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

## Dismissals

Human-only. A dismissed `Important` finding no longer blocks.

| ID | Dismissed by | Date | Reason |
|----|--------------|------|--------|
| | | | |

---

## Summary

- Current verdict: BLOCKED (round 1 of max 3)
- Open Important: R1-1
- Security findings, all rounds: 0 found · 0 fixed · 0 dismissed
- Pre-existing recorded: 0
