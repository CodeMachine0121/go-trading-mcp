# 參數掃描（外掛）— Architecture Design

**Status:** Confirmed（autonomous run — decisions recorded in BRIEF.md）
**Source PRD:** `.sdd/2026-12-18-backtest-parameter-sweep/PRD.md`
**Tech context:** Go · MCP 外掛（`modelcontextprotocol/go-sdk`，Streamable HTTP，無狀態）· 能力清單即功能（`cmd/server/tool_catalog*.go`）· 回覆精簡在 `internal/domain/models/domains`· 交易服務形狀以 `go-trading/.sdd/2026-12-18-backtest-parameter-sweep/ARCH.md` 為準

---

## 1. Design Goal & Guiding Principle

- **In one sentence:** `backtestParameters()` 多一個 `parameterSweep` 物件參數（四個回測能力因此都有）；`ReplayResultDomain` 在輪次明細的 `result` 認出矩陣（有 `axes` 與 `cells`）時交給新的 `ParameterSweepResultDomain` 重排成「每種數字一張表」。
- **Guiding principle:** **只重排、不認數字。** 表的種類取自格子成績單裡實際出現的純量欄位，不寫死任何數字名稱——交易服務成績單多一個數字，外掛零改動就多一張表；數字以原始 JSON 片段複製，小數一位不動。

---

## 2. Change Scope

| Area | Action | What / Why |
| :--- | :--- | :--- |
| `cmd/server/tool_catalog.go` | **Modify** | `backtestParameters()` 加 `bodyParameter("parameterSweep", vo.ToolParameterKindObject, parameterSweepNote, false)` |
| `cmd/server/tool_catalog_strategy.go` | **Modify** | `parameterSweepNote`（可掃參數、兩種寫法、最多兩軸、格數上限 100、整次一筆輪次、一格接一格比較久、送出前先算格數）；`trading_get_backtest_run` 說明加一段「參數掃描的矩陣怎麼讀」；`trading_list_backtest_runs` 說明加「參數掃描列帶 `parameterSweep`（軸與格數），沒有報酬率三個數字」 |
| `internal/domain/models/domains/parameter_sweep_result_domain.go` | **Add** | 矩陣重排 |
| `internal/domain/models/domains/replay_result_domain.go` | **Modify** | `condense` 處理 `result` 時，若是矩陣就交給 `ParameterSweepResultDomain` |
| 測試 | **Add / Modify** | `parameter_sweep_result_domain_test.go`（table-driven：兩軸、一軸、分段、失敗格、新數字、看不懂原封）；`replay_result_domain` 測試加「一般成績單不受影響」；`tool_catalog_test` 釘 `parameterSweep` 出現在四個回測能力、說明句子 |
| `README.md` | **Modify** | 「回測輪次」一節加參數掃描與精簡矩陣 |
| `TradingServiceProxy`、`ApiToolService`、`ApiToolController`、`ApiToolDomain.Relayed` | **Not touched** | 照既有 `CondensingReplayResults()` 路徑 |

---

## 3. New Classes / Modules

| Name | Kind | Responsibility (purpose) | Collaborators | Satisfies (PRD scenario) |
| :--- | :--- | :--- | :--- | :--- |
| `ParameterSweepResultDomain` | Domain Model | 建構子吃矩陣的原始 JSON；`ToCondensedContent() (string, bool)`：讀 `axes[].values` 決定列（第一軸）與欄（第二軸，沒有就一欄）；段落＝有任一格帶 `inSampleSummary` 時 `["inSampleSummary","validationSummary"]`，否則 `["summary"]`；每段的表名＝該段所有格子成績單裡**純量欄位**（數字、字串、null）的聯集，依第一次出現的順序；每張表是 `[][]json.RawMessage`，沒有成績單的格子填 `null`；輸出 `{axes, cellCount, segments: {inSample|validation|whole: {<數字名>: [[…]]}}, failedCells: [{values, failureReason}]}`。不是矩陣或解不開 → 回 `false`，原封 | — | US-02 全部 |

---

## 4. Modified Components

