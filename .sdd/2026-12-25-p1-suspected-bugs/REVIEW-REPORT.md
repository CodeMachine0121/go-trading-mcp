# Review Report — p1-suspected-bugs

Rules: .sdd/REVIEW.md (last updated 2026-12-25)
Design: none (bug-fix PR; scope checked against PR #54 description and commit history)
Base branch: origin/main

Rounds are appended in order. Never edit a past round; record fixes and dismissals in
later rounds and in the Dismissals table.

---

## Round 1 — PASS

- Date: 2026-12-25
- Reviewer: Google Gemini (Antigravity) — fresh context: yes
- Reviewed: `339c79c96da7aa0c79bc024b3697b60f3885365f..dde6d0cfd5b98e193c5b23cf8f5d0df7c7586d14` · working tree clean
- Files reviewed: 17 (ignored: 3 — `.sdd/2026-09-17-trading-assistant-connector/CONTRACT.md`, `.sdd/2026-09-17-trading-assistant-connector/PRD.md`, `.sdd/UL-MAP.md`)
- Scanners: `sec_scan.py` built-in secret checks ran (0 candidates); `govulncheck ./...` ran (0 vulnerabilities); `golangci-lint run` ran (0 issues); `tools/singleuse` ran (exit 0); `go vet -tags acceptance ./...` ran (exit 0) · no external SARIF scanner (semgrep/gosec/trivy) installed · KEV data: 2026-12-24
- Ceiling: no external SARIF SAST/SCA scanner installed (Pass B relied on `sec_scan.py` built-in checks, `govulncheck`, `golangci-lint`, and full manual review of the diff and surrounding code); 0 outside-diff scanner candidates
- Actively exploited (KEV), anywhere in the repo: none

### Focus Areas Verified

1. **Minimal fixes with fail-first tests:** Each of the 6 fixes lands in a dedicated, minimal commit with unit and/or acceptance tests that fail before the fix (`0899775` empty/null path refusal, `4326003` >16 MiB success error, `706c783` dead `ToolOutcomeUnknownTool` removal with acceptance test pinning `go-sdk/mcp` `-32602` refusal, `0eda947` acceptance `/health` 200 check, `a127a7b` `backendProgram.Stop` wait after SIGTERM failure, `f4d9257` `.`/`..`/`/` path refusal, `dde6d0c` `backendProgram.Start` `/health` 200 check; `5b05df8` is a PRD clarification). Verified with `go test -race -count=1 ./...` (404 unit tests, all green) and `go test -tags acceptance -count=1 ./test/acceptance/...` (24 acceptance tests, all green).
2. **No unintended behaviour change & byte-identical goldens:** `git diff origin/main...HEAD -- test/acceptance/testdata/` is empty; no `cmd/server/tool_catalog*.go` production file or condenser domain file changed; `TestCatalogueGolden`, `TestRequestGolden`, and `TestCondenserGolden` all pass byte-for-byte.
3. **Path refusal bypass resistance & backend ID compatibility:**
   - `ToolArgumentsDomain.PlainTextAt` decodes JSON strings before checking, so `""`, `null` (JSON `null` unmarshals into Go `string` as a no-op returning `""`), and JSON Unicode escapes (`"\u002e\u002e"`, `"\u002f"`) are refused before escaping.
   - `url.PathEscape` runs after the `.`/`..`/`/` check and encodes `%` → `%25`, `?` → `%3F`, `#` → `%23`, `{`/`}` → `%7B`/`%7D`, whitespace/newlines → `%20`/`%0D`/`%0A`, backslash → `%5C`, and non-ASCII Unicode (e.g. `／` U+FF0F) → UTF-8 percent bytes. Against `go-trading`'s `gin.Default()` router (`UseRawPath = false`), a single `net/http` decode leaves `%2e%2e`, `%2f`, spaces, backslashes, and fullwidth characters inside the single route parameter segment without route escape or header/query/placeholder injection.
   - Query parameters go through `url.Values.Encode()` in `trading_service_proxy.go:233`, keeping path and query separation intact; empty/non-path values remain for the trading service to judge.
   - Checked against all `go-trading` controller `.Param(...)` formats (numeric `uint`/`uint64` IDs, UUID/string identifiers, crypto and stock symbols such as `BTCUSDT`/`2330.TW`/`BRK.B`, RFC3339 `openTime`, and `spot`/`contract` market): none are refused (including `0`, internal dots, and `...`). All path parameters in the catalogue are declared required via `pathParameter()` (`cmd/server/tool_catalog.go:13-16`).
4. **16 MiB ceiling preserves 401 and refusal handling:** `trading_service_proxy.go:103-115` reads `answerSizeCeiling+1` bytes, classifies via `responseOf(statusCode, content[:min(len(content), answerSizeCeiling)])`, and converts to `ErrTradingServiceAnswerTooLarge` only when `response.Outcome == vo.TradingServiceSucceeded && len(content) > answerSizeCeiling`. Oversized 401 still returns `TradingServiceIdentityNotRecognized` (mapped to `ErrReconnectRequired`) and oversized 4xx/5xx still returns `TradingServiceRefused` (cut at 16 MiB), with `defer drainAndClose` bounding residual drain to 64 KiB.
5. **Changed test expectations match PR disclosure:** Only the three test updates and one removed dead-branch unit test explicitly named in PR #54 changed expectations (`TestAnAnswerIsReadOnlyUpToACeiling` → `TestAnAnswerOverTheCeilingIsNeverHandedOnCutAsASuccess`, `TestAnOversizedAnswerStopsDrainingAtTheCeiling`, `TestBuildRequestEscapesAValueThatWouldOtherwiseNameSomethingElse`, and removal of `TestAnAbilityThisConnectorDoesNotHaveIsSaidSoRatherThanAttempted` replaced by `TestConnector_RefusesAToolItDoesNotOfferWithoutAskingTheTradingService`).
6. **Traditional Chinese style & `.sdd/REVIEW.md` fail conditions:** `ErrPathValueNotAllowed` (`放進網址的欄位不能是「.」或「..」，也不能含有「/」`), `ErrTradingServiceAnswerTooLarge` (`交易服務的回答太大，外掛沒有轉交。交易服務已經處理了這次請求，請勿直接原樣重送；請縮小範圍後再決定下一步`), and `README.md` match existing punctuation (`：` / `「」` / `。` / `；`), no trailing period on errors, and domain vocabulary. Zero hits on any `.sdd/REVIEW.md` Fail condition.

### Findings

| ID | Grade | Tags | Location | Failing scenario | Status |
|----|-------|------|----------|------------------|--------|
| R1-1 | Nit | | `internal/domain/service/api_tool_service.go:53` | Unreachable via MCP (verified in `go-sdk@v1.8.0/mcp/server.go:1006-1012` that unregistered tool names return `-32602` before `ApiToolController.handle` runs), but if a future internal Go caller or test invokes `ApiToolService.CallApiTool` with a misspelled or unregistered `ToolName`, the unchecked map lookup yields a zero `ApiToolDomain{}` (`verb == ""`, `pathTemplate == ""`) whose `BuildRequest` succeeds and causes `TradingServiceProxy.Send` to send an unintended authenticated `GET <baseUrl>` with the caller's bearer token instead of failing fast. | open |
| R1-2 | Nit | | `internal/infrastructure/tradingservice/trading_service_proxy.go:108-114` | When the trading service returns HTTP 2xx with a body larger than 16 MiB, `string(content[:min(len(content), answerSizeCeiling)])` allocates an extra 16 MiB heap string copy (and `responseOf` scans it) only to discard `response` on the next line when returning `ErrTradingServiceAnswerTooLarge`, increasing transient memory pressure under concurrent oversized 2xx replies. | open |
| R1-3 | Pre-existing | | `tools/backendanswers/backend_program.go:142` | `http.Get(p.URL + "/health")` uses `http.DefaultClient` (no timeout); if another local process takes the released ephemeral port, accepts the TCP connection, and stalls without sending HTTP headers, `Start` blocks indefinitely instead of reaching the `<-deadline` / `<-ctx.Done()` select below. | recorded |

Status values: `open` · `fixed in round {k}` · `dismissed (see Dismissals)` · `recorded` (Pre-existing).

### Earlier findings re-checked this round

*(Round 1 — none for this feature; Phase 0 review nits R1-1 and R1-2 from `.sdd/2026-12-25-refactor-p0-mcp-safety-net/REVIEW-REPORT.md` are both resolved by commits `0eda947` and `a127a7b`.)*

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
- Pre-existing recorded: 1
