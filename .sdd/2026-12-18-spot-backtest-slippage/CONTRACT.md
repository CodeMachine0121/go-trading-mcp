# Contract Traceability Matrix — 2026-12-18-spot-backtest-slippage（go-trading-mcp）

Contract: PRD.md
Design map: ARCH.md
Implementation: `git diff c3dd09c..HEAD` — `cmd/server/tool_catalog.go`（`backtestParameters`）、`cmd/server/tool_catalog_strategy.go`（`contractBacktestParameters`）；AC-6 由既有的轉述路徑負責（ARCH：未改動）
Oracle: Acceptance Criteria（8 clauses；PRD §6 NFR 為 N/A，§4 無編號業務規則）

Out of Scope（反向檢查）：成績單新數字、融資融券、組合回測、連接器自己驗證。差異中沒有任何一項落入。

## Clauses

`Spec-expected` 欄是 Phase 2 從 PRD 推出的業務 oracle；稽核欄檢查的是經 ARCH 橋接後的具體形態
（「滑點那一格」＝ `slippagePercentage` 參數；「交易服務收到」＝ `BuildRequest` 的 body；「拒絕原話」＝ `ToolOutcomeRefusedByTradingService` 且內容為交易服務原字串）。

`Test audit` / `Code audit` 是 Claude 的 shadow verdict（先記錄、跑 Jev 後不改）。`Jev test` / `Jev code` 為 Jev 的選擇與信心。`Status` 與 `Route` 照 `jev_audit.py` 原樣抄錄。

