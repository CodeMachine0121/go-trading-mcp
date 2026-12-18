# 滾動驗證（Walk-Forward）— Architecture Design（外掛）

**Status:** Confirmed（autonomous run — decisions recorded in BRIEF.md and §8）
**Source PRD:** `.sdd/2026-12-18-walk-forward-validation/PRD.md`
**Tech context:** Go MCP 外掛 · 工具目錄（`cmd/server/tool_catalog*.go`）· 原樣轉交＋`ReplayResultDomain` 精簡 · **建在參數掃描之上**（`.sdd/2026-12-18-backtest-parameter-sweep/ARCH.md`，須先合併；類別名照它）· 交易服務的形狀以交易服務本功能 ARCH 為準

---

## 1. Design Goal & Guiding Principle

- **In one sentence:** `backtestParameters()` 多一個 `walkForwardValidation` 物件參數（四個回測能力因此都有，與 `parameterSweep` 並列）；`ReplayResultDomain` 在輪次明細的 `result` 認出滾動驗證結果（有 `windows`）時交給新的 `WalkForwardValidationResultDomain`，重排成每窗格一列的短表加兩個總結數字。
- **Guiding principle:** **只重排、不算數字。** 挑哪一格、合計、效率全是交易服務算好的；外掛只挑欄位、把 `null` 寫成「無法計算」、把沒挑到的窗格寫成「沒有可選的旋鈕值」。數字以原始 JSON 片段複製，小數一位不動。送出時原樣轉達，拒絕原話帶回——不在外掛裡重判任何規則。

---

## 2. Change Scope

| Area | Action | What / Why |
| :--- | :--- | :--- |
| `cmd/server/tool_catalog.go` | **Modify** | `backtestParameters()` 加 `bodyParameter("walkForwardValidation", vo.ToolParameterKindObject, walkForwardValidationNote, false)` |
| `cmd/server/tool_catalog_strategy.go` | **Modify** | `walkForwardValidationNote`；`trading_get_backtest_run` 說明加「滾動驗證的結果怎麼讀」；`trading_list_backtest_runs` 說明加「滾動驗證列帶 `walkForwardValidation`（窗格數、效率、合計報酬率），先看它再看 `parameterSweep`」 |
| `internal/domain/models/domains/walk_forward_validation_result_domain.go` | **Add** | 滾動驗證結果重排 |
| `internal/domain/models/domains/replay_result_domain.go` | **Modify** | `condense` 處理 `result` 時，先試滾動驗證，再試掃描矩陣，最後照舊 |
| 測試 | **Add / Modify** | `walk_forward_validation_result_domain_test.go`（table-driven：完成的六窗格、效率 null、沒挑到的窗格、驗證段失敗的窗格、看不懂原封）；`replay_result_domain` 測試加「掃描矩陣與一般成績單不受影響」；`tool_catalog_test` 釘 `walkForwardValidation` 出現在四個回測能力與說明句子 |
| `README.md` | **Modify** | 「回測輪次」一節加滾動驗證 |
| `TradingServiceProxy`、`ApiToolService`、`ApiToolController`、`ApiToolDomain.Relayed`、列表的轉交 | **Not touched** | 送出與列表原樣轉交；列表的 `walkForwardValidation` 欄位自然帶到助理面前 |
| `ParameterSweepResultDomain` | **Not touched** | 滾動驗證結果沒有 `cells`，不會被它認走 |

---

## 3. New Classes / Modules

| Name | Kind | Responsibility (purpose) | Collaborators | Satisfies (PRD scenario) |
| :--- | :--- | :--- | :--- | :--- |
| `WalkForwardValidationResultDomain` | Domain Model | 建構子吃 `result` 的原始 JSON。`ToCondensedContent() (string, bool)`：有 `windows` 陣列才算認得，否則回 `false`（原封）。輸出 `{selectionMetric, axes, windowCount, windows: [...], walkForwardEfficiency, combinedValidationReturnRate}`——**窗格在前、兩個總結數字在後**。每列：`validationStartTime`、`validationEndTime`、`chosenValues`、`tuningSelectionFigure`、`validationTotalReturnRate`、`validationMaximumDrawdown`、`validationPositionOpenCount`（後三個取自 `validationSummary` 的 `totalReturnRate`／`maximumDrawdown`／`positionOpenCount`，原始片段照抄）、`remark`（`noSelectableValues` 為真 → 「沒有可選的旋鈕值」；`failureReason` 非空 → 那句原話；否則不寫這個鍵）。`walkForwardEfficiency`／`combinedValidationReturnRate` 為 `null` → 字串「無法計算」。`axes` 只留 `label`。不帶 `tuningSummary`、整張 `validationSummary`、交易明細與權益曲線 | — | US-02 全部 |

---

## 4. Modified Components

