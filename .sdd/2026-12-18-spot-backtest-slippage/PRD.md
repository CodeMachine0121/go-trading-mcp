# Product Requirements Document (PRD)

**功能名稱**：現貨回測的滑點（連接器）
**切片**：`2026-12-18-spot-backtest-slippage`
**對應切片**：`go-trading` 與 `go-trading-frontend` 的同名切片
**狀態**：Draft
**來源共識**：[BRIEF.md](BRIEF.md)

---

## 1. Background & Goal (Why & Goal)

- **Problem Statement**：交易服務的現貨重演現在收「滑點」了，助手的兩支現貨重演工具說不出這一格；
  助手比較策略時，現貨那一張用的仍是「每次都成交在那個價位」的尺。
- **Expected Outcome**：四支重演工具（現貨兩支、合約兩支）都說得出**同一格滑點**，說明一字不差。
- **Out of Scope**：成績單新數字、融資融券、組合回測、連接器自己驗證。

## 2. User Personas

- **AI 助手（外部，經連接器）**：替使用者跑「建規則 → 重演 → 讀成績單 → 調整」那一圈。

## 3. User Stories & Acceptance Criteria

### US-01 — 現貨重演說得出滑點 [priority: P1]

**As a** AI 助手，**I want** 在現貨重演時給滑點，**so that** 現貨與合約的成績單用同一把尺。

```gherkin
Scenario: 重演一支現貨策略腳本看得到滑點
  Given 助手要重演一支現貨策略腳本
  When 讀工具說明
  Then 看得到「滑點」那一格，且不是必填

Scenario: 重演一份現貨交易策略看得到同一格
  Given 助手要重演一份現貨交易策略
  When 讀工具說明
  Then 「滑點」那一格與重演策略腳本的一字不差

Scenario: 現貨與合約的滑點一字不差
  Given 助手要重演合約
  When 讀工具說明
  Then 「滑點」那一格與現貨重演的一字不差，且只有一格

Scenario: 給了就原樣送到交易服務
  Given 助手給滑點 0.05
  When 發動現貨重演
  Then 交易服務收到的滑點是 0.05

Scenario: 沒給就不送
  Given 助手沒給滑點
  When 發動現貨重演
  Then 交易服務收不到滑點，成績單與這一刀之前相同

Scenario: 拒絕照原話轉述
  Given 助手給滑點 -1
  When 發動現貨重演
  Then 助手讀到交易服務的拒絕原話「滑點不得為負」
```

### US-02 — 說明寫出助手看不到的事 [priority: P1]

```gherkin
Scenario: 說明說出留白的代價
  Given 助手讀「滑點」那一格的說明
  When 決定要不要給
  Then 讀得到「不給就不計」以及「偏差與交易次數成正比」

Scenario: 說明說出偏哪幾種成交
  Given 助手讀「滑點」那一格的說明
  When 判斷成績單怎麼讀
  Then 讀得到「信號、止損、止盈都算，強平不算」以及「負值或超過 100 會被拒絕」
```

## 4. Business Flow & Logic

助手 → 連接器（原樣放進請求）→ 交易服務（驗證與計算）→ 連接器（原樣交回）→ 助手。

## 5. UI/UX Design & Interaction

N/A（工具說明即介面）。

## 6. Non-Functional Requirements

N/A。

## 7. Dependencies & Risks

- **依賴**：交易服務的同名切片先上線；否則現貨重演會把這一格當作不認得而忽略（不會報錯，成績單不計滑點）。

## 8. Appendix

- 決策紀錄：[BRIEF.md](BRIEF.md) 的「Decisions & assumptions」。
