# MCP Catalogue Slimming — Draft Wording

**Status:** Prototype draft. It produced the "prototype" figures in `ARCH.md` §1. Use it as the starting text; `ARCH.md` §4 has the rules for changing it.

Texts are in Traditional Chinese because they are what assistants read. Generated from the prototype, so every text below was measured.

## 1. Server instructions

```text
這個外掛讓你代使用者操作交易服務：查行情、寫策略腳本、組交易策略、重演一段行情、養策略機器人、記交易日誌，也能在使用者的 K 線圖上畫線。

**帳號**：以使用者授權的帳號進行，**絕不要向使用者要電子郵件或密碼**。要他重新連線時，請他到 Claude Code 的 /mcp 選單。交易服務內建的行情對話助手刻意不在這裡，要用請直接告訴使用者。

**做不成時**：被拒絕是交易服務自己的說法，照它說的改一改再試，不要重送一樣的。「等待交易服務回覆逾時」表示可能仍在處理，**絕不要原樣重送**，先用讀取類能力確認目前的狀態。「連不到交易服務」表示請求根本沒有送達，晚一點再試。

**欄位通則**（個別欄位另有說明的從其說明）
- 價格、金額、數量、百分比給字串精確小數；*Percentage 是百分點，"3" 即 3%，"0.1" 即 0.1%。
- 時間是 RFC3339 世界標準時間；交易日誌的 filledAt 帶使用者時區。
- 彙總刻度：1m／5m／15m／1h／4h／1d。
- marketDataKind：kCandle（現貨 K 線，建立時的預設）或 contractKCandle（永續合約）。同一代號在兩邊是兩種商品。
- 「整份改寫」「整組取代」：沒帶到的會變空，先讀出原樣帶回再改。
- 旋鈕 parameters：[{"name":…,"kind":…,"defaultValue":…}]，kind 為 lookbackCount（大於零整數，系統取最大值決定回看根數）、number、boolean（0 否、非零是）、orderFlowPriceStep（訂單流價位寬度，最細 0.00000001，只限合約且至多一個）；算式以 indicator.LookbackCount／Number／Boolean("名字") 取用。parameterValues：[{"name":…,"value":…}]。
- 腳本用途 usage：chart（圖表用，網頁指標選單只列這種）或 calculation（計算用；只有它能當信號來源、篩選腳本或直接回測）。圖表上找不到指標時，徵得同意後用 trading_switch_strategy_script_usage 切換。

**讀回覆**：有 readingHint 就先讀它再回答。清單過長會精簡並附總數（*TotalCount、totalCount），筆數與勝率讀總數或成績單，不要數明細。null 是沒有或算不出來，**不是 0**。

**錢的事**：合約機器人開著自動下單時，**會真的在使用者的幣安帳戶上開倉與平倉**；現貨機器人不下單。幣安金鑰與自動下單開關**只能由使用者自己在網頁上做**；**絕不要請使用者把 API Key 或 Secret Key 貼進對話**，他貼了也不要複述、不要轉送。

**交易日誌**：同一代號可能有現貨與合約，沒說是哪一本時先問，得到回答前不要送出。價格必須是使用者說的實際價，機器人的參考價不是。

**標【管理員】的能力**：被拒絕時照原話轉達、不要重試，也不要教使用者怎麼變成管理員。

**畫線**：只能動助手畫的，使用者手畫的動不了。
```

## 2. Reading hints

Not part of `tools/list`. Each is attached to a result (`ARCH.md` §3).

### 一般成績單（現貨與合約共用）

```text
先看交易筆數（幾乎沒交易不等於很穩）與 stopLossExitCount；每筆交易的 exitReason 說它怎麼出場，期末未平倉不計入。筆數與勝率讀 summary，不要數明細。填了成本時 totalTransactionCost 是總成本，profit 與勝率都是扣成本後的淨額。
**判斷好壞先看 excessReturn**（totalReturnRate−buyAndHoldTotalReturnRate，-0.05 即落後 5 個百分點），再與兩邊的最大回撤一起讀。買進持有是同標的同期間全押做多抱到最後，付同樣的進場成本與滑點；合約為一倍做多、不計資金費率、不會強平。有 inSample 與 validation 時，只拿 inSample 調參數，只拿 validation 判斷好壞。
sharpeRatio／sortinoRatio／calmarRatio 以完整資金曲線的每日報酬年化（台股 252 天、加密貨幣與合約 365 天，無風險利率 0），不要用精簡後的 equityCurve 自己估，期間很短時不可靠。profitFactor 一筆都沒虧時是 null，costToGrossProfitRatio 價差沒賺時是 null。
**null 是不適用，不是 0**；整個欄位不存在表示當時還沒算，要比較就重跑。
```

### 合約成績單（接在一般之後）

```text
合約必看 liquidationExitCount、totalFundingFee（負為淨收入）、longTradeCount／longWinRate、shortTradeCount／shortWinRate 與 blockedOpeningCount（被交易規格擋下的開倉）。conflictedCandleCount 是買賣條件同時成立的格數。成本照名目收；同一格先算資金費率，再算止損與強平（離進場價近的先到），最後止盈與收盤信號。maintenanceMarginBasis 說明維持保證金的來源與時間。
```

### 參數掃描

```text
segments 裡每種數字一張表：列是第一軸取值、欄是第二軸取值，只有一軸時就一列。null 是失敗格，參數值與原因見 failedCells。有 inSample 與 validation 兩組時，**只拿調參段挑參數、只拿驗證段判斷好壞**。系統只交矩陣，不挑最佳一組、不標高原：請描述哪一片附近的數字都還好、哪裡只有單一格突出。矩陣沒有交易明細，要看完整成績單就用那組值單獨回測。缺少買進持有對照三格表示當時還沒算，不是 0。
```

### 滾動驗證

