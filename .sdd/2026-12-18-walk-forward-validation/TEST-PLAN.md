# Test Plan — 滾動驗證 (go-trading-mcp)

Mode: code-first. Expected outcomes pinned from PRD.md before tests were written.

| ID | Scenario (PRD) | Expected outcome | Owner | Status |
|---|---|---|---|---|
| C1 | 合法的滾動驗證回覆輪次 | each of the four replay abilities declares an optional object walkForwardValidation; the body sent carries it and parameterSweep exactly as given | catalog | done |
| C2 | 合法的滾動驗證回覆輪次（回覆不含窗格結果） | an accepted run answer reaches the assistant exactly as the trading service wrote it | catalog / ApiToolDomain.Relayed | done |
| C3 | 交易服務的拒絕原話帶回 | refusal "滾動驗證最多 24 個窗格，這次是 25 個" reaches the assistant unchanged on all four abilities | catalog / Relayed | done |
| C4 | 沒給選優指標以總報酬率挑 | relayed as given (no local default); get-run description names totalReturnRate first as the default | catalog | done |
| C5 | 完成的滾動驗證回精簡表格 | 6 windows → windowCount 6, 6 rows each with validationStartTime, validationEndTime, chosenValues, tuningSelectionFigure, validationTotalReturnRate, validationMaximumDrawdown, validationPositionOpenCount copied as raw JSON; then walkForwardEfficiency 0.5 and combinedValidationReturnRate 0.045; no tuningSummary/validationSummary/trades/curves | WalkForwardValidationResultDomain | done |
| C6 | 效率無法計算 | null efficiency → "無法計算"; null or missing combined → "無法計算" | WalkForwardValidationResultDomain | done |
| C7 | 沒有可選旋鈕值的窗格 | that row's remark is "沒有可選的旋鈕值"; validation figures null | WalkForwardValidationResultDomain | done |
| C8 | 驗證段重演失敗的窗格（ARCH） | remark is the failure's own words, written unescaped | WalkForwardValidationResultDomain | done |
| C9 | 列表標明是滾動驗證 | list answer relayed as is; list description says the walkForwardValidation row comes first | catalog | done |
| C10 | 別人的輪次 | unchanged relay of the trading service's 404 — covered by existing tests | existing | done |
| C11 | 看不懂原封（ARCH） | a sweep matrix, a plain report, windows:null and non-JSON are not taken as a walk-forward result; a run detail with a sweep still gets its tables | WalkForwardValidationResultDomain / ReplayResultDomain | done |
| C12 | 能力說明寫清楚規則（PRD §4–5） | get-run description: must go with parameterSweep, no validationStartTime, shape, metrics, 24 windows, windows × cells within the sweep cap, ask for lengths, say the two figures first, "無法計算" as is | catalog | done |
| C13 | 目錄預算 | every ability ≤ 8 KiB and gzip tools/list ≤ 35 KiB | catalog | done |

## Result

- Falsify: 13 hand mutations over the changed production code, all killed.
- Gate: 100% of changed production statements covered (go test -coverpkg=./..., diff-scoped).
- Budget after the change: largest ability trading_backtest_contract_strategy_script 8187 / 8192 bytes; gzip tools/list 35831 / 35840 bytes.
