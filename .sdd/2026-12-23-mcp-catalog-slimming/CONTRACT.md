# Contract Traceability Matrix — 2026-12-23-mcp-catalog-slimming

Contract: `.sdd/2026-12-23-mcp-catalog-slimming/PRD.md`
Design map: `.sdd/2026-12-23-mcp-catalog-slimming/ARCH.md`
Implementation: `cmd/server/`, `internal/domain/models/domains/`, `README.md`, `.sdd/REVIEW.md`
Oracle: PRD Acceptance Criteria + Business Rules + NFRs (29 clauses)

> Ceiling: Static conformance audit against the PRD Acceptance Criteria — test assertions and production code paths were judged independently against the spec-derived oracle, supplemented by corroborating runs of the budget/catalog tests and an independent schema diff against `d822477`. It does not mutate code or run invented scenarios.

## Before and After (Independently Verified)

Verified directly by running `TestTheCatalogStaysWithinPayloadSizeBudgets` on `HEAD` (`ab165bf`) and an isolated `git archive` comparison against base `d822477` (`main`). Approximate tokens count one per Chinese/full-width character (`>= 0x2E80`) and one per four other characters.

| Metric | Before (`d822477`) | After (`ab165bf`) | Target (PRD §1) | Ongoing Limit | Met |
| :--- | ---: | ---: | ---: | ---: | :--- |
| Abilities | 114 | 114 | 114 | 114 | yes |
| `tools/list`, raw bytes | 131,604 | 76,161 (−42.1%) | ≤ 79,000 | ≤ 98,304 | yes |
| `tools/list`, gzip bytes | 35,695 | 18,521 (−48.1%) | ≤ 20,000 | ≤ 24,576 | yes |
| Approximate tokens (`tools/list`) | 38,911 | 21,610 (−44.5%) | ≤ 23,000 | — | yes |
| Largest ability, bytes | 8,047 | 3,685 (−54.2%) | ≤ 4,096 | ≤ 5,120 | yes |
| Instructions, characters | 2,576 | 1,344 (−47.8%) | ≤ 2,048 | ≤ 2,048 | yes |
| 30+ char sentences on > 2 abilities | 11 | 0 | 0 | 0 | yes |

### Ten largest abilities

| Before (`d822477`) | Bytes | After (`ab165bf`) | Bytes |
| :--- | ---: | :--- | ---: |
| `trading_create_strategy_bot` | 8,047 | `trading_backtest_contract_strategy_script` | 3,685 |
| `trading_backtest_contract_strategy_script` | 8,043 | `trading_backtest_strategy_script` | 3,072 |
| `trading_backtest_strategy_script` | 7,846 | `trading_update_strategy_bot` | 3,045 |
| `trading_update_strategy_bot` | 6,473 | `trading_create_strategy_bot` | 3,016 |
| `trading_backtest_contract_trading_strategy` | 5,285 | `trading_backtest_contract_trading_strategy` | 2,664 |
| `trading_backtest_trading_strategy` | 4,534 | `trading_backtest_trading_strategy` | 2,397 |
| `trading_create_strategy_script` | 4,261 | `trading_create_strategy_script` | 2,223 |
| `trading_get_backtest_run` | 4,153 | `trading_create_contract_k_candle` | 1,868 |
| `trading_list_strategy_bot_runs` | 2,559 | `trading_update_contract_k_candle` | 1,831 |
| `trading_calculate_contract_indicator` | 2,517 | `trading_get_backtest_run` | 1,704 |

### Independent schema & convention checks

- **114 tools schema & routing parity (`d822477` vs `ab165bf`):** Independently serialized `tools/list` and ran `BuildRequest` / refusal `Relayed` probes across all 114 tools from both commits. Result: `114` names identical, `0` JSON schema diffs (parameter names, order, kinds/types, required lists), `0` diffs in HTTP verbs, path templates, query/body routing, wait tiers (`Watching`/`Waiting`), or refusal pass-through.
- **`README.md` convention + budget table:** Present at `README.md:473-497` (4-question hierarchy, plain-sight warnings, full budget table including 3,000 bytes per feature, and what to do when text does not fit).
- **`.sdd/REVIEW.md` fail condition:** Present at `.sdd/REVIEW.md:24` (`Catalogue budget: a size limit raised, or how-to-read text added to a tool description instead of a readingHint.`).