```text
每窗格一列：在調參段挑中的值，與它在緊接的驗證段的表現。**回覆先講 walkForwardEfficiency 與 combinedValidationReturnRate**；「無法計算」照實說，不是 0。
```

### 策略機器人

```text
各標的狀態在 watchedSymbols：lastSentSignal（沒送過就沒有）、conflicting、haltReason、allocationPercentage，合約另有 autoOrderPosition。分到的資金要自己算：capital × allocationPercentage ÷ 100，少於 100 的部分是沒動用的錢。
**停擺看寫在哪裡**：機器人上的 haltReason 是整台停擺；標的上的只停那個標的，其他照常。scriptFailed 是腳本出錯，orderFlowRefused 是訂單流超過上限。停止再啟動會清掉停擺，持倉不動。
**合約機器人的 autoOrderEnabled 為真時，會真的在使用者的幣安帳戶上開倉與平倉**：開倉掛限價（參考價 ± autoOrderEntrySlippageTolerancePercentage），平倉以市價，並掛止損止盈。沒有這一欄時不要猜是開還是關。
tradingDirections 是交易方向（只有合約有）；notifications 只管寄不寄訊息，不影響下單。
合約訊息裡的建議照交易所規則取整，預估強平價與資金費率成本是估算；交易所不收時只寫原因，請調整 capital、倉位大小或槓桿。
```

### 標的篩選

```text
candidates 依推薦序排列，recommendationRank 1 最值得考慮。status：passed、rejected（reason 照原話說；stage 是 basicCondition 或 portability）、unfinished（無法完成，不是標的不好）、cancelled、waiting、processing。contribution 只有設了現有組合才有：gapReductionDays 是加入後最長空窗縮短了幾天。**通過只代表經得起分段檢查，不是買賣建議**，回覆時務必帶到。
```

## 3. Tool descriptions

Tools that are not listed keep their present description.

### `trading_add_chart_drawings`

```text
在繪圖板上新增一批助手繪圖，不必先問使用者。整批檢查，一個不合就整批拒絕；每板最多 200 個。

先用 trading_get_k_candle_series 或 trading_get_contract_k_candle_series 以相同 interval 讀行情：每個 openTime 須正好是已存在那根 K 線的起始時間，**價格優先用 snapTo**。奇異筆（brush）只能由使用者手畫。畫完請使用者回到網頁的看盤工作區才看得到。
```

### `trading_add_contract_trade_fill`

```text
對持倉中的合約交易加倉、減倉或平倉。減倉超過持倉會被拒絕（反手請先平倉再開新單）。歸零即已平倉，提醒他寫檢討。
```

### `trading_add_contract_trade_note`

```text
在合約交易上加附註（任何狀態都能加）。
```

### `trading_add_spot_trade_fill`

```text
對持有中的現貨交易加買進或賣出。賣出超過持有會被拒絕。全部賣出即已平倉，說出淨損益並提醒他寫檢討。
```

### `trading_add_spot_trade_note`

```text
在現貨交易上加附註（任何狀態都能加）。
```

### `trading_add_to_contract_watchlist`

```text
把永續合約標的加進合約追蹤名單，並當場補齊行情與交易規格（約二十秒）。
```

### `trading_add_to_watchlist`

```text
把現貨標的加進觀察清單並補齊歷史。
```

### `trading_adopt_strategy_script`

```text
把市集上的一支策略腳本**複製一份給你**，出現在 adopted 清單。副本看不到算式、改不動、不能再上架，作者之後的改動不會影響它。已有同名的會被拒絕。
```

### `trading_backfill_contract_k_candles`

```text
把合約 K 線從最後一根補到現在（只補 K 線；指定天數或持倉統計用 trading_sync_contract_k_candle_history）。
```

### `trading_backfill_k_candles`

```text
把現貨 K 線從最後一根補到現在（指定天數用 trading_sync_k_candle_history）。
```

### `trading_backtest_contract_strategy_script`

```text
拿**一支吃合約行情的策略腳本**在逐倉合約帳戶上重演永續合約行情（吃 K 線的用 trading_backtest_strategy_script）。立刻回輪次，不等算完，看結果與排隊規則同 trading_backtest_strategy_script。

每注押保證金，成本照名目（保證金 × 槓桿）收，資金費率一律計入，強平看標記價格。還沒有交易規格的標的會被拒絕，先加入合約追蹤名單。

**訂單流上限（宣告 orderFlowPriceStep）**：一次至多 31 個 UTC 日曆日，回看根數與暖機都算在內；單格至多 1,000 價位、一次至多 2,000,000 價位。暖機取宣告的最大回看根數，**沒宣告就用 200 根**；交易策略則把各來源換算成最細刻度後取最大。機器人沒有暖機，每個來源各算「自己的回看根數 × 刻度」，超過時那個標的停擺（orderFlowRefused）。超過時：縮短區間、宣告較小的回看根數、換細一點的刻度，或放寬 orderFlowPriceStep。
```

### `trading_backtest_contract_trading_strategy`

```text
拿**一份吃合約行情的交易策略**在逐倉合約帳戶上重演永續合約行情（吃 K 線的用 trading_backtest_trading_strategy）。立刻回輪次，不等算完；合約帳戶規則與訂單流上限見 trading_backtest_contract_strategy_script。

各來源刻度不同時，以最細的為步調，較粗的只聽已走完的最後一根。
```

### `trading_backtest_strategy_script`

```text
拿**一支策略腳本**重演一段**現貨**行情。

**立刻回輪次（id、status），不等算完**：把輪次編號說給使用者，用 trading_get_backtest_run 看結果；queued 會自動開始，不要重送。同時筆數滿了就等，或用 trading_cancel_backtest_run 取消一筆。

只買進與賣出平倉，沒有放空、槓桿或交易模式；要那些或吃合約行情時改用 trading_backtest_contract_strategy_script。每一格只看得到腳本宣告的最大回看根數，指標需要幾根就宣告多大。研發策略時給 validationStartTime：只拿調參段調參數，只拿驗證段判斷好壞。
```

