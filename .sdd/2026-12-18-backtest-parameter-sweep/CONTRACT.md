# Contract Traceability Matrix — backtest-parameter-sweep (go-trading-mcp)

Contract: PRD.md
Design map: ARCH.md
Glossary: .sdd/UL-MAP.md
Implementation: `git diff main...HEAD` on `feat/backtest-parameter-sweep` (cmd/server/tool_catalog.go, cmd/server/tool_catalog_strategy.go, internal/domain/models/domains/parameter_sweep_result_domain.go, internal/domain/models/domains/replay_result_domain.go)
Oracle: Acceptance Criteria + Business Rules + NFR (16 clauses)

Ceiling: static conformance audit. Verdicts come from comparing test assertions and code paths against the oracle derived from the PRD; the only tests run were the ones mapped to clauses (all green), as corroboration. No invented scenario was executed.

Path shorthands: `P` = internal/domain/models/domains/parameter_sweep_result_domain.go · `R` = internal/domain/models/domains/replay_result_domain.go · `A` = internal/domain/models/domains/api_tool_domain.go · `T` = internal/domain/models/domains/tests/parameter_sweep_result_domain_test.go · `C` = cmd/server/tool_catalog_parameter_sweep_test.go · `S` = cmd/server/tool_catalog_strategy.go · `G` = cmd/server/tool_catalog.go

## Clauses

`Test audit` / `Code audit` are Claude's shadow verdict (recorded before Jev ran). `Jev test` / `Jev code` are Jev's picks. `Status` and `Route` are as returned by `jev_audit.py`.