---

## Clauses

The `Spec-expected` column holds the business-observable oracle from Phase 2; the concrete artifact it bridges to (via `UL-MAP.md` / `ARCH.md`) is what the audit columns check.

`Test audit` / `Code audit` are the reviewer's shadow verdict (recorded before running Jev). `Jev test` / `Jev code` are Jev's pick with its confidence. `Status` and `Route` are copied directly from `jev_audit.py` as returned.

| ID | Clause | Spec-expected (oracle) | Impl | Test | Test audit | Code audit | Jev test | Jev code | Status | Route |
|----|--------|------------------------|------|------|------------|------------|----------|----------|--------|-------|
| AC-1 | US-01 The targets are met | Whole list ≤ 79,000 raw bytes, ≤ 20,000 compressed bytes, ≤ 23,000 approx tokens; no ability > 4,096 bytes; guidance ≤ 2,048 chars | `cmd/server/tool_catalog*.go`, `cmd/server/dependencies.go:57-83` | `cmd/server/tool_catalog_test.go:756-796`, `cmd/server/tool_catalog_budget_test.go:17-26` | shallow | produces-oracle | mis-asserted 0.57 | produces-oracle 0.13 | 🟠 mis-asserted | escalate (disagree) |
| AC-2 | US-01 The change is reported | Report shows raw bytes, compressed bytes, approx tokens before/after, and ten largest abilities before/after | `cmd/server/tool_catalog_test.go:768-789`, `CONTRACT.md:11-40` | — | no-test | produces-oracle | no-test 1.00 | produces-oracle 0.51 | 🟡 partial | escalate (low confidence) |
| AC-3 | US-01 The next feature fits | Adding Smart DCA & portfolio settings (~2,000 raw / ~560 compressed) and guide fits under every new limit without removing other text | `cmd/server/tool_catalog_budget_test.go:17-22`, headroom 22,143 raw / 6,055 gzip / 1,435 max tool | — | no-test | produces-oracle | no-test 1.00 | unclear 0.16 | ❔ unclear | escalate (disagree) |
| AC-4 | US-02 The same abilities | Same 114 abilities with identical names, settings, types, and required lists | `cmd/server/tool_catalog.go:130-180`, `cmd/server/tool_catalog*.go` | `cmd/server/tool_catalog_test.go:32-177` | shallow | produces-oracle | asserts-oracle 0.52 | unclear 0.53 | ❔ unclear | escalate (disagree) |
| AC-5 | US-02 The same requests | Requests that worked before send the exact same verb/path/query/body to the trading service | `internal/domain/models/domains/api_tool_domain.go:221-265` | `internal/domain/models/domains/tests/api_tool_domain_test.go:26-120` | asserts-oracle | produces-oracle | asserts-oracle 0.44 | produces-oracle 0.89 | ✅ conforms | escalate (low confidence) |
| AC-6 | US-02 A setting left unsaid | Backtest without `fillTiming` omits that setting from what is sent | `internal/domain/models/domains/api_tool_domain.go:236-260` | `cmd/server/tool_catalog_short_term_replay_test.go:53-61` | asserts-oracle | produces-oracle | asserts-oracle 0.97 | produces-oracle 0.96 | ✅ conforms | accept |
| AC-7 | US-02 Refusals | Refusal from trading service reaches assistant word-for-word unchanged, with no reading guide | `internal/domain/models/domains/api_tool_domain.go:166-197` | `cmd/server/tool_catalog_reading_hint_test.go:131-155`, `api_tool_domain_test.go:229-258` | asserts-oracle | produces-oracle | asserts-oracle 0.93 | produces-oracle 0.99 | ✅ conforms | accept |
| AC-8 | US-02 Real money and credentials | Guidance states web-only for auto-orders/keys, never ask/repeat key, contract auto-order really trades | `cmd/server/dependencies.go:75`, `cmd/server/tool_catalog_binance_trading_key.go:9-17` | `cmd/server/dependencies_test.go:141-154`, `tool_catalog_binance_auto_order_test.go:111-123` | asserts-oracle | produces-oracle | asserts-oracle 0.97 | produces-oracle 0.31 | ✅ conforms | escalate (low confidence) |
| AC-9 | US-03 A finished backtest | Finished spot backtest preserves every figure; guide says judge by excess return first, validation when present, null is not 0 | `replay_result_domain.go:113-140`, `replay_reading_hint_domain.go:11-65`, `reading_hint_domain.go:43-68` | `replay_reading_hint_domain_test.go:46-91`, `tool_catalog_reading_hint_test.go:75-111`, `replay_result_domain_test.go:159-167` | asserts-oracle | produces-oracle | asserts-oracle 0.76 | produces-oracle 0.77 | ✅ conforms | recheck (mid confidence) |
| AC-10 | US-03 A finished contract backtest | Contract backtest guide also explains liquidations, funding fees, and openings blocked by trading specification | `replay_reading_hint_domain.go:16-18,59-65` | `replay_reading_hint_domain_test.go:59-64`, `tool_catalog_contract_backtest_test.go:178-186` | asserts-oracle | produces-oracle | asserts-oracle 0.95 | produces-oracle 0.80 | ✅ conforms | recheck (mid confidence) |
| AC-11 | US-03 Other kinds — parameter sweep | Finished parameter sweep keeps figures as before; guide says describe matrix and do not name a best cell | `replay_reading_hint_domain.go:20,50-56`, `replay_result_domain.go:118-135` | `replay_reading_hint_domain_test.go:65-70`, `parameter_sweep_result_domain_test.go:200-215`, `tool_catalog_parameter_sweep_test.go:43-52` | asserts-oracle | produces-oracle | asserts-oracle 0.96 | produces-oracle 0.85 | ✅ conforms | accept |
| AC-12 | US-03 Other kinds — walk-forward validation | Finished walk-forward keeps figures as before; guide says lead with efficiency and combined validation return | `replay_reading_hint_domain.go:22,50-54`, `replay_result_domain.go:118-135` | `replay_reading_hint_domain_test.go:71-76`, `walk_forward_validation_result_domain_test.go:148-171`, `tool_catalog_walk_forward_validation_test.go:47-49` | asserts-oracle | produces-oracle | asserts-oracle 0.79 | produces-oracle 0.67 | ✅ conforms | recheck (mid confidence) |
| AC-13 | US-03 Other kinds — symbol screening | Finished symbol screening keeps figures as before; guide says passing is not advice to buy or sell | `tool_catalog_symbol_screening.go:29-31,78-84`, `api_tool_domain.go:185-195`, `reading_hint_domain.go:41-53` | `tool_catalog_symbol_screening_test.go:205-214`, `tool_catalog_reading_hint_test.go:75-111` | asserts-oracle | produces-oracle | asserts-oracle 0.75 | produces-oracle 0.85 | ✅ conforms | recheck (mid confidence) |
| AC-14 | US-03 A strategy bot | Reading a strategy bot attaches guide telling whole-bot halt from one watched symbol's halt | `tool_catalog_automation.go:37-80,108-113`, `api_tool_domain.go:185-195`, `reading_hint_domain.go:29-37` | `tool_catalog_multi_symbol_strategy_bot_test.go:108-123`, `tool_catalog_reading_hint_test.go:16,113-129`, `reading_hint_domain_test.go:32-53` | asserts-oracle | produces-oracle | asserts-oracle 0.83 | produces-oracle 0.51 | ✅ conforms | escalate (low confidence) |
| AC-15 | US-03 Not finished yet | Queued or running backtest / symbol screening returns trading service's answer identically with no guide | `reading_hint_domain.go:41-53`, `replay_result_domain.go:128-135`, `api_tool_domain.go:151-195`, `tool_catalog_symbol_screening.go:78-84` | `tool_catalog_reading_hint_test.go:131-155`, `replay_reading_hint_domain_test.go:106-123`, `reading_hint_domain_test.go:55-78`, `api_tool_domain_test.go:229-258` | asserts-oracle | produces-oracle | asserts-oracle 0.99 | produces-oracle 0.93 | ✅ conforms | accept |
| AC-16 | US-03 An answer the connector does not recognise | Unrecognised answer shape reaches assistant identically with no guide | `reading_hint_domain.go:29-63`, `replay_reading_hint_domain.go:41-65` | `reading_hint_domain_test.go:10-78`, `replay_reading_hint_domain_test.go:94-123`, `tool_catalog_reading_hint_test.go:131-155` | asserts-oracle | produces-oracle | asserts-oracle 0.95 | produces-oracle 0.64 | ✅ conforms | recheck (mid confidence) |
| AC-17 | US-04 Size of one ability — 5,120 accepted | Size check accepts an ability of 5,120 bytes | `cmd/server/tool_catalog_budget_test.go:17-21`, `tool_catalog_test.go:768-777` | `cmd/server/tool_catalog_test.go:768-777` | asserts-oracle | produces-oracle | asserts-oracle 0.73 | produces-oracle 0.79 | ✅ conforms | recheck (mid confidence) |
| AC-18 | US-04 Size of one ability — 5,121 refused | Size check refuses 5,121 bytes, naming ability and size | `cmd/server/tool_catalog_budget_test.go:17-21`, `tool_catalog_test.go:768-777` | `cmd/server/tool_catalog_test.go:768-777` | asserts-oracle | produces-oracle | asserts-oracle 0.71 | produces-oracle 0.65 | ✅ conforms | recheck (mid confidence) |
| AC-19 | US-04 Whole list over its limit | List of 98,305 bytes is refused, stating size and limit | `cmd/server/tool_catalog_budget_test.go:17-21`, `tool_catalog_test.go:790-792` | `cmd/server/tool_catalog_test.go:790-792` | asserts-oracle | produces-oracle | asserts-oracle 0.35 | produces-oracle 0.55 | ✅ conforms | escalate (low confidence) |
| AC-20 | US-04 A long sentence on two abilities | Same 30+ char sentence on two abilities is accepted | `cmd/server/tool_catalog_budget_test.go:24-27,68-90` | `cmd/server/tool_catalog_budget_test.go:68-90` | asserts-oracle | produces-oracle | asserts-oracle 0.83 | produces-oracle 0.80 | ✅ conforms | recheck (mid confidence) |
| AC-21 | US-04 A long sentence on three abilities | Same 30+ char sentence on three abilities is refused, naming sentence and abilities | `cmd/server/tool_catalog_budget_test.go:24-27,68-90` | `cmd/server/tool_catalog_budget_test.go:68-90` | asserts-oracle | produces-oracle | mis-asserted 0.45 | diverges 0.40 | 🔴 violation | escalate (violation) |
| AC-22 | US-04 The written rule | Instructions for adding an ability state placement rules, 3,000 bytes/feature, limits, and overflow rule | `README.md:473-498` | — | no-test | produces-oracle | no-test 1.00 | produces-oracle 0.61 | 🟡 partial | recheck (mid confidence) |
| AC-23 | US-05 Administrator-only abilities | Guidance says relay refusal as-is, no retry, don't explain how to become admin; 9 admin abilities carry short mark | `cmd/server/dependencies.go:79`, `tool_catalog_symbol_screening.go:34-90` | `cmd/server/tool_catalog_symbol_screening_test.go:27-38` | asserts-oracle | produces-oracle | asserts-oracle 0.92 | produces-oracle 0.33 | ✅ conforms | escalate (low confidence) |
| AC-24 | US-05 Setting formats | Guidance gives formats of amounts, percentages, times, intervals, market kinds, and script parameters once | `cmd/server/dependencies.go:64-71` | `tool_catalog_test.go:388-392`, `tool_catalog_trade_journal_test.go:199-201`, `tool_catalog_contract_script_test.go:83-85`, `tool_catalog_order_flow_test.go:13-22` | shallow | produces-oracle | asserts-oracle 0.80 | produces-oracle 0.77 | ✅ conforms | escalate (disagree) |
| BR-1 | §4 Placement hierarchy | Explanations follow 4-question order: omit discoverable refusals, reading guides on answers, 3+ shared in instructions, rest once on ability | `cmd/server/dependencies.go:57-83`, `replay_reading_hint_domain.go:10-25` | `tool_catalog_budget_test.go:68-90`, `tool_catalog_reading_hint_test.go:75-111` | asserts-oracle | produces-oracle | asserts-oracle 0.45 | produces-oracle 0.24 | ✅ conforms | escalate (low confidence) |
| BR-2 | §4 Always in plain sight | Warnings about real money, credentials, and confirming before deleting records remain visible | `dependencies.go:75`, `tool_catalog_binance_trading_key.go:12-16`, `tool_catalog_trade_journal.go:121-125`, `tool_catalog_spot_trade_journal.go:112-116` | `dependencies_test.go:141-154`, `tool_catalog_binance_auto_order_test.go:66-76`, `tool_catalog_trade_journal_test.go:243`, `tool_catalog_spot_trade_journal_test.go:152` | asserts-oracle | produces-oracle | asserts-oracle 0.89 | produces-oracle 0.60 | ✅ conforms | recheck (mid confidence) |
| BR-3 | §4 Unreachable / timeout edge cases | Unreachable trading service or timed-out wait is reported as today, with no reading guide | `internal/domain/service/api_tool_service.go:60-72` | `internal/application/tests/api_tool_application_test.go:72-84` | shallow | produces-oracle | asserts-oracle 0.88 | produces-oracle 0.84 | ✅ conforms | escalate (disagree) |
| NFR-1 | §6 Limits & guide length ≤ 1,000 chars | Enforced limits: 98,304 raw, 24,576 gzip, 5,120 single ability, 2,048 guidance chars; every reading guide ≤ 1,000 chars | `tool_catalog_budget_test.go:17-22`, `tool_catalog_automation.go:39-44`, `tool_catalog_symbol_screening.go:30-31`, `replay_reading_hint_domain.go:11-23` | `tool_catalog_test.go:770-796`, `tool_catalog_reading_hint_test.go:75-111`, `replay_reading_hint_domain_test.go:46-91` | asserts-oracle | produces-oracle | mis-asserted 0.33 | diverges 0.23 | 🔴 violation | escalate (violation) |
| NFR-2 | §6 Security, compatibility & Traditional Chinese | Acts as authorised user as today; 114 ability names compatible; assistant-facing text in Traditional Chinese aligned with `UL-MAP.md` | `cmd/server/dependencies.go:15-83`, `cmd/server/tool_catalog*.go` | `cmd/server/dependencies_test.go:95-108`, `cmd/server/tool_catalog_test.go:167-174` | asserts-oracle | produces-oracle | shallow 0.28 | produces-oracle 0.68 | 🟠 mis-asserted | escalate (disagree) |

