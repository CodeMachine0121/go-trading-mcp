# 現貨回測的滑點（連接器）— Architecture Design

**切片**：`2026-12-18-spot-backtest-slippage`
**規格來源**：[PRD.md](PRD.md)（Acceptance Criteria 為 oracle）
**共識來源**：[BRIEF.md](BRIEF.md)
**範本切片**：`2026-09-20-backtest-transaction-costs`

---

## 1. Design Goal & Guiding Principle

**一句話**：`slippagePercentage` 從 `contractBacktestParameters()` 搬進 `backtestParameters()`，其餘一個字都不動。

**支配這一刀的決定**：`contractBacktestParameters()` 本來就是 `backtestParameters()` 加上合約多問的幾格。
滑點從這一刀起現貨也收，所以它屬於共用的那一份——搬過去之後四支重演工具**結構上**一字不差，
合約那兩支透過 `append(backtestParameters(), ...)` 自動繼續拿到它。連接器仍然不驗證、不換算。

---

## 2. Change Scope

| 檔案 | Action | 改什麼 |
|:---|:---|:---|
| `cmd/server/tool_catalog.go` | **Modify** | `backtestParameters()` 多 `slippagePercentage`（選填、字串、body） |
| `cmd/server/tool_catalog_strategy.go` | **Modify** | `contractBacktestParameters()` 刪掉 `slippagePercentage` |
| `cmd/server/tool_catalog_contract_backtest_test.go` | **Modify** | 「合約獨有的格」清單去掉 `slippagePercentage`；`TestTheSpotReplaysTakeNoneOfTheContractBoxes` 改成檢查 `leverage`，滑點改為「現貨兩支都有」 |
| `cmd/server/tool_catalog_test.go` | **Modify** | 新增：兩支現貨重演都宣告 `slippagePercentage`、形狀一致、說明說出 PRD 要的那幾句；給了原樣送、沒給不送 |
| `README.md` | **Modify** | 合約重演那段「加 `leverage`、`slippagePercentage` 與 `tradingMode`」改成只列 `leverage` 與 `tradingMode`；現貨條件處補一句滑點 |

### 一個字都不改

| 元件 | 為什麼 |
|:---|:---|
| `ApiToolDomain`、`ToolParameterVo`、代理、轉送路徑 | 這條路上沒有任何分支認得個別參數名 |
| `contractAccountReplayNote` | 「滑點無效」會被拒絕那一句對合約仍然成立 |
| `.sdd/UL-MAP.md` | 沒有新詞（「合約重演…可選滑點」那一列仍然正確） |

---

## 3. Modified Components

### `backtestParameters()` — 多一格

```
slippagePercentage   選填、字串
說明（沿用合約那一格的措辭，補上偏差那一句）：
  每次成交不利滑點百分點（0.05 即 0.05%，信號／止損／止盈皆算、合約的強平不算）。
  **不給就是完全不計**，成績偏樂觀且偏差與交易次數成正比；負值或 >100 拒絕（正好 100 可以）
```

位置放在 `exitCostPercentage` 之後：滑點與交易成本是相鄰的兩件事（成交在什麼價位／成交之後付多少）。

---

## 4. Traceability

| PRD Scenario | Fulfilled by |
|:---|:---|
| US-01 重演一支現貨策略腳本看得到滑點 | `backtestParameters()` |
| US-01 重演一份現貨交易策略看得到同一格 | `backtestParameters()`（兩支共用） |
| US-01 現貨與合約的滑點一字不差 | `contractBacktestParameters()` = `backtestParameters()` + 合約格，且不再自帶滑點 |
| US-01 給了就原樣送 / 沒給就不送 | 既有 body 轉送（未改動） |
| US-01 拒絕照原話轉述 | 既有錯誤轉述（未改動） |
| US-02 說明說出留白的代價 / 偏哪幾種成交 | `slippagePercentage` 的說明文字 |

---

## 5. Extensibility & Handoff Notes

- 交易服務若日後加「累計滑點」成績單數字，就在 `costedReportCardNote` 旁補一句怎麼讀，與 `totalTransactionCost` 同法。
- 任何「現貨也開始收」的合約格，都照這一刀的搬法：從 `contractBacktestParameters()` 移到 `backtestParameters()`，不在兩邊各留一份。

## 6. Risks & Open Decisions

- **風險**：連接器先於交易服務上線時，現貨重演會靜靜忽略這一格（成績單不計滑點）。部署順序：交易服務先。
- **Open decisions**：無。
