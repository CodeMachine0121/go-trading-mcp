# Contract Traceability Matrix — walk-forward-validation (go-trading-mcp)

Contract: PRD.md (`.sdd/2026-12-18-walk-forward-validation/PRD.md`, v1.0 Finalized)
Design map: ARCH.md (same folder)
Glossary: `.sdd/UL-MAP.md`
Implementation: branch `feat/walk-forward-validation` on top of `origin/main` (parameter sweep #48 merged)
Oracle: Acceptance Criteria (15 clauses: 8 AC from Section 3, 5 BR from Sections 4–5, 2 NFR from Section 6)

> **Ceiling:** static conformance audit. Oracles came from the PRD alone before code was opened; tests and code paths were judged against them. No new probes were run for the verdicts. `go test -race ./...` passed separately during implementation.

## Clauses

`Test audit`/`Code audit` are Claude's shadow verdict, recorded before Jev ran; `Status` and `Route` are copied as `jev_audit.py` returned them.

| ID | Clause | Spec-expected (oracle) | Impl | Test | Test audit | Code audit | Jev test | Jev code | Status | Route |
|----|--------|------------------------|------|------|------------|------------|----------|----------|--------|-------|
| AC-1 | 合法的滾動驗證回覆輪次 — Given 回測要求與掃描軸合法，調參段 180 天、驗證段 30 天 / When 助理送出 / Then 回覆一筆回測輪次的編號與排隊中或進行中；回覆不含任何窗格結果 | the assistant gets the run number and queued/running status, with no window results | `cmd/server/tool_catalog.go:98-129`<br>`domain/models/domains/api_tool_domain.go:132-145` | `cmd/server/tool_catalog_walk_forward_validation_test.go:14-35`<br>`cmd/server/tool_catalog_walk_forward_validation_test.go:65-77` | asserts-oracle | produces-oracle | mis-asserted 0.15 | produces-oracle 0.17 | 🟠 mis-asserted | escalate (disagree) |
| AC-2 | 交易服務的拒絕原話帶回 — Given 交易服務拒絕「最多 24 個窗格、這次是 25 個」/ Then 助理拿到的拒絕原因就是那句話；沒有輪次編號 | the refusal reaches the assistant word for word; no run number | `domain/models/domains/api_tool_domain.go:132-145` | `cmd/server/tool_catalog_walk_forward_validation_test.go:53-63` | asserts-oracle | produces-oracle | asserts-oracle 0.99 | produces-oracle 0.87 | ✅ conforms | accept |
| AC-3 | 沒給選優指標以總報酬率挑 — When 助理送出沒給選優指標的滾動驗證 / Then 交易服務以總報酬率挑 | the trading service picks by total return (the plugin adds no metric of its own) | `cmd/server/tool_catalog.go:98-129`<br>`cmd/server/tool_catalog_strategy.go:204-256` | `cmd/server/tool_catalog_walk_forward_validation_test.go:14-51` | shallow | produces-oracle | no-test 0.44 | produces-oracle 0.31 | 🟡 partial | escalate (disagree) |
| AC-4 | 完成的滾動驗證回精簡表格 — Given 6 個窗格，效率 0.5、合計 +4.5% / Then 拿到 6 列，每列有驗證段起訖、挑中的旋鈕值、調參段選優數字、驗證段報酬率、最大回撤、開倉次數；之後是效率 0.5 與合計 +4.5%；沒有任何窗格的交易明細或權益曲線 | 6 rows each with validation start/end, chosen values, tuning figure, validation return, max drawdown, open count; then efficiency 0.5 and combined +4.5%; no trades or equity curves | `domain/models/domains/walk_forward_validation_result_domain.go:36-138`<br>`domain/models/domains/replay_result_domain.go:110-130` | `domain/models/domains/tests/walk_forward_validation_result_domain_test.go:57-89`<br>`domain/models/domains/tests/walk_forward_validation_result_domain_test.go:148-166` | asserts-oracle | produces-oracle | asserts-oracle 0.84 | produces-oracle 0.16 | ✅ conforms | escalate (low confidence) |
| AC-5 | 效率無法計算 — Given 滾動驗證效率無法計算 / Then 效率那一行寫「無法計算」 | the efficiency reads 無法計算 | `domain/models/domains/walk_forward_validation_result_domain.go:70-79`<br>`domain/models/domains/walk_forward_validation_result_domain.go:128-131` | `domain/models/domains/tests/walk_forward_validation_result_domain_test.go:91-114` | asserts-oracle | produces-oracle | asserts-oracle 0.99 | produces-oracle 0.72 | ✅ conforms | recheck |
| AC-6 | 沒有可選旋鈕值的窗格 — Given 窗格 3 沒有可選的旋鈕值 / Then 窗格 3 那一列寫「沒有可選的旋鈕值」 | window 3 row says 沒有可選的旋鈕值 | `domain/models/domains/walk_forward_validation_result_domain.go:116-123` | `domain/models/domains/tests/walk_forward_validation_result_domain_test.go:116-133` | asserts-oracle | produces-oracle | asserts-oracle 0.91 | unclear 0.59 | ❔ unclear | escalate (disagree) |
| AC-7 | 列表標明是滾動驗證 — Then 那一筆標明是滾動驗證，帶窗格數與滾動驗證效率 | the listed run is marked walk-forward with window count and efficiency | `cmd/server/tool_catalog_strategy.go:245-256`<br>`domain/models/domains/api_tool_domain.go:132-145` | `cmd/server/tool_catalog_walk_forward_validation_test.go:37-51` | shallow | produces-oracle | asserts-oracle 0.80 | produces-oracle 0.28 | ✅ conforms | escalate (disagree) |
| AC-8 | 別人的輪次 — When 助理查看別人的滾動驗證輪次 / Then 回覆「找不到」 | not found | `domain/models/domains/api_tool_domain.go:132-145`<br>`cmd/server/tool_catalog_strategy.go:204-256` | `cmd/server/tool_catalog_backtest_run_test.go:95-110` | shallow | produces-oracle | mis-asserted 0.16 | unclear 0.36 | ❔ unclear | escalate (disagree) |
| BR-1 | 送出：照原樣轉給交易服務，回覆輪次。查看：沿用「看一筆回測輪次」，對滾動驗證改回精簡表格 | submit relays as is; viewing condenses a walk-forward result into the short table | `cmd/server/tool_catalog.go:98-129`<br>`domain/models/domains/replay_result_domain.go:110-130` | `cmd/server/tool_catalog_walk_forward_validation_test.go:14-35`<br>`domain/models/domains/tests/walk_forward_validation_result_domain_test.go:148-166` | asserts-oracle | produces-oracle | asserts-oracle 0.89 | produces-oracle 0.68 | ✅ conforms | recheck |
| BR-2 | 代辦規矩：先講效率與合計報酬率 | the assistant is told to state the two figures first | `cmd/server/tool_catalog_strategy.go:204-256` | `cmd/server/tool_catalog_walk_forward_validation_test.go:37-51` | asserts-oracle | produces-oracle | asserts-oracle 0.97 | produces-oracle 0.61 | ✅ conforms | recheck |
| BR-3 | 代辦規矩：無法計算照實說 | the assistant is told to say 無法計算 as it is | `cmd/server/tool_catalog_strategy.go:204-256` | `cmd/server/tool_catalog_walk_forward_validation_test.go:37-51` | asserts-oracle | produces-oracle | asserts-oracle 0.95 | unclear 0.24 | ❔ unclear | escalate (disagree) |
| BR-4 | 代辦規矩：沒給長度先問 | the assistant is told to ask for the two lengths when not given | `cmd/server/tool_catalog_strategy.go:204-256` | `cmd/server/tool_catalog_walk_forward_validation_test.go:37-51` | asserts-oracle | produces-oracle | asserts-oracle 1.00 | not-implemented 0.37 | ❌ gap | escalate (disagree) |
| BR-5 | （§5）能力說明寫清楚窗格怎麼切、兩個上限、送出後怎麼查 | the ability text says how windows are cut, both caps, and how to look afterwards | `cmd/server/tool_catalog_strategy.go:204-256` | `cmd/server/tool_catalog_walk_forward_validation_test.go:37-51` | asserts-oracle | produces-oracle | asserts-oracle 0.83 | produces-oracle 0.71 | ✅ conforms | recheck |
| NFR-1 | Performance：精簡表格最多 24 列，不帶明細，回覆保持短 | one short row per window, no trades or curves | `domain/models/domains/walk_forward_validation_result_domain.go:94-125` | `domain/models/domains/tests/walk_forward_validation_result_domain_test.go:57-89` | asserts-oracle | produces-oracle | asserts-oracle 0.96 | produces-oracle 0.76 | ✅ conforms | recheck |
| NFR-2 | Security：以授權使用者的身分呼叫，與既有能力相同 | called as the authorised user like every other ability | `cmd/server/tool_catalog.go:98-129` | `cmd/server/tool_catalog_walk_forward_validation_test.go:14-35` | shallow | produces-oracle | asserts-oracle 0.41 | produces-oracle 0.21 | ✅ conforms | escalate (disagree) |

### Rechecks (Status left as returned)

- **BR-4 (gap per Jev, not-implemented 0.37):** the sentence is there — `cmd/server/tool_catalog_strategy.go:238` "**沒說兩段長度就先問**", and `TestLookingAtABacktestRunTeachesWalkForwardValidation` pins it. Claude's view: conforms. Needs James.
- **AC-1 (mis-asserted per Jev, 0.15) and AC-8 (Jev mis-asserted 0.16):** very low confidence. AC-1's test checks the four abilities send `walkForwardValidation` and `parameterSweep` exactly as given and that an accepted answer reaches the assistant byte for byte; AC-8 is the unchanged 404 relay, pinned by the existing get-run description test. Claude's view: AC-1 conforms; AC-8 shallow (no walk-forward-specific test, same code path).
- **AC-3 (partial per Jev):** the plugin deliberately adds no default — the trading service picks total return. The plugin's part (relay as given, description names `totalReturnRate` first) is pinned; the default itself is tested in go-trading.
- **AC-6, BR-3 (unclear per Jev):** `TestAWindowWithoutAValidationResultSaysWhy` asserts the remark text exactly; `TestAWalkForwardFigureThatCannotBeWorkedOutSaysSo` and the description test pin 無法計算. All 13 hand mutations were killed (TEST-PLAN.md).

## Orphans (code with no clause)

| Code | Description | Verdict |
|------|-------------|---------|
| `internal/domain/models/domains/walk_forward_validation_result_domain.go:124-126` | A window whose validation replay failed gets the failure's own words as `remark`. | from ARCH §3; not in the PRD |
| `internal/domain/models/domains/walk_forward_validation_result_domain.go:101-102` | A window without a validation summary writes its three validation figures as `null`. | undocumented detail |
| `cmd/server/tool_catalog_strategy.go` (contract notes and boxes) | Contract replay text trimmed to fit the 8 KiB ability budget (see deviation 3). | budget housekeeping, no behaviour |

## Deviations from ARCH (merged code and budgets win)

1. **Parameter note** is one pointer, `滾動驗證見 trading_get_backtest_run`, not the long `walkForwardValidationNote` ARCH described: the parameter rides on four abilities, and `trading_backtest_contract_strategy_script` was at 8177 / 8192 bytes before this change.
2. **`trading_get_backtest_run` text is shorter than ARCH asked.** The whole catalog was at 35524 / 35840 gzip bytes before this change, so only the key points fit: must go with `parameterSweep`, no `validationStartTime`, shape and the three metrics, tuning pick then the validation stretch right after, 24 windows, windows × cells within the sweep cap, ask for the lengths, say the two figures first, say 無法計算 as is. Left out: the tail-drop rule, "one run, slower than a plain backtest", "a short tuning stretch inflates the annualised figures", what `remark` means, and the two figures' formulas. The list text says "（窗格數與效率）" rather than naming each field. After the change: gzip 35831 / 35840.
3. **Contract notes trimmed** (no meaning lost, the parameter boxes still say it): the leverage box drops "名目＝保證金×倍數" (the account note says 名目（保證金×槓桿）), the trading-mode box drops the "交易規則：" prefix, and the account note drops the example "（五倍槓桿手續費為保證金五倍）". Phrases pinned by tests (e.g. 沒有 spot 這一種, longShort（不給即是，多空反手）) were kept. After the change the contract script ability is 8187 / 8192 bytes.
4. **`axes`** in the condensed table is a list of label strings (`["均線週期"]`), ARCH said "only keep `label`".
5. **README** gets a 滾動驗證 subsection under 回測輪次, as ARCH listed.

## Summary

- Conforms: 9/15 clauses ✅ (60%)
- Violations: none
- Mis-asserted: AC-1
- Partial: AC-3
- Gaps: BR-4
- Unclear: AC-6, AC-8, BR-3
- Jev: ran on 15 clauses
- Needs James: AC-1 (disagree), AC-3 (disagree), AC-4 (low confidence), AC-6 (disagree), AC-7 (disagree), AC-8 (disagree), BR-3 (disagree), BR-4 (disagree), NFR-2 (disagree)
