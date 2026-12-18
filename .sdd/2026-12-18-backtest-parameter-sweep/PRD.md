# Product Requirements Document (PRD) — 參數掃描（外掛）

**Status:** Finalized
**Version:** v1.0
**Owner:** James Hsueh
**Stakeholders:** Engineering

---

## 1. Background & Goal (Why & Goal)

- **Problem Statement:** 交易服務可以一次掃一到兩個參數、交回結果矩陣，但助理今天只能一次送一組參數；而一張 100 格、每格一整張成績單的矩陣原樣交給助理會塞滿它能讀的空間。
- **Expected Outcome:**
  - 四個回測能力多一個選填的參數掃描，不給時一字不差。
  - 看一筆完成的參數掃描時，助理拿到「每種成績單數字一張表」的精簡矩陣；有驗證起點時只給調參段與驗證段。
  - 助理只陳述矩陣，不宣稱系統挑出了最佳參數。
- **Out of Scope:** 挑最佳、標高原、畫圖；新增能力。

---

## 2. User Personas

- **Primary Role(s):** 在 Claude Code 等助理裡請助理調參的使用者；助理本身。
- **Usage Context:** 「幫我看均線週期 10 到 50、止損 1% 到 3% 哪一片比較穩」。

---

## 3. User Stories & Acceptance Criteria

### US-01 — [priority: P0] 助理送得出參數掃描
**As a** 使用者, **I want** 助理替我送出一到兩個參數的掃描, **so that** 我不必請它送幾十次回測。

```gherkin
Scenario: 帶兩個掃描軸送出
  When 助理送出腳本回測並帶「均線週期」10 到 30 每 10、止損 1 和 2 兩個掃描軸
  Then 帶回一筆回測輪次，寫明它是參數掃描、共 6 格

Scenario: 不帶參數掃描時不變
  When 助理送出不帶參數掃描的回測
  Then 回覆與今天送出回測的回覆相同

Scenario: 拒絕原話帶回
  Given 交易服務以「上限 100 格、這次 110 格」拒絕
  When 助理送出參數掃描
  Then 助理拿到的拒絕句子就是「上限 100 格、這次 110 格」
```

### US-02 — [priority: P0] 看參數掃描拿到精簡矩陣
**As a** 助理, **I want** 完成的參數掃描整理成每種數字一張表, **so that** 一百格也讀得下、比得出來。

```gherkin
Scenario: 兩軸的表
  Given 一次「均線週期」10、20、30 × 止損 1、2 的掃描已完成，沒有驗證起點
  When 助理看那筆輪次
  Then 回覆列出兩軸取值與 6 格
  And 成績單上的每一種數字各有一張 3 列 2 欄的表，數字與交易服務給的相同

Scenario: 一軸只有一列
  Given 一次只掃槓桿 2、3、5、10 的掃描已完成
  When 助理看那筆輪次
  Then 每張表只有一列 4 格

Scenario: 有驗證起點只給調參段與驗證段
  Given 掃描有驗證起點
  When 助理看那筆輪次
  Then 回覆有調參段一組表與驗證段一組表
  And 沒有整段那一組表

Scenario: 失敗的格子
  Given 「均線週期」20 那兩格腳本出錯
  When 助理看那筆輪次
  Then 每張表裡那兩格是空的
  And 另外列出那兩格的參數值與失敗原因

Scenario: 新的成績單數字自動成表
  Given 成績單多了一個新數字
  When 助理看完成的參數掃描
  Then 回覆多一張那個數字的表

Scenario: 還沒完成的掃描原樣轉交
  Given 一次參數掃描進行中
  When 助理看那筆輪次
  Then 回覆就是交易服務給的狀態與進度

Scenario: 一般回測的精簡不變
  Given 一般回測完成
  When 助理看那筆輪次
  Then 回覆與今天的精簡成績單相同
```

### US-03 — [priority: P1] 助理照規矩說明矩陣
**As a** 使用者, **I want** 助理只陳述矩陣、不替系統宣稱最佳, **so that** 我自己判斷哪一片穩。

```gherkin
Scenario: 能力說明寫明不挑最佳
  When 助理讀四個回測能力與看一筆回測輪次的說明
  Then 說明寫明系統只交矩陣、不挑最佳一組、不標高原
  And 寫明有驗證起點時只拿調參段挑參數、只拿驗證段判斷好壞
  And 寫明矩陣沒有交易明細，要看完整成績單就用那組值單獨回測
  And 寫明格數上限預設 100、送出前先算格數
```

---

## 4. Business Flow & Logic

- 送出：四個回測能力原樣轉達，多一個選填欄位。
- 看：完成且帶矩陣的輪次 → 整理成每種數字一張表（列＝第一軸、欄＝第二軸），分段時只給調參段與驗證段；其他回覆原樣或照既有成績單精簡。
- 整理只重排、不改數字；看不懂的回覆原封轉交。

---

## 5. UI/UX Design & Interaction

- N/A（助理介面）。

---

## 6. Non-Functional Requirements

- **Performance:** 精簡矩陣不重複欄位名；100 格兩段的合約成績單仍是單一回覆。
- **Security:** 不變（每次呼叫自帶授權）。

---

## 7. Dependencies & Risks

- **External Dependencies:** 交易服務的參數掃描（`go-trading/.sdd/2026-12-18-backtest-parameter-sweep/ARCH.md` 的矩陣形狀）。
- **Known Risks:** 100 格 × 兩段 × 約二十種數字仍有數十 KB；說明引導助理先縮小範圍。

---

## 8. Appendix

- 決策紀錄：同資料夾 `BRIEF.md`「Decisions & assumptions」。
