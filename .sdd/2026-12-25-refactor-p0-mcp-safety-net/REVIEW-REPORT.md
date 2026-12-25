# Review Report — refactor-p0-mcp-safety-net

Rules: .sdd/REVIEW.md (last updated 2026-12-25)
Design: .sdd/2026-12-25-refactor-p0-mcp-safety-net/DESIGN.md
Base branch: main

Rounds are appended in order. Never edit a past round; record fixes and dismissals in
later rounds and in the Dismissals table.

---

## Round 1 — PASS

- Date: 2026-12-25
- Reviewer: Gemini Neon (High) (Antigravity) — fresh context: yes
- Reviewed: `2d19f8fedf501dcf582d059172d48fd7bd4a8d41..89e3551950766dd04ac3fc34aca118be815a97ed` · working tree clean
- Files reviewed: 226 (ignored: 4 — `go.sum`, `.sdd/REVIEW.md`, `.sdd/2026-12-25-refactor-p0-mcp-safety-net/BRIEF.md`, `.sdd/2026-12-25-refactor-p0-mcp-safety-net/DESIGN.md`; `test/acceptance/testdata/**` was reviewed per `.sdd/REVIEW.md`)
- Scanners: `sec_scan.py` built-in secret checks ran (0 candidates); `govulncheck@v1.10.0 ./...` ran (0 vulnerabilities); `golangci-lint` v2.15.0 ran (0 issues); `tools/singleuse` ran (exit 0, 31 baseline entries) · no external SARIF scanner (semgrep/gosec/trivy) installed · KEV data: 2026-12-24
- Ceiling: no external SARIF SAST/SCA scanner installed (Pass B relied on `sec_scan.py` built-in checks, `govulncheck`, `golangci-lint`, and full manual review of the diff); 0 outside-diff scanner candidates
- Actively exploited (KEV), anywhere in the repo: none

### Focus Areas Verified

