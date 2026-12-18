# Review Report — 2026-12-18-backtest-risk-adjusted-returns

Rules: .sdd/REVIEW.md (last updated 2026-12-18)
Design: ARCH.md
Base branch: origin/main

Rounds are appended in order. Never edit a past round; record fixes and dismissals in
later rounds and in the Dismissals table.

---

## Round 1 — PASS

- Date: 2026-12-18
- Reviewer: Google Gemini (Antigravity) — fresh context: yes
- Reviewed: `9fa1756aa42b794641454ef90b57116df41dae0a..6695d168c0c333d07a1e863baa7e85299d5efcbc` · working tree clean
- Files reviewed: 2 (ignored: 5)
- Scanners: builtin-secrets ran (0) · semgrep missing · osv-scanner missing · trivy missing · gitleaks missing · KEV data: fresh 2026-12-17
- Ceiling: no external SAST or dependency scanner installed; manual Pass B only; 0 outside-diff candidates not reviewed
- Actively exploited (KEV), anywhere in the repo: none

### Findings

| ID | Grade | Tags | Location | Failing scenario | Status |
|----|-------|------|----------|------------------|--------|
| R1-1 | Nit | | cmd/server/tool_catalog_short_term_replay_test.go:216 | Test fixture passes top-level `{"summary":...,"equityCurve":...}` rather than the `{"result":{"summary":...,"equityCurve":...}}` envelope returned by `GET /backtest-runs/{id}`; if `"result"` recursion in `ReplayResultDomain.condense` were ever removed, this test would still pass | open |

Status values: `open` · `fixed in round {k}` · `dismissed (see Dismissals)` · `recorded` (Pre-existing).

### Spec gaps

Business rules a finding revealed that the PRD does not state. Add them to `PRD.md` as
scenarios.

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