---

## Recheck & Escalation Notes

- **AC-1 (`mis-asserted`, disagree):** The live catalog meets every one-time slimming target (76,161 / 18,521 / 21,610 / 3,685 / 1,344 vs targets 79,000 / 20,000 / 23,000 / 4,096 / 2,048). By design (PRD §1, ARCH §7), `TestTheCatalogStaysWithinPayloadSizeBudgets` enforces the higher *ongoing* limits (98,304 / 24,576 / 5,120 / 2,048) so future features fit without tripping CI.
- **AC-2, AC-3, AC-22 (`partial` / `unclear`):** Reporting (AC-2), Smart DCA headroom (AC-3), and README convention (AC-22) are verified directly above and in `README.md:473-497`, not pinned by automated tests.
- **AC-4 (`unclear`, disagree):** Automated `TestTheCatalogueCoversEveryThingTheTradingServiceOffersAndNothingElse` pins all 114 tool names, while parameter parity across all 114 tools was verified by our independent schema diff against `d822477` (`0` diffs).
- **AC-14 (`conforms`, agree, low confidence on code):** Fixed in `058da76` (`R1-1` resolved). `ReadingHintDomain.ExplainsReplyWith` (`reading_hint_domain.go:29-37`) and `ApiToolDomain.ExplainedBy` (`api_tool_domain.go:139-146,185-194`) now attach `strategyBotReadingHint` to all four bot abilities (`trading_create_strategy_bot`, `trading_get_strategy_bot`, `trading_update_strategy_bot`, `trading_run_strategy_bot_now`) in every state (whether `"runState":"running"`, `"runState":"stopped"`, `"status":"running"`, or `"status":"queued"`), while `ExplainedOnceFinishedBy` / `ExplainsFinishedReplyWith` restricts the `queued`/`running` suppression to async runs (`trading_get_symbol_screening_run` and `trading_get_backtest_run`). Corroborated by `TestAStrategyBotIsExplainedWhateverStateItIsIn` (`cmd/server/tool_catalog_reading_hint_test.go:115-129`) and `TestAReplyThatIsNotARunIsExplainedInAnyState` (`internal/domain/models/domains/tests/reading_hint_domain_test.go:32-53`).
- **AC-21 (`violation` by Jev, low confidence 0.45/0.40):** Re-checked `cmd/server/tool_catalog_budget_test.go:68-90`. The guard itself correctly splits on `。；\n`, deduplicates per ability, checks `utf8.RuneCountInString(sentence) >= 30`, and fails via `assert.LessOrEqualf(..., len(abilityNames), 2, ...)` naming both `sentence` and `abilityNames`. Jev flagged it because the test runs only on the live catalog (0 violations) rather than feeding a synthetic 3-ability fixture.
- **AC-24 (`conforms` by Jev; shadow `shallow`):** `connectorInstructions` (`cmd/server/dependencies.go:64-71`) lists all six formats once, including `彙總刻度：1m／5m／15m／1h／4h／1d`, though existing tests assert 5 of the 6 formats (omitting an explicit assertion on `彙總刻度`).
- **BR-3 (`conforms` by Jev; shadow `shallow`):** `ApiToolService.CallApiTool` (`internal/domain/service/api_tool_service.go:60-72`) returns `FailureReasonDomain` before `apiTool.Relayed` is ever called, guaranteeing no `readingHint` on unreachable or timeout errors. `api_tool_application_test.go:72-84` tests unreachable on `trading_health`; timeout is tested separately in `trading_service_proxy_test.go`.
- **NFR-1 (`violation` by Jev, low confidence 0.33/0.23):** Re-checked all 4 catalog limits (`98,304`, `24,576`, `5,120`, `2,048`) and all 6 reading hints: every hint is ≤ 1,000 runes (longest is ordinary+contract = 832 runes; bot = 439 runes; sweep = 247 runes; screening = 200 runes; walk-forward = 107 runes), asserted across `tool_catalog_reading_hint_test.go:108` and `replay_reading_hint_domain_test.go:88`. Jev only saw lines 78-91 of `replay_reading_hint_domain_test.go` without the table cases above it.
- **NFR-2 (`mis-asserted` by Jev, low confidence 0.28):** Auth guard (`dependencies.go:15-54`) and 114 names are untouched and tested; Traditional Chinese / `UL-MAP.md` terminology is manually verified across all changed catalog texts (no automated Chinese-language linter test).
- **Recheck clauses (AC-9, AC-10, AC-12, AC-13, AC-16, AC-17, AC-18, AC-20, AC-22, BR-2):** All re-read and corroborated by running `go test -count=1 ./...` (all packages pass).

