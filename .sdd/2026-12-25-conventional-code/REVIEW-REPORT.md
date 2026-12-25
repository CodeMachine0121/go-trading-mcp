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

## Wave 2 — independent review

**Verdict: PASS**

- **Date:** 2026-12-25
- **Reviewer:** Gemini (independent model, fresh context)
- **Reviewed range:** `4917487..9633d04` (25 commits) · working tree clean
- **Scanners & ceiling:** `sec_scan.py` ran (built-in secret scan: 0 candidates; no external SARIF scanners installed; KEV data fresh `2026-12-25`, 0 KEV hits; 0 outside-diff candidates). Manual integration/bug and security passes completed. Contract audit is a static conformance audit supplemented by Jev and the full verification suite.
- **Independent checks run on `9633d04`:** `go build ./...`, `go vet ./...`, `go vet -tags acceptance ./test/acceptance/...`, `golangci-lint run` (0 issues), `go run ./tools/singleuse` (0 issues; baseline 5, ceiling 5, agreed exceptions 0), `go generate ./...` (clean, zero diff), `go test -race -count=1 ./...` (423 unit tests, green), `go test -tags acceptance ./test/acceptance -count=1` (24 acceptance tests, green), coverage `95.5%` (`705/738` statements covered, **33 uncovered** vs 34 after wave 1: 16 in `cmd/server/main.go`, 15 in `internal/connectorauthorization/repository_mock.go`, 1 in `internal/apitool/tool_arguments_domain.go`, 1 in `internal/connectorauthorization/verdict_inspections.go`), `git diff 4917487..9633d04 -- test/acceptance/testdata` and `git diff c751ce0..9633d04 -- test/acceptance/testdata` (both empty, byte-identical). All 25 commits authored and committed by `CodeMachine0121 <CodeMachine0121@gmail.com>` with no `Co-Authored-By`.

### Lead decisions recorded

1. **Coverage rule (`DESIGN.md` §3.3):** Updated to *"the number of uncovered statements may not grow at the end of a wave"* (coverage % may drop when code becomes data; Wave 2 moved from 34 → 33 uncovered statements while percentage moved 95.9% → 95.5% as tool tables became data). `DESIGN.md` §3.3 is updated in this commit.
2. **`singleuse` baseline plan:** Accepted as `29 → 5 → 5 → 5 → 1 → 0` across waves 1, 2, 3a, 3b, 3c, 4 (declaring the tool tables as package variables eliminated 19 single-use table functions in wave 2).

### Contract audit (`DESIGN.md` §5 Wave 2)

| Clause | Scope | Shadow audit | Jev audit | Status |
|---|---|---|---|---|
| W2-01 | Wave 1 nit fixes: unknown key check in `TestEveryToolWaitsAsLongAsWrittenHere` (`cmd/server/tool_catalog_waiting_test.go:38-57`) and whitespace handling in `rawjson.IsPresent`/`OrNull` (`internal/utilities/rawjson/rawjson.go:92-106`, `rawjson_test.go:95-120`) | asserts-oracle / produces-oracle | mis-asserted 0.29 / produces-oracle 0.63 (route: escalate — Jev flagged our combined oracle wording for `OrNull` on `"\t null "`; verified directly: `OrNull` intentionally preserves valid JSON `"\t null "` and turns blank/whitespace-only into `"null"`, matching W1-N2 and `rawjson.go:99`) | conforms |
| W2-02 | `buildMcpServer` accepts `apitool.IToolRequestProxy` (`cmd/server/dependencies.go:88-108`); catalog test helpers drive an in-memory MCP session (`cmd/server/assembled_server_test.go:20-253`) | asserts-oracle / produces-oracle | asserts-oracle 0.60 / produces-oracle 0.89 (route: recheck — verified directly) | conforms |
| W2-03 | `.claude/rules/architecture/go-package-by-feature.md` and `.claude/rules/naming.md` adopt trading-service feature folder names per `DESIGN.md` §1.2 (doc-only) | doc-verified | not run (doc-only) | conforms |
| W2-04 | Shared sentinel errors moved to `internal/domainerror/domainerror.go` with zero internal imports; mapped in `internal/apitool/failure_reason_domain.go` | asserts-oracle / produces-oracle | asserts-oracle 0.89 / produces-oracle 0.73 (route: recheck — verified directly) | conforms |
| W2-05 | `internal/connectorauthorization/` owns domain, DTO, VO, consumer interfaces (`repository.go`), merged use case with `now func() time.Time`, coalesced `verdict_inspections.go`, and HTTP `Handler` (`Register` + `Guard`); `IClock`/`Clock` and forwarding application deleted | asserts-oracle / produces-oracle | asserts-oracle 0.95 / produces-oracle 0.97 (route: accept) | conforms |
| W2-06 | `internal/infrastructure/memory/connector_authorization_verdict_repository.go` implements `connectorauthorization.IConnectorAuthorizationVerdictRepository` with bounded active/inactive SHA-256 buckets; `internal/infrastructure/persistence/` deleted | asserts-oracle / produces-oracle | asserts-oracle 0.65 / produces-oracle 0.99 (route: recheck — verified directly) | conforms |
| W2-07 | `internal/utilities/httpgzip/middleware.go` owns gzip middleware with zero internal imports and preserves `Accept-Encoding`/`Vary`/SSE/HEAD/204/304/Flusher/Unwrap behavior | asserts-oracle / produces-oracle | asserts-oracle 0.43 / produces-oracle 0.88 (route: escalate — verified all 297 lines of `middleware_test.go` directly; identical assertions to `4917487` with package rename only) | conforms |
| W2-08 | `internal/apitool/` owns engine, consumer `IToolRequestProxy`, merged `ApiToolUseCase` + `Handler`, cross-feature duplicate-name panic in `Handler.Register`, and `ApiToolVo.ToMcpTool`; old `application`, `controller`, `domain/interface`, `domain/service` deleted | asserts-oracle / produces-oracle | asserts-oracle 0.91 / produces-oracle 0.89 (route: accept) | conforms |
| W2-09 | Tools declared as plain `ApiToolVo` data with named parameter constructors, `WaitTier`/`WaitLimitsVo`, `ReadingHintVo`, and `Condense`; builder methods and `ToolDefinitionDto` deleted; all 114 tools verified | asserts-oracle / produces-oracle | asserts-oracle 0.75 / produces-oracle 0.77 (route: recheck — verified directly) | conforms |
| W2-10 | Wave 2 done-when invariants: old layers retain only Wave 3 condensers/backtest hint/tests + parked `replay_relay_test.go`; §1.3 import direction holds; all Sensitive paths exist; `singleuse` baseline 5; uncovered statements 33 ≤ 34; `testdata` byte-identical | verified by repo checks | not run (structural invariant) | conforms |

### Focus checks