### `trading_backtest_trading_strategy`

```text
拿**一份現貨交易策略**重演一段行情。立刻回輪次，不等算完，看結果與排隊規則同 trading_backtest_strategy_script。只重演現貨；放空、槓桿或合約交易策略用 trading_backtest_contract_trading_strategy。

各來源刻度不同時，以最細的為步調，較粗的只聽已走完的最後一根。
```

### `trading_browse_marketplace`

```text
瀏覽市集上架中的策略腳本（只有名字與說明，看不到算式）。
```

### `trading_calculate_contract_indicator`

```text
用算式算一次**永續合約**指標（strategyScriptId 與 script 擇一，算式須收 []indicator.ContractKCandle）；現貨的用 trading_calculate_indicator。走完的格子不夠算時會被拒絕並說出可用根數，先用 trading_backfill_contract_k_candles 補。訂單流上限見 trading_backtest_contract_strategy_script。
```

### `trading_calculate_indicator`

```text
用算式算一次**現貨**指標（strategyScriptId 與 script 擇一）；合約的用 trading_calculate_contract_indicator。只採用走完的刻度區間、不補洞；與交易時段沒有重疊會被拒絕。
```

### `trading_cancel_backtest_run`

```text
取消一筆排隊中或進行中的回測輪次；已經結束的會被拒絕。
```

### `trading_cancel_symbol_screening_run`

```text
【管理員】取消排隊中或進行中的標的篩選；已處理完的標的保留結果。
```

### `trading_change_password`

```text
更換密碼。**改完會收回全部登入，包含這個外掛的授權**，需到 /mcp 選單重新連線；改前先告知使用者。
```

### `trading_compare_contract_trades_with_backtest`

```text
拿合約交易策略的已平倉實單對照同期間重演，需要時間，逾時不要立刻重送。單列重演失敗時實盤照常。期間由實單決定；用了訂單流而超過 31 天時那一列會說出原因，只能改那份交易策略。
```

### `trading_compare_spot_trades_with_backtest`

```text
拿現貨交易策略的已平倉實單對照同期間重演，需要時間，逾時不要立刻重送。重演不計成本，回覆時要說出來。單列重演失敗時實盤照常。
```

### `trading_create_contract_k_candle`

```text
新增或覆蓋一根**永續合約** 1m K 線（一般由系統自抓）。
```

### `trading_create_k_candle`

```text
新增或覆蓋一根現貨 1m K 線（一般由系統自抓）。
```

### `trading_create_strategy_bot`

```text
建立策略機器人，在 1 到 10 個監聽標的上定時自己跑。建立不等於啟動，用 trading_start_strategy_bot 啟動；**新建的自動下單一律是關的**，只能由使用者在網頁打開，打開後會真的下單。

**交易方向（合約）**：只有 long → 買入開多、賣出平多；只有 short → 賣出開空、買入平空；兩個都選 → 多空反手。

**通知只管寄不寄訊息**，關掉照樣下單；連續持有只寄一次。

**資金分配**：分到的資金＝capital × 分配比例 ÷ 100，沒用到的不借給別的標的。

止損止盈上線前先用回測對過（帶 stopLossPercentage／takeProfitPercentage）。訂單流超過上限的標的會停擺，見 trading_backtest_contract_strategy_script。回覆怎麼讀見 readingHint。
```

### `trading_create_strategy_script`

```text
建立一支策略腳本。marketDataKind 建立後不得更換。usage：要畫在圖上看的給 chart，要組策略、篩選或回測的給 calculation。

**合約行情（indicator.ContractKCandle）**：現貨 K 線有的每一項都有且同名（Symbol、OpenTimeUnixSeconds、Open、High、Low、Close、Volume、QuoteVolume、TakerBuyBaseVolume、TakerBuyQuoteVolume），另有 TradeCount；Mark、Index、PremiumIndex（各含 Open／High／Low／Close）；FundingRate（延續上次結算）與 FundingSettledInBar（為真那一格才真的收付）；OpenInterest、OpenInterestValue、AccountLongShare、AccountShortShare、AccountLongShortRatio、TopTraderPositionLongShare、TopTraderPositionShortShare、TopTraderPositionLongShortRatio；Footprint（PriceStep、由低到高的 Levels〔Price、BuyVolume、SellVolume、TradeCount〕、Delta、PointOfControl）。
**沒有值一律是零，分不出「沒錄到」與「真的是零」**；較早的持倉統計用 trading_sync_contract_k_candle_history 補。

**訂單流足跡**要宣告 kind 為 orderFlowPriceStep 的旋鈕才有，一次至多 31 個 UTC 日曆日（含回看與暖機），上限見 trading_backtest_contract_strategy_script。

使用者要的是合約腳本時，不要改寫成吃 K 線的去湊。
```

### `trading_create_symbol_screening_profile`

```text
【管理員】建立標的篩選設定。只送使用者說了的項目，其餘用預設。
```

### `trading_create_trading_strategy`

```text
建立一份交易策略：用買賣條件組合幾支策略腳本的信號。吃 K 線的掛現貨機器人，吃合約行情的掛合約機器人。

**交易策略沒有交易方向，送 tradingMode 會整份被拒絕**：方向設在合約機器人（tradingDirections）或合約回測（tradingMode），所以同一份可以同時養做多與做空的機器人。
```

### `trading_delete_contract_k_candle`

```text
刪掉一根永續合約 K 線。
```

### `trading_delete_contract_trade`

```text
刪除一筆合約交易與它的全部紀錄。**刪除前必須先向使用者確認是哪一筆**，不要猜。
```

### `trading_delete_spot_trade`

```text
刪除一筆現貨交易與它的全部紀錄。**刪除前必須先向使用者確認是哪一筆**，不要猜。
```

### `trading_delete_strategy_bot`