---

## Orphans (code with no clause)

| Code | Description | Verdict |
|------|-------------|---------|
| *(none)* | Round-1 orphan (`ExplainsFinishedReplyWith` suppressing `readingHint` on strategy bots) was removed in `058da76` by splitting `ExplainsReplyWith` / `ExplainedBy` from `ExplainsFinishedReplyWith` / `ExplainedOnceFinishedBy` | — |

Out-of-scope check: no new abilities/settings/trading rules, no merged/renamed/removed abilities, no Smart DCA/portfolio implementation, no condensing limit changes.

---

## Changed & Removed Test Audit (128 changed, 5 removed, 2 added in Round 2)

Every changed test across all 22 `cmd/server/*_test.go` files and 4 `internal/domain/models/domains/tests/*_test.go` files, plus all 5 removed tests and Round-2 fixes (`058da76`, `090551a`), was inspected diff-by-diff:

- **5 removed tests — all justified:**
  1. `TestTheOtherReplaysPointBackToTheBuyAndHoldBenchmarkRules` (`tool_catalog_short_term_replay_test.go`): replaced by shared `result.readingHint` on `trading_get_backtest_run`, covered by `TestTheSpotScriptReplayTeachesTheBuyAndHoldBenchmark`, `TestTheOtherReplaysPointBackToTheRiskAdjustedReturnRules`, and `TestLookingAtABacktestRunSaysAMissingBenchmarkWasNeverComputed`.
  2–5. `TestWritingABotComparesTheStopWithTheEstimatedLiquidationPrice`, `TestWritingABotSaysALongThatCannotBeLiquidatedGetsNoPrice`, `TestWritingABotSaysTheWarningComparesTheUnroundedEstimate`, `TestWritingABotSaysWhatHappensWithoutATradingSpecification` (`tool_catalog_contract_bot_run_details_test.go`): dropped with their sentences under PRD §4 Q1 because the bot's own message states the warning, missing spec, and estimated liquidation price when they apply.