| Component | Current role | Change needed |
| :--- | :--- | :--- |
| `ReplayResultDomain.condense` | 精簡曲線與交易，遞迴 `inSample`／`validation`／`result` | 處理 `result` 前先試 `NewParameterSweepResultDomain(part).ToCondensedContent()`；成功就以它取代 `result`、標記已精簡；否則走原本的遞迴 |
| `backtestParameters()` | 現貨與交易策略共用參數 | 加 `parameterSweep`；合約的 `contractBacktestParameters()` 由它 append，自動也有 |
| `trading_get_backtest_run` 說明 | 成績單精簡規則 | 加：「參數掃描完成時 `result` 是精簡矩陣：`segments` 裡每種數字一張表（列＝第一軸取值、欄＝第二軸取值），`null` 是失敗格（原因見 `failedCells`）；有驗證起點時只有 `inSample` 與 `validation`——**只拿調參段挑參數、只拿驗證段判斷好壞**；系統不挑最佳也不標高原，請描述哪一片附近的數字都還好、哪裡只有單一格突出；矩陣沒有交易明細，要看完整成績單就用那組值單獨回測」 |

`parameterSweepNote` 的參數形狀（交易服務 ARCH 的 JSON 名稱）：`{"axes":[{"field":"strategyScriptParameter","strategyScriptParameterName":"emaPeriod","signalSourceLabel":"趨勢（交易策略才要）","from":"10","to":"30","step":"10"} | {"field":"stopLossPercentage","values":["1","2"]}]}`；`field` 可為 `stopLossPercentage`、`takeProfitPercentage`、`entryCostPercentage`、`exitCostPercentage`、`leverage`／`slippagePercentage`（只限合約）、`strategyScriptParameter`。

---

## 5. Component Relationships

```mermaid
flowchart LR
    A[助理] -->|trading_backtest_* + parameterSweep| C[ApiToolController] --> S[ApiToolService] --> P[TradingServiceProxy] --> T[(交易服務)]
    A -->|trading_get_backtest_run| C
    P -. 成功回覆 .-> D[ApiToolDomain.Relayed] --> R[ReplayResultDomain]
    R -->|result 是矩陣| M[ParameterSweepResultDomain]
```

---

## 6. Extensibility & Handoff Notes

- **Most likely next requirement:** 多段滾動驗證的結果（每段一張矩陣＋挑出的那一格）。
- **Where it lands:** 若交易服務把每段的矩陣放在某個欄位下，`ReplayResultDomain` 在那個欄位遞迴即可重用 `ParameterSweepResultDomain`。
- **Do not hardcode:** 數字名稱、格數上限（說明只寫「預設 100」）。
- **Known debt / deferred:** 巢狀成績單欄位（合約的維持保證金依據）不進表。

---

## 7. Traceability

| PRD Scenario | Fulfilled by |
| :--- | :--- |
| US-01 帶兩個掃描軸送出／不帶時不變／拒絕原話帶回 | `backtestParameters()` 的 `parameterSweep`（選填、原樣轉達）；`Relayed` 不碰拒絕 |
| US-02 兩軸的表／一軸一列 | `ParameterSweepResultDomain`（列＝第一軸、欄＝第二軸或一欄） |
| US-02 有驗證起點只給調參段與驗證段 | 段落選擇規則 |
| US-02 失敗的格子 | 表中 `null` ＋ `failedCells` |
| US-02 新的成績單數字自動成表 | 表名取自格子純量欄位的聯集 |
| US-02 還沒完成原樣轉交／一般回測精簡不變 | 沒有矩陣時 `ParameterSweepResultDomain` 回 false，`ReplayResultDomain` 照舊 |
| US-03 說明寫明四件事 | `parameterSweepNote`、`trading_get_backtest_run` 說明；`tool_catalog_test` 釘句子 |

---

## 8. Risks & Open Decisions

- 交易服務若改了矩陣欄位名（`axes`、`cells`、`summary`、`inSampleSummary`、`validationSummary`、`failureReason`），重排會退回原封轉交——不會壞，但會變大；兩邊以交易服務 ARCH 為準。
- 100 格 × 兩段 × 約二十五種合約數字仍有數十 KB；說明引導助理先縮小範圍。