```text
刪掉一台策略機器人。還有進場單掛在幣安上時會被拒絕（autoOrderEntryOutstanding）：請使用者自己到網頁關掉自動下單、等進場單撤掉再刪，不要重送。
```

### `trading_delete_symbol_screening_profile`

```text
【管理員】刪除篩選設定；有篩選正在用時會被拒絕。
```

### `trading_delete_trade_tag`

```text
刪除標籤；還貼在交易上的不能刪，會說出還有幾筆。
```

### `trading_get_backtest_run`

```text
看一筆回測輪次：status 為 queued（會自動開始）、running（看 progressPercent）、succeeded（result 是成績單）、failed 或 cancelled。給 waitSeconds 可以順便等。failureReason 照原話說：「超過時間上限」與「被重新啟動打斷」不是腳本壞了。

**怎麼讀成績單寫在 result.readingHint，回覆使用者前先讀它。**

**參數掃描 parameterSweep**（四件回測能力都收）：{"axes":[{"field":"strategyScriptParameter","strategyScriptParameterName":"emaPeriod","from":"10","to":"30","step":"10"},{"field":"stopLossPercentage","values":["1","2"]}]}。field 可為 stopLossPercentage、takeProfitPercentage、entryCostPercentage、exitCostPercentage、strategyScriptParameter（交易策略另給 signalSourceLabel），leverage 與 slippagePercentage 只限合約。取值給 from／to／step 或 values。最多兩軸、預設 100 格，**送出前先算格數**。整次是一筆輪次，比單次久很多。

**滾動驗證 walkForwardValidation**（須搭 parameterSweep、不可給 validationStartTime）：{"tuningStretchDays":180,"validationStretchDays":30,"selectionMetric":"totalReturnRate"}（或 maximumDrawdown、winRate）。每窗格在調參段挑一格，再跑緊接的驗證段；最多 24 窗格，窗格數 × 格數也受掃描上限限制。**沒說兩段長度就先問**。
```

### `trading_get_binance_trading_key_status`

```text
查幣安交易金鑰設定了沒、可交易哪些市場。configured 為 false 時只說「尚未設定」，請使用者自己到網頁的設定頁設定，**絕不要請他把金鑰貼進對話**。
```

### `trading_get_chart_drawings`

```text
看一份繪圖板，**畫線或移除前先讀一次**。source 為 assistant 的是助手畫的，manual 的是使用者手畫的。brush（奇異筆）是手畫曲線，錨點時間不一定對得上 K 線，過密時只回取樣的 20 點。
```

### `trading_get_contract_k_candle`

```text
讀一根指定的永續合約 K 線。
```

### `trading_get_contract_k_candle_history_sync`

```text
看合約歷史同步進度。外層是合約 K 線，positionStatistic 是持倉統計，兩組不加總。fetchFailureReason 是來源不答話（仍算 succeeded），failureReason 是服務故障。
```

### `trading_get_contract_k_candle_series`

```text
查區間的**永續合約**彙總 K 線序列（含標記／指數／溢價；null 是沒有資料，不是零）。都不給刻度時由系統挑，照抄回覆的實際刻度。超過 200 根只留最新 200 根。
```

### `trading_get_contract_maintenance_margin_tiers`

```text
查合約標的的完整維持保證金分級；空陣列表示交易服務沒設定金鑰或還沒抓到，不是錯誤。
```

### `trading_get_contract_trade`

```text
查看單筆合約交易。算不出來的項目照原話說，不要說成 0。
```

### `trading_get_contract_trade_statistics`

```text
看合約績效統計（只計期間內平倉）。沒有已平倉時勝率不適用、不是 0%；沒設止損的不計入 R。
```

### `trading_get_current_user`

```text
查目前帳號的識別碼、電子郵件與是否為管理員（isAdmin）。
```

### `trading_get_k_candle`

```text
讀一根指定的現貨 K 線。
```

### `trading_get_k_candle_history_sync`

```text
看現貨歷史同步進度。fetchFailureReason 是來源不答話（仍算 succeeded；連續 15 個交易日沒資料多半是代號不對），failureReason 是服務故障。presumedClosedDayCount 是當成休市跳過的天數，skippedCount 是不合格的根數。
```

### `trading_get_k_candle_series`

```text
查區間的現貨彙總 K 線序列（UTC 零點切分）。都不給刻度時由系統挑，照抄回覆的實際刻度。超過 200 根只留最新 200 根。
```

### `trading_get_spot_trade`

```text
查看單筆現貨交易。算不出來的項目照原話說，不要說成 0。
```

### `trading_get_spot_trade_statistics`

```text
看現貨績效統計（只計期間內平倉；台股與加密貨幣分兩組，金額不跨幣別加總）。沒有已平倉時勝率不適用、不是 0%；平均 R 要說出以幾筆計。
```

### `trading_get_strategy_bot`

```text
讀一台策略機器人的設定與狀態。怎麼讀寫在回覆的 readingHint。
```

### `trading_get_strategy_script`

```text
讀一支策略腳本的完整內容，含算式與旋鈕；市集副本沒有算式。
```

### `trading_get_symbol_screening_profile`

```text
【管理員】看一份自己的篩選設定。
```

### `trading_get_symbol_screening_run`

```text
【管理員】看標的篩選的進度與結果；怎麼讀寫在回覆的 readingHint。failureReason 照原話說。
```

### `trading_get_trading_strategy`

```text
讀一份交易策略的完整內容。它沒有交易方向，方向在機器人或合約回測上。
```

### `trading_list_backtest_runs`

```text
列出自己的回測輪次，新到舊；回覆時說出 totalCount。使用者問起過去的回測時用這一件找，不要憑記憶重跑。參數掃描與滾動驗證的列沒有單一報酬率，改看 parameterSweep 與 walkForwardValidation。
```

### `trading_list_contract_funding_rate_settlements`

```text
查區間的資金費率結算。費率為正時做多的付給做空的；結算時間不要自行取整；markPrice 為 null 是沒記到，不是零。
```

