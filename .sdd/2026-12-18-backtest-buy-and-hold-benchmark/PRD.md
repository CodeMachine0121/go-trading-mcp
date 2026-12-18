# Product Requirements Document (PRD) — 買進持有對照（連接器）

**Status:** Draft · **Version:** v1.0 · **Owner:** James Hsueh

---

## 1. Background & Goal

- **Problem Statement:** 交易服務的成績單多了買進持有總報酬率、買進持有最大回撤、超額報酬。
  助手若不知道它們的意思與規則，會把負的超額報酬漏看、把合約對照線誤當成帶槓桿的、把舊成績單的缺漏讀成零。
- **Expected Outcome:**
  - 三個數字連同成績單原樣交給助手（整段、調參段、驗證段）。
  - 回測與回測輪次工具的共用說明寫出：三個數字的意思、對照線怎麼走、合約假設、怎麼用、舊成績單沒有它們。
- **Out of Scope:** 連接器自己算對照數字；新工具或新參數。

---

## 2. User Personas

- **Primary Role:** 透過外部 AI 助理發動重演、讀成績單的使用者；直接讀說明的是助手。
- **Usage Context:** 使用者問「這支策略好不好」「哪一支比較好」時，助手要拿對照線回答。

---

## 3. User Stories & Acceptance Criteria

### US-01 — [P0] 三個數字原樣交給助手

**As a** 使用者, **I want** 助手拿到的對照數字和交易服務算的一字不差,
**so that** 助手說的話和我在網頁上看到的一致。

```gherkin
Scenario: 數字原樣通過
  Given 一筆成績單的買進持有總報酬率 +20%、超額報酬 −5 個百分點
  When 助手看這一筆回測輪次
  Then 助手拿到的買進持有總報酬率是 +20%、超額報酬是 −5 個百分點

Scenario: 精簡不碰三個數字
  Given 一筆給了驗證起點、資金曲線超過兩百點的完成回測
  When 助手看這一筆回測輪次
  Then 資金曲線被精簡到兩百點
  And 整段、調參段、驗證段三張成績單的三個數字與交易服務給的一字不差

Scenario: 舊成績單不補
  Given 一筆成績單沒有買進持有數字的完成回測
  When 助手看這一筆回測輪次
  Then 助手拿到的成績單沒有那三個數字
```

### US-02 — [P0] 說明讓助手讀懂、會用

**As a** 使用者, **I want** 助手知道對照線怎麼來、什麼時候拿它說話,
**so that** 它告訴我的是「策略有沒有贏過什麼都不做」，而不只是「策略賺了多少」。

```gherkin
Scenario: 三個數字的意思
  When 助手讀回測與回測輪次工具的說明
  Then 說明寫出買進持有總報酬率、買進持有最大回撤、超額報酬的意思
  And 說明寫出超額報酬是策略總報酬率減買進持有總報酬率、單位是百分點

Scenario: 對照線的規則與合約假設
  When 助手讀回測與回測輪次工具的說明
  Then 說明寫出對照線在第一個成交時刻全押做多、抱到最後、付同樣的進場成本與滑點
  And 說明寫出它不跟策略的倉位大小模式與交易模式
  And 說明寫出合約對照線是一倍做多、不計資金費率、不會強平

Scenario: 怎麼用
  When 助手讀回測與回測輪次工具的說明
  Then 說明要它判斷策略好不好時先看超額報酬（尤其驗證段），並和兩邊的最大回撤一起讀

Scenario: 舊成績單的缺漏不是零
  When 助手讀回測與回測輪次工具的說明
  Then 說明寫出看不到那三個數字代表當時還沒算、不是零，要比較就重跑
```

---

## 4. Business Flow & Logic

- **Core Business Rules:**
  - 成績單照舊原樣轉送，只精簡資金曲線與交易明細；三個新數字不動。
  - 說明放在四種重演與回測輪次工具共用的那一段，只寫一次。
- **Edge Cases:** 舊成績單沒有三個數字 → 照轉，不補。

---

## 5. UI/UX Design & Interaction

- N/A（沒有畫面）；助手讀到的是工具說明。

---

## 6. Non-Functional Requirements

- **相容性：** 工具名稱與參數不變；說明變長要保持精簡，不擠掉既有規則。
- **Performance / Security / Analytics：** N/A。

---

## 7. Dependencies & Risks

- **Dependencies:** 後端同名切片 `2026-12-18-backtest-buy-and-hold-benchmark` 先合併。
- **Known Risks:** 說明越長，助手越可能略過——所以只寫助手自己看不出來的那幾件事。

---

## 8. Appendix

- `2026-09-20-backtest-transaction-costs`（共用說明段的放法）
- `2026-10-10-background-backtest-runs`（回測輪次與成績單精簡）
