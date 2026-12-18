# Product Requirements Document (PRD) — 滾動驗證（外掛）

**Status:** Finalized
**Version:** v1.0
**Owner:** James Hsueh
**Stakeholders:** Engineering

---

## 1. Background & Goal (Why & Goal)

- **Problem Statement:** 交易服務新增滾動驗證；助理沒有能力送出它，也不會把每窗格結果讀成一張短表。
- **Expected Outcome:**
  - 助理能送出滾動驗證，拿到回測輪次。
  - 查看完成的滾動驗證時拿到每窗格一列的精簡表格、合計報酬率與滾動驗證效率。
- **Out of Scope:** 投資組合回測、錨定窗格、新指標、每窗格的交易明細與權益曲線。

---

## 2. User Personas

- **Primary Role(s):** 在 Claude Code 裡透過外掛操作的已登入使用者。
- **Usage Context:** 請助理「幫我對這支腳本做 walk-forward」，稍後回來看結論。

---

## 3. User Stories & Acceptance Criteria

### US-01 — [priority: P0] 送出滾動驗證
**As a** 使用者, **I want** 助理替我送出滾動驗證, **so that** 不必自己到操作台填。

```gherkin
Scenario: 合法的滾動驗證回覆輪次
  Given 回測要求與掃描格合法，調參段 180 天、驗證段 30 天
  When 助理送出滾動驗證
  Then 回覆一筆回測輪次的編號與排隊中或進行中
  And 回覆不含任何窗格結果

Scenario: 交易服務的拒絕原話帶回
  Given 交易服務拒絕「最多 24 個窗格、這次是 25 個」
  When 助理送出滾動驗證
  Then 助理拿到的拒絕原因就是那句話
  And 沒有輪次編號

Scenario: 沒給選優指標以總報酬率挑
  When 助理送出沒給選優指標的滾動驗證
  Then 交易服務以總報酬率挑每個窗格的旋鈕值
```

### US-02 — [priority: P0] 查看精簡表格
**As a** 使用者, **I want** 助理看到的是一張短表加兩個總結數字, **so that** 它能直接說出站不站得住。

```gherkin
Scenario: 完成的滾動驗證回精簡表格
  Given 一筆完成的滾動驗證，6 個窗格，滾動驗證效率 0.5、驗證段合計報酬率 +4.5%
  When 助理查看這筆輪次
  Then 拿到 6 列，每列有驗證段起訖、挑中的旋鈕值、調參段選優數字、驗證段報酬率、最大回撤、開倉次數
  And 之後是滾動驗證效率 0.5 與驗證段合計報酬率 +4.5%
  And 沒有任何窗格的交易明細或權益曲線

Scenario: 效率無法計算
  Given 一筆完成的滾動驗證，滾動驗證效率無法計算
  When 助理查看這筆輪次
  Then 效率那一行寫「無法計算」

Scenario: 沒有可選旋鈕值的窗格
  Given 窗格 3 沒有可選的旋鈕值
  When 助理查看這筆輪次
  Then 窗格 3 那一列寫「沒有可選的旋鈕值」

Scenario: 列表標明是滾動驗證
  Given 我有一筆完成的滾動驗證
  When 助理列出我的回測輪次
  Then 那一筆標明是滾動驗證，帶窗格數與滾動驗證效率

Scenario: 別人的輪次
  When 助理查看別人的滾動驗證輪次
  Then 回覆「找不到」
```

---

## 4. Business Flow & Logic

- 送出：照原樣轉給交易服務，回覆輪次。查看：沿用「看一筆回測輪次」，對滾動驗證改回精簡表格。
- 代辦規矩：先講效率與合計報酬率；無法計算照實說；沒給長度先問。

---

## 5. UI/UX Design & Interaction

- 能力說明寫清楚窗格怎麼切、兩個上限、送出後怎麼查。

---

## 6. Non-Functional Requirements

- **Performance:** 精簡表格最多 24 列，不帶明細，回覆保持短。
- **Security:** 以授權使用者的身分呼叫，與既有能力相同。

---

## 7. Dependencies & Risks

- 交易服務的滾動驗證與外掛的參數掃描能力須先上線。

---

## 8. Appendix

- `go-trading/.sdd/2026-12-18-walk-forward-validation/`
