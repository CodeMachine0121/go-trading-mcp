# Review Report: Conventional Code

One section per wave. The author records what was checked; the reviewer adds the round and its verdict.

## Wave 1: behaviour in place

**Range:** `eed6261..` up to the commit that adds this section. **Review:** not done yet.

### Checked by the author

| Check | Result |
|---|---|
| Every commit | build, vet, lint, `singleuse`, unit and acceptance tests green; `test/acceptance/testdata` identical to `c751ce0` |
| End of the wave | `go test -race ./...` green; `go generate ./...` changes nothing |
| Unit test functions | 404 → 420, none lost |
| Acceptance test functions | 24 → 24 |
| Coverage (§3.3) | 95.6% → 95.9% |
| `singleuse` baseline | 31 → 29 |
| Changed expected values | none. In tests that were there before, only the builder calls of the condensers changed, and cases were added |

Two comparisons with `c751ce0` go beyond the goldens. They were run by hand and are not in the repository:

- **Condensers and hints:** both versions got the same random answers, 20,000 before each commit from
  `refactor(k-candle)` on: spaces between the tokens, equal keys, wrong shapes, cut JSON, broken UTF-8, limits hit
  exactly. Every output was the same byte for byte.
- **gzip:** 300,000 random `Accept-Encoding` and `Vary` headers. Same headers and body.

### Do the guards bite? (`DESIGN.md` §3.4)

Each break was made in a copy of the sources.

| Break | What failed |
|---|---|
| The long wait taken off `trading_add_to_watchlist` | `TestEveryToolWaitsAsLongAsWrittenHere`; all goldens and acceptance tests stayed green, as the design says |
| The methods of replace and remove swapped | `TestRequestGolden` and the proxy's own test |
| One table left out of `apiToolCatalog` (there is no `registerFeatures` yet) | `TestCatalogueGolden` and the tests of those tools |
| HTML escaped in `rawjson` | 8 cases of `TestCondenserGolden`, and `TestCondenserGolden_Envelope` |
| One name declared twice | the connector does not start: `api tool "trading_health" is declared twice` |

### Where the code differs from the design

- `rawjson` has more than §5.1 first listed: `Fields`, `ParseFields`, `List.Last`, `List.Equal`, `Encode`, `IsPresent`,
  `OrNull`. The matrix, the windows and the runs of a bot have keys in a fixed order, which `Object` would sort.
  §5.1 is up to date.
- `verdictInspections` also holds the clock and looks into the memory first, so that finding, asking and remembering
  are in one place.

### Left for wave 4

`TradingServiceProxy.Send`, `InspectConnectorAuthorization` and `send`, `ApiToolDomain.BuildRequest` and
`FailureReasonDomain`. No function in `internal/` is nested deeper than 3.

## Wave 1 — independent review

**Verdict: PASS**

- **Date:** 2026-12-25
- **Reviewer:** Gemini (independent model, fresh context)
- **Reviewed range:** `eed6261..3ea45b4` · working tree clean
- **Files reviewed:** 39 code/test/tool files (5 `.sdd/**` files outside diff count per `.sdd/REVIEW.md`, with `.sdd/REVIEW.md` Sensitive paths verified)
- **Scanners & ceiling:** `sec_scan.py` ran (built-in secret scan: 0 candidates; no external SARIF scanners installed; KEV data fresh `2026-12-24`, 0 KEV hits; 0 outside-diff candidates). Manual integration, edge-case, concurrency, and security passes completed. Contract audit is a static conformance audit supplemented by running the existing verification suite.
- **Independent checks run on `3ea45b4`:** `go build ./...`, `go vet ./...`, `go vet -tags acceptance ./test/acceptance/...`, `golangci-lint run` (0 issues), `go run ./tools/singleuse` (0 issues; baseline 29, ceiling 29, agreed exceptions 0), `go generate ./...` (clean), `go test -race ./...` (420 unit tests, green), `go test -tags acceptance ./test/acceptance -count=1` (24 acceptance tests, green), coverage `95.9%` (baseline `95.6%`), `git diff eed6261..3ea45b4 -- test/acceptance/testdata` (empty, byte-identical).

### Contract audit (`DESIGN.md` §5 Wave 1)