| ID | Clause | Spec-expected (oracle) | Impl | Test | Test audit | Code audit | Jev test | Jev code | Status | Route |
|----|--------|------------------------|------|------|------------|------------|----------|----------|--------|-------|
| AC-1 | US-01 重演一支現貨策略腳本看得到滑點：Given 助手要重演一支現貨策略腳本 When 讀工具說明 Then 看得到「滑點」那一格，且不是必填 | 現貨策略腳本重演的說明裡有「滑點」一格，且非必填 | cmd/server/tool_catalog.go:123-125（經 tool_catalog_strategy.go:259 併入） | cmd/server/tool_catalog_test.go:896 `TestBothSpotReplaysOfferSlippageWithoutDemandingIt` | asserts-oracle | produces-oracle | asserts-oracle 0.99 | produces-oracle 0.81 | ✅ conforms | recheck (mid confidence) |
| AC-2 | US-01 重演一份現貨交易策略看得到同一格：Given 助手要重演一份現貨交易策略 When 讀工具說明 Then 「滑點」那一格與重演策略腳本的一字不差 | 現貨交易策略重演的「滑點」一格與策略腳本重演的一字不差 | cmd/server/tool_catalog.go:123-125（兩支共用 `backtestParameters()`，tool_catalog_strategy.go:281） | cmd/server/tool_catalog_contract_backtest_test.go:205 `TestEveryReplayDeclaresTheSameSingleSlippageBox`（`trading_backtest_trading_strategy` 子案例） | asserts-oracle | produces-oracle | asserts-oracle 0.72 | produces-oracle 0.17 | ✅ conforms | escalate (low confidence) |
| AC-3 | US-01 現貨與合約的滑點一字不差：Given 助手要重演合約 When 讀工具說明 Then 「滑點」那一格與現貨重演的一字不差，且只有一格 | 兩支合約重演各只有一格「滑點」，且與現貨的一字不差 | cmd/server/tool_catalog_strategy.go:286-293（`append(backtestParameters(), tradingMode, leverage)`，不再自帶滑點） | cmd/server/tool_catalog_contract_backtest_test.go:205 `TestEveryReplayDeclaresTheSameSingleSlippageBox`（兩個合約子案例：`declaredCount == 1` 且 `Equal(spotBox, parameter)`） | asserts-oracle | produces-oracle | asserts-oracle 0.76 | unclear 0.36 | ❔ unclear | escalate (disagree) |
| AC-4 | US-01 給了就原樣送到交易服務：Given 助手給滑點 0.05 When 發動現貨重演 Then 交易服務收到的滑點是 0.05 | 交易服務收到的滑點是 0.05 | internal/domain/models/domains/api_tool_domain.go:185-221（body 參數照原值轉送）＋ tool_catalog.go:123 | cmd/server/tool_catalog_test.go:927 `TestTheSpotReplaysForwardSlippageOnlyWhenGiven`（兩支現貨，斷言 body 含 `"slippagePercentage":"0.05"`） | asserts-oracle | produces-oracle | asserts-oracle 0.53 | produces-oracle 0.83 | ✅ conforms | escalate (low confidence) |
| AC-5 | US-01 沒給就不送：Given 助手沒給滑點 When 發動現貨重演 Then 交易服務收不到滑點，成績單與這一刀之前相同 | 交易服務收不到滑點（成績單不變由交易服務負責） | internal/domain/models/domains/api_tool_domain.go:197-200（沒給的格 `continue`，不進 body） | cmd/server/tool_catalog_test.go:927 `TestTheSpotReplaysForwardSlippageOnlyWhenGiven`（`NotContains(body, "slippagePercentage")`） | asserts-oracle | produces-oracle | asserts-oracle 0.87 | produces-oracle 0.47 | ✅ conforms | escalate (low confidence) |
| AC-6 | US-01 拒絕照原話轉述：Given 助手給滑點 -1 When 發動現貨重演 Then 助手讀到交易服務的拒絕原話「滑點不得為負」 | 助手讀到交易服務原話「滑點不得為負」 | 既有、未改動：trading_service_proxy.go:280-281（非 2xx → Refused，內容原樣）→ api_tool_domain.go:132-137（拒絕不濃縮）→ vo/trading_service_response_vo.go:41-44（Refused → `ToolOutcomeRefusedByTradingService`，內容原樣）；BuildRequest 不驗值（api_tool_domain.go:185-221） | internal/application/tests/replay_relay_application_test.go:51 `TestARefusedReplayReachesTheAssistantInTheTradingServicesWords`；internal/infrastructure/tradingservice/tests/trading_service_proxy_test.go:110 `TestTheVerdictFollowsWhatTheTradingServiceAnswered` | asserts-oracle | produces-oracle | asserts-oracle 0.31 | diverges 0.32 | 🔴 violation | escalate (violation) |
| AC-7 | US-02 說明說出留白的代價：Given 助手讀「滑點」那一格的說明 When 決定要不要給 Then 讀得到「不給就不計」以及「偏差與交易次數成正比」 | 說明含「不給就不計」與「偏差與交易次數成正比」 | cmd/server/tool_catalog.go:124-125 | cmd/server/tool_catalog_test.go:913 `TestTheSlippageBoxSaysWhatCannotBeDiscoveredBySending` | asserts-oracle | produces-oracle | asserts-oracle 0.77 | produces-oracle 0.89 | ✅ conforms | recheck (mid confidence) |
| AC-8 | US-02 說明說出偏哪幾種成交：Given 助手讀「滑點」那一格的說明 When 判斷成績單怎麼讀 Then 讀得到「信號、止損、止盈都算，強平不算」以及「負值或超過 100 會被拒絕」 | 說明含「信號、止損、止盈都算，強平不算」與「負值或超過 100 會被拒絕」 | cmd/server/tool_catalog.go:124-125 | cmd/server/tool_catalog_test.go:913 `TestTheSlippageBoxSaysWhatCannotBeDiscoveredBySending` | asserts-oracle | produces-oracle | asserts-oracle 0.53 | produces-oracle 0.79 | ✅ conforms | escalate (low confidence) |

### Recheck / escalation notes

