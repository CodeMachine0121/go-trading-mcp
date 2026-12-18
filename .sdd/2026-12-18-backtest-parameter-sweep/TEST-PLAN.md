# Test Plan — 參數掃描（外掛）

Mode: code-first. Expected outcomes pinned from PRD.md before tests were written.

| ID | Scenario (PRD) | Expected outcome | Owner | Status |
|---|---|---|---|---|
| C1 | 帶兩個掃描軸送出 | every replay ability declares an optional object `parameterSweep` and sends it to the trading service as given; the run it returns (with its cell count) is relayed | tool catalog | done |
| C2 | 不帶參數掃描時不變 | a submit without it sends no `parameterSweep` key | tool catalog | done |
| C3 | 拒絕原話帶回 | a refusal "最多 100 格，這次是 110 格" reaches the assistant unchanged | ApiToolDomain.Relayed | done |
| C4 | 兩軸的表 | axes listed, cellCount 6, each scalar figure is a 3-row × 2-column table, figures byte-identical | ParameterSweepResultDomain | done |
| C5 | 一軸只有一列 | 4 values → every table is one row of 4 | ParameterSweepResultDomain | done |
| C6 | 有驗證起點只給調參段與驗證段 | segments inSample and validation, no whole | ParameterSweepResultDomain | done |
| C7 | 失敗的格子 | those cells are null in every table; failedCells lists their values and reason | ParameterSweepResultDomain | done |
| C8 | 新的成績單數字自動成表 | an extra summary figure becomes an extra table | ParameterSweepResultDomain | done |
| C9 | 還沒完成的掃描原樣轉交 | a running sweep's detail comes back byte-identical | ReplayResultDomain | done |
| C10 | 一般回測的精簡不變 | a single replay's detail is condensed as before (short one byte-identical) | ReplayResultDomain | done |
| C11 | 能力說明寫明不挑最佳 | descriptions state: only a matrix, no best/plateau; in-sample to choose, validation to judge; no trades, rerun singly for the full report; cap 100, count cells first | tool catalog | done |