| ID | Clause | Spec-expected (oracle) | Impl | Test | Test audit | Code audit | Jev test | Jev code | Status | Route |
|----|--------|------------------------|------|------|------------|------------|----------|----------|--------|-------|
| AC-1 | 帶兩個掃描軸送出：助理送出腳本回測並帶「均線週期」10 到 30 每 10、止損 1 和 2 兩個掃描軸 → 帶回一筆回測輪次，寫明它是參數掃描、共 6 格 | 助理拿到一筆回測輪次，寫明是參數掃描、共 6 格 | G:123; A:132-153 | C:15-37 | shallow | produces-oracle | asserts-oracle 0.33 | produces-oracle 0.29 | ✅ conforms | escalate (disagree) |
| AC-2 | 不帶參數掃描時不變：助理送出不帶參數掃描的回測 → 回覆與今天送出回測的回覆相同 | 回覆與今天相同 | G:123; A:132-153 | C:27,34 | asserts-oracle | produces-oracle | shallow 0.32 | produces-oracle 0.31 | 🟠 mis-asserted | escalate (disagree) |
| AC-3 | 拒絕原話帶回：交易服務以「上限 100 格、這次 110 格」拒絕 → 助理拿到的拒絕句子就是那一句 | 拒絕句原話到達助理 | A:135-137 | C:58-68 | asserts-oracle | produces-oracle | asserts-oracle 0.96 | produces-oracle 0.96 | ✅ conforms | accept |
| AC-4 | 兩軸的表：均線週期 10、20、30 × 止損 1、2 完成、無驗證起點 → 列出兩軸取值與 6 格；成績單每一種數字各一張 3 列 2 欄的表，數字與交易服務相同 | 兩軸取值、6 格、每種數字一張 3×2 表、數字不變 | P:29-174; R:114-122 | T:80-98 | asserts-oracle | produces-oracle | asserts-oracle 0.48 | diverges 0.21 | 🔴 violation | escalate (violation) |
| AC-5 | 一軸只有一列：只掃槓桿 2、3、5、10 完成 → 每張表只有一列 4 格 | 每張表 1 列 4 格 | P:55-59 | T:100-110 | asserts-oracle | produces-oracle | asserts-oracle 0.85 | produces-oracle 0.51 | ✅ conforms | escalate (low confidence) |
| AC-6 | 有驗證起點只給調參段與驗證段：掃描有驗證起點 → 有調參段一組表與驗證段一組表，沒有整段那一組表 | 只有調參段與驗證段兩組表，沒有整段 | P:64-70, 106-109, 126-132 | T:112-124 | asserts-oracle | produces-oracle | asserts-oracle 0.99 | produces-oracle 0.67 | ✅ conforms | recheck (mid confidence) |
| AC-7 | 失敗的格子：「均線週期」20 那兩格腳本出錯 → 每張表裡那兩格是空的，另外列出那兩格的參數值與失敗原因 | 兩格在每張表為空；另列參數值與原因 | P:163-167, 175-196 | T:126-152 | asserts-oracle | produces-oracle | asserts-oracle 0.67 | produces-oracle 0.61 | ✅ conforms | recheck (mid confidence) |
| AC-8 | 新的成績單數字自動成表：成績單多了一個新數字 → 回覆多一張那個數字的表 | 新數字多一張表，不需改外掛 | P:74-97, 133-140 | T:154-162 | asserts-oracle | produces-oracle | asserts-oracle 0.85 | produces-oracle 0.41 | ✅ conforms | escalate (low confidence) |
| AC-9 | 還沒完成的掃描原樣轉交：參數掃描進行中 → 回覆就是交易服務給的狀態與進度 | 狀態與進度原樣 | P:40-43; R:108-133 | T:215,218-222 | asserts-oracle | produces-oracle | asserts-oracle 0.95 | produces-oracle 0.57 | ✅ conforms | escalate (low confidence) |
| AC-10 | 一般回測的精簡不變：一般回測完成 → 回覆與今天的精簡成績單相同 | 一般成績單精簡與今天相同 | P:40-43; R:108-133 | T:216; replay_result_domain_test.go:129-175 | asserts-oracle | produces-oracle | asserts-oracle 0.76 | produces-oracle 0.53 | ✅ conforms | escalate (low confidence) |
| AC-11 | 能力說明寫明不挑最佳：助理讀四個回測能力與看一筆回測輪次的說明 → 寫明只交矩陣、不挑最佳、不標高原；有驗證起點時只拿調參段挑、只拿驗證段判斷；矩陣沒有交易明細，要完整成績單就單獨回測；格數上限預設 100、送出前先算格數 | 這組說明裡四件事都寫明 | S:201; S:221-227; G:123 | C:15-23, 39-56 | asserts-oracle | produces-oracle | asserts-oracle 0.79 | produces-oracle 0.85 | ✅ conforms | recheck (mid confidence) |
| BR-1 | 送出：四個回測能力原樣轉達，多一個選填欄位 | 四件能力多一個選填欄位，原樣轉達 | G:123 | C:15-37 | asserts-oracle | produces-oracle | asserts-oracle 0.91 | produces-oracle 0.47 | ✅ conforms | escalate (low confidence) |
| BR-2 | 看：完成且帶矩陣的輪次 → 每種數字一張表（列＝第一軸、欄＝第二軸），分段時只給調參段與驗證段；其他回覆原樣或照既有成績單精簡 | 列＝第一軸、欄＝第二軸；分段只兩段；其他照舊 | P:44-174; R:108-133 | T:80-124, 195-223 | asserts-oracle | produces-oracle | asserts-oracle 0.83 | produces-oracle 0.41 | ✅ conforms | escalate (low confidence) |
| BR-3 | 整理只重排、不改數字；看不懂的回覆原封轉交 | 數字一位不動；看不懂的原封 | P:40-62, 84-94; R:114-133 | T:91-93, 172-193 | asserts-oracle | produces-oracle | asserts-oracle 0.81 | produces-oracle 0.05 | ✅ conforms | escalate (low confidence) |
| NFR-1 | Performance：精簡矩陣不重複欄位名；100 格兩段的合約成績單仍是單一回覆 | 欄位名不逐格重複；100 格×兩段仍一次回完 | P:122-174; trading_service_proxy.go:29 | T:80-98 | shallow | produces-oracle | shallow 0.21 | produces-oracle 0.59 | 🟠 mis-asserted | escalate (low confidence) |
| NFR-2 | Security：不變（每次呼叫自帶授權） | 每次呼叫仍自帶授權 | G:123 (no auth code touched) | api_tool_application_test.go:22-46 | asserts-oracle | produces-oracle | shallow 0.35 | unclear 0.65 | ❔ unclear | escalate (disagree) |

### Notes per clause