### `trading_list_contract_k_candles`

```text
查區間的**永續合約** 1m K 線（null 是沒有資料，不是零，用 trading_sync_contract_k_candle_history 補）。長區間改用 trading_get_contract_k_candle_series。
```

### `trading_list_contract_position_statistics`

```text
查區間的每 5 分鐘持倉統計。即時來源只留最近三十天，更早的用 trading_sync_contract_k_candle_history 補。
```

### `trading_list_contract_trades`

```text
列出合約交易，由新到舊，預設最近 20 筆；回覆時說出總數。待檢討的是 status=closed。
```

### `trading_list_contract_trading_symbols`

```text
列出系統認得的**永續合約**標的，追蹤中的是 isWatched=true。tradingSpecification 只含最小一級維持保證金率。
```

### `trading_list_k_candles`

```text
查區間的現貨 1m K 線。長區間改用 trading_get_k_candle_series。
```

### `trading_list_spot_trades`

```text
列出現貨交易，由新到舊，預設最近 20 筆；回覆時說出總數。待檢討的是 status=closed。
```

### `trading_list_strategy_bot_runs`

```text
看策略機器人的執行紀錄，新到舊，每個標的各留最近 50 輪；超過 50 筆只回最新 50 筆並附 totalCount。

**合約輪次**另帶 suggestedDirection、suggestedLeverage、suggestedNotional（名目）；suggestedStake 是保證金。交易所不收的那一輪與舊紀錄沒有這三樣。連續 hold 不一定是沒有信號：最新合約 K 線早超過 5 分鐘時那個標的會跳過，先用 trading_list_contract_k_candles 確認，多半是不在追蹤名單。

**autoOrder（下單結果）**status：pending、filled、partiallyDone（平倉已成、新倉沒開成）、unfilled（進場單沒成交已撤單，不是失敗）、notPlaced、abandoned（送出前放棄）。entryStatus：working、filled、partiallyFilled（其餘已撤單）、unfilled。entrySlippagePercentage 正數表示對使用者不利。protectionMissing 表示部位沒有掛上該有的止損或止盈。
```

### `trading_list_strategy_bots`

```text
列出你的每一台策略機器人，含是否在跑。欄位讀法見 trading_get_strategy_bot 回覆的 readingHint。
```

### `trading_list_strategy_scripts`

```text
列出你用得到的策略腳本：自己寫的（mine）與市集副本（adopted，看不到算式）。清單不含原始碼，要讀算式用 trading_get_strategy_script。
```

### `trading_list_symbol_screening_profiles`

```text
【管理員】列出自己的標的篩選設定。
```

### `trading_list_symbol_screening_runs`

```text
【管理員】列出自己的標的篩選，新到舊；回覆時說出 totalCount。
```

### `trading_list_trade_tags`

```text
列出失誤標籤與型態標籤（兩本日誌共用）。
```

### `trading_list_trading_symbols`

```text
列出系統認得的現貨標的，觀察清單上的是 isWatched=true。交易時段與即時更新照欄位說，不要自行推算。
```

### `trading_peek_live_contract_k_candle`

```text
看一眼**永續合約**標的的即時 1m K 線（最新價，不含標記價格）；只看得到合約追蹤名單上的。status：forming（還在走）、closed（走完了，一分鐘內存入）、stalled（重連中，等一下就好）。等滿沒有更新是正常結果。
```

### `trading_peek_live_k_candle`

```text
看一眼現貨標的的即時 1m K 線。status：forming（還在走）、closed（走完已存入）、stalled（重連中，等一下就好）、unavailable（分不到即時名額，**不會自己好**，要改觀察清單）、marketClosed（休市，什麼都別做）。等滿沒有更新是正常結果。
```

### `trading_record_contract_trade`

```text
記一筆使用者手動下的永續合約交易（不下單）。回覆時說出編號、開倉均價、計畫風險與時間。同一標的同一方向已有持倉中會被拒絕，改用 trading_add_contract_trade_fill。多筆依序送，中途被拒就停下。
```

### `trading_record_spot_trade`

```text
記一筆使用者手動買進的現貨交易（不下單；只有先買後賣，沒有做空與槓桿）。回覆時說出編號與時間。同一標的已有持有中會被拒絕，改用 trading_add_spot_trade_fill。多筆依序送，中途被拒就停下。
```

### `trading_remove_chart_drawings`

```text
移除助手畫的繪圖：給 ids 移除指名的，不給就移除這份繪圖板上助手畫的全部。指名到使用者手畫的或不存在的會整次拒絕；手畫的請使用者自己在網頁上刪。
```

### `trading_remove_contract_trade_fill`

```text
刪除持倉中交易的一筆開倉／平倉紀錄，不能刪到沒有開倉。
```

### `trading_remove_from_contract_watchlist`

```text
把合約標的移出合約追蹤名單（歷史不刪）。監聽它的合約機器人會每一輪跳過它，移除前先用 trading_list_strategy_bots 確認。
```

### `trading_remove_from_watchlist`

```text
把現貨標的移出觀察清單（已存 K 線不刪）。
```

### `trading_remove_spot_trade_fill`

```text
刪除持有中交易的一筆買賣，不能刪到沒有買進。
```

### `trading_run_strategy_bot_now`

```text
叫策略機器人立刻跑一輪（已停止時，停擺的標的也會跑）。回覆是機器人最新狀態；這一輪的紀錄用 trading_list_strategy_bot_runs 讀。
```

### `trading_save_telegram_delivery`

```text
設定或覆蓋電報通知；設完用 trading_send_telegram_test_message 測試（chatId 填錯不會報錯，只會收不到）。
```

### `trading_save_trade_journal_settings`

```text
設定合約日誌的掛單／吃單手續費率（整組取代，不得為負；舊紀錄不變）。
```

### `trading_start_strategy_bot`