1. **Behaviour unchanged:** `test/acceptance/testdata` is byte-identical to both `4917487` and `c751ce0`. All 114 tools declared as `apitool.ApiToolVo` data produce identical `tools/list`, `initialize`, `requests.txt`, wait limits (`TestEveryToolWaitsAsLongAsWrittenHere`), and all 60 condenser goldens. `TestToMcpToolTellsTheAssistantEverythingItHasToKnowToChoose` (`internal/apitool/vo_test.go:12-46`) checks every fact of the deleted `TestToDefinitionDtoTellsTheAssistantEverythingItHasToKnowToChoose` (name, description, both parameters' name/kind/description/requiredness) plus `"required":[]` for zero parameters. Diffing every changed `assert.`/`require.` line across all `*_test.go` files in `4917487..9633d04` confirmed zero other expected values were edited (only package/helper renames, 3 new tests, and the two wave 1 nit fixes). Unit tests grew `420 → 423`; acceptance tests stayed `24`.
2. **Move commits & commit-5 deviation:** `git diff -M` confirmed all five move commits (`f6e8733`, `ba87e62`, `514d430`, `9db9986`, `00f9421`) are pure moves with only package/import/compiler updates, keeping renames and layer merges in separate commits (`ee9f7b6`, `cc71400`, `cdc3ff7`, `decb19d`, `570f4e7`, `886e1a9`, `db31ff8`). The commit-5 (`ba87e62`) deviation declaring the three interfaces in `internal/connectorauthorization/repository.go` is sound: because `internal/domain/interface` imported the moved authorization types, leaving those interfaces behind would have created an import cycle and broken the rule that moved features never import old layers; commit 6 (`ee9f7b6`) then narrowed the proxy to `Inspect` and commit 8 (`cdc3ff7`) removed `IClock`.
3. **Package layout & roles (`.claude/rules/architecture/go-package-by-feature.md`):** Verified via `go list` import graph and symbol inspection. All three interfaces live on the consumer side (`internal/apitool/repository.go`, `internal/connectorauthorization/repository.go`) with capability-based `Proxy` names (`IToolRequestProxy`, `IConnectorAuthorizationProxy`); no static helpers (`internal/utilities/{rawjson,httpgzip}` import stdlib only); `internal/apitool/delivery.go` and `internal/connectorauthorization/delivery.go` only bind MCP/HTTP, extract bearer tokens, register tools/metadata routes, and map errors — `go-sdk` types do not leak into `domain.go` or `usecase.go`; zero moved packages import `internal/domain/`; shared parameter lists use `slices.Concat` with zero `append` calls in production `cmd/server/tool_catalog*.go`.
4. **Authorization & trading service proxy security properties:** Token verification (`Guard` → `VerifyConnectorAuthorization` → `IsGrantedTo` with trailing-slash normalization; rejection → `auth.ErrInvalidToken` 401 with `WWW-Authenticate` metadata URL; timeout/unreachable → non-401 without forcing re-auth), coalescing (`singleflight` keyed by SHA-256 hex digest with double-checked cache lookup and non-caching of transient errors), cancellation (`context.WithoutCancel(ctx)` protects coalesced sibling callers while proxy timeout bounds the upstream RPC), capacity (`memory.ConnectorAuthorizationVerdictRepository` keeps separate O(1) bounded buckets of 10,000 active / 2,000 inactive SHA-256 entries under `sync.RWMutex` with `defer Unlock()` and cross-bucket cleanup), `401 = reconnect` (`outcomeOf(401)` → `TradingServiceIdentityNotRecognized` → `ErrReconnectRequired` → `ToolOutcomeReconnectRequired`, never retried, oversized 401 still triggers reconnect), bearer hygiene (only `Bearer ` scheme forwarded, non-Bearer ignored, tokens/answers excluded from logs), `16 MiB` response ceiling, `64 KiB` drain ceiling, SSE immediate close without drain, and `Guard → CompressGzip → mcpHandler` middleware order are all preserved intact.
5. **`.sdd/REVIEW.md` Sensitive paths:** All 15 Sensitive path patterns resolve to existing files and accurately cover the moved sensitive code (`internal/connectorauthorization/**`, `internal/apitool/delivery.go`, `internal/infrastructure/memory/**`, plus `tradingservice` files, `config.go`, `tool_catalog_binance_trading_key.go`, build/CI, `baseline.go`, `testdata/**`). Ignore paths (`internal/*/repository_mock.go`), Fail conditions, and Medium risk paths (`internal/*/repository.go`) were updated in step with the moves.

### Findings

| ID | Grade | Tags | Location | Failing scenario | Status |
|---|---|---|---|---|---|
| W2-N1 | Nit | | `cmd/server/assembled_server_test.go:167-177` | Given a test that passes `apitool.TradingServiceResponseVo{Outcome: apitool.TradingServiceIdentityNotRecognized, ...}` to `offeredTool.AnswerTo` (or `answerOf`), the MCP layer collapses every non-succeeded outcome to `IsError: true`, so `AnswerTo` maps `isError` back to `apitool.TradingServiceRefused` rather than `TradingServiceIdentityNotRecognized`. No current test in `cmd/server/` passes `TradingServiceIdentityNotRecognized` to `AnswerTo`/`answerOf`, so nothing is mis-asserted today; worth keeping in mind when these helpers move to `internal/apitool/apitooltest` in wave 6. | fixed in `66703fd` |

- **Important:** 0 (0 security)
- **Nit:** 1
- **Pre-existing:** 0
- **Spec gaps:** none

## Wave 3a: the market features

**Range:** `47ce7c3..` up to the commit that adds this section. **Review:** not done yet.

`health`, `user`, `kcandle`, `contractkcandle`, `contractmarketdata`, `tradingsymbol`, `watchlist`, `indicator` and
`chartdrawing`, one commit each. `tool_catalog_{market,contract,chart_drawing}.go` are gone.

### Checked by the author

| Check | Result |
|---|---|
| Every commit | build, vet, lint, `singleuse`, unit tests with `-race` and acceptance tests green; `test/acceptance/testdata` identical to `c751ce0` |
| End of the wave | `go generate ./...` changes nothing |
| Unit test functions | 423 → 425, none lost |
| Acceptance test functions | 24 → 24 |
| Uncovered statements (§3.3) | 33 → 33, of 738 → 759 |
| `singleuse` baseline | 5 → 5 |
| Changed expected values | none |

### For the reviewer

- **Two cases of `TestEveryCondensationKindCondensesOnlyWhenSucceeded` became tests of their own**, because no feature
  may import another: `TestKCandleSeriesIsCondensedOnlyWhenSucceeded` and
  `TestChartDrawingBoardIsCondensedOnlyWhenSucceeded`. Payload, marker and the three assertions are the same.
- **`contractkcandle` declares the series tool apart from its table.** How a long series is shortened comes in with
  `Deps`, so `Register` completes a copy of the declaration.
- `buildMcpServer` takes the mux since `health` adds an address to it. The helper of the catalogue tests passes an empty
  one.
- `.sdd/REVIEW.md`: a change of any `internal/*/delivery.go` counts as a change of the catalogue (Medium).

## Wave 3b: the strategy features

**Range:** `dd74725..` up to the commit that adds this section. **Review:** not done yet.

`strategyscript`, `tradingstrategy`, `backtest`, `strategybot` and `symbolscreening`, one commit each.
`tool_catalog_{strategy,symbol_screening}.go` and `internal/domain` are gone.

### Checked by the author

| Check | Result |
|---|---|
| Every commit | build, vet, lint, `singleuse`, unit tests with `-race` and acceptance tests green; `test/acceptance/testdata` identical to `c751ce0` |
| End of the wave | `go generate ./...` changes nothing |
| Unit test functions | 425 → 427; one was replaced, see below |
| Acceptance test functions | 24 → 24 |
| Uncovered statements (§3.3) | 33 → 33, of 759 → 769 |
| `singleuse` baseline | 5 → 5 |
| Changed expected values | none |

### For the reviewer

- **`TestEveryCondensationKindCondensesOnlyWhenSucceeded` is gone; its five cases are five tests now**, two of them since
  the market features. The three here are `TestStrategyScriptListIsCondensedOnlyWhenSucceeded`,
  `TestReplayResultIsCondensedOnlyWhenSucceeded` and `TestStrategyBotRunsAreCondensedOnlyWhenSucceeded`. Payloads,
  markers and the three assertions of each case are the same.
- The replay tests that waited in `internal/domain` are `internal/backtest/delivery_test.go`.
- `backtest` has one table instead of three. The tools are the same, and an assistant sees them sorted by name anyway.
- 「遷移狀態」 of the architecture rules names only what has not moved.

## Wave 3c: journal, settings and the composition root

**Range:** `de02635..` up to the commit that adds this section. **Review:** not done yet.

`tradejournal`, `telegramdelivery` and `binancetradingkey`, then `registerFeatures` with `newConnector`, then
`instructions.go`. No `tool_catalog*.go` is left in production code.

### Checked by the author

| Check | Result |
|---|---|
| Every commit | build, vet, lint, `singleuse`, unit tests with `-race` and acceptance tests green; `test/acceptance/testdata` identical to `c751ce0` |
| End of the wave | `go test -race -count=3 ./...` green; `go generate ./...` changes nothing |
| Unit test functions | 427 → 427 |
| Acceptance test functions | 24 → 24 |
| Uncovered statements (§3.3) | 33 → 33, of 769 → 771 |
| `singleuse` baseline | 5 → 1; one agreed exception, `cmd/server.registerFeatures` |
| Changed expected values | none |
| Imports (§1.3) | no feature imports another |

### Do the guards still bite? (`DESIGN.md` §3.4)

Each break was made in a copy of the sources.

| Break | What failed |
|---|---|
| The long wait taken off `trading_add_to_watchlist` | `TestEveryToolWaitsAsLongAsWrittenHere`; goldens and acceptance tests stayed green, as before |
| The verbs of adding to and removing from the watchlist swapped | `TestRequestGolden` only; no unit test |
| `watchlist` left out of `registerFeatures` | `TestCatalogueGolden`, `TestConnector_ListsEveryTool`, `TestRequestGolden` and unit tests |
| HTML escaped in `rawjson` | `TestCondenserGolden`, `TestCondenserGolden_Envelope` and unit tests |
| One name declared in two features | the connector does not start: `api tool "trading_health" is declared twice` |
| The long tier fed from the replay setting (not in the design) | `TestEveryToolWaitsAsLongAsWrittenHere`; no golden |

### For the reviewer

- **`ApplicationConfig.WaitLimits()` is new.** The catalogue tests register the features themselves now. Had the step
  from setting to tier stayed inside `newConnector`, no test would have seen two of them mixed up; the last break above
  shows that one does.
- `registerFeatures` also registers `connectorauthorization`. The catalogue tests give it a handler without a use case,
  because registering only serves the metadata.
- `serverInstructions` in `tool_catalog_test.go` asks the whole connector, since the catalogue tests build a server
  without instructions. Its assertions are unchanged.
- `CLAUDE.md` and 「遷移狀態」 say that only the tests of the tools have not moved. The README and `UL-MAP.md` still name
  `tool_catalog*.go` and `apiToolCatalog`; they follow with the other documents, as designed.


## Waves 3a–3c — independent review

**Verdicts:** Wave 3a **PASS** · Wave 3b **PASS** · Wave 3c **PASS**

- **Date:** 2026-12-25
- **Reviewer:** Gemini (independent model, fresh context)
- **Reviewed range:** `80fc002..1608d46` (22 commits; judged separately per wave: 3a `47ce7c3..8ebf33e` [10 commits], 3b `dd74725..81bcf4e` [6 commits], 3c `de02635..1608d46` [6 commits]) · working tree clean
- **Scanners & ceiling:** `sec_scan.py --base 80fc002` ran (built-in secret scan: 0 candidates; no external SARIF scanners installed; KEV data fresh `2026-12-25`, 0 KEV hits; 0 outside-diff candidates). Manual integration/bug and security passes completed. Contract audit is a static conformance audit supplemented by Jev and the full verification suite.
- **Independent checks run on `1608d46`:** `go build ./...`, `go vet ./...`, `go vet -tags acceptance ./test/acceptance/...`, `golangci-lint run` (0 issues), `go run ./tools/singleuse` (0 issues; 1 agreed exception `cmd/server.registerFeatures`, baseline 1 `cmd/server.loadApplicationConfig`, ceiling 1), `go generate ./...` (clean, zero diff), `go test -race -count=1 ./...` (427 unit tests, green), `go test -tags acceptance ./test/acceptance -count=1` (24 acceptance tests, green), coverage `95.7%` (`738/771` statements covered, **33 uncovered** vs 33 after wave 2: 16 in `cmd/server/main.go`, 15 in `internal/connectorauthorization/repository_mock.go`, 1 in `internal/apitool/tool_arguments_domain.go`, 1 in `internal/connectorauthorization/verdict_inspections.go`), `git diff 80fc002..1608d46 -- test/acceptance/testdata` and `git diff c751ce0..1608d46 -- test/acceptance/testdata` (both empty, byte-identical). All 22 commits authored and committed by `CodeMachine0121 <CodeMachine0121@gmail.com>` with no `Co-Authored-By`.

### Contract audit (`DESIGN.md` §5 Waves 3a–3c)

| Wave | Clause | Scope | Shadow audit | Jev audit | Status |
|---|---|---|---|---|---|
| 3a | W3a-01 | 9 market features (`health`, `user`, `kcandle`, `contractkcandle`, `contractmarketdata`, `tradingsymbol`, `watchlist`, `indicator`, `chartdrawing` — 37 tools) moved with `Deps`/`Register`; `/health` mux route in `internal/health/delivery.go:27-33`; `tool_catalog_{market,contract,chart_drawing}.go` removed | asserts-oracle / produces-oracle | shallow 0.25 / produces-oracle 0.73 (route: escalate — `dependencies_test.go:128-136` checks 200 OK while `test/acceptance/connector_test.go:34` checks the `{"status":"Healthy"}` payload; verified directly) | conforms |
| 3a | W3a-02 | `contractkcandle` wires `trading_get_contract_k_candle_series` condensation via `Deps.CondenseKCandleSeries` on a copy (`internal/contractkcandle/delivery.go:134-164`) from `cmd/server/dependencies.go:114-120` with zero cross-feature imports and local `contractRangeParameters` | asserts-oracle / produces-oracle | asserts-oracle 0.64 / produces-oracle 0.51 (route: escalate — verified directly alongside `cmd/server/tool_catalog_test.go:802`) | conforms |
| 3a | W3a-03 | Split condenser tests for `kcandle` (`internal/kcandle/domain_test.go:88-112`) and `chartdrawing` (`internal/chartdrawing/domain_test.go:121-145`) preserve exact payloads, markers (`"kCandleTotalCount":250`, `"anchorTotalCount":30`), and 3 assertions (`Succeeded`, `Refused`, `IdentityNotRecognized`) | asserts-oracle / produces-oracle | asserts-oracle 0.63 / unclear 0.12 (route: escalate — `Relayed`'s `Succeeded` guard lives in `internal/apitool/domain.go`, outside the domain refs passed; verified directly) | conforms |
| 3b | W3b-01 | 5 strategy features (`strategyscript`, `tradingstrategy`, `backtest`, `strategybot`, `symbolscreening` — 40 tools) moved with `Deps`/`Register`; `backtest` consolidates 7 tools, shared parameter slices (`slices.Concat`), domain files, and parked replay relay tests (`internal/backtest/delivery_test.go`); `tool_catalog_{strategy,symbol_screening}.go` and `internal/domain/` deleted | asserts-oracle / produces-oracle | no-test 0.27 / produces-oracle 0.49 (route: escalate — catalogue tests for the 7 backtest tools intentionally stay in `cmd/server/tool_catalog_*_test.go` until wave 6; verified all 7 declarations and `delivery_test.go` directly) | conforms |
| 3b | W3b-02 | Remaining 3 split condenser tests (`internal/strategyscript/domain_test.go:95-116`, `internal/backtest/domain_test.go:282-306`, `internal/strategybot/domain_test.go:77-98`) preserve exact payloads, markers (`"scriptOmitted":true`, `"equityCurvePointTotalCount":300`, `"totalCount":55`), and 3 assertions; combined `TestEveryCondensationKindCondensesOnlyWhenSucceeded` removed cleanly | asserts-oracle / produces-oracle | asserts-oracle 0.93 / produces-oracle 0.41 (route: escalate — verified directly) | conforms |
| 3c | W3c-01 | Final 3 features (`tradejournal` [32 tools across 3 delivery files], `telegramdelivery` [4], `binancetradingkey` [1]) moved; zero production `cmd/server/tool_catalog*.go` files left; `binancetradingkey` keeps read-only status boundary (`internal/binancetradingkey/delivery.go:1-27`) | asserts-oracle / produces-oracle | asserts-oracle 0.97 / produces-oracle 0.99 (route: accept) | conforms |
| 3c | W3c-02 | `ApplicationConfig.WaitLimits()` (`cmd/server/config.go:67-73`), `newConnector` and `registerFeatures` (`cmd/server/dependencies.go:39-136`), and `cmd/server/main.go` wire all 17 features + `connectorauthorization`, map wait tiers without mix-up, preserve `Guard → CompressGzip → mcpHandler` and HTTP server timeouts, and reduce `singleuse` to 1 agreed exception (`cmd/server.registerFeatures`) + baseline 1 (`cmd/server.loadApplicationConfig`) | asserts-oracle / produces-oracle | asserts-oracle 0.45 / produces-oracle 0.95 (route: escalate — verified directly with `tool_catalog_waiting_test.go:17-57` and `dependencies_test.go:79-225`) | conforms |
| 3c | W3c-03 | `connectorInstructions` moves byte-for-byte unchanged into `cmd/server/instructions.go:1-29`; `serverInstructions` (`cmd/server/tool_catalog_test.go:719-723`) reads from `assembledConnector` with identical assertions | asserts-oracle / produces-oracle | asserts-oracle 0.71 / produces-oracle 0.97 (route: recheck — verified byte-for-byte against `80fc002`) | conforms |

### Per-wave judgements & focus checks

1. **Wave 3a (`47ce7c3..8ebf33e`) — PASS:** All 9 feature commits are pure move + `Deps`/`Register` + composition-root wiring (37 tools total: `health` 1, `user` 2, `kcandle` 10, `contractkcandle` 10, `contractmarketdata` 3, `tradingsymbol` 2, `watchlist` 4, `indicator` 2, `chartdrawing` 3). Diffing all 37 tool declarations and shared parameter lists against `80fc002` confirmed exact identity (only `trading_get_k_candle_series` inlined `NewKCandleSeriesResponseDomain(content).ToCondensedContent()` and `trading_get_contract_k_candle_series` moved to `kCandleSeriesTool` wired via `Deps.CondenseKCandleSeries` on a value copy without mutating package tables). `kcandle/domain.go` and `chartdrawing/domain.go` had zero non-package diffs; both split condenser tests (`TestKCandleSeriesIsCondensedOnlyWhenSucceeded`, `TestChartDrawingBoardIsCondensedOnlyWhenSucceeded`) preserve exact payloads, markers, and 3 assertions. Unit tests grew `423 → 425`; uncovered statements stayed `33`; `singleuse` baseline stayed `5`. One minor nit (`W3a-N1`).
2. **Wave 3b (`dd74725..81bcf4e`) — PASS:** All 5 feature commits are pure move + `Deps`/`Register` + wiring (40 tools total: `strategyscript` 10, `tradingstrategy` 5, `backtest` 7, `strategybot` 9, `symbolscreening` 9). Diffing all 40 declarations and shared parameter lists (`strategyScriptWriteParameters`, `tradingStrategyWriteParameters`, `backtestParameters`, `spotBacktestParameters`, `contractBacktestParameters`, `strategyBotWriteParameters`, `symbolScreeningProfileWriteParameters`) against `80fc002` confirmed 100% identity. Every moved domain file across `strategyscript`, `backtest` (5 files), and `strategybot` had zero non-package diffs. The 5 parked replay relay tests moved verbatim to `internal/backtest/delivery_test.go`, and the remaining 3 cases of `TestEveryCondensationKindCondensesOnlyWhenSucceeded` became `TestStrategyScriptListIsCondensedOnlyWhenSucceeded`, `TestReplayResultIsCondensedOnlyWhenSucceeded`, and `TestStrategyBotRunsAreCondensedOnlyWhenSucceeded` with identical payloads, markers, and assertions. `tool_catalog_{strategy,symbol_screening}.go` and `internal/domain/` are completely removed; 「遷移狀態」 updated accurately. Unit tests grew `425 → 427`; uncovered statements stayed `33`; `singleuse` baseline stayed `5`. No findings.
3. **Wave 3c (`de02635..1608d46`) — PASS:** Final 3 feature commits move 37 tools (`tradejournal` 32 across `delivery.go` [6], `contract_trade_delivery.go` [15], `spot_trade_delivery.go` [11]; `telegramdelivery` 4; `binancetradingkey` 1), all 100% identical to `80fc002` with shared parameter slices using `slices.Concat` (zero `append` calls across all 17 features). Across all 17 features, **114 unique tools** are declared and registered exactly once via `registerFeatures` (`cmd/server/dependencies.go:104-136`) — zero missing, zero duplicated. `ApplicationConfig.WaitLimits()` (`cmd/server/config.go:67-73`) maps `Long ← TradingServiceLongRequestTimeout`, `Backtest ← TradingServiceReplayTimeout`, `LiveUpdate ← LiveUpdateWaitLimit` without mix-up and is pinned across all 114 tools by `TestEveryToolWaitsAsLongAsWrittenHere`. `newConnector` preserves `Stateless`/`JSONResponse`/`PropagateRequestCancellation`, `Guard → CompressGzip → mcpHandler` middleware order, and `ReadHeaderTimeout: 10s`, `IdleTimeout: 120s`, `WriteTimeout: 0`. `connectorInstructions` in `cmd/server/instructions.go` is byte-for-byte identical to `80fc002`. `tools/singleuse/exceptions.go` holds only the agreed `cmd/server.registerFeatures`, and `baseline.go` holds only `cmd/server.loadApplicationConfig` (ceiling lowered `5 → 1`). `go list` confirmed zero cross-feature imports and full compliance with `DESIGN.md` §1.3 and `.claude/rules/architecture/go-package-by-feature.md`. Security check: `internal/connectorauthorization/**`, `internal/apitool/**`, `internal/infrastructure/{memory,tradingservice}/**`, `internal/utilities/**`, and `internal/domainerror/**` had zero diff in `80fc002..1608d46`; `internal/binancetradingkey/delivery.go` exposes only read-only `trading_get_binance_trading_key_status`; all 15 `.sdd/REVIEW.md` Sensitive paths resolve to existing files (`internal/binancetradingkey/**` updated in `e713acc`). All §3.4 guard breaks are verified and recorded. Unit tests stayed `427`; acceptance tests stayed `24`; uncovered statements stayed `33`; `testdata` byte-identical. One minor nit (`W3c-N1`).

### Findings

| ID | Wave | Grade | Tags | Location | Failing scenario | Status |
|---|---|---|---|---|---|---|
| W3a-N1 | 3a | Nit | | `internal/contractkcandle/delivery.go:159-164` | Given a caller (such as a future wave 6 feature test) that invokes `contractkcandle.Register(server, contractkcandle.Deps{ToolHandler: h})` without setting `CondenseKCandleSeries`, `Register` silently registers `trading_get_contract_k_candle_series` with `Condense: nil` instead of failing fast, so a 250-candle contract series passes through uncondensed. Safe today because `cmd/server/dependencies.go:114-120` wires `kcandle.NewKCandleSeriesResponseDomain` and `TestOnlyDesignatedAbilitiesCondenseResponses` pins it. | fixed in `0b768b5` |
| W3c-N1 | 3c | Nit | | `.sdd/REVIEW.md:92` | Given a small future PR (<300 changed lines, touching no Sensitive path — e.g. changing a `WaitTier` or wiring in `internal/tradejournal/contract_trade_delivery.go` or `internal/tradejournal/spot_trade_delivery.go`, which declare 26 of the 114 tools), `/pr-prep` checks the Medium-risk glob `internal/*/delivery.go`, finds no match against `*_delivery.go`, and classifies the tool-catalog change as `Low` risk instead of `Medium`. Sensitive (High-risk) paths are unaffected; widen to `internal/*/*delivery.go` in wave 4 or wave 7. | fixed in the commit that adds this note |

- **Important:** 0 (0 security)
- **Nit:** 2 (1 in 3a, 0 in 3b, 1 in 3c)
- **Pre-existing:** 0
- **Spec gaps:** none

## Wave 4: function shape

**Range:** `0b768b5..` up to the commit that adds this section. **Review:** not done yet.

The first two commits fix the nits of waves 3a and 3c. The rest is wave 4 in the order of `DESIGN.md` §5.

### Checked by the author

| Check | Result |
|---|---|
| Every commit | build, vet, lint, `singleuse`, unit tests with `-race` and acceptance tests green; `test/acceptance/testdata` identical to `c751ce0` |
| Unit test functions | 427 → 428: two new ones, for the nit of 3a and for comparing recordings; the test of the baseline's ceiling went with the baseline |
| Acceptance test functions | 24 → 24 |
| Uncovered statements (§3.3) | 33 → 33, of 771 → 770 |
| `singleuse` | baseline 1 → gone; one agreed exception, `cmd/server.registerFeatures` |
| Changed expected values | none |

Two comparisons go beyond the goldens. They were run by hand and are not in the repository:

- **Requests, refusals and the proxy:** `b0212d7` and `fddfd9b` got the same random input: 60,000 tools and arguments for
  `BuildRequest`, 196 chains of errors for `FailureReasonDomain`, 4,000 calls each of `Send` and `Inspect` against a
  stand-in that answers with random statuses and bodies. What went over the wire and what came back is the same, byte for
  byte.
- **`tools/backendanswers -check`** with `4065d8e`, after its walk was split: all 23 answers equal the kept ones, and the
  container is gone afterwards.

### Functions with more than five outermost statements

Counted by script over `cmd`, `internal` and `tools`, without tests and mocks. No function has more than five parameters
or three results, or is nested deeper than 3. Error handling is not counted as a thing.

| Function | Statements | Things it does |
|---|---|---|
| `cmd/server` `registerFeatures` | 18 | one: a list of registrations of the same kind |
| `cmd/server` `newConnector` | 8 | proxy; guard; server with its features; MCP entrance; listener |
| `cmd/server` `main` | 12 | assemble; listen for the signal; serve; wait; drain |
| `apitool` `CallApiTool` | 8 | find the tool; build the request; send it; explain a failure; relay the answer |
| `apitool` `EncodedSubset` | 6 | choose the values; encode them |
| `backtest` `replayPart.Condense` | 8 | shorten the lists; the two parts; the result of a run; encode |
| `backtest` `ToCondensedContent` of the matrix and of the windows | 7, 9 | read; lay out the parts (two or three); write them in order |
| `backtest` `Segments`, `Hint` | 6, 6 | collect and choose; read and choose |
| `chartdrawing`, `kcandle`, `strategyscript`: `ToCondensedContent`, `Sampled`, `WithoutSource` | 7–10 | read; hand back what is short enough; shorten; note how long it was; encode |
| `memory` `Save` | 7 | make the entry; put it in one bucket and take it out of the other |
| `tradingservice` `Send` | 9 | describe the question; watch, or choose the wait; ask; read the answer |
| `tradingservice` `Inspect` | 9 | ask; refuse another status; read the judgement |
| `tradingservice` `ask` | 12 | address; request; headers; send |
| `tradingservice` `FirstUpdate` | 6 | refusal; first update; broken stream; quiet market |
| `httpgzip` `WriteHeader` | 8 | let an interim status pass; once only; decide; start compressing; write |
| `rawjson` `ParseFields`, `AppendField` | 6, 6 | check the shape; walk or join |
| `backendanswers` `Record`, `Check`, `answers` | 9, 12, 13 | record, clear, write, manifest, report; read, refuse another machine, record, compare, report; commit, backend, start, walk |
| `backendanswers` `Take`, `requestDto.Send` | 9, 11 | dispatch, send, check, remember, keep; build, send, read |
| `backendanswers` `backendProgram.Start`, `Build`, `Migrate`, `Stop` | 17, 6, 7, 6 | port, command, watch its end, wait until healthy; the others at most three |
| `backendanswers` `newThrowawayDatabase`, `throwawayBackend.Start`, `DifferenceTo`, `Step`, `main` | 9, 7, 8, 6, 12 | at most five each |
| `singleuse` `Run`, `List`, `Load` | 11, 9, 6 | find the root, load per system, report; run and read `go list`; parse and check each package |

### For the reviewer

- **`internal/infrastructure/tradingservice/whole_answer.go` is new and Sensitive.** It holds the reading half of `Send`,
  word for word, beside `live_answer.go`. `Inspect` goes through the same `ask` as the tools now; it still sends no
  `Authorization` header.
- **`ErrReconnectRequired` stays outside the table of `FailureReasonDomain`.** It is the one failure of which only the
  sentence itself is said, without what is wrapped around it.
- `inputSchemaDto` lists its keys in the order a map gave them: `properties`, `required`, `type`.
- `singleuse.Add` was nested four deep. It walks one list of declarations now.
- `contractkcandle.Register` panics without `CondenseKCandleSeries`, at start, as a repeated tool name does.

## Wave 5: names

**Range:** `c65ca3f..` up to the commit that adds this section. **Review:** not done yet.

In the order of `DESIGN.md` §5, with one commit more: `refactor(trading-service): call a request a request`. The table of
wave 4 above uses the names of that time.

### Checked by the author

| Check | Result |
|---|---|
| Every commit | build, vet, lint, `singleuse`, unit tests with `-race` and acceptance tests green; `test/acceptance/testdata` identical to `c751ce0` |
| Unit and acceptance test functions | 428 → 428, 24 → 24 |
| Uncovered statements (§3.3) | 33 → 33, of 770 |
| Changed expected values | none |
| `git grep -nE 'Replay\|apiToolsPerNames\|methodsPerVerbs' -- '*.go'` | nothing |
| `go generate ./...` | no difference |
| `tools/backendanswers -check` with `4065d8e` | all 23 answers equal the kept ones |

Two comparisons by script, not in the repository:

- **Every string literal and struct tag** outside the mocks, `39ce0b3` against the end of the wave: the only differences
  are four texts in unit tests, where "replay" became "backtest" (three names of cases and the name of a made-up tool).
- **The commit with the comments** changes comments only: without them, the tokens of every Go file are the same.

### For the reviewer

- **Errors and receivers were renamed by script.** An error keeps its own name where two are in use at once
  (`tool_catalog_contract_test.go`, `tool_catalog_parameter_sweep_test.go`). Three `:=` had to become `=`, because their
  only new variable was the error: one in `Inspect`, two in tests.
- **`Send` and `Inspect` shadow `ctx`** with the one that carries the wait limit. `transportError` must see that one, or a
  wait that ran out would read as a trading service that cannot be reached.
- **`ApiToolVo`, `ApiToolDomain` and `ApiToolUseCase` keep `Api`**, because `DESIGN.md` §1.4 names them so. Every other
  initialism is written as Go does.
- Two yes-or-no fields that the design does not list were renamed too, with their tags kept: `HasNoSelectableValues` and
  `IsActive` of the inspection.
- The names of tests and of their helpers (`abilityName`, `boxNamed`, `TestNoAbility…`) stay for wave 6, which renames
  tests by subject. Their comments already say tool and parameter.

## Waves 4–5 — independent review

**Verdicts:** Wave 4 **PASS** · Wave 5 **PASS**

- **Date:** 2026-12-25
- **Reviewer:** Gemini (independent model, fresh context)
- **Reviewed range:** `b0212d7..22c787b` (22 commits; judged separately per wave: Wave 4 `0b768b5..39ce0b3` [12 commits], Wave 5 `c65ca3f..22c787b` [10 commits]) · working tree clean
- **Scanners & ceiling:** `sec_scan.py --base b0212d7` ran (built-in secret scan: 0 candidates; no external SARIF scanners installed; KEV data fresh `2026-12-25`, 0 KEV hits; 0 outside-diff candidates). Manual integration, edge-case, concurrency, AST, and security passes completed. Contract audit is a static conformance audit supplemented by Jev (`jev-latest`) and the full verification suite.
- **Independent checks run on `22c787b`:** `go build ./...`, `go vet ./...`, `go vet -tags acceptance ./test/acceptance/...`, `golangci-lint run` (0 issues), `go run ./tools/singleuse` (0 issues; 1 agreed exception `cmd/server.registerFeatures`, baseline deleted), `go generate ./...` (clean, zero diff), `go test -race -count=1 ./...` (428 unit tests, green), `go test -tags acceptance ./test/acceptance -count=1` (24 acceptance tests, green), coverage `95.7%` (`737/770` statements covered, **33 uncovered** vs 33 after wave 3c: 16 in `cmd/server/main.go`, 15 in `internal/connectorauthorization/repository_mock.go`, 1 in `internal/apitool/tool_arguments_domain.go`, 1 in `internal/connectorauthorization/verdict_inspections.go`), `git diff b0212d7..22c787b -- test/acceptance/testdata` and `git diff c751ce0..22c787b -- test/acceptance/testdata` (both empty, byte-identical), `git grep -nE 'Replay|apiToolsPerNames|methodsPerVerbs' -- '*.go'` (empty). All 22 commits authored and committed by `CodeMachine0121 <CodeMachine0121@gmail.com>` with no `Co-Authored-By`.

### Lead decision recorded

- **`ApiToolVo` / `ApiToolDomain` / `ApiToolUseCase` (and `NewApiToolUseCase`):** will be renamed to `APITool…` (Go initialism, matching Cajex) as the first commit of the next wave — intentionally not raised as a finding in this review.

### Contract audit (`DESIGN.md` §5 Waves 4–5)

| Wave | Clause | Scope | Shadow audit | Jev audit | Status |
|---|---|---|---|---|---|
| 4 | W4-01 | Wave 3 nit fixes: `contractkcandle.Register` panics when `Deps.CondenseKCandleSeries` is nil (`internal/contractkcandle/delivery.go:158-169`, `delivery_test.go:12-38`); `.sdd/REVIEW.md:92` Medium glob widened to `internal/*/*delivery.go` | asserts-oracle / produces-oracle | asserts-oracle 0.99 / produces-oracle 0.99 (route: accept) | conforms |
| 4 | W4-02 | `cmd/server/config.go` moved cleanly to `cmd/server/server_settings.go` (`8366e7f`), `serverSettings` + `newServerSettings()` (`a0a99d2`) removes the final `singleuse` baseline entry while preserving all 10 env vars, defaults, slash trimming, and invalid-duration fallback | asserts-oracle / produces-oracle | asserts-oracle 0.79 / produces-oracle 0.95 (route: recheck — verified directly) | conforms |
| 4 | W4-03 | `ApiToolVo.ToMCPTool` (`internal/apitool/delivery.go:54-69`) uses typed `inputSchemaDto` / `inputPropertyDto` (`internal/apitool/dto.go:48-61`), eliminating `map[string]any` while keeping `"required":[]` (non-nil slice), sorted map keys for `properties`, and exact `properties`/`required`/`type` field order | asserts-oracle / produces-oracle | asserts-oracle 0.44 / diverges 0.21 (route: escalate — Jev saw `vo_test.go:24`'s `assert.JSONEq` string key order `type,properties,required` vs `inputSchemaDto` struct field order `properties,required,type`; verified directly that struct order matches Go's sorted `map[string]any` output and `TestCatalogueGolden` `tools_list.json` is byte-identical) | conforms |
| 4 | W4-04 | `ApiToolDomain.BuildRequest` (`internal/apitool/domain.go:56-93`) delegates missing-check and placement to `ToolParameterVo.IsMissingIn` and `ToolParameterVo.PlaceValue` (`internal/apitool/vo.go:81-106`) with `requestDraft`, preserving required-empty-path refusal, path-traversal refusal (`.`, `..`, `/`), escaping, and `EncodedSubset(nil)` | asserts-oracle / produces-oracle | asserts-oracle 0.93 / produces-oracle 0.72 (route: recheck — verified directly) | conforms |
| 4 | W4-05 | `FailureReasonDomain.ToToolResultDto` (`internal/apitool/failure_reason_domain.go:1-57`) checks `ErrReconnectRequired` standalone first, then loops over ordered `failureOutcomes` (`ErrTradingServiceTimedOut` before `context.DeadlineExceeded`), preserving exact outcomes and messages | asserts-oracle / produces-oracle | asserts-oracle 0.80 / produces-oracle 0.76 (route: recheck — verified directly) | conforms |
| 4 | W4-06 | `TradingServiceProxy.Send` and `Inspect` share `send(ctx, wireRequestVo)` (`internal/infrastructure/tradingservice/trading_service_proxy.go:55-219`), whole-answer reading lives in new Sensitive `whole_answer.go:1-38`, preserving `Inspect` without `Authorization`, 16 MiB / 64 KiB caps, 401 = reconnect, and timeout/cancellation | asserts-oracle / produces-oracle | asserts-oracle 0.69 / produces-oracle 0.69 (route: recheck — verified directly) | conforms |
| 4 | W4-07 | `tools/backendanswers` splits `manifestDto.DifferencesTo`, `requestDto.Send`, `stepVo.CheckAnswer`, `recordedAnswerDto.Created`, `throwawayBackend`, and `healthQuestion` onto data-owning types; `tools/singleuse` flattens `privateFunctions.Add` nesting to ≤3 and removes `baseline.go` / `baseline_test.go`, leaving only `agreedExceptions` (`cmd/server.registerFeatures`) | asserts-oracle / produces-oracle | asserts-oracle 0.55 / produces-oracle 0.77 (route: escalate — verified all 7 `backendanswers` files and `singleuse` directly) | conforms |
| 5 | W5-01 | `.sdd/UL-MAP.md` settled first (`c65ca3f`), removing all 4 dead entries (`contractKCandleScriptNote`, `LiveUpdateSnapshotDto`, `sharedReplayPointerNote`, `shortTermReplayNote`) and establishing `backtest`/`tool`/`parameter`/`activeVerdictLifetime`/`inactiveVerdictLifetime` | doc-verified | not run (doc-only) | conforms |
| 5 | W5-02 | Separate rename commits (`daf19d6`, `dda7296`, `8dc6c82`, `7b2f3fd`, `e0a7d53`, `6c5ae2c`, `01f30c4`): `Replay`→`Backtest`, verbs (`Relay`/`Condense`/`Call`/`toResponse`), yes/no questions (`isHeaderWritten`, `IsTruncated`, `CanExplain`, `HasNoSelectableValues`, `IsActive`), Go initialisms (`URL`/`MCP`/`HTTP`/`JSON`/`ID`/`DCA`) and `*By*` maps, verdict lifetimes, `err` and 1-letter consistent receivers, `wireRequestVo`/`send`; zero struct tag changes and zero production string literal changes | asserts-oracle / produces-oracle | asserts-oracle 0.88 / produces-oracle 0.80 (route: recheck — AST verified across all files) | conforms |
| 5 | W5-03 | Comment-only commit `211585d` (`docs(code)`) produces 0 Go token diffs across all 69 files; every exported type, function, method, and interface method is documented in English within 120 columns with no `TODO`/`FIXME`/commented-out code and no leftover `box`/`fifty`/`replay`/`ask` terminology | AST-verified | not run (comment-only) | conforms |

### Per-wave judgements & focus checks

1. **`internal/infrastructure/tradingservice/` first (`trading_service_proxy.go`, `whole_answer.go`, `live_answer.go`, `connector_authorization_inspection_wire.go`):**
   - **`ctx` shadowing / rebinding in `Send` and `Inspect`:** Verified across all three execution paths. In `Send` (live branch, lines 69–79), `ctx, stopWatching := context.WithTimeout(ctx, request.LiveUpdateWaitLimit)` derives a child context from the caller's `ctx` (preserving parent cancellation and any earlier parent deadline), passes it to `t.send(ctx, wireRequest)` where `transportError(ctx, err)` sees the timeout-bearing context, and defers `stopWatching()` until after `liveAnswer.FirstUpdate()` closes the stream. In `Send` (whole branch, lines 82–96), `ctx, stopWaiting := context.WithTimeout(ctx, responseWaitLimit)` rebinds `ctx` to the child context, passes it to both `t.send(ctx, wireRequest)` and `wholeAnswer{httpResponse: httpResponse}.Response(ctx)` so body-read timeouts report `ErrTradingServiceTimedOut` instead of `ErrTradingServiceUnreachable`, and defers `stopWaiting()` until after `wholeAnswer.Response` finishes and `drainAndClose` completes. In `Inspect` (lines 100–132), `ctx, stopWaiting := context.WithTimeout(ctx, t.requestTimeout)` rebinds `ctx`, passes it to `t.send` (with empty `accessToken`, so zero `Authorization` header is sent), registers `defer drainAndClose(httpResponse.Body)` after `defer stopWaiting()` (so LIFO drains/closes before releasing the timer), and passes the derived `ctx` to `hasTimedOut(ctx, err)` and `transportError(ctx, err)` during JSON decoding. No cancellation or deadline is lost.
   - **Caps & 401 = reconnect:** `whole_answer.go` (added to `.sdd/REVIEW.md` Sensitive paths in `c725196`) preserves `answerSizeCeiling` (`16 << 20`, 16 MiB) via `io.LimitReader(..., answerSizeCeiling+1)`, decides oversized refusal before converting to `string`, and restricts `ErrTradingServiceAnswerTooLarge` to `TradingServiceSucceeded` so oversized `401` responses still truncate to 16 MiB and map through `outcomeOf(401)` → `TradingServiceIdentityNotRecognized` → `ErrReconnectRequired` → reconnect. `drainAndClose` preserves `bodyDrainCeiling` (`64 << 10`, 64 KiB) on whole answers, non-200 live answers, and `Inspect` responses, while 200 SSE streams still close immediately without draining. `Inspect` still decodes through `io.LimitReader(httpResponse.Body, answerSizeCeiling)`.

2. **Wave 4 (`0b768b5..39ce0b3`) — PASS:**
   - **Behaviour unchanged:** `test/acceptance/testdata` is byte-identical to both `b0212d7` and `c751ce0`; uncovered statements stayed `33` (`737/770`, 95.7%); unit tests moved `427 → 428` (+2 new tests `TestRegister_NeedsTheRuleForALongSeries` and `TestManifestDto_DifferencesTo`, -1 deleted `TestBaselineExceptions_OnlyGetFewer` with the removed baseline); acceptance tests stayed `24`; zero expected values in existing tests were altered.
   - **Function shape & `singleuse`:** AST scan over all production files (`cmd/`, `internal/`, `tools/`, excluding tests and mocks) confirmed zero functions exceed 5 parameters, 3 results, or nesting depth 3; every function listed with >5 outermost statements in the author's table performs ≤5 logical steps (with `registerFeatures` as a single group of same-kind registrations). `go run ./tools/singleuse` passes with 0 findings, no baseline files left, and only the single agreed exception `cmd/server.registerFeatures`. Only three `any` occurrences remain in production code, all permitted (`singleflight.Group.Do`, `sync.Pool.New`, and generic type parameter `[T any]` in `rawjson.Encode`).
   - **Ownership & edge cases:** Behaviour moved cleanly to data owners (`serverSettings`, `inputSchemaDto`, `ToolParameterVo`, `failureOutcomes` on `FailureReasonDomain`, `wholeAnswer`/`wireRequestVo`, `manifestDto`/`requestDto`/`stepVo`/`recordedAnswerDto`/`throwawayBackend`/`healthQuestion`). Verified edge cases across all restructured functions: `inputSchemaDto` preserves sorted map keys and non-nil `[]` `Required`; `BuildRequest` preserves `IsMissingIn` short-circuiting and `EncodedSubset(nil)` returning `nil`; `FailureReasonDomain` preserves priority order (`ErrReconnectRequired` → `ErrTradingServiceTimedOut` → `context.DeadlineExceeded` → `AnswerTooLarge` → `Unreachable` → fallback); `throwawayBackend.Remove` preserves exact LIFO teardown order (`program.Stop` → `database.Remove` → `os.RemoveAll`); `privateFunctions.Add` safely looks up nil `*ast.Ident` in `info.Uses`. One minor Nit (`W4-N1`).

3. **Wave 5 (`c65ca3f..22c787b`) — PASS:**
   - **Behaviour & literal/tag invariance:** AST comparison of `39ce0b3` vs `22c787b` across every non-mock Go file confirmed **0 struct tag diffs**, **0 string literal diffs in production code**, and exactly the 4 test-only literal updates (`"an ordinary backtest"`, `"a split backtest…"`, `"backtest"`, `"a single backtest's report"`). Token-level comparison of `01f30c4` vs `211585d` confirmed **0 code token diffs** in the comment commit. External names (tool names, schemas, JSON tags, env vars including `TRADING_SERVICE_REPLAY_TIMEOUT_SECONDS`, routes, headers, log keys `ability`/`succeeded`/`outcome`/`error`, Chinese text) are untouched.
   - **Naming, receivers & comments:** Each rename category landed in its own focused commit after `.sdd/UL-MAP.md` was updated first. AST audit confirmed every production receiver is 1 letter and consistent per type; Go initialisms (`URL`, `MCP`, `HTTP`, `JSON`, `ID`, `DCA`) and `*By*` map names follow `naming.md` (with `ApiTool*` deferred to the next wave's first commit per lead decision); yes/no fields and predicates read as questions (with `ShortenIn`'s comment documenting its bool return and `listedPackageDto.DepOnly` matching `go list -json`); zero exported types, functions, methods, or interface methods lack doc comments; zero prose comments exceed 120 columns; zero `TODO`/`FIXME`/commented-out code or leftover `box`/`fifty`/`replay`/`ask` words in production code.
   - **Dependency direction & security:** `go list` confirmed full compliance with `DESIGN.md` §1.3 (zero cross-feature imports; `domainerror` and `utilities/*` import stdlib only). All 16 `.sdd/REVIEW.md` Sensitive path entries resolve to existing files, including `whole_answer.go`, `server_settings.go`, and `tools/singleuse/exceptions.go`.

### Findings

| ID | Wave | Grade | Tags | Location | Failing scenario | Status |
|---|---|---|---|---|---|---|
| W4-N1 | 4 | Nit | | `internal/apitool/domain.go:78` (`internal/apitool/vo.go:92`) | Given a tool call with large `ToolParameterInBody` arguments (such as a strategy `script` string or `parameterSweep` / `drawings` JSON), `BuildRequest` evaluates `arguments.PlainTextAt(parameter.Name)` before calling `parameter.PlaceValue`, running `json.Unmarshal` and allocating a string copy for every body parameter only for `PlaceValue` to discard `value` in the `ToolParameterInBody` branch. Passing `arguments ToolArgumentsDomain` to `PlaceValue` (matching `IsMissingIn` right above it) avoids the wasted decode and allocation while preserving identical behaviour. | fixed in `28cfa9f` |

- **Important:** 0 (0 security)
- **Nit:** 1 (1 in Wave 4, 0 in Wave 5)
- **Pre-existing:** 0
- **Spec gaps:** none

## Wave 6: tests

- **Commits:** `713d8a1..dd10fb2` (28, first and last included)
- **Author's status:** done, waiting for review
- **Behaviour:** `test/acceptance/testdata` is untouched in every commit

The first two commits are what was left over: `ApiTool…` is spelled `APITool…` (`713d8a1`), and `BuildRequest` no longer
decodes an argument that goes into the body as it is (`28cfa9f`, W4-N1).

### What changed

| Subject | Result |
|---|---|
| Tests of the tools | beside their feature, through `internal/apitool/apitooltest`: a test registers one feature and lists and calls its tools as an assistant does. Tests about several features or the whole catalogue stay in `cmd/server` |
| Every test, old and new name | `TESTS.md`: none removed, none merged |
| W2-N1 | the helper hands on the text and the mark `IsError`. It no longer turns every error into `TradingServiceRefused` |
| The three files outside their package | in their package, with mocks. `tradingservice` and `memory` import the feature, so the real ones would be an import cycle |
| Mocks | mockery v3.9.2, `.mockery.yml`; `make mock` and the CI step run the same command. `go.uber.org/mock` is gone |
| Clock | no `time.Sleep` and no `time.Since` in any test: `testing/synctest` or a channel. A wait limit of 20 s remains as a guard against hanging |
| Names | `Test<Subject>_<Behaviour>`; tool and parameter instead of ability and box; names of cases in English |

### Does a translated expectation check as much as before?

gomock and testify differ in one dangerous way: **an expectation without a count means exactly one call in gomock and any
number in testify.** The translation, applied to every expectation:

| gomock | testify | Same because |
|---|---|---|
| no count, or `Times(1)` | `Once()` | a second call fails; a missing one fails at the end, because `NewMock…(t)` asserts the expectations |
| `Times(n)` | `Times(n)` | the same |
| `InOrder` | `mock.InOrder` | the one pair whose order matters |
| `AnyTimes` | `Maybe()` | only in `apitooltest`, where a test may make no call. Two more were in `connectorauthorization/delivery_test.go`, on the memory; they have exact counts since the final fix round |
| no expectation | no expectation | an unexpected call fails the test |
| a token or value as argument | the same value | only `gomock.Any()` became `mock.Anything` |

Breaking the code in a copy shows that the tests notice:

| Break | Noticed by |
|---|---|
| a request is sent twice; the token is dropped | five tests; three tests |
| a failure to get a verdict is remembered; a verdict is not remembered | `…NotBeingAbleToAskIsNeverRemembered`; three tests of the use case |
| callers no longer share one inspection; one that gives up ends it for the others | the two `synctest` tests |
| the address of the trading service reaches the caller; unreachable reads as a rejection | the two tests of `Handler` |
| any `Authorization` scheme is forwarded | the test hangs until its time limit instead of failing at once: testify stops the goroutine of the HTTP handler, and the client waits |
| the rest of an endless body is read; the longer wait is ignored | the two tests of the proxy |

A verdict that is never saved made one test hang with gomock too; since the memory is mocked it fails at once.

**Where a check moved:** that a 401, a 403, a 503 or a cut connection is read correctly was seen through the real proxy by
the tests of the two handlers. The proxy's own tests check it: 503 and the cut connection were added there, for
`Inspect`. That a verdict is asked for again after a minute needs the real memory, so that test lives in `memory`.

### Checked by the author

| Check | Result |
|---|---|
| Commits with code | build, vet, lint, `singleuse`, unit tests with `-race` and acceptance tests green |
| Unit and acceptance test functions | 428 → 432, 24 → 24 |
| `go test -race ./... -count=3` | green |
| Uncovered statements in code people write | 18 → **17**, of 826 (97.9% covered) |
| Uncovered statements with the generated mocks | 33 → **73**, of 962 (92.4% covered) |
| `govulncheck` | nothing found |
| `singleuse` exceptions | unchanged, one |

**The total with mocks misses the 95.6% of `DESIGN.md`.** mockery writes more code per method (`Run`, `Return`,
`RunAndReturn`, nil checks) than mockgen, and nobody calls most of it. Nothing people wrote lost coverage.

### For the reviewer

- The moves were made by a script that copies a test with its comment and the helpers it needs. `git diff --color-moved`
  shows what differs beyond the move.
- Every sentence of the instructions that a tool test checked is now in `cmd/server/instructions_test.go`.
- Neighbouring tests that differ in input only were **not merged**: that keeps every old test traceable by name.

## Wave 7: documents

- **Commits:** `79be219..2bd754e` (5, first and last included), and the one that adds this section
- **Author's status:** done, waiting for review. No Go file changed

| Document | Result |
|---|---|
| `.claude/rules/`, `CLAUDE.md` | 「遷移狀態」 and every "not moved" sentence are gone; mockery, call counts, no waiting by the clock, test names |
| `.sdd/REVIEW.md` | conditions name the files of today; `internal/infrastructure/tradingservice/**`, `cmd/server/dependencies.go` and `.mockery.yml` are Sensitive. Every listed path exists |
| `.sdd/UL-MAP.md` | `apiToolCatalog`, `contractApiTools` and the renamed test |
| `README.md` | the tree of today, `config.go` → `server_settings.go`, where to add a tool, 114 tools |

### Checked by the author

| Check | Result |
|---|---|
| `git grep` for the old folders, `gomock`, 「遷移狀態」, 「未搬」 outside `.sdd/2026-*` | only `cmd/server/tool_catalog*_test.go`, and the line in `REVIEW.md` that says why mock counts matter |
| `tools/backendanswers -check` with `d97d9bc`, `main` of go-trading on 2026-12-26 | all 23 answers equal the kept ones |

## Waves 6–7 — independent review

**Verdicts:** Wave 6 **PASS** · Wave 7 **PASS**

- **Date:** 2026-12-26
- **Reviewer:** Gemini (independent model, fresh context)
- **Reviewed range:** `77a45de..26e6845` (34 commits; judged separately per wave: Wave 6 `713d8a1..dd10fb2` [28 commits], Wave 7 `79be219..26e6845` [6 commits]) · working tree clean
- **Scanners & ceiling:** `sec_scan.py --base 77a45de` ran (built-in secret scan: 0 candidates; no external SARIF scanners installed; KEV data fresh `2026-12-25`, 0 KEV hits; 0 outside-diff candidates). `govulncheck ./...` ran after `github.com/stretchr/objx v0.5.3` was added (0 vulnerabilities). Manual integration/bug, mock-translation, assertion-parity, and security passes completed. Contract audit is a static conformance audit supplemented by Jev (`jev-latest`) and the full verification suite.
- **Independent checks run on `26e6845`:** `go build ./...`, `go vet ./...`, `go vet -tags acceptance ./test/acceptance/...`, `golangci-lint run` (0 issues), `go run ./tools/singleuse` (0 issues; 1 agreed exception `cmd/server.registerFeatures`), `make mock && git diff --exit-code` (clean, mockery `v3.9.2`), `govulncheck ./...` (0 vulnerabilities), `go test -race -count=3 ./...` (432 unit tests, green), `go test -tags acceptance ./test/acceptance -count=1` (24 acceptance tests, green), coverage **97.9% hand-written** (`809/826` statements covered, **17 uncovered**: 16 in `cmd/server/main.go`, 1 in `internal/apitool/tool_arguments_domain.go`; total with generated mocks `889/962` = `92.4%`, 73 uncovered), `git diff 77a45de..26e6845 -- test/acceptance/testdata` and `git diff c751ce0..26e6845 -- test/acceptance/testdata` (both empty, byte-identical). All 34 commits authored and committed by `CodeMachine0121 <CodeMachine0121@gmail.com>` with no `Co-Authored-By`.

### Lead decision recorded

- **Coverage rule (`DESIGN.md` §3.3):** Generated mocks (mockery output) are excluded from the "uncovered statements may not grow" rule; hand-written code is what counts (now **17 uncovered of 826**, down from 18). `DESIGN.md` §3.3 is updated in this commit.

### Contract audit (`DESIGN.md` §5 Waves 6–7)

| Wave | Clause | Scope | Shadow audit | Jev audit | Status |
|---|---|---|---|---|---|
| 6 | W6-01 | Carryover fixes: `ApiTool*` → `APITool*` (`713d8a1`, 39 files, 0 `ApiTool` left outside `.sdd/2026-*`), W4-N1 undecoded body parameter (`28cfa9f`, `internal/apitool/domain.go:72`, `vo.go:90-103`), W2-N1 `apitooltest.Reply{Content, IsError}` (`66703fd`, `internal/apitool/apitooltest/offered_tool.go:63-83`) | asserts-oracle / produces-oracle | asserts-oracle 0.36 / produces-oracle 0.27 (route: escalate — low confidence; verified all three commits directly) | conforms |
| 6 | W6-02 | Shared `internal/apitool/apitooltest` helper and all 14 feature tool test moves (`8420f85..6a8a740`), shared instructions in `cmd/server/instructions_test.go` (`e97ea8d`), `TESTS.md` maps 100% of old tests (409 mapped + 45 unchanged = 454 including 2 `TestMain`, + 4 added = 458; `go test -list` 428→432 unit, 24→24 acceptance), `testdata` byte-identical, 0 expected values edited | verified by full script & diff audit | not run (structural/test-migration invariant) | conforms |
| 6 | W6-03 | Mockery `v3.9.2` (`.mockery.yml`, `Makefile`, `.github/workflows/ci.yml`), `go.uber.org/mock` and `tool` directive removed (`1cbbe75`), all 33 `.EXPECT()` calls audited against `77a45de` for counts, arguments, ordering, and `Maybe()` | asserts-oracle / produces-oracle | no-test 0.28 / produces-oracle 0.27 (route: escalate — test-infra clause; audited all 33 expectations directly + `make mock && git diff --exit-code`) | conforms |
| 6 | W6-04 | Three formerly external `_test` files (`apitool/delivery_test.go`, `connectorauthorization/delivery_test.go`, `connectorauthorization/usecase_test.go`) join their feature packages with mocks (`351cf2b`); zero `tests/` dirs or external `_test` packages tracked below `internal/`; moved checks verified in `trading_service_proxy_test.go:425-431` (503, `Hijack` cut connection) and `memory/remembered_verdict_test.go:1-50` (TTL expiry) | asserts-oracle / produces-oracle | asserts-oracle 0.65 / unclear 0.24 (route: escalate — production code unchanged; verified moved tests directly) | conforms |
| 6 | W6-05 | Zero `time.Sleep` or `time.Since` in `*_test.go`: `testing/synctest` in `connectorauthorization/usecase_test.go:213-301` (`482cdb0`); channel-gated servers in `trading_service_proxy_test.go:358-688` and `test/acceptance/connector_test.go:162-173` (`fba5b5c`, `9ec5d59`) | asserts-oracle / produces-oracle | asserts-oracle 0.56 / produces-oracle 0.12 (route: escalate — verified directly under `go test -race -count=3 ./...`) | conforms |
| 6 | W6-06 | `Test<Subject>_<Behaviour>` naming (`481bfc3`), `tool`/`parameter` wording (`f635106`), English subtest/case names (`09d6e1e`, 0 non-ASCII subtest names left); hand-written uncovered statements 17 ≤ 18; `go test -race -count=3 ./...` green | verified by AST/regex & suite checks | not run (naming & stability invariant) | conforms |
| 7 | W7-01 | `.claude/rules/` and `CLAUDE.md` remove 「遷移狀態」 and all "not moved" notes and document mockery, call counts, clock-free tests, and test naming (`79be219`) | doc-verified | not run (doc-only) | conforms |
| 7 | W7-02 | `.sdd/REVIEW.md` updates fail conditions, Ignore paths (`**/repository_mock.go`), Sensitive paths (`tradingservice/**`, `dependencies.go`, `.mockery.yml`), and inter-feature import wording (`5ad7862`, `2bd754e`); all 15 Sensitive paths match real files | doc-verified | not run (doc-only) | conforms |
| 7 | W7-03 | `.sdd/UL-MAP.md` (`b7ec471`), `README.md` (`117c6dc`), `REVIEW-REPORT.md` and `PR.md` (`26e6845`) match current types, directory tree, `server_settings.go`, and 114 tools | doc-verified | not run (doc-only) | conforms |
| 7 | W7-04 | `git grep` for `tool_catalog`, `apiToolCatalog`, `internal/domain/`, `internal/application`, `internal/controller`, `ability`, `gomock`, `config.go`, `遷移狀態\|未搬` outside `.sdd/2026-*` finds only legitimate surviving references | verified by repo grep | not run (doc invariant) | conforms |

### Per-wave judgements & focus checks

1. **Wave 6 (`713d8a1..dd10fb2`) — PASS:**
   - **Focus (1) Mock expectations & `Maybe()`:** Audited **100% of all 33 `.EXPECT()` sites** across the repository (plus sampled moved tool tests across all 14 feature commits `8420f85..6a8a740`, well over 30 translations):
     - All 16 gomock-translated expectations (`internal/apitool/usecase_test.go:109,123,136,148`, `internal/backtest/delivery_test.go:85,102,136`, `internal/connectorauthorization/usecase_test.go:97,116,131,198,201,223,266`, `internal/infrastructure/memory/remembered_verdict_test.go:34`, plus `internal/apitool/apitooltest/assistant.go:42` `AnyTimes` → `Maybe`) check **at least as much as gomock checked**: exact call counts (`Once()` / `Times(n)`), identical token/argument matching, `mock.InOrder` on the transient-error-then-success pair (`usecase_test.go:196-204`), and `NewMock*(t)` auto-assertion.
     - All 12 newly-mocked proxy expectations (`internal/apitool/delivery_test.go:140,156,172,185,208,268,286,316`, `internal/connectorauthorization/delivery_test.go:93,118,143,175`) specify `.Once()` and exact tokens (and `apitool/delivery_test.go:286` now checks the full `TradingServiceRequestVo` struct; `connectorauthorization/delivery_test.go:93` leaves `""` and `"Basic ..."` with no expectation so any accidental introspection fails).
     - Every `.Maybe()` checked: `internal/apitool/apitooltest/assistant.go:47` (parity with gomock `AnyTimes()`, safe because `OfferedTool.ReplyTo` requires `received != nil` and `RequestFrom` distinguishes nil vs non-nil) and `internal/connectorauthorization/delivery_test.go:31-32` (`Find`/`Save` on the no-op memory mock in `Handler` tests). One minor Nit (`W6-N2`) recorded for `remembersNoVerdict()` (`usecase_test.go:50`) omitting an explicit count and for `REVIEW-REPORT.md:552` stating `Maybe()` is only in `apitooltest`.
   - **Focus (2) Zero tests lost, `testdata` untouched, no expected value edited:** Scripted cross-check of `28cfa9f` vs `26e6845` against `TESTS.md` confirmed **0 missing old tests, 0 bogus mappings, 0 unaccounted HEAD tests**: 409 mapped + 45 unchanged = 454 (428 unit + 24 acceptance + 2 `TestMain`), + 4 added = 458 (`go test -list . ./...`: 432 unit, 24 acceptance). Every phrase previously asserted on `serverInstructions(t)` survived verbatim in `cmd/server/instructions_test.go`. Full assertion comparison across `77a45de..dd10fb2` confirmed zero edited expected values (only helper/identifier renames, W2-N1 `Reply{Content, IsError}`, mock replacements, and channel-based replacements for `time.Since`). `test/acceptance/testdata` has 0 diff.
   - **Focus (3) Three parked test files & moved checks:** `internal/apitool/delivery_test.go`, `internal/connectorauthorization/delivery_test.go`, and `internal/connectorauthorization/usecase_test.go` are now in their feature packages using generated mocks; zero tracked `tests/` dirs or external `_test` packages remain below `internal/`. Verified all moved checks exist and run: HTTP `503` and `Hijack` cut-connection on `Inspect` in `internal/infrastructure/tradingservice/trading_service_proxy_test.go:425-431`; verdict TTL expiry (30 s cached, 60 s expired, 20 s token expiry at 25 s) with real memory in `internal/infrastructure/memory/remembered_verdict_test.go:1-50`; and two new unit tests in `internal/connectorauthorization/usecase_test.go:142-179` covering cache hit and singleflight double-check hit.
   - **Focus (4) Hanging-until-timeout case (`internal/apitool/delivery_test.go:169-181`):** Root cause confirmed and documented with a cheap quick-failing fix in `W6-N1` below.
   - **Focus (5) Carryover fixes:** `APITool` rename (`713d8a1`) is complete across all 39 files (`git grep ApiTool -- ':!.sdd/2026-*'` returns 0 hits); W4-N1 (`28cfa9f`) passes `ToolArgumentsDomain` into `ToolParameterVo.PlaceValue` and leaves `ToolParameterInBody` undecoded; W2-N1 (`66703fd`) returns `apitooltest.Reply{Content, IsError}` without collapsing errors to `TradingServiceRefused`.
   - **Security:** `go.mod` adds only `github.com/stretchr/objx v0.5.3` (indirect, `govulncheck` clean) and drops `go.uber.org/mock`, `golang.org/x/mod`, `golang.org/x/tools`, and the `tool` directive. `.github/workflows/ci.yml` runs `make mock && git diff --exit-code` with pinned `mockery/v3@v3.9.2`. No production security boundary changed.

2. **Wave 7 (`79be219..26e6845`) — PASS:**
   - **Focus (6) Stale-name greps & Sensitive paths:** Outside `.sdd/2026-*`:
     - `apiToolCatalog`, `internal/application`, `internal/controller`, `config.go`, `遷移狀態`, `未搬`: **0 hits**.
     - `internal/domain`: **0 hits** for `internal/domain/` (only valid `internal/domainerror` imports).
     - `tool_catalog`: only `README.md:40,484`, both accurately citing `cmd/server/tool_catalog_test.go`.
     - `ability` / `abilities`: only the preserved external log key `slog.String("ability", toolName)` (`internal/apitool/delivery.go:79`), test fixture `"trading_no_such_ability"` (`internal/apitool/usecase_test.go:183`), the UL-MAP rule forbidding `ability` (`.sdd/UL-MAP.md:20`), plain English in `cmd/server/dependencies.go:98`, and unrelated words (`capabilities`, `Vulnerability`, `capability`, `portability`).
     - `gomock`: only `.sdd/REVIEW.md:105` (historical Lessons entry explaining why mock counts matter).
     - All **15 Sensitive path patterns** in `.sdd/REVIEW.md` resolve to existing files (`internal/connectorauthorization/**`, `internal/apitool/delivery.go`, `internal/infrastructure/memory/**`, `internal/infrastructure/tradingservice/**`, `cmd/server/server_settings.go`, `cmd/server/dependencies.go`, `internal/binancetradingkey/**`, `.env.example`, `.github/workflows/**`, `Dockerfile`, `docker-compose.yml`, `.golangci.yml`, `.mockery.yml`, `tools/singleuse/exceptions.go`, `test/acceptance/testdata/**`).
   - Rules, `CLAUDE.md`, `REVIEW.md` (`2bd754e` aligning inter-feature import rule with `naming.md`), `UL-MAP.md`, and `README.md` are internally consistent and accurately describe the finished codebase. No findings in Wave 7.

### Whole-PR sanity pass (`origin/main...HEAD` = `c751ce0..26e6845`)

- **Diff stats:** 128 commits, 247 files changed, `+15,592 / -11,916` (note: local `main` in this worktree sits behind `origin/main` at `2d19f8f`; `origin/main` is `c751ce0`, the PR #55 base).
- **Invariants:** `git diff c751ce0..26e6845 -- test/acceptance/testdata` is empty (0 bytes changed across all 129 files); `go list` confirms 0 violations of `DESIGN.md` §1.3 across all 28 packages; 0 stray tracked files (only an empty untracked local directory `internal/infrastructure/tradingservice/tests` from Wave 2, not tracked by git).
- **`PR.md`:** Accurate on High risk, Sensitive paths, review entry points, pre-merge checks (`backendanswers -check`, `docker build` + `/health`), merge-commit rule, and `git revert -m 1` rollback.

### Findings

| ID | Wave | Grade | Tags | Location | Failing scenario | Status |
|---|---|---|---|---|---|---|
| W6-N1 | 6 | Nit | | `internal/apitool/delivery_test.go:169-181` (same pattern at `140-318` and `internal/connectorauthorization/delivery_test.go:93-178`) | Given a regression that forwards a non-Bearer `Authorization` header (e.g. `"Basic amFtZXM6c2VjcmV0"`), `tradingService.Send` fails its testify expectation inside the `httptest.NewServer` handler goroutine, calling `t.FailNow()` (`runtime.Goexit()`). That kills the server goroutine without closing the connection while the test goroutine stays blocked in `assistantSession.CallTool(context.Background(), ...)` until `go test` times out (10 min default), and invokes `FailNow` off the test goroutine. **Quick-failing fix (cheap):** match `mock.Anything` for the token in `RunAndReturn`, capture `forwardedToken`, and assert `assert.Empty(t, forwardedToken)` on the test goroutine (fails in `<1 ms` with an exact diff); optionally set a 5 s timeout on the test HTTP client / `CallTool` context in `connectedAssistant` and `callConnector` so unexpected-call `Goexit` failures also fail promptly. | fixed in `5fb1410` |
| W6-N2 | 6 | Nit | | `internal/connectorauthorization/usecase_test.go:48-52` (`internal/connectorauthorization/delivery_test.go:31-32`, `REVIEW-REPORT.md:552`) | Given a regression in `verdictInspections` that loops and calls `rememberedVerdicts.Find` repeatedly on a single uncontended lookup, `remembersNoVerdict()` has no `Once()`/`Times(n)` (or `.Maybe()`), so testify accepts any call count ≥1 — conflicting literally with `.sdd/REVIEW.md:25` ("an expectation without `Once()` or `Times(n)`, which accepts any number of calls"). Also `delivery_test.go:31-32` uses `.Maybe()` on `Find`/`Save`, whereas `REVIEW-REPORT.md:552` says `Maybe()` is used only in `apitooltest`. No business-logic check is lost because every `Inspect`/`Send`/`Save` expectation in `usecase_test.go` uses `Once()`/`Times(n)` and both cache-hit and singleflight double-check paths are pinned with `.Once()` at lines 156 and 170–173. | fixed in `4ca15c6` |
| W6-N3 | 6 | Nit | | `cmd/server/tool_catalog_order_flow_test.go:11,37` | Mechanical `Box` → `Parameter` rename produced duplicated words in two test names (`TestToolCatalog_EveryParameterParameterNamesTheFourKindsTheSameWay` and `TestToolCatalog_OnlyARunsParameterParameterTalksAboutThisTimesValues`), making `-run` filtering awkward. Cosmetic only. | fixed in `bef8149` |

- **Important:** 0 (0 security)
- **Nit:** 3 (3 in Wave 6, 0 in Wave 7)
- **Pre-existing:** 0
- **Spec gaps:** none

## Final fix round

- **Commits:** `5fb1410..bef8149` (3, first and last included), and the one that adds this section
- **Author's status:** done; the three nits of wave 6 are fixed, none is open. W2-N1 and W4-N1 were
  fixed in wave 6 but still marked open; their rows are corrected
- **Behaviour:** only tests and documents changed; `test/acceptance/testdata` is untouched and no expected value was edited

| Finding | Commit | Fix |
|---|---|---|
| W6-N1 | `5fb1410` | the tests of `apitool` compare the forwarded token and request themselves, after the call. A request whose goroutine ends without an answer is answered with an error. A call gives up after 5 s, there and in `callConnector` |
| W6-N2 | `4ca15c6` | `remembersNoVerdict` takes the exact number of lookups: 2 for each verdict, 4 for two calls, 17 for 16 callers at once, 3 for two callers. The tests of the handler count `Find`, `Inspect` and `Save`. `Maybe()` is left in `apitooltest` only, and the table of wave 6 says so |
| W6-N3 | `bef8149` | `TestToolCatalog_TheFourParameterKindsAreNamedTheSameWayEverywhere` and `TestToolCatalog_OnlyARunTakesParameterValues`; `TESTS.md` follows |

**A time limit alone was not enough for W6-N1.** `CallTool` came back after 5 s, but closing the test server then waited
for the request whose goroutine was gone. That is why such a request is answered (`answeringEveryRequest`).

Breaking the code in a copy:

| Break | Before | Now |
|---|---|---|
| a scheme other than Bearer is forwarded | no result within the limit of 30 s | fails in under 0.01 s: `Should be empty, but was Basic …` |
| a request is sent twice | not run | eight tests fail, each in under 0.01 s |
| the wrong token is inspected | not run | the tests of the handler fail after 5 s each |
| the memory is asked once more, by the caller or in the inspection | accepted, as W6-N2 says; not run | the mock names the call too many; a test that waits for the verdict fails after 5 s |
| a verdict is never saved | not run | seven tests fail at once, two of them tests of the handler |

Checked for each of the three commits: build, vet, lint, `singleuse`, unit tests with `-race` and the acceptance tests are
green. Still 432 unit and 24 acceptance test functions.