| Clause | Scope | Shadow audit | Jev audit | Status |
|---|---|---|---|---|
| W1-01 | Wait table pins all 114 tools (`cmd/server/tool_catalog_waiting_test.go:14-71`) | asserts-oracle / produces-oracle | asserts-oracle 0.77 / unclear 0.41 (test-only clause; verified all 13 `Waiting`/`Watching` declarations in `cmd/server/tool_catalog*.go`) | conforms |
| W1-02 | R1-1: refuse undeclared tool name before sending (`api_tool_service.go:47-63`) | asserts-oracle / produces-oracle | asserts-oracle 0.83 / produces-oracle 1.00 | conforms |
| W1-03 | R1-2: refuse oversized 2xx answer without 16 MiB string copy, keeping 401/refusal cut text (`trading_service_proxy.go:105-124`) | asserts-oracle / produces-oracle | asserts-oracle 0.87 / produces-oracle 0.87 | conforms |
| W1-04 | R1-3: 1 s health client timeout + context cancellation (`tools/backendanswers/backend_program.go:126-168`) | asserts-oracle / produces-oracle | asserts-oracle 0.67 / produces-oracle 0.91 | conforms |
| W1-05 | `internal/utilities/rawjson` contract (§5.1) | asserts-oracle / produces-oracle | asserts-oracle 0.84 / produces-oracle 0.79 | conforms |
| W1-06 | `CondensedBy` function field replaces `ResponseCondensationKind` switch (`api_tool_domain.go:45-161`) | asserts-oracle / produces-oracle | asserts-oracle 0.97 / produces-oracle 0.96 | conforms |
| W1-07 | Live SSE peek extracted to `liveAnswer.FirstUpdate` (`live_answer.go:17-70`) | asserts-oracle / produces-oracle | asserts-oracle 0.63 / produces-oracle 0.60 | conforms |
| W1-08 | Gzip `Accept-Encoding` negotiation on `acceptedEncodings`/`encodingParameters` (`gzip_response_middleware.go:85-156`) | asserts-oracle / produces-oracle | asserts-oracle 0.31 / produces-oracle 0.68 (remaining cases at lines 17-62, 105-185 verified directly) | conforms |
| W1-09 | Coalesced authorization inspection in `verdictInspections` + inline `verify` in `Guard` (`verdict_inspections.go:14-64`, `connector_authorization_controller.go:38-61`) | asserts-oracle / produces-oracle | asserts-oracle 0.76 / produces-oracle 0.83 | conforms |

### Focus checks

1. **Behaviour unchanged:** `test/acceptance/testdata` has zero diff; zero existing test functions were removed or had expected values edited (only `baselineCeiling` lowered `31 -> 29` per plan and `.CondensingXxx()` builder calls updated to `.CondensedBy(...)`). All rewrites (`rawjson`, K-candle, strategy-bot, strategy-script, chart-drawing, replay/recordList/runResult, parameter-sweep, walk-forward, reading hint, `live_answer`, `gzip`, `verdict_inspections`) preserve exact byte-level output and edge-case semantics across empty, `null`, huge/decimal numbers, unicode, HTML characters (`SetEscapeHTML(false)`), duplicate keys (last wins for `Object`, first-seen order for `sweepSegment`), malformed JSON, `Accept-Encoding` q-value / `Vary` edge cases, and singleflight concurrency.
2. **Wait test:** `TestEveryToolWaitsAsLongAsWrittenHere` fills every required parameter by kind, asserts `require.NoError` for every tool (none skipped), and compares all 114 `{response, liveUpdate}` pairs against `everyAbilityTheTradingServiceOffers` using three distinct timeout values (`10s`, `210s`, `300s`). Matches all 13 `Waiting`/`Watching` declarations in `cmd/server/tool_catalog*.go`.
3. **Three nit fixes (R1-1, R1-2, R1-3):** All three fixes are correct and covered by targeted unit tests that fail without the fix.
4. **Cajex rules & `.sdd/REVIEW.md` fail conditions:** No fail condition triggered. All touched/added functions in `internal/` do ≤5 things with nesting ≤3; `singleuse` baseline decreased `31 -> 29` with zero agreed exceptions; behaviour lives on data-owning objects (`boardDrawing`, `scriptEntry`, `recordList`, `replayPart`, `runResult`, `sweepMatrix`, `sweepCell`, `sweepSegment`, `walkForwardWindow`, `liveAnswer`, `acceptedEncodings`, `encodingParameters`, `verdictInspections`); `rawjson` has zero internal imports and decodes no numbers.
5. **Sensitive paths:** `trading_service_proxy.go`, `live_answer.go` (added to Sensitive paths), `connector_authorization_controller.go`, `connector_authorization_service.go`, and `verdict_inspections.go` (added to Sensitive paths) retain all size ceilings (`16 MiB`), body-close/drain guarantees, `Authorization` token hygiene (never logged; SHA-256 singleflight key), `context.WithoutCancel` sibling protection, non-caching of failures, and separation of `401` (`auth.ErrInvalidToken`) from timeout/unreachable errors.