```text
啟動策略機器人；會清掉各標的的停擺與上一次信號，持倉不動。
```

### `trading_stop_strategy_bot`

```text
停掉策略機器人；不刪紀錄、不關自動下單。
```

### `trading_submit_symbol_screening_run`

```text
【管理員】送出標的篩選，立刻回編號：說給使用者，用 trading_get_symbol_screening_run 看結果；queued 會自動開始，不要重送。
```

### `trading_switch_strategy_script_usage`

```text
切換一支你自己的策略腳本（含市集副本）的用途。**切成 chart 時，正被交易策略或篩選設定用著就會被拒絕**（strategyScriptUsageInUse，會說出是哪幾份）：照原話告訴使用者先把它換掉，不要重送。
```

### `trading_sync_contract_k_candle_history`

```text
補齊永續合約的歷史 K 線與持倉統計（只補缺漏）。立刻回輪次 ID，用 trading_get_contract_k_candle_history_sync 看進度。
```

### `trading_sync_k_candle_history`

```text
補齊現貨歷史 K 線（只補缺漏）。立刻回輪次 ID，用 trading_get_k_candle_history_sync 看進度。
```

### `trading_update_contract_k_candle`

```text
改一根永續合約 K 線的數字。
```

### `trading_update_contract_trade_fill`

```text
修正一筆開倉／平倉紀錄（整筆取代）。平倉後已鎖定，只能加附註或刪除重記。
```

### `trading_update_contract_trade_plan`

```text
修改進場計畫（整份取代）。平倉後已鎖定，改用 trading_add_contract_trade_note。
```

### `trading_update_k_candle`

```text
改一根現貨 K 線的價量。
```

### `trading_update_spot_trade_fill`

```text
修正一筆買賣（整筆取代）。平倉後已鎖定，只能加附註或刪除重記。
```

### `trading_update_spot_trade_plan`

```text
修改現貨交易計畫（整份取代）。平倉後已鎖定，改用 trading_add_spot_trade_note。
```

### `trading_update_strategy_bot`

```text
改一台**已停止的**策略機器人（整份改寫；在跑的先用 trading_stop_strategy_bot 停掉）。

**不給就保留原本的**：marketDataKind、autoOrderEntrySlippageTolerancePercentage、tradingDirections、notifications、自動下單。positionPlan 整組改寫（沒帶 leverage 回 1 倍），但 capitalAllocations 不給時：標的沒變就保留原本的比例，**多了或少了標的就重新平均分配**，先跟使用者說清楚。

**symbols 是修改後的完整清單**，只改別的也要照抄。

被拒時整次都不改，**不要重送同一份**：watchedSymbolHoldsPosition（先空手）、watchedSymbolAutoOrderOutstanding（等下單做完）、tradingDirectionAutoOrderOn（請使用者到網頁關掉自動下單再改方向）。
```

### `trading_update_strategy_script`

```text
改一支**你自己的**策略腳本（整份改寫；只有 marketDataKind 不給時保留原本的，且不能更換）。市集副本改不動。改用途用 trading_switch_strategy_script_usage。合約行情的欄位見 trading_create_strategy_script。
```

### `trading_update_symbol_screening_profile`

```text
【管理員】改寫篩選設定（整份改寫，未給的回預設值；不影響已送出的篩選）。
```

### `trading_update_trading_strategy`

```text
改一份你自己的交易策略（整份改寫；只有 marketDataKind 不給時保留原本的，且不能更換）。交易策略沒有交易方向，送 tradingMode 會整份被拒絕。
```

### `trading_write_contract_trade_review`

```text
寫或改合約交易檢討（整份取代）。平倉後才能寫。
```

### `trading_write_spot_trade_review`

```text
寫或改現貨交易檢討（整份取代）。平倉後才能寫。
```

## 4. Parameter descriptions

Only texts that change. "Used by" counts tools; shared lists stay shared in code.

