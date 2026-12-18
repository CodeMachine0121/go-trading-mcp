# 助理讀得懂買進持有對照 — Architecture Design

**Status:** Confirmed（非互動：依 BRIEF／PRD 決定與既有慣例）
**Source PRD:** `.sdd/2026-12-18-backtest-buy-and-hold-benchmark/PRD.md`
**Tech context:** Go · MCP 工具目錄（`cmd/server/tool_catalog*.go`）· 回覆精簡在 `ReplayResultDomain`
**建立在：** `2026-12-18-backtest-risk-adjusted-returns`（連接器那一份 ARCH：`shortTermReplayNote` 放完整讀法、`sharedReplayPointerNote` 一句話指回去）

---

## 1. Design Goal & Guiding Principle

- **In one sentence:** 只改說明文字；成績單本來就原封轉交，三格自動到助理手上。
- **Guiding principle:** **完整讀法只住一個地方。** 與前一刀同一條路：完整讀法寫進 `shortTermReplayNote`
  （只掛在 `trading_backtest_strategy_script`），其餘三件重演經 `sharedReplayPointerNote` 一句話列出三個欄位名並指回去。
  外掛不驗證、不換算、不補算。

### 交易服務給的形狀（後端 ARCH 決定）

- 三個欄位扁平在成績單同一層：`buyAndHoldTotalReturnRate`、`buyAndHoldMaximumDrawdown`、`excessReturn`。
- **單位與 `totalReturnRate` 相同（比例）**：`excessReturn = -0.05` 就是 −5 個百分點。說明要講清楚，否則助理會把 −0.05 說成 −0.05 個百分點。
- **舊成績單整個鍵不出現**（後端 `omitempty`），不是 `null`、不是 0。

---

## 2. Change Scope

| Area | Action | What / Why |
| :--- | :--- | :--- |
| `cmd/server/tool_catalog_strategy.go` · `shortTermReplayNote` | **Modify** | 多一段買進持有對照的完整讀法（US-02 的四個情境） |
| `cmd/server/tool_catalog_strategy.go` · `sharedReplayPointerNote` | **Modify** | 多一句：成績單含 buyAndHoldTotalReturnRate／buyAndHoldMaximumDrawdown／excessReturn，讀法見 trading_backtest_strategy_script |
| `cmd/server/tool_catalog_strategy.go` · `trading_get_backtest_run` 說明 | **Modify** | 精簡那一段多半句：三格與其他成績單數字一樣不動；看不到它們＝當時還沒算、不是 0（US-01「舊成績單不補」、US-02「缺漏不是零」） |
| `cmd/server/tool_catalog_short_term_replay_test.go` · `cmd/server/tool_catalog_backtest_run_test.go` | **Modify** | 說明必須說出口的每一句（欄位名、單位、規則、合約假設、用法、缺漏不是零） |
| `internal/domain/models/domains/tests/replay_result_domain_test.go` | **Modify** | 多一列：有驗證起點、曲線 > 200 點時，三段的三格一字不差；沒有三格的舊成績單照轉、不補（US-01） |
| `internal/domain/models/domains/replay_result_domain.go` | **Not touched** | 只動資金曲線與交易明細兩張清單；成績單本來就逐字轉交 |
| 工具名、參數清單、`ApiToolDomain`、控制器、代理 | **Not touched** | 沒有新工具、新參數（NFR 相容性） |
| `contractAccountReplayNote` | **Not touched** | 合約假設只有一句，跟著完整讀法寫一次；不在合約說明重複 |

---

## 3. New Classes / Modules

無。

---

## 4. Modified Components

### `shortTermReplayNote` 多的那一段（要點，措辭由實作定，保持精簡）

```
**買進持有對照**：buyAndHoldTotalReturnRate、buyAndHoldMaximumDrawdown 是同標的、同期間在**第一個成交時刻全押做多、抱到最後**的總報酬率與最大回撤
（付同樣的進場成本與合約滑點、出場成本不預扣；**不跟**倉位大小模式與交易模式；**合約為一倍做多、不計資金費率、不會強平**）。
excessReturn ＝ totalReturnRate − buyAndHoldTotalReturnRate，與總報酬率同單位（-0.05 即 −5 個百分點）。
判斷策略好不好**先看 excessReturn（尤其 validation 那一張）**，並把兩邊的最大回撤放在一起讀；只押一成時它多半為負，那是閒置資金，不是錯。
**看不到這三格＝當時還沒算，不是 0**；要比較就重跑。
```

### `sharedReplayPointerNote` 多的那一句

```
成績單含 buyAndHoldTotalReturnRate／buyAndHoldMaximumDrawdown／excessReturn（買進持有對照），讀法見 trading_backtest_strategy_script。
```

### `trading_get_backtest_run` 精簡段多的那半句

```
…成績單數字（含買進持有對照三格）一個不動；舊成績單沒有那三格＝當時還沒算、不是 0。
```

---

## 5. Component Relationships

```mermaid
flowchart LR
    Svc[交易服務：算三格] --> Run[trading_get_backtest_run]
    Run --> RR[ReplayResultDomain：只精簡兩張清單] --> Assistant[助理]
    Desc[shortTermReplayNote / sharedReplayPointerNote / backtest run 說明] --> Assistant
```

---

## 6. Extensibility & Handoff Notes

- **下一個成績單指標**：同樣只在 `shortTermReplayNote` 加讀法、`sharedReplayPointerNote` 加欄位名。
- **若交易服務日後輸出對照線的資金曲線**（新清單）：那才要動 `ReplayResultDomain`——用與 `equityCurve` 同一個兩百點取樣，頭尾必留。
- **Do not:** 在外掛端計算、換算成百分點或補算三格；把「缺鍵」補成 `null` 或 0。

---

## 7. Traceability

| PRD Scenario | Fulfilled by |
| :--- | :--- |
| US-01 數字原樣通過 | `ReplayResultDomain`（未改動；成績單逐字轉交） |
| US-01 精簡不碰三個數字 | `ReplayResultDomain`（未改動）＋ 新增測試列釘住三段 |
| US-01 舊成績單不補 | `ReplayResultDomain`（未改動）＋ 測試列；`trading_get_backtest_run` 說明 |
| US-02 三個數字的意思 | `shortTermReplayNote`（欄位意思、超額報酬＝相減、單位） |
| US-02 對照線的規則與合約假設 | `shortTermReplayNote`（全押做多、抱到最後、同成本滑點、不跟倉位大小與交易模式、合約一倍不計資金費率不強平）＋ `sharedReplayPointerNote` 指路 |
| US-02 怎麼用 | `shortTermReplayNote`（先看 excessReturn、尤其驗證段，與兩邊最大回撤一起讀） |
| US-02 舊成績單的缺漏不是零 | `shortTermReplayNote` ＋ `trading_get_backtest_run` 說明 |

---

## 8. Risks & Open Decisions

- 說明變長一段：只寫一次、其餘指路；只寫助理自己看不出來的（單位、合約假設、缺漏不是零）。
- **單位誤讀**是這一刀最大的風險（比例 vs 百分點），所以說明裡用一個具體例子釘住。
- Open for implementation: 無。