- **Changed & renamed tests — all Round-1 weakenings/drifts resolved in `090551a` & `058da76`:**
  - All request-building, forwarding, required-field, wait-tier, auth, and refusal-relay tests remain intact.
  - `cmd/server/tool_catalog_symbol_screening_test.go:121` (`TestSubmittingAScreeningNeedsAProfileAndSymbols`): now asserts `"照使用者貼的原樣"` on the `symbols` parameter box.
  - `cmd/server/tool_catalog_spot_trade_journal_test.go:220` (`TestASpotStrategyBoxSaysOnlyASpotStrategyFits`): now calls `assertRefusalReaches(t, "trading_record_spot_trade", "只能指名 K 線（現貨）交易策略")`.
  - `cmd/server/tool_catalog_backtest_run_test.go:128-130` (`TestListingBacktestRunsFiltersOnlyWhatWasAsked`): now asserts `"預設 20"` and `"上限 200"` on the `limit` parameter box.
  - Renamed tests to match updated assertions:
    - `TestReadingABotsRoundsSaysEachRecordNamesItsSymbol` → `TestReadingABotsRoundsSaysTheirOrderAndHowManyAreKept` (`cmd/server/tool_catalog_multi_symbol_strategy_bot_test.go:149`).
    - `TestRecordingATradeSaysAnUnlabelledFirstRecordOpensThePosition` → `TestRecordingATradeShowsAnEntryRecordAndItsRequiredFields` (`cmd/server/tool_catalog_trade_journal_test.go:318`).
    - `TestAnAbilityExplainsOnlyItsFinishedSuccessfulAnswers` → `TestAnAbilityAnsweringWithARunExplainsOnlyFinishedSuccessfulAnswers` (`internal/domain/models/domains/tests/api_tool_domain_test.go:229`).
  - New tests added in `058da76`: `TestAStrategyBotIsExplainedWhateverStateItIsIn` (`cmd/server/tool_catalog_reading_hint_test.go:115`) and `TestAReplyThatIsNotARunIsExplainedInAnyState` (`internal/domain/models/domains/tests/reading_hint_domain_test.go:32`).