### Findings

| ID | Grade | Tags | Location | Failing scenario | Status |
|---|---|---|---|---|---|
| W1-N1 | Nit | | `cmd/server/tool_catalog_waiting_test.go:51-55` | Given a future edit that adds an entry with a misspelled or removed tool name to `waitLimitsOfTheSlowTools` (without modifying an existing slow tool), the loop over `everyAbilityTheTradingServiceOffers` silently ignores the unknown key instead of failing the test. All 13 current keys match real tools, so all 114 tools are pinned today. | fixed in `c23bbaf` |
| W1-N2 | Nit | | `internal/utilities/rawjson/rawjson.go:92-104` | Given a `json.RawMessage` not pre-trimmed by `json.Unmarshal` (e.g. `json.RawMessage(" null ")` or `json.RawMessage("   ")`), `IsPresent` returns `true` instead of `false`, and `OrNull` returns whitespace instead of `"null"` (emitting invalid JSON if passed to `Fields.Encode()`). Safe today because every current caller passes `json.Unmarshal` output, which Go's `encoding/json` already trims. | fixed in `4055bf6` |

- **Important:** 0 (0 security)
- **Nit:** 2
- **Pre-existing:** 0
- **Spec gaps:** none

## Wave 2: the engine

**Range:** `4917487..` up to the commit that adds this section. **Review:** not done yet.

The first two commits fix the nits of wave 1 (W1-N1, W1-N2). The rest is wave 2 in the order of `DESIGN.md` §5.

### Checked by the author

| Check | Result |
|---|---|
| Every commit with code | build, vet, lint, `singleuse`, unit tests with `-race` and acceptance tests green, mocks up to date; `test/acceptance/testdata` identical to `c751ce0` |
| End of the wave | `go test -race -count=5 ./...` green; `go generate ./...` changes nothing |
| Unit test functions | 420 → 423. One was replaced: `TestToDefinitionDtoTells…` tested the deleted `ToolDefinitionDto`, `TestToMcpToolTells…` checks the same in the MCP tool |
| Acceptance test functions | 24 → 24 |
| Coverage (§3.3) | **95.9% → 95.5%, lower than the rule allows**, see below |
| `singleuse` baseline | 29 → 5, planned were 24 |
| Changed expected values | none in the refactoring commits |

**Coverage.** Less is uncovered than before: 34 → 33 statements. The percentage falls because the tables are data now and
no longer count as (covered) statements: 824 → 738. Of the 33, 16 are in `main` and 15 in the generated mock of the
verdict repository, which no test uses before wave 6. Without mocks: 97.6% → 97.4%.

**Do the guards still bite?** In a copy of the sources: with the wait tier taken off `trading_add_to_watchlist`,
`TestEveryToolWaitsAsLongAsWrittenHere` fails and the goldens stay green, as in wave 1. With one name in two tables the
connector does not start: `api tool "trading_health" is declared twice`.

### Where the code differs from the design

- **Commit 5 already declares the three interfaces in `connectorauthorization/repository.go`.** The feature may not
  import the old interface folder, which imports the feature. Commit 6 then narrows and names the proxy.
- **The baseline is 5, not 24.** A table that is a variable is no function that is used once. Waves 3a and 3b have no
  entries left to remove; §3.3 and §5 have the new numbers.
- **The table commits follow the subject, not the file:** the Binance key is in the automation commit, both journals
  share one, and system and account are in the market commit. The order also differs, so that no parameter helper was
  left with a single use on the way.
- **The replay tests of the application and three condensing tests of the engine** are parked in
  `internal/domain/models/domains/tests/replay_relay_test.go` until `backtest` exists (3b). They need condensers, which
  `apitool` may not import.
- `Handler.Register` hands each tool to `ApiToolUseCase.Declare`, which knows the names and panics.