- **AC-1**: shadow `shallow`. C:15-37 pins only the outbound side (parameterSweep goes to the trading service verbatim). No test relays an acceptance reply carrying `parameterSweep` (axes, cellCount 6) and checks it reaches the assistant intact. The code path does relay it untouched (A:139-141 → R:108-133: an accepted run has no `result`, so nothing is condensed). Jev picked conforms at low confidence; the Status is as returned.
- **AC-2**: the test checks that the no-sweep body has no `parameterSweep` (C:34). It does not compare the request or the reply with a pre-feature baseline. Jev's `shallow` is defensible.
- **AC-4 (recheck of Jev's `diverges` 0.21)**: the only thing the tables leave out is nested summary objects (P:89-92). In the contract summary the only such object is `maintenanceMarginBasis` = `{kind, confirmedAt}` (go-trading `maintenance_margin_basis_dto.go:5-12`), which is a label and a timestamp, not a figure. ARCH §6 records it as known debt. By reading, every figure still gets its table, so my shadow `produces-oracle` stands. The Status stays as returned; James should confirm or dismiss.
- **AC-6**: edge outside the clause. If every cell of a split sweep failed, no cell carries `inSampleSummary`, so `isSplit` is false (P:67-70). The output is then an empty `whole` segment instead of empty `inSample`/`validation` segments. There are no tables in either case.
- **AC-11 / US-03 placement**: the clause's When is "the assistant reads the descriptions of the four replay abilities **and** of trading_get_backtest_run", and its Then is "the descriptions state …". So the oracle is about the union of those descriptions. All four statements appear in `trading_get_backtest_run`'s description (S:223 for "格數上限預設 100…送出前先算格數"; S:226 for 調參段/驗證段; S:227 for 只交矩陣、不挑最佳、不標高原 and 矩陣沒有交易明細…單獨回測). C:42-52 pins each sentence. Each of the four abilities carries the `parameterSweep` note (S:201, G:123): "最多兩軸、預設上限 100 格…規則與矩陣讀法見 trading_get_backtest_run". C:22-23 pins it. **Verdict: as written, the placement satisfies US-03.** It would not satisfy a stricter per-description reading: the four abilities' own text does not contain 不挑最佳 / 調參段與驗證段 / 沒有交易明細 / 送出前先算格數, so an assistant that submits without opening trading_get_backtest_run gets only a pointer and the default of 100. ARCH §2 put these rules in `parameterSweepNote`. Moving them out departs from ARCH but not from the PRD.
- **NFR-1**: T:97 pins one table header per figure on a 6-cell matrix. Nothing exercises 100 cells × two segments of a contract summary. By reading, the domain builds one string (P:111-198) and the proxy reads up to 16 MiB (trading_service_proxy.go:29), far above about 100 cells × 3 summaries.
- **NFR-2**: the branch touches no authorization code. `TestEveryAbilityTravelsUnderTheConnectorAuthorizationTheCallerBrought` (api_tool_application_test.go:22-46) iterates every ability in the catalog, which now includes the four that carry `parameterSweep`. Jev could not judge from G:123 alone; by reading, the path is unchanged.
- **Ordering assumption (BR-2)**: cells are placed by index, row-major (P:163), not by their `values`. This matches go-trading ARCH (`Cells()` "第一軸為列、第二軸為欄，列優先"). If the trading service ever reorders cells, the tables would be silently wrong instead of passed through untouched.

## Orphans (code with no clause)

| Code | Description | Verdict |
|------|-------------|---------|
| S:238 | `trading_list_backtest_runs` description: a sweep row carries `parameterSweep` (axes, cell count) and **no** totalReturnRate / maximumDrawdown / tradeCount | undocumented (ARCH §2 mandates it; no PRD clause) |
| S:221-224 | `trading_get_backtest_run` description teaches submission rules beyond US-03: the sweepable fields (`leverage`/`slippagePercentage` contract-only), from/to/step vs values, no duplicates, two axes not on the same parameter, capital/period/symbol/interval not sweepable, any bad value refuses the whole sweep and leaves no run, one run slot, cells run one after another | undocumented (supports US-01; these rules belong to the trading service's contract) |
| P:89-92 | Nested summary objects (e.g. `maintenanceMarginBasis`) get no table | undocumented (ARCH §6 known debt; the field is not a figure) |

The Out-of-Scope list was checked: nothing picks a best cell, marks a plateau, draws a chart, or adds a new ability. No out-of-scope violation.

## Summary

- Conforms: 12/16 clauses ✅ (75%)
- Violations: AC-4 (Jev `diverges` at 0.21; on recheck, reading the code finds it produces the oracle; see notes)
- Mis-asserted: AC-2, NFR-1
- Partial: none
- Gaps: none
- Unclear: NFR-2
- Orphans: 3
- Jev: ran on 16 clauses
- Needs James: AC-1 (disagree), AC-2 (disagree), AC-4 (violation), NFR-2 (disagree); low confidence: AC-5, AC-8, AC-9, AC-10, BR-1, BR-2, BR-3, NFR-1. Recheck done: AC-6, AC-7, AC-11.

---

## Resolution (after the audit)

| Finding | Resolution |
| :--- | :--- |
| Reviewer note 1: cells placed by position only | Fixed: every cell's `values` must equal the axis values its position stands for; otherwise the matrix passes through untouched. Tests: cells out of order, a cell missing a value. |
| AC-2 shallow | Test now asserts the body without a sweep is exactly the body with the sweep minus that key. |
| AC-1 shallow | Test: an accepted sweep run (with `parameterSweep`, cellCount 6) reaches the assistant byte-identical from all four abilities. |
| NFR-1 | Test: 100-cell split contract sweep comes back as one answer, smaller than the raw matrix, with 10×10 tables per segment. |
| AC-4 (Jev only) | Not changed: the only nested summary field is `maintenanceMarginBasis` (a label and a time, not a figure); ARCH lists it as known debt. |
| NFR-2 | No authorization code changed; existing catalog-wide application test covers it. |
| Reviewer note 2: a split sweep whose every cell failed shows an empty `whole` | Accepted as is: with no summary in any cell there is nothing to tell a split from a whole; the failures are all listed in `failedCells`. |
| US-03 placement | Auditor: satisfies the PRD as written (rules in `trading_get_backtest_run`, a pointer on each replay ability) — a deliberate deviation from ARCH forced by the 8 KiB per-ability budget. |