| Component | Current role | Change needed |
| :--- | :--- | :--- |
| `ReplayResultDomain.condense` | 精簡曲線與交易；`result` 是矩陣時交給 `ParameterSweepResultDomain` | 處理 `result` 前**先**試 `NewWalkForwardValidationResultDomain(part).ToCondensedContent()`；成功就以它取代 `result`、標記已精簡；否則走掃描矩陣與原本的遞迴 |
| `backtestParameters()` | 現貨與交易策略共用參數（含 `parameterSweep`） | 加 `walkForwardValidation`；合約的 `contractBacktestParameters()` 由它 append，自動也有 |
| `walkForwardValidationNote`（新常數，住在 `tool_catalog_strategy.go`） | — | 形狀：`{"tuningStretchDays":180,"validationStretchDays":30,"selectionMetric":"totalReturnRate"}`；`selectionMetric` 可為 `totalReturnRate`（預設）／`maximumDrawdown`／`winRate`。要點：**一定要同時給 `parameterSweep`**；不可再給 `validationStartTime`；窗格每次往後滾一個驗證段、尾巴不足一段捨棄；最多 24 個窗格、窗格數 × 每次掃描格數不超過掃描格數上限（預設 100）；**使用者沒說兩段長度就先問，不要自己編**；整次一筆輪次、比一般回測久 |
| `trading_get_backtest_run` 說明 | 成績單與矩陣的精簡規則 | 加：「滾動驗證完成時 `result` 是每窗格一列的短表，之後是 `walkForwardEfficiency`（滾動驗證效率＝驗證段年化平均 ÷ 調參段年化平均）與 `combinedValidationReturnRate`（驗證段依序連乘）。**回覆使用者時先講這兩個數字**；寫「無法計算」就照實說（調參段平均沒賺，或沒有可計入的窗格）；`remark` 是那個窗格沒有驗證段結果的原因；調參段很短時年化會被放大」 |
| `trading_list_backtest_runs` 說明 | 列表欄位 | 加一句 `walkForwardValidation` 的意思 |

---

## 5. Component Relationships

```mermaid
flowchart TD
    Tool[trading_backtest_* 四件] -->|body 原樣，含 walkForwardValidation| Proxy[TradingServiceProxy] --> API[(交易服務)]
    Get[trading_get_backtest_run] --> RR[ReplayResultDomain]
    RR -->|result 有 windows| WF[WalkForwardValidationResultDomain]
    RR -->|result 有 axes+cells| PS[ParameterSweepResultDomain]
    RR -->|其他| Old[既有精簡]
```

---

## 6. Extensibility & Handoff Notes

- **Most likely next requirement:** 助理想看某一窗格的完整調參段矩陣，或交易服務多給每窗格的新數字。
- **Where it lands:** 每列的欄位清單只在 `WalkForwardValidationResultDomain` 一處；多一個數字＝多一個鍵。要整張矩陣時應由交易服務另開查詢，外掛不在這裡展開。
- **Do not hardcode:** 掃描格數上限只寫「預設 100」；窗格上限 24 是交易服務固定值，可以寫死在說明裡。
- **Known debt / deferred:** 不做本地預檢（窗格數、試算數）——交易服務拒絕原話帶回已經夠清楚。

---

## 7. Traceability

| PRD Scenario | Fulfilled by |
| :--- | :--- |
| US-01 合法的滾動驗證回覆輪次 | `backtestParameters()` 的 `walkForwardValidation`（原樣轉達）；回覆照既有送出路徑（只有輪次，沒有窗格結果） |
| US-01 交易服務的拒絕原話帶回 | `Relayed` 不碰拒絕 |
| US-01 沒給選優指標以總報酬率挑 | 原樣轉達，交易服務預設；`walkForwardValidationNote` 寫明預設 |
| US-02 完成的滾動驗證回精簡表格 | `WalkForwardValidationResultDomain`（每列六欄、總結在後、沒有明細與曲線） |
| US-02 效率無法計算 | `null` → 「無法計算」 |
| US-02 沒有可選旋鈕值的窗格 | `remark` = 「沒有可選的旋鈕值」 |
| US-02 列表標明是滾動驗證 | 列表原樣轉交 `walkForwardValidation`（窗格數、效率）；`trading_list_backtest_runs` 說明 |
| US-02 別人的輪次 | 交易服務「找不到」原樣帶回 |

---

## 8. Risks & Open Decisions

- 交易服務若改了欄位名（`windows`、`validationSummary`、`noSelectableValues`、`failureReason`、`walkForwardEfficiency`、`combinedValidationReturnRate`），重排會退回原封轉交——不會壞，但會變大；以交易服務 ARCH 為準。
- 驗證段報酬率以比例原樣給（0.1 = 10%），換算由助理說明；與既有成績單一致。
- 交易服務的滾動驗證列同時帶 `parameterSweep`（每窗格的軸與格數）；說明要求助理先看 `walkForwardValidation`，避免把它說成普通掃描。