- **Design differences verified:**
  - Sweep and walk-forward hints are matched after layout (`segments`, `windowCount`), preventing a misleading table guide on an un-laid-out reply.
  - `notifications` uses `{"buy":false}` example; `autoOrderEntrySlippageTolerancePercentage` retains the partial-fill no-stop-loss warning.

---

## Summary

- Conforms: 21/29 clauses ✅ (72.4%, per Jev verdicts; 0 real code violations against PRD)
- Violations: AC-21, NFR-1 (Jev low-confidence flags on live-catalog check / truncated ref; manually re-verified compliant)
- Mis-asserted: AC-1 (ongoing limit vs one-time target, by design), NFR-2 (Traditional Chinese not auto-tested)
- Partial: AC-2, AC-22 (report & README verified manually, no automated test)
- Gaps: none
- Unclear: AC-3, AC-4 (both verified independently above; no single automated test)
- Orphans: 0
- Jev: ran on 29 clauses (`jev-latest`; re-run on AC-7, AC-13, AC-14, AC-15, AC-16 at `ab165bf`)
- Needs James: AC-1 (disagree), AC-2 (low confidence), AC-3 (disagree), AC-4 (disagree), AC-5 (low confidence), AC-8 (low confidence), AC-14 (low confidence), AC-19 (low confidence), AC-21 (violation), AC-23 (low confidence), AC-24 (disagree), BR-1 (low confidence), BR-3 (disagree), NFR-1 (violation), NFR-2 (disagree)