1. **No behaviour change except repeated-tool-name guard:** Only 8 production `.go` files changed across `main...HEAD` — 5 are `goimports`-only, `internal/domain/models/domains/replay_result_domain.go:152` drops a redundant `json.RawMessage(...)` conversion, `internal/infrastructure/tradingservice/trading_service_proxy.go:96,128,182` adds two verified `//nolint:bodyclose // closed by drainAndClose` annotations (both immediately followed by `defer drainAndClose(httpResponse.Body)`) plus `defer func() { _ = httpResponse.Body.Close() }()` (preserving non-draining SSE close), and `internal/domain/service/api_tool_service.go:26-28` adds the agreed duplicate-tool-name panic. `git log --name-status main..HEAD -- test/acceptance/testdata` shows strictly `A` (never modified after recording). Commit `89e3551` added 4 HTML-escaping golden pairs at `HEAD`, and running `HEAD`'s entire golden suite (`TestCatalogueGolden`, `TestRequestGolden`, `TestCondenserGolden`) against unmodified `main` (`2d19f8f`) in a scratch copy passed with exit 0. Both catalogue golden SHA-256 hashes match `DESIGN.md` §1 (`88537f01...`, `91eacac4...`). Unit test count grew from 395 to 400 with 0 tests removed and 0 expected values altered.
2. **Byte-exact goldens & deliberate update path:** `test/acceptance/golden_test.go:42-65` compares raw bytes with `bytes.Equal`, `.gitattributes` sets `test/acceptance/testdata/** -text`, and `checkTestdataIsUsed()` fails full runs on unused files. Verified in an isolated scratch copy: mutating 1 byte in `tools_list.json` failed at byte 100 (`changed: trading_add_chart_drawings`), and mutating 1 character (`。` → `！`) in `cmd/server/tool_catalog.go` (`trading_health`) failed both uncompressed and gzip `TestCatalogueGolden` cases at byte 46962 (`changed: trading_health`). Verified `CI=true go test -tags acceptance ./test/acceptance -run TestCatalogueGolden -update` exits 1.
3. **Black-box acceptance tests:** All 9 Go files in `test/acceptance/` carry `//go:build acceptance` and import nothing from `github.com/CodeMachine0121/go-trading-mcp/...`. `TestMain` compiles `./cmd/server` once into a temp directory (`defer os.RemoveAll`), each test runs an isolated subprocess with clean `Env`, `t.TempDir()`, free port, `httptest` stand-in, and LIFO `t.Cleanup` teardown (killing the connector before closing the `httptest` server). Passed `go test -tags acceptance ./test/acceptance -count=3` (8.9s).
4. **Fixtures & `tools/backendanswers` safety:** Full scan of `test/acceptance/testdata/backend/**` (1.0 MB, under 1.5 MB limit) and `edge/**` found zero secrets, tokens, emails, or personal data. `tools/backendanswers` reads the backend repo read-only via `git rev-parse --verify` + `git archive` into a temp folder, spins up a throwaway `postgres:17-alpine` container on `127.0.0.1::5432` removed with non-context `docker rm --force --volumes`, builds child `migrate`/`server` `Env` from scratch (never inheriting `os.Environ()`), generates a random per-run signing key, redirects all 23 outbound URL env vars of `go-trading` `4065d8e` plus `HTTP_PROXY`/`HTTPS_PROXY` to `127.0.0.1:1`, enforces matching `GOARCH` on `-check`, and masks all dynamic IDs/timestamps present in the 23 recorded answers.
5. **Rules & `CLAUDE.md`:** All 6 shared rule files (`architecture.md`, `background-jobs.md`, `code-style.md`, `naming.md`, `persistence.md`, `testing.md`) are byte-identical (`cmp -s`) to `/Users/james/workspace/SideProjects/Cajex/cajex/.claude/rules/` and `go-trading` branch `refactor/p0-cajex-rules` (`d14c8d6c`). `.claude/rules/README.md` is byte-identical to `go-trading` `refactor/p0-cajex-rules`. Adapted files (`refactoring.md`, `architecture/go-package-by-feature.md`, `testing/go-package-by-feature.md`, `CLAUDE.md`) are consistent with `go-trading` PR 133 and accurately reflect MCP's 18 packages, migration notice, Traditional Chinese user-facing text, gomock until Phase 7, and golden workflow.
6. **CI & `.sdd/REVIEW.md` fail conditions:** `.github/workflows/ci.yml` splits `verify` into parallel `static`, `test` (unit + `-race`), and `acceptance` jobs with `publish` requiring `[static, test, acceptance]`; `publish`, `prune`, and `deploy` gating (`github.event_name == 'push' && github.ref == 'refs/heads/main'`), permissions, and steps are unchanged; all 8 Actions are pinned to commit SHAs; every job has `timeout-minutes` (15m, 10m for `prune`/`deploy`); nothing is silently skipped (`go vet -tags acceptance`, `golangci-lint` v2.15.0, `singleuse`, mock freshness, `govulncheck` v1.10.0, compiler-matches-Dockerfile check, `acceptance` + `git diff --exit-code`). Zero hits on any `.sdd/REVIEW.md` Fail condition.

### Findings

| ID | Grade | Tags | Location | Failing scenario | Status |
|----|-------|------|----------|------------------|--------|
| R1-1 | Nit | | `test/acceptance/connector_harness_test.go:129-132` | If another local HTTP server binds the just-closed ephemeral port before `./server` listens and returns `404` on `GET /health`, `http.Get` succeeds with `err == nil`; because `response.StatusCode` is not checked, `tryStartConnector` returns `(started, true)` pointing at the wrong server while `./server` exits with `address already in use`, bypassing the 5-attempt port retry loop. | open |
| R1-2 | Nit | | `tools/backendanswers/backend_program.go:160-163,178-179` | If the backend child process exits on its own mid-plan and `stopping.Process.Signal(syscall.SIGTERM)` returns an error (`os.ErrProcessDone` / `ESRCH`), `Stop()` returns early without waiting on `<-p.ended`; `LastOutput()` discards the error and immediately reads `p.output.Bytes()`, leaving a small data-race window if `os/exec` is still flushing the pipe into `p.output`. | open |

Status values: `open` · `fixed in round {k}` · `dismissed (see Dismissals)` · `recorded` (Pre-existing).

### Earlier findings re-checked this round

*(Round 1 — none)*

### Spec gaps

None.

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
