# Review Report — Smart DCA & Portfolio Backtest (assistant connector)

Rules: .sdd/REVIEW.md (last updated 2026-12-18)
Design: .sdd/2026-12-23-backtest-smart-dca-portfolio/ARCH.md
Base branch: main

Rounds are appended in order. Never edit a past round; record fixes and dismissals in
later rounds and in the Dismissals table.

---

## Round 1 — PASS

- Date: 2026-12-23
- Reviewer: Gemini (Antigravity review agent) — fresh context: yes
- Reviewed: `d3172ac999ef535684a02552e3fa77de6ce8e893..91b799006c14eb1f56dfee1d748f5a0effef7eac` · working tree clean (excluding untracked `.sdd/2026-12-23-backtest-smart-dca-portfolio/CONTRACT.md` under Ignore paths)
- Files reviewed: 10 (ignored: 5 under `.sdd/**`)
- Scanners: built-in secret scan ran (0) · external SARIF scanners (semgrep/gosec/govulncheck/trivy) not installed · KEV data: 2026-12-23
- Ceiling: no external static or dependency SARIF scanner installed; security review relies on manual Pass B audit plus built-in secret checks; 0 outside-diff candidates reported
- Actively exploited (KEV), anywhere in the repo: none

### Findings

| ID | Grade | Tags | Location | Failing scenario | Status |
|----|-------|------|----------|------------------|--------|
| R1-1 | Nit | | `internal/domain/models/domains/replay_reading_hint_domain.go:59-67` | Given a JSON result containing an explicit null key (`{"twr":null}` or `{"symbolResults":null}`), `json.Unmarshal` populates the `json.RawMessage` field with `[]byte("null")` (`!= nil`), so `Hint()` returns a Smart DCA or portfolio reading hint with `true` instead of `("", false)`, unlike `{"summary":null}`, `{"windowCount":null}`, or `{"segments":null}`. Current `go-trading` omits these keys via nil embedded pointers (`*DcaReportDto`, `*PortfolioReportDto`), so this does not trigger against today's backend, but checking `string(raw) != "null"` (or using typed fields) would keep null-handling consistent across all recognizer keys. | open |

Status values: `open` · `fixed in round {k}` · `dismissed (see Dismissals)` · `recorded` (Pre-existing).

### Earlier findings re-checked this round

*(None — first round.)*

### Spec gaps

- none

---

## Dismissals

Human-only. A dismissed `Important` finding no longer blocks.

| ID | Dismissed by | Date | Reason |
|----|--------------|------|--------|
| | | | |

---

## Summary

- Current verdict: PASS (round 1 of max 3)
- Open Important: none
- Security findings, all rounds: 0 found · 0 fixed · 0 dismissed
- Pre-existing recorded: 0
