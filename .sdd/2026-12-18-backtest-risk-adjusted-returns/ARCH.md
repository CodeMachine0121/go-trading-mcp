# 助理讀得懂風險調整後報酬 — Architecture Design

**Status:** Confirmed（非互動，見 BRIEF「Decisions & assumptions」）
**Source PRD:** `.sdd/2026-12-18-backtest-risk-adjusted-returns/PRD.md`
**Tech context:** Go · MCP 工具目錄（`cmd/server/tool_catalog*.go`）· 回覆精簡在 `ReplayResultDomain`

---

## 1. Design Goal & Guiding Principle

- **In one sentence:** 只改說明文字；成績單本來就原封轉交，三格自動到助理手上。
- **Guiding principle:** **完整讀法只住一個地方。** 沿用短線指標的做法：`shortTermReplayNote`（只掛在
  `trading_backtest_strategy_script`）寫完整讀法，另外三件經 `sharedReplayPointerNote` 一句話指回去。
  外掛不驗證、不換算、不補算——與「這個連接器 explains and relays; it does not reinterpret」同一立場。

---

## 2. Change Scope

| Area | Action | What / Why |
| :--- | :--- | :--- |
| `cmd/server/tool_catalog_strategy.go` · `shortTermReplayNote` | **Modify** | 多一段三格的完整讀法（US-01） |
| `cmd/server/tool_catalog_strategy.go` · `sharedReplayPointerNote` | **Modify** | 多一句「成績單含 sharpeRatio／sortinoRatio／calmarRatio，讀法見 trading_backtest_strategy_script」（US-01） |
| `cmd/server/tool_catalog_strategy.go` · `trading_get_backtest_run` 說明 | **Modify** | 精簡那一段多一句：三格由交易服務用完整曲線算好，不要用精簡後的 equityCurve 自己估（US-02） |
| `cmd/server/tool_catalog_short_term_replay_test.go` | **Modify** | 說明必須說出口的每一句；精簡不動三格 |
| `internal/domain/models/domains/replay_result_domain.go` | **Not touched** | 只動兩張會隨長度變大的清單；成績單本來就逐字轉交 |
| 參數清單、`ApiToolDomain`、控制器、代理 | **Not touched** | 沒有新參數、新能力 |

---

## 3. New Classes / Modules

無。

---

## 4. Modified Components

### `shortTermReplayNote` 多的那一段（要點，措辭由實作定）

```
**風險調整後報酬**：sharpeRatio（夏普）、sortinoRatio（索提諾，只把下跌的日子當風險）、calmarRatio（卡瑪＝年化報酬率÷最大回撤），
以日終權益的每日報酬計算、台股一年 252 天／加密貨幣 365 天年化、無風險利率 0；越高越好，負值是虧錢。
**null 是不適用、不是 0**：每日報酬少於兩個時三格都是 null；沒有起伏時夏普 null、一天都沒跌時索提諾 null、沒有回撤時卡瑪 null。
期間很短時年化數字不可靠；比較策略請用 validation 的這三格。
```

### `trading_get_backtest_run` 精簡段多的那一句

```
sharpeRatio／sortinoRatio／calmarRatio 是交易服務用完整、未精簡的資金曲線算的——**不要用精簡後的 equityCurve 自己估**。
```

---

## 5. Component Relationships

```mermaid
flowchart LR
    Svc[交易服務：算三格] --> Run[trading_get_backtest_run]
    Run --> RR[ReplayResultDomain：只精簡兩張清單] --> Assistant[助理]
    Desc[shortTermReplayNote / sharedReplayPointerNote] --> Assistant
```

---

## 6. Extensibility & Handoff Notes

- **下一個成績單指標**（例如買進持有對照的三格）：同樣只在 `shortTermReplayNote` 加讀法、`sharedReplayPointerNote` 加名字。
- **Do not:** 在外掛端計算或補算指標；為這三格改 `ReplayResultDomain`。

---

## 7. Traceability

| PRD Scenario | Fulfilled by |
| :--- | :--- |
| US-01 現貨策略腳本重演的說明寫出完整讀法 | `shortTermReplayNote` |
| US-01 其他三件重演指回完整讀法 | `sharedReplayPointerNote` |
| US-01 不適用就說不適用 | `shortTermReplayNote` 的 null 規則 |
| US-02 看一筆回測輪次的說明叫助理不要自己估 | `trading_get_backtest_run` 說明 |
| US-02 精簡不動三格 | `ReplayResultDomain`（未改動；測試釘住） |
| US-02 舊的成績單原樣轉交 | `ReplayResultDomain`（未改動） |

---

## 8. Risks & Open Decisions

- 說明變長一段：只寫一次、其餘指路，控制在最小。
- Open for implementation: 無。