| Parameter | Used by | Description |
| :--- | ---: | :--- |
| `drawings` | `trading_add_chart_drawings` | 1 到 20 個，如 {"kind":"horizontalLine","anchors":[{"openTime":"2026-10-19T08:00:00Z","snapTo":"low"}],"color":"red","lineWidth":2,"lineStyle":"dashed"}。各 2 個錨點：trendLine／ray／fibonacciRetracement／rectangle／dateAndPriceRange；各 1 個：horizontalLine／horizontalRay／verticalLine。錨點為 openTime 加 snapTo（open／high／low／close）或 price 二選一。樣式可省略：color（red／orange／yellow／green／teal／cyan／blue／indigo／purple／pink／gray／silver）、lineWidth（1 到 4）、lineStyle（solid／dashed／dotted） |
| `market` | `trading_add_chart_drawings` +2 | spot 或 contract |
| `symbol` | `trading_add_chart_drawings` +8 | 交易標的 |
| `fee` | `trading_add_contract_trade_fill` +1 | 實際手續費；省略依費率算 |
| `filledAt` | `trading_add_contract_trade_fill` +3 | 省略即以現在記下；回覆後說出時間請他確認 |
| `liquidity` | `trading_add_contract_trade_fill` +1 | maker（掛單）或 taker（吃單，預設） |
| `price` | `trading_add_contract_trade_fill` +1 | 使用者說的實際開倉價或平倉價，不是機器人參考價；沒說先問他 |
| `quantity` | `trading_add_contract_trade_fill` +1 | 數量 |
| `fee` | `trading_add_spot_trade_fill` +1 | 手續費，沒說即 0；台股賣出併入證交稅 |
| `price` | `trading_add_spot_trade_fill` +1 | 使用者說的實際買進或賣出價，不是機器人參考價；沒說先問他 |
| `quantity` | `trading_add_spot_trade_fill` +1 | 數量。台股以股計、須為整數（一張 1,000 股，換算後請他確認） |
| `symbol` | `trading_add_to_contract_watchlist` | 合約代號（可能與現貨不同，如 1000SHIBUSDT） |
| `aggregationInterval` | `trading_backtest_contract_strategy_script` +3 | 彙總刻度 |
| `endTime` | `trading_backtest_contract_strategy_script` +3 | 終點 |
| `entryCostPercentage` | `trading_backtest_contract_strategy_script` +3 | 開倉手續費，佔押下去的金額（合約為名目）。不給就是不計，成績偏樂觀；比較不同交易頻率時務必填 |
| `exitCostPercentage` | `trading_backtest_contract_strategy_script` +3 | 平倉手續費與稅。不給時沿用 entryCostPercentage。參考（先向使用者確認）：台股買 0.0855、賣 0.3855；幣安吃單各 0.1 |
| `fillTiming` | `trading_backtest_contract_strategy_script` +3 | close（預設，當根收盤價）或 nextOpen（下根開盤價，最後一根不成交）。研發短線策略請用 nextOpen |
| `initialCapital` | `trading_backtest_contract_strategy_script` +3 | 起始資金 |
| `leverage` | `trading_backtest_contract_strategy_script` +1 | 槓桿倍數（預設 1，做空 1 倍仍可能強平）；超過標的上限會被拒絕 |
| `parameterSweep` | `trading_backtest_contract_strategy_script` +3 | 參數掃描，寫法見 trading_get_backtest_run |
| `parameterValues` | `trading_backtest_contract_strategy_script` +1 | 本次旋鈕值，不寫回腳本 |
| `parameters` | `trading_backtest_contract_strategy_script` +3 | 自帶算式時宣告的旋鈕（見系統說明） |
| `positionSizingMode` | `trading_backtest_contract_strategy_script` +3 | allIn（預設）／percentage／fixedAmount |
| `positionSizingValue` | `trading_backtest_contract_strategy_script` +3 | 搭配 positionSizingMode 的數字 |
| `script` | `trading_backtest_contract_strategy_script` +3 | 未存的算式（與 strategyScriptId 擇一） |
| `slippagePercentage` | `trading_backtest_contract_strategy_script` +3 | 每次成交的不利滑點（強平不算）。不給就是不計，成績偏樂觀 |
| `startTime` | `trading_backtest_contract_strategy_script` +3 | 起點 |
| `stopLossPercentage` | `trading_backtest_contract_strategy_script` +3 | 止損距進場價。不給就是不模擬止損。與機器人 positionPlan 同名、不同事 |
| `strategyScriptId` | `trading_backtest_contract_strategy_script` +1 | 既有的計算用策略腳本（與 script 擇一） |
| `takeProfitPercentage` | `trading_backtest_contract_strategy_script` +3 | 止盈距進場價，可單獨給。同一根同時碰到止損與止盈算止損 |
| `tradingMode` | `trading_backtest_contract_strategy_script` +1 | longShort（預設，多空反手）／longOnly／shortOnly |
| `validationStartTime` | `trading_backtest_contract_strategy_script` +3 | 切成調參段（inSample）與驗證段（validation）的時刻，兩段各自空手重演；不給則只有整段 |
| `walkForwardValidation` | `trading_backtest_contract_strategy_script` +3 | 滾動驗證，寫法見 trading_get_backtest_run |
| `endTime` | `trading_calculate_contract_indicator` +1 | 截止時間（省略即現在） |
| `parameterValues` | `trading_calculate_contract_indicator` +1 | 本次旋鈕值 |
| `resultType` | `trading_calculate_contract_indicator` +3 | float（預設）／floatList／bool／boolList／signal（回測必用） |
| `startTime` | `trading_calculate_contract_indicator` +1 | 觀察區間起點 |
| `strategyScriptId` | `trading_calculate_contract_indicator` +1 | 既有策略腳本（與 script 擇一，兩種用途都能算） |
| `symbol` | `trading_calculate_contract_indicator` +6 | 合約標的 |
| `high` | `trading_create_contract_k_candle` +3 | 最高價 |
| `indexHigh` | `trading_create_contract_k_candle` +1 | 指數最高 |
| `indexOpen` | `trading_create_contract_k_candle` +1 | 指數開盤 |
| `markHigh` | `trading_create_contract_k_candle` +1 | 標記最高 |
| `markOpen` | `trading_create_contract_k_candle` +1 | 標記開盤 |
| `open` | `trading_create_contract_k_candle` +3 | 開盤價 |
| `openTime` | `trading_create_contract_k_candle` +7 | 起始時間 |
| `premiumIndexHigh` | `trading_create_contract_k_candle` +1 | 溢價最高 |
| `premiumIndexOpen` | `trading_create_contract_k_candle` +1 | 溢價開盤（可負） |
| `quoteVolume` | `trading_create_contract_k_candle` +1 | 成交額 |
| `tradeCount` | `trading_create_contract_k_candle` +1 | 成交筆數 |
| `autoOrderEntrySlippageTolerancePercentage` | `trading_create_strategy_bot` +1 | 進場滑價容忍度，0 到 5（建立時預設 0.1）。合約開倉限價＝參考價 ×（1 ± 容忍度 ÷ 100），最多等一個觸發間隔，沒成交就撤單；0 可能常常不成交。平倉一律市價，現貨無作用 |
| `marketDataKind` | `trading_create_strategy_bot` +3 | 行情種類，建立後不得更換 |
| `notifications` | `trading_create_strategy_bot` +1 | 輪次訊息開關，只放使用者要改的：{"buy":true,"sell":true,"hold":false}（即建立時的預設） |
| `positionPlan` | `trading_create_strategy_bot` +1 | 建議部位（可不給）。{"capital":"50000","sizingMode":"percentage","sizingValue":"10","stopLossPercentage":"3","takeProfitPercentage":"5"}。capital 是整台機器人的總金額（合約為保證金、非名目），沒給它就沒有建議部位。sizingMode：allIn（預設）／percentage／fixedAmount，從各標的分到的資金算。capitalAllocations 選填：[{"symbol":"BTCUSDT","allocationPercentage":"60"}]，不給即平均分配；要給就每個監聽標的都給、各大於 0、至多兩位小數、合計不超過 100。leverage 只有合約機器人收（預設 1） |
| `symbols` | `trading_create_strategy_bot` +1 | 監聽標的，1 到 10 個、不得重複。合約標的須已在合約追蹤名單上，槓桿不得超過任何一個標的的上限。修改時給完整清單：漏列一個就是移除它 |
| `tradingDirections` | `trading_create_strategy_bot` +1 | 只有合約機器人有：long、short 或兩個都給（多空反手，建立時的預設）。使用者說了方向才給 |
| `tradingStrategyId` | `trading_create_strategy_bot` +1 | 交易策略 ID，行情種類須與機器人相同 |
| `description` | `trading_create_strategy_script` +1 | 市集讀者唯一看得到的說明 |
| `parameters` | `trading_create_strategy_script` +1 | 算式宣告的旋鈕（見系統說明） |
| `script` | `trading_create_strategy_script` +1 | Go 純運算算式：package main／import "indicator"／func Calculate(data []indicator.KCandle) 回傳 resultType；吃合約行情的收 []indicator.ContractKCandle。可用 math／sort，禁 os／net／time／亂數 |
| `usage` | `trading_create_strategy_script` | chart 或 calculation（預設） |
| `minimumAverageDailyQuoteVolume` | `trading_create_symbol_screening_profile` +1 | 近 30 天日均成交額（預設 20000000） |
| `minimumTradeCount` | `trading_create_symbol_screening_profile` +1 | 最少平倉筆數（1～200，預設 6） |
| `parameterValues` | `trading_create_symbol_screening_profile` +1 | 旋鈕值 |
| `strategyScriptId` | `trading_create_symbol_screening_profile` +1 | 自己的合約、signal、計算用策略腳本，不可宣告訂單流 |
| `buyCondition` | `trading_create_trading_strategy` +1 | 條件樹：{"sourceLabel":"短均線","signal":"buy"} 或 {"operator":"and","conditions":[…]}（and／or） |
| `marketDataKind` | `trading_create_trading_strategy` +1 | 行情種類，建立後不得更換；每個來源的腳本都要吃同一種 |
| `sellCondition` | `trading_create_trading_strategy` +1 | 形狀同 buyCondition |
| `signalSources` | `trading_create_trading_strategy` +1 | [{"label":"短均線","strategyScriptId":1,"aggregationInterval":"1h","parameterValues":[{"name":"期數","value":20}]}]。只能指名你自己的（含市集副本）、計算用的策略腳本；各來源刻度可以不同 |
| `waitSeconds` | `trading_get_backtest_run` +1 | 最多等幾秒（0 到 60，預設不等） |
| `displayableCandleCount` | `trading_get_contract_k_candle_series` +1 | 可顯示根數，與 interval 擇一 |
| `endTime` | `trading_get_contract_k_candle_series` +5 | 訖（含） |
| `interval` | `trading_get_contract_k_candle_series` +1 | 與 displayableCandleCount 擇一 |
| `startTime` | `trading_get_contract_k_candle_series` +5 | 起（含） |
| `limit` | `trading_list_backtest_runs` | 最多回幾筆（預設 20、上限 200） |
| `status` | `trading_list_backtest_runs` | queued／running／succeeded／failed／cancelled |
| `strategyScriptId` | `trading_list_backtest_runs` | 只看這支策略腳本 |
| `tradingStrategyId` | `trading_list_backtest_runs` | 只看這份交易策略 |
| `symbol` | `trading_list_strategy_bot_runs` | 只看這個監聽標的 |
| `marketDataKind` | `trading_list_strategy_bots` | 只列其中一種 |
| `firstEntryFill` | `trading_record_contract_trade` | {"kind":"entry","filledAt":"2026-09-27T14:03:00+08:00","price":"97905","quantity":"0.03","liquidity":"taker","fee":"1.47"}。price（使用者說的實際開倉價）與 quantity 必填；liquidity 省略即吃單；fee 省略依費率算 |
| `plan` | `trading_record_contract_trade` | 皆選填：{"plannedStopLossPrice":"96380","plannedTakeProfitPrice":"100785","entryReason":"…","confidence":3}。做多止損低於開倉價、止盈高於，做空相反 |
| `setupTagIds` | `trading_record_contract_trade` +3 | 型態標籤 ID |
| `tradingStrategyId` | `trading_record_contract_trade` +1 | 依循的交易策略 ID，須為使用者自己的、同一種行情；不給即自行判斷 |
| `firstBuyFill` | `trading_record_spot_trade` | {"kind":"buy","filledAt":"2026-09-27T10:15:00+08:00","price":"1050","quantity":"1000","fee":"1496"}。price（使用者說的實際買進價）與 quantity 必填；台股以股計、須為整數；fee 沒說即 0 |
| `plan` | `trading_record_spot_trade` | 皆選填：{"plannedStopLossPrice":"1000","plannedTakeProfitPrice":"1150","entryReason":"…","confidence":3}。止損低於第一筆買進價、止盈高於 |
| `ids` | `trading_remove_chart_drawings` | 逗號分隔的助手繪圖編號；不給即移除全部 |
| `usage` | `trading_switch_strategy_script_usage` | chart 或 calculation |
| `plannedStopLossPrice` | `trading_update_contract_trade_plan` | 計畫止損價：做多低於開倉價，做空相反 |
| `plannedTakeProfitPrice` | `trading_update_contract_trade_plan` +1 | 計畫止盈價，在止損的另一邊 |
| `plannedStopLossPrice` | `trading_update_spot_trade_plan` | 計畫止損價，低於第一筆買進價 |
| `mistakeTagIds` | `trading_write_contract_trade_review` +1 | 失誤標籤 ID |