- **AC-1 / AC-7（recheck）**：重讀路徑無異。對應測試單獨執行為綠（corroboration only）。AC-7 的說明寫「不給就是完全不計」，與 PRD 的「不給就不計」語意相同；測試斷言的是前者的原字串。
- **AC-2 / AC-4 / AC-5 / AC-8（low confidence）**：Jev 對 code 的信心偏低，推測是因為傳給它的範圍只有 `backtestParameters()` 與 `BuildRequest`，看不到兩支工具如何 `append` 共用清單。Claude 逐行追過：現貨兩支（tool_catalog_strategy.go:259、281）都展開 `backtestParameters()`，`BuildRequest` 對 body 參數沒有任何依參數名的分支。
- **AC-3（disagree）**：Jev 判 code `unclear 0.36`。Claude 的讀法：`contractBacktestParameters()`（tool_catalog_strategy.go:286-293）＝ `backtestParameters()` ＋ `tradingMode` ＋ `leverage`，滑點只會出現一次；兩支合約工具（:318、:339）都展開它。測試同時鎖定「恰好一格」與「與現貨相等」。
- **AC-6（violation，Jev 低信心 0.32）**：Claude 不同意 `diverges`。拒絕路徑由 proxy（非 2xx → `TradingServiceRefused`，內容原樣）→ `Relayed`（非成功不濃縮）→ `ToToolResultDto`（內容原樣），中間沒有任何依參數名的分支，連接器也不驗值，所以 `-1` 一定會原樣送到交易服務，它回的字串也原樣交回。Jev 拿到的範圍沒有包含 `vo/trading_service_response_vo.go:33-45` 與 `service/api_tool_service.go:54-72`，可能因此判斷不出最後一跳。**測試面的弱點是真的**：這個 AC 由既有的通用測試負責，用的是另一句拒絕話（「驗證起點必須落在期間之內」）與另一組參數，從來沒有送出 `slippagePercentage:-1`，也沒涵蓋 `trading_backtest_trading_strategy`。如果日後連接器自己拒絕 `-1` 並換上自己的話，這兩個測試還是會過，所以要嚴格看的話這個 AC 的測試其實偏 shallow。

## Orphans (code with no clause)

| Code | Description | Verdict |
|------|-------------|---------|
| cmd/server/tool_catalog_contract_backtest_test.go:192 `TestTheSpotReplaysTakeNoneOfTheContractBoxes` | 現貨重演不收 `leverage`（由滑點改為檢查槓桿） | 既有行為的回歸保護，不屬於本切片 AC；非 out-of-scope，不算違規 |
| cmd/server/tool_catalog.go:124 | 說明多了「買貴賣便宜」一詞 | 未被任何 clause 要求的補充說明；與 PRD 不衝突，屬 undocumented |

## Summary

- Conforms: 7/8 clauses ✅ (88%) — AC-1, AC-2, AC-4, AC-5, AC-6 (after fix), AC-7, AC-8
- Violations: none（AC-6 was a low-confidence Jev `diverges`; resolved after the fix below）
- Mis-asserted: —
- Partial: —
- Gaps: —
- Unclear: AC-3（Jev `unclear 0.36`，與 Claude 意見不同）
- Orphans: 2（皆為良性／未記錄，非違規）
- Jev: ran on 8 clauses
- Needs James: AC-2（low confidence）、AC-3（disagree）、AC-4（low confidence）、AC-5（low confidence）、AC-8（low confidence）

Ceiling：這是靜態的一致性稽核，針對 Acceptance Criteria 判讀測試的斷言與程式碼路徑；不會執行自創的情境。唯一執行過的是已對應到 clause 的那些測試，用來佐證，結果全綠。

## Re-run after fix

- **AC-6** — added `TestARefusedSlippageReachesTheAssistantInTheTradingServicesWords`
  (`internal/application/tests/replay_relay_application_test.go:63-99`): for both spot replay abilities it sends
  `slippagePercentage: "-1"`, asserts the forwarded body carries it untouched, and asserts the assistant receives the
  trading service's 「滑點不得為負」 refusal verbatim with outcome `refusedByTradingService`.
  Jev re-run: `asserts-oracle 0.97` / `produces-oracle 0.81` → **✅ conforms**, route `recheck` (mid confidence; re-read: path has no per-parameter branch).
