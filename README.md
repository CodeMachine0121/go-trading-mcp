# go-trading-mcp

讓 **AI 助理**代你操作 [`go-trading`](../go-trading) 的一層外掛（MCP server，純 Go）。

交易服務會的每一件事——查行情、算指標、寫策略腳本、組交易策略、重演一段行情、
養策略機器人、推通知——都成為助理呼叫得到的一個**能力**，目前一百多件。

在 Claude Code 的 `/mcp` 選單按一次連線、在瀏覽器登入並按「允許」，之後說人話就能操作自己的東西。
**密碼從不經過對話**，授權過期時 Claude Code 會自己換新。

**已經有一台跑在 `https://trading-mcp.coding-afternoon.com/mcp`**，不必自己架：

```bash
claude mcp add --scope user --transport http \
  go-trading https://trading-mcp.coding-afternoon.com/mcp
```

（`/mcp` 與 `--scope user` 兩樣都不能省，理由見〈快速開始〉。）

## 它做什麼、不做什麼

| | |
| :--- | :--- |
| **做** | 確認每一次呼叫帶來的外掛授權、帶著它把助理的要求轉達給交易服務、把交易服務的回答（含拒絕的原話）帶回來 |
| **不做** | 不自己存行情、不自己算指標、不下單、**不改變任何一條業務規則** |
| **刻意不做** | **不代理交易服務內建的行情對話助手**——見下 |

交易服務拒絕的，外掛不放行；交易服務允許的，外掛不多問。
**它沒有自己的資料庫，也不保管任何人的身分**——所以重啟不必重新授權，也可以同時跑不只一份。

### 為什麼少了「行情對話助手」

交易服務有一個內建的 AI 對話助手，而這個外掛**刻意不把它接出來**。

代理它等於讓**一個 AI 自己決定去花另一個 AI 的錢**：那個助手一次回答來回數十趟、
要好幾分鐘、按 token 計費，而中間沒有任何人判斷過這一次值不值得。

你自己去用它完全沒問題（`POST /chat`）。不該存在的是「助理可以自己伸手拿」這件事，
所以它不在清單上——而**不在清單上的能力，沒有辦法被誤呼叫**。
`cmd/server/tool_catalog_test.go` 守著這條界線。

## 快速開始

有兩條路：**接到已經跑著的那一台**，或**自己在本機跑一台**。
日常用前者，改這個外掛的程式碼才需要後者。

### 接到已經部署好的那一台

```bash
claude mcp add --scope user --transport http \
  go-trading https://trading-mcp.coding-afternoon.com/mcp
```

然後 `/mcp` 應該看到 `go-trading ✔ Connected`。

這一行有**兩個地方踩過坑**，都不會給你看得懂的錯誤訊息：

**一、網址結尾一定要有 `/mcp`。**

MCP 掛在 `/mcp`，根路徑上什麼都沒有。少打這三個字，助理會拿到 404，
接著去試 OAuth 自動註冊，那條路一樣 404，於是畫面上寫的是
`Dynamic Client Registration rejected (HTTP 404)`——
一句完全指不到「你網址打短了」的話。

```
https://trading-mcp.coding-afternoon.com/mcp   →  200   ✅
https://trading-mcp.coding-afternoon.com/      →  404   ❌
```

**二、`--scope user` 不要省。**

Claude Code 把所有設定放在**同一個** `~/.claude.json`，而每個開著的 session
各自握著一份自己讀進來的副本。存檔時是整份寫回去，所以**比你晚存檔、但比你早開啟的
那個 session，會把你剛改好的設定連同它的舊值一起蓋掉**。

專案層那一格特別容易被這樣輾過。寫進 user scope 至少換一格。
真的又被蓋掉的話：先把其他 Claude Code 視窗關掉，再跑一次上面那行。

第一次呼叫時外掛會回 401 並指出授權說明，Claude Code 看到後會在 `/mcp` 選單把
`go-trading` 標成需要授權：選它、按 Authenticate，瀏覽器會打開交易服務的網站，登入並按「允許」即可。

### 自己在本機跑一台

先把 `go-trading` 跑起來（預設 `localhost:8080`），然後：

```bash
go mod download
make start        # 啟動於 :8090，MCP 掛在 /mcp
curl localhost:8090/health   # {"status":"Healthy"}
```

接到助理：

```bash
claude mcp add --scope user --transport http go-trading http://localhost:8090/mcp
```

### 接上之後怎麼用

授權一次之後就直接問人話：

> 「BTCUSDT 最近一天每小時的形狀？」
> 「把我那支布林通道在台積電上用 1 小時刻度回測 2026 年，起始資金 100 萬。」
> 「幫我開一台機器人，每 15 分鐘在 BTC、ETH、SOL 上跑一次那份交易策略。」
> 「同一段再跑一次，這次停損放 2%，差很多嗎？」
> 「BTCUSDT 永續這兩天的資金費率是正還是負？大戶偏多還是偏空？」

建立帳號與登入都在交易服務的網站上做；外掛不會、也不該向你要密碼。

### 接不上的時候

| 看到什麼 | 多半是 |
| :--- | :--- |
| `Dynamic Client Registration rejected (HTTP 404)` | 網址少了結尾的 `/mcp` |
| `MCP endpoint not found` | 同上 |
| 明明改好了、重開又變回舊網址 | 別的 Claude Code session 把 `~/.claude.json` 整份蓋回去了。關掉其他視窗再設定一次 |
| `/mcp` 裡顯示需要授權 | 還沒授權，或授權被撤銷。選 `go-trading` → Authenticate，在瀏覽器登入並允許 |
| 回覆說「請到 Claude Code 的 /mcp 選單重新連線」 | 交易服務不認得這份授權了。照做一次 |
| 瀏覽器登入回 **429** | 密碼連錯三次被鎖了，**一週**。訊息裡有可以再試的時間；改密碼也會解鎖 |
| 授權成功但每件事都被擋 | 帳號還沒被放行（`isEnabled`）。放行只發生在系統外面 |

先確認端點本身活著：

```bash
curl -s -o /dev/null -w '%{http_code}\n' \
  https://trading-mcp.coding-afternoon.com/mcp \
  -X POST -H 'Content-Type: application/json' \
  -H 'Accept: application/json, text/event-stream' \
  -d '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"t","version":"1"}}}'
# 401 且帶 WWW-Authenticate = 端點沒問題，接下來交給 Claude Code 的授權流程
```

### 或者用 Docker

```bash
docker compose up -d
curl localhost:8090/health   # {"status":"Healthy"}
```

映像檔 7 MB、非 root、沒有掛任何 volume——這個外掛不寫檔案，掛上去也不會讓它記得任何事。

**唯一要注意的一格：容器裡的 `localhost` 是容器自己。** 所以預設值是
`http://host.docker.internal:8080`（交易服務跑在你的機器上），不是 `localhost:8080`。
交易服務之後也搬進 Docker 時，改成 `http://go-trading:8080` 並讓兩邊在同一個網路上，
改法寫在 `docker-compose.yml` 最下面。

連接埠**只綁在 `127.0.0.1`**。這不是因為端點危險，而是因為本機跑的這一台是給你自己
改程式用的——它指向的多半是你電腦上那份測試資料，沒有理由讓同一個網段的人碰得到。

| 指令 | 用途 |
| :--- | :--- |
| `make docker-up` | 背景啟動 |
| `make docker-down` | 停掉並移除 |
| `make docker-logs` | 跟著看紀錄 |
| `make docker-build` | 重新編映像檔 |

## 授權是怎麼回事

外掛是一個 **OAuth 受保護資源**，交易服務是**授權伺服器**（外掛授權）：

1. 沒帶授權的呼叫一律回 401，`WWW-Authenticate` 指向
   `/.well-known/oauth-protected-resource/mcp`，裡面寫著這個外掛的正式位址（`PUBLIC_BASE_URL` + `MCP_PATH`）
   與授權伺服器（`TRADING_SERVICE_PUBLIC_URL`）。
2. Claude Code 自己向交易服務註冊、打開瀏覽器；你在交易服務的網站登入並按「允許」。
3. 之後每一次呼叫都帶著那份外掛授權。外掛向交易服務確認它**有效、使用者還在、而且是發給這個外掛的**，
   以授權的 SHA-256 指紋記住結果最多一分鐘（不超過它自己的到期時刻），然後帶著同一份授權去代辦。
4. 過期由 Claude Code 自己向交易服務換新，外掛不參與。

- **外掛不經手密碼、不保管任何身分**，授權也不會出現在回答或紀錄裡。
- **可以同時跑不只一份。** 連線（`Mcp-Session-Id`）仍然存在，但不再承載身分；
  落到另一份時 Claude Code 重開一段連線即可，不必重新授權。
- **整個 `/mcp` 都要授權**，沒有匿名能力；只有 `/health` 與授權說明不需要。
- 交易服務暫時不在時回的是「連不到交易服務」，不會叫你重新授權；等不到答案時回的是「等待交易服務回覆逾時」，同樣不會叫你重新授權。
- 同一份授權同時湧入多次確認時合併成一次向交易服務詢問；有效的結果記一分鐘、無效的只記 15 秒，且兩者各有容量上限（有效 10,000、無效 2,000），大量隨機的無效授權擠不掉有效的快取。

## 做不成的時候，它會說清楚是哪一種

這幾句話絕不混用，因為它們要你做的事完全不同：

| 回覆 | 意思 | 你該做什麼 |
| :--- | :--- | :--- |
| `請到 Claude Code 的 /mcp 選單重新連線…` | 交易服務不認得這份外掛授權 | 在 `/mcp` 選單重新授權 |
| `連不到交易服務` | **你送的沒有錯**，請求根本沒送達，是它現在不在 | 等一下，唯讀的事送同一件事，不要密集連打 |
| `等待交易服務回覆逾時…` | 請求送出了但等不到答案，交易服務**可能仍在處理、甚至已經做完** | **不要原樣重送**：寫入／觸發類先查狀態再決定，重型查詢縮小範圍或稍後再試 |
| `交易服務的回答太大…` | 交易服務**已經做完**，但回答超過 16 MiB，外掛一個字都沒有轉交 | **不要原樣重送**：查詢就縮小範圍，寫入／觸發類先查狀態 |
| （交易服務的原話） | 規則不通過、不是你的、額度用完… | 照它說的改一改再送 |

**拒絕的原因一字不改地帶回來**，助理才知道該把回溯天數改成多少、該去哪裡拿權限。

## 設定

全部有預設值，`.env` 可整份省略。見 `.env.example`。

| 變數 | 預設值 | 用途 |
| :--- | :--- | :--- |
| `TRADING_SERVICE_BASE_URL` | `http://localhost:8080` | 外掛自己連交易服務用的位址（可以是內部位址）。**填錯這一個，其餘全部不會動** |
| `TRADING_SERVICE_PUBLIC_URL` | `http://localhost:8080` | 交易服務對外的位址，寫進授權說明當作授權伺服器（正式環境 `https://trading-api.coding-afternoon.com`） |
| `PUBLIC_BASE_URL` | `http://localhost:8090` | 外掛對外的位址（不含路徑）。外掛授權必須發給它 + `MCP_PATH`；**由設定給、不從請求推算**，因為前面的轉送會改寫協定 |
| `SERVER_BIND_ADDRESS` | `127.0.0.1` | 聽在哪張網卡上。**預設只聽本機**（在 Docker 裡必須是 `0.0.0.0`，見 `docker-compose.yml`） |
| `SERVER_PORT` | `8090` | 外掛自己聽在哪個埠 |
| `MCP_PATH` | `/mcp` | 掛在哪個路徑上 |
| `TRADING_SERVICE_REQUEST_TIMEOUT_SECONDS` | `30` | 單次請求逾時（一般能力與外掛授權確認） |
| `TRADING_SERVICE_LONG_REQUEST_TIMEOUT_SECONDS` | `210` | 長耗時同步能力（兩種指標計算、機器人立刻跑一輪、加入觀察／合約追蹤名單、手動補齊歷史，共 7 件）自己的逾時。**要比交易服務自己的上限（腳本／訂單流下載 180 秒、機器人單輪 120 秒）長**，讓交易服務先回答 |
| `TRADING_SERVICE_REPLAY_TIMEOUT_SECONDS` | `300` | 兩件實盤 vs 回測、「看一筆回測輪次」與「看一筆標的篩選輪次」自己的逾時。**要比交易服務多標的循序重演與順便等的上限（60 秒）長**，讓交易服務自己先說「沒跑完」，而不是外掛先放棄 |
| `LIVE_UPDATE_WAIT_LIMIT_SECONDS` | `10` | 「看一眼即時更新」最長等幾秒 |

打錯的數字會**退回預設值而不是讓外掛起不來**——一個時間打錯，不該讓整個東西掛掉。

## 即時跟盤只給「看一眼」

`trading_peek_live_k_candle` 收到第一則更新就回，最多等 `LIVE_UPDATE_WAIT_LIMIT_SECONDS` 秒。
**等滿沒收到東西是正常結果，不是錯誤**——凌晨三點的台股本來就是這樣。
要連續看就重複呼叫；外掛不維持一條永遠開著的通道。

## 永續合約是另一條線

交易服務的**永續合約**與現貨從來源到儲存零交集：自己的 K 線、自己的追蹤名單、自己的同步輪次，
另外還有資金費率結算、持倉統計、交易規格、完整的維持保證金分級。外掛把它們接成 **19 件能力**：

- **名字一律帶 `contract`**，而且只問得到合約那一條線；現貨的能力一件都不會問到合約。
  同一個代號在兩邊是兩種商品——問錯邊不會被拒絕，只會拿回一份看起來正常、講的是另一件事的數字。
- 合約 K 線**每一項都必填**（含標記價格、指數價格、溢價指數；溢價指數可以是負的）。
- **完整維持保證金分級要交易服務設定了幣安帳戶金鑰才有**，沒有時回空的——那不是錯誤。
- **加入合約追蹤名單要等二十秒左右**，它當場補齊 K 線、完整資金費率、三十天持倉統計與交易規格。
- **`trading_peek_live_contract_k_candle`** 看一眼合約標的即時的那一根（與現貨的看一眼同一個等待上限）：內容是最新價、不含標記價格；走完的那一根由每分鐘那一輪存入；只看得到合約追蹤名單上的合約標的。

### 吃合約行情的策略腳本

策略腳本多了一格 **`marketDataKind`**：`kCandle`（現貨 K 線，建立時不給就是它）或 `contractKCandle`（合約行情格）。
**修改時不給就是保留原本的**——這是「整份改寫、沒帶到就變空」的唯一例外；**建立後不得更換**。

吃合約行情的策略腳本用 **`trading_calculate_contract_indicator`** 算：
填的東西與 `trading_calculate_indicator` 一模一樣，算式入口改收 `[]indicator.ContractKCandle`。
兩種計算都會拒絕吃另一種行情的策略腳本。要讓它常駐盯盤，就把用它的合約交易策略掛上一台**合約機器人**（見〈合約機器人〉）。

合約行情格的教學（每一個欄位名、沒有值一律為零、延續的資金費率不是每一格都收付）只寫在一處，
建立／修改策略腳本與合約指標計算三件能力讀的是同一段話。

### 策略腳本的用途

每一支策略腳本（含市集副本）帶著 **`usage`**：`chart`（圖表用，網頁 K 線圖表的指標選單只列這種）或 `calculation`（計算用）。

- **只有計算用的能當交易策略的信號來源、標的篩選設定的腳本、直接回測指名的腳本**；單純算一次指標兩種都可以。
  交易策略的兩件寫入、兩件直接回測腳本、篩選設定的兩件寫入都說這件事。
- **建立**策略腳本多一格選填的 `usage`（不給即不送，交易服務當作計算用）；**改寫不宣告 `usage`**——交易服務改寫時收到用途即拒，
  所以這一格刻意不放進建立與改寫共用的那份清單。
- 新能力 **`trading_switch_strategy_script_usage`**（`PUT /strategy-scripts/{id}/usage`，內文只有必填的 `usage`）：
  自己的腳本與市集副本都能切；切成圖表用時有交易策略或篩選設定在用即被拒（`strategyScriptUsageInUse`，說出是哪幾份），原話轉交。
- 列出、查看、瀏覽市集、加入副本都說明 `usage`；升級前的腳本一律是計算用，使用者說「圖表上找不到我的指標」時助理可以幫他切。

### 合約機器人

策略機器人也多了一格 **`marketDataKind`**：`kCandle`（**現貨機器人**，建立時不給就是它）或 `contractKCandle`（**合約機器人**）。
與策略腳本、交易策略同一條規則：**修改時不給就是保留原本的、建立後不得更換**，外掛不給就不送。

- 現貨機器人只引用吃 K 線的交易策略；合約機器人只引用吃合約行情的交易策略，盯的每一個合約標的**都必須已在合約追蹤名單上**。
- 合約機器人的 `positionPlan` 多收 **`leverage`**（不給即一倍）；現貨機器人給大於一倍照舊被拒絕。
  說明裡的形狀範例刻意不含 `leverage`——助理會照抄範例，現貨機器人抄到它就會被拒絕。
- `trading_list_strategy_bots` 可帶 `marketDataKind` 只列一種。
- 兩種共用同一組機器人能力，因為交易服務兩種共用同一組入口；是否合法一律由交易服務判斷。
- 合約機器人的建議部位**照交易所規則算**（數量步進取整、價格跳動單位、預估強平價、資金費率估算，交易所不收時說出原因），
  說明照交易服務的規則寫，外掛不算任何一個數字。
- 合約機器人的執行紀錄多帶 `suggestedDirection`、`suggestedLeverage`、`suggestedNotional`（只在有建議的那一輪；現貨沒有），
  外掛原樣轉交，讀輪次的兩個能力說明裡寫出它們的意思。

### 一台機器人盯多個交易標的

一台策略機器人把同一份交易策略同時套在 1–10 個**監聽標的**上，每個標的各自判斷、各自送訊息、各自自動下單、各自記執行紀錄。

- 建立與修改機器人宣告 **`symbols`**（字串陣列、必填），不再宣告單一的 `symbol`——助理填了舊的那一格也不會送出。
  數量、重複（大小寫不拘）、追蹤名單、槓桿上限一律由交易服務判斷，外掛原樣轉送。
- **修改時 `symbols` 是完整清單**：留下的保留狀態、新加的空白、沒列的移除；說明要助理只改別的設定時也照抄原本的標的。
  移除還有機器人持倉或沒做完自動下單的標的時，交易服務以 409、`reason` 為 `watchedSymbolHoldsPosition`／`watchedSymbolAutoOrderOutstanding` 整次拒絕，原樣轉交。
- 建立、讀取、修改、立刻跑一輪這四件的回覆帶 `readingHint`，說明 **`watchedSymbols`**（每個標的的 `lastSentSignal`、`conflicting`、`haltReason`，合約另有 `autoOrderPosition`），
  以及機器人上的 `haltReason` 是**整台停擺**、標的上的是**標的停擺**（其他標的照常）。
- 合約機器人開著自動下單時每個標的都會真的下單（用它分到的那一份，見〈資金分配〉）。
- **`trading_list_strategy_bot_runs`** 多一格可選的查詢 `symbol` 只看一個標的；每一筆紀錄帶 `symbol`，輪次編號跨標的不重複。

### 資金分配

`positionPlan.capital` 是**整台機器人的總金額**（合約機器人是保證金，名目＝保證金 × 槓桿），每個監聽標的只用
**分到的資金**＝`capital × allocationPercentage ÷ 100`，倉位大小模式在那一份裡運作；分配固定、沒用到的不借給別的標的。

- 建立與修改機器人時 `positionPlan` 可另帶選填的 **`capitalAllocations`**（`[{"symbol","allocationPercentage"}]`）。
  它住在 `positionPlan` 這個物件裡，隨整個物件原樣轉送——外掛沒有新增任何一格，也不檢查規則
  （每個監聽標的都給或都不給、不重複、大於 0 且不超過 100、最多兩位小數、合計不超過 100），拒絕原樣轉交。
- 不給即由交易服務平均分配（100 ÷ 標的數，無條件捨去到兩位小數）；修改時監聽標的不變（順序不論）即保留、變了即重新平均，說明要助理加減標的前先講清楚。
- 同樣這四件的 `readingHint` 說明每個監聽標的上的 **`allocationPercentage`**；回覆不帶分到的金額，由助理照公式自己算。
- 形狀範例刻意不含 `capitalAllocations`——助理會照抄範例，抄到別台的標的就會被拒絕；寫法另起一句、以「例如盯 BTCUSDT、ETHUSDT 時」帶出。

### 合約重演與合約交易策略

- **`trading_backtest_contract_strategy_script`**（`POST /contract-backtests`）在**逐倉合約帳戶**上重演一支吃合約行情的策略腳本；
  條件是現貨重演那一份（含 `slippagePercentage`，留白即不計），加 `leverage`（留白即一倍）與 `tradingMode`
  （`longShort`／`longOnly`／`shortOnly`，留白即多空反手）。
- **`trading_backtest_contract_trading_strategy`**（`POST /trading-strategies/{id}/contract-backtests`）重演一份合約交易策略；
  條件與合約腳本重演同一份，**`tradingMode` 也由這一次說**（交易策略不再帶交易模式，留白即多空反手）。
- 兩件共用一份條件清單（與現貨共用的那一份，加上自己必填的 `symbol` 與 `initialCapital`）與一段合約帳戶說明（寫在 `trading_backtest_contract_strategy_script`，另一件指過去）：逐倉、強平看標記價格、
  資金費率一律計入、分級只有今天那一組，以及怎麼讀強平、資金費用、多空分開的勝率、被擋下的開倉。
- 建立／修改交易策略多了 `marketDataKind`（建立後不得更換、修改不給即保留）。**交易策略沒有 `tradingMode`**——
  交易服務送來即整份拒絕，所以兩件寫入都不宣告這一格（見〈交易方向與結論通知〉）。
- 現貨重演兩件的說明從「這個服務只重演現貨」改成「這兩件只重演現貨，合約的事改用合約重演」。

### 交易方向與結論通知

交易服務讓交易策略只回答買入、賣出、持有；「買入、賣出代表什麼」改由用它的那一方決定。

- 建立／修改交易策略**不再宣告 `tradingMode`**；建立交易策略的說明講方向搬到哪裡，
  同一份交易策略可以同時養做多與做空的機器人。
- 建立／修改機器人多兩格，都是**不給就不送**（建立時交易服務套預設、修改時保留）：
  - **`tradingDirections`**（只有合約機器人）：`["long"]` 只做多（買入做多、賣出平多）、`["short"]` 只做空（賣出做空、買入平空）、兩者即多空反手；至少一個，現貨送來即拒。
  - **`notifications`**（`{buy, sell, hold}`）：預設買入開、賣出開、持有關；修改時沒給的維持原本的。關掉只是不寄那一則輪次訊息，
    信號、去重與自動下單照舊；持有通知在回到持有時寄一則「回到持有」。
- **改交易方向**時自動下單開著即被拒（`tradingDirectionAutoOrderOn`），某個監聽標的還有持倉或沒做完的自動下單也被拒；
  開關自動下單只能在網頁上，所以**外掛改不了真錢機器人的方向**——修改機器人的說明講這件事。
- 建立、讀取、修改、立刻跑一輪這四件的回覆帶 `readingHint`，說明 `tradingDirections`、`notifications` 與停擺的讀法。
- 標的篩選設定照舊自己帶 `tradingMode`。

### 短線重演

四件重演（現貨與合約、策略腳本與交易策略）共用：

- **`fillTiming`**：`close`（預設，說出信號那一格收盤成交）或 `nextOpen`（下一格開盤成交）。說明要助理研發短線時用 `nextOpen`。
- **`validationStartTime`**：切出調參段與驗證段，結果多 `inSample` 與 `validation` 兩份、各自從空手開始。
  說明要助理**只拿調參段調參、只以驗證段判斷**。
- 成績單上的 `readingHint` 教助理讀成績單，包括這五格統計：`profitFactor`、`expectancy`、`averageHoldingSeconds`、
  `maximumConsecutiveLossCount`、`costToGrossProfitRatio`。
- 四件重演**不再當場回成績單、也不再等比較久**：送出就回一筆回測輪次，見下一節。

### 回測輪次

交易服務把使用者送出的回測改成**先記下一筆回測輪次、立刻回覆**，重演在背後走，成績單留在輪次上。四件重演能力的輸入一字不改，
回覆變成輪次（`id`、`status`）；說明要助理**把輪次編號說給使用者**、拿 `id` 去看、`queued` 時不要重送。
另外三件（`internal/backtest/delivery.go`）：

- **`trading_get_backtest_run`**（`GET /backtest-runs/{id}`）：狀態（`queued`／`running`／`succeeded`／`failed`／`cancelled`）、進度、完成時的成績單、失敗時的原因。
  可帶 `waitSeconds`（最多 60）順便等：輪次提前結束就提前回。**它等比較久**（`TRADING_SERVICE_REPLAY_TIMEOUT_SECONDS`），
  而且**成績單交給助理前會先精簡**（`BacktestResultDomain`，精簡的是回覆裡的 `result`）：資金曲線超過 200 點時平均取 200 點（頭尾必留）並加
  `equityCurvePointTotalCount`；交易明細、定期入金（`deposits`）與買進紀錄（`orders`）超過 100 筆時各只留最近 100 筆，並加 `closedTradeTotalCount`、`depositTotalCount`、`orderTotalCount`；`inSample`／`validation` 各自照做。
  **成績單一個數字都不動**；還沒有成績單的輪次、被拒絕的回覆與看不懂的回覆原封轉交。
- **`trading_list_backtest_runs`**（`GET /backtest-runs`）：新到舊，可依 `status`、`strategyScriptId`、`tradingStrategyId` 篩，`limit` 預設 20、最多 200，回覆帶 `totalCount`。每一列的 `executionMode` 原樣轉交，看得出哪幾筆是定期定額累積；投資組合的 `symbol` 是各標的以逗號相連。
- **`trading_cancel_backtest_run`**（`POST /backtest-runs/{id}/cancel`）：只有排隊中與進行中能取消。

說明裡的規矩：「超過時間上限」「被重新啟動打斷」照原因說、不猜成腳本壞了；使用者問以前跑過的用列表找、不重跑。

#### 參數掃描

四件重演能力都多一個選填的 `parameterSweep`（物件，原樣轉達）：在同一份要求上變動一到兩個參數，交易服務把所有組合各重演一遍，**整次算一筆回測輪次**。
不帶它時送出與回覆一字不變；交易服務的拒絕（例如「最多 100 格，這次是 110 格」）原話轉給助理。
參數上的說明刻意很短（它掛在四件能力上），可掃欄位、寫法與格數上限集中寫在 `trading_get_backtest_run` 的說明裡，矩陣讀法隨結果的 `readingHint` 送到。

完成的參數掃描在 `trading_get_backtest_run` 的 `result` 是一張矩陣（`axes` 與 `cells`），交給助理前由 `ParameterSweepResultDomain` **重排成每種數字一張表**：
`{axes, cellCount, segments: {whole | inSample + validation: {<數字名>: [[…]]}}, failedCells: [{values, failureReason}]}`。
兩軸時列＝第一軸取值、欄＝第二軸取值；只有一軸時是一列。有驗證起點時只給調參段與驗證段兩組表。失敗的格子在每張表裡是 `null`，參數值與原因另列在 `failedCells`。
**只重排、不認數字**：表的種類取自格子成績單裡實際出現的純量欄位，成績單多一個數字就多一張表；數字以原始 JSON 片段複製，一位不動；巢狀欄位（例如維持保證金依據）不進表。
看不懂的矩陣與還沒完成的輪次原封轉交；一般回測的精簡不變。說明要助理只陳述矩陣、不替系統宣稱最佳或標高原。

#### 滾動驗證

四件重演能力都再多一個選填的 `walkForwardValidation`（物件，原樣轉達，形狀 `{tuningStretchDays, validationStretchDays, selectionMetric}`），**一定要和 `parameterSweep` 一起送**：
交易服務把期間切成前後相接的窗格，每個窗格在調參段上掃描、依選優指標（`totalReturnRate` 預設、`maximumDrawdown`、`winRate`）挑一格，再拿那一格跑緊接在後的驗證段，**整次算一筆回測輪次**。
窗格上限、試算上限與所有拒絕都由交易服務判，拒絕原話轉給助理；外掛不做本地預檢。參數上的說明只是一句指向 `trading_get_backtest_run`，寫法集中寫在那裡，讀法隨結果的 `readingHint` 送到
（大小上限見「說明要寫在哪裡」）。

完成的滾動驗證在 `trading_get_backtest_run` 的 `result` 帶 `windows`，交給助理前由 `WalkForwardValidationResultDomain` **重排成每窗格一列的短表，兩個總結數字在後**：
`{selectionMetric, axes: [<軸名>], windowCount, windows: [{validationStartTime, validationEndTime, chosenValues, tuningSelectionFigure, validationTotalReturnRate, validationMaximumDrawdown, validationPositionOpenCount, remark?}], walkForwardEfficiency, combinedValidationReturnRate}`。
**只重排、不算數字**：挑哪一格、合計與效率都是交易服務算好的，數字以原始 JSON 片段複製；`null` 的總結數字寫成「無法計算」；沒挑到旋鈕值的窗格 `remark` 寫「沒有可選的旋鈕值」，驗證段重演失敗的窗格寫那句原話。
不帶調參段成績單、整張驗證段成績單、交易明細與權益曲線。列表那一列另帶交易服務的 `walkForwardValidation`（窗格數、效率、合計報酬率），原樣轉交；說明要助理先看它、回覆先講兩個總結數字。

#### 定期定額累積與投資組合

只有兩件**現貨**重演（`trading_backtest_strategy_script`、`trading_backtest_trading_strategy`）收這五個選填設定，原樣轉達；合約重演不提供：

- **定期定額累積**：`executionMode: "dcaAccumulation"`、`recurringDeposit`、`orderSizing`、`allowScaleIn`。
- **投資組合**：`portfolio: {symbols, weights}`，可以單獨用，也可以和定期定額累積一起用。整次算一筆回測輪次。

給了 `portfolio` 可以不給 `symbol`，定期定額累積不能給 `initialCapital`，所以現貨重演這兩格不再是必填；少了什麼由交易服務判，拒絕原話（含 `field`）轉給助理。
沒說的設定不送、也不代填預設值。寫法集中寫在 `trading_get_backtest_run` 的說明裡，並要助理在使用者沒說金額或權重時**先問**。

成績單的讀法由 `BacktestReadingHintDomain` 挑：有 `twr` 的是定期定額累積，有 `symbolResults` 的是投資組合，兩個都有就兩段都附。數字一個不動，
只有太長的 `deposits` 與 `orders` 會精簡；每月結算、相關性矩陣與各標的成績不裁切。

## 可以開好幾份

外掛**不在任何一份上保留連線狀態**（MCP 的 Streamable HTTP 以無狀態模式運作）：每一次呼叫自帶外掛授權，落在哪一份都一樣，
所以部署端可以同時開好幾份、不需要黏住同一份。Claude Code 既有的連線不必重新授權。

## 幣安自動下單（開關只讀）

交易服務讓使用者留一組自己的**幣安交易金鑰**，並在每台策略機器人上多一個**自動下單**開關。
**合約機器人開著自動下單時會真的在使用者的幣安帳戶上開倉與平倉**：開倉掛有上限的限價進場單、平倉立刻以市場價成交，並掛上止損止盈（現貨機器人目前仍不下單）。
外掛對開關與金鑰**只讀**：

- 每一個回覆機器人的能力都原樣帶出 `autoOrderEnabled`，說明要助理提到它時說清楚開著會真的開倉平倉。
- **`trading_get_binance_trading_key_status`**（`GET /users/me/binance-trading-key/status`）回答有沒有設定、可交易市場（`spot`／`contract`）與設定時刻；
  **不含任何一段金鑰內容**，連 API Key 結尾也沒有。另立一件而不併入 `trading_get_current_user`：「我是誰」回答身分，
  併入就得替一次詢問打兩個入口再自己拼回覆。
- **沒有**存入／更換／移除金鑰、打開／關掉自動下單的能力；建立與修改機器人也**不宣告、不轉送** `autoOrderEnabled`（交易服務修改時保留原本的開關）。
  這幾件只能由使用者自己在網頁的設定頁、機器人詳細頁做；說明要助理**絕不請使用者把金鑰貼進對話，貼了也不複述、不轉送**。
- **進場滑價容忍度** `autoOrderEntrySlippageTolerancePercentage` 是機器人設定，外掛**讀得到也改得動**：建立與修改機器人宣告這一格
  （字串精確小數、百分點、0～5 含、非必填）。**不填就不送**——建立時交易服務給 0.1，修改時保留原值；外掛不設預設值，否則一次只改間隔的修改會把 0.3 蓋回 0.1。
  開倉的進場單價格＝參考價 ±（做多加、做空減）容忍度，一個觸發間隔內沒成交就撤單；平倉不受影響。範圍檢查留給交易服務。
- **`trading_list_strategy_bot_runs`** 與 `trading_run_strategy_bot_now` 的說明解釋執行紀錄上的 `autoOrder`：整體結果
  （`pending`／`filled`／`partiallyDone`／`unfilled` 沒有成交／`notPlaced`／`abandoned`）、進場欄位（`referencePrice`、`entryLimitPrice`、
  `entrySlippageTolerancePercentage`、`requestedQuantity`、`entryExecutedQuantity`、`entrySlippagePercentage` 正數對使用者不利）與
  `entryStatus`（`working`／`filled`／`partiallyFilled`／`unfilled`）。
- **`trading_delete_strategy_bot`**：進場單還掛在幣安上時交易服務以 409、`reason` 為 `autoOrderEntryOutstanding` 拒絕刪除，拒絕原樣轉交；
  說明要助理請使用者到網頁關掉這台的自動下單、等撤單後再刪。

## 合約交易日誌

使用者收到機器人信號後**自己到交易所手動下單**，再請助理記下這一筆。外掛接成 **19 件能力**
（`internal/tradejournal/`）：記一筆（開倉）、加倉／減倉／平倉與修正、刪除紀錄、改計畫、加附註、寫檢討、貼型態標籤、
列出／查看／刪除交易、看統計、看實盤 vs 回測、看／改手續費率（只用於合約）、列出／新增／改名／刪除標籤（兩本日誌共用）。

- 所有規則與數字都在交易服務：外掛不驗證、不重算、不帶預設值。**時間省略即交易服務以現在記下**，列出交易省略筆數即最近 20 筆、省略期間即不限期間，統計省略期間即最近 30 天。
- 合約那一本一律稱**開倉、加倉、減倉、平倉**與**開倉價、平倉價、開倉均價**，說明裡不出現「成交」。
- 說明裡寫給助理的規矩：**開倉價必須是使用者說的實際價格**（機器人訊息的參考價不是開倉價，沒說就先問）；
  **刪除交易前先確認是哪一筆**，指的不只一筆時先列出、不猜；一句話講多筆時依序送、中途被拒就停；記下的時間用台北時間回報。
- 「算不出／無法計算／估算」照交易服務的說法帶回，不說成 0。
- **實盤 vs 回測會替每個標的重演一次**，等待時間與重演相同。

## 現貨交易日誌

加密貨幣現貨與台股的另一本日誌，與合約那本各自一組 **13 件能力**（`internal/tradejournal/`）：
記一筆（買進）、加買進／賣出與修正、刪除紀錄、改計畫、加附註、寫檢討、貼型態標籤、列出／查看／刪除、看統計、看實盤 vs 回測。

- **現貨只有先買後賣、沒有做空與槓桿**：使用者說了就說明，不送出。
- **台股以整數股計**：「一張」換成 1,000 股並說出來請使用者確認。
- **手續費沒說即 0**（現貨沒有費率）；台股賣出提醒證交稅要併入手續費。
- **BTCUSDT 這類現貨與合約都有的代號**，使用者沒說是哪一本時先問。
- 統計依市場分成台股（新台幣）與加密貨幣（USDT）兩組，金額不跨幣別加總；實盤 vs 回測的重演不計成本。

## 標的篩選（只有管理員）

交易服務只開放給管理員的「標的篩選」，外掛轉達成 **9 件能力**（`internal/symbolscreening/`）：
列出／查看／建立／修改／刪除篩選設定、送出篩選、列出／查看／取消篩選。

- **管理員由營運者在系統外開通**，外掛與交易服務都沒有開通的方法；`trading_get_current_user` 的回覆會帶 `isAdmin`。
- 不是管理員時交易服務回「這是管理員功能」，外掛照原話帶回；每件能力的說明都要助理**照原話轉達、不要重試**。
- **送出篩選時標的清單照使用者貼的原樣送**（全形逗號、大小寫、重複由交易服務整理）；建立設定**只送使用者說了的項目**，預設值由交易服務決定。修改設定是整份改寫。
- 送出就回一筆排隊中的篩選；`trading_get_symbol_screening_run` 可順便等一下（`waitSeconds`，最多 60 秒），回每個候選標的的結論（通過／淘汰在哪一關／無法完成／已取消）、組合貢獻（現有組合最長空窗縮短幾天）與推薦順序。說明要求助理講清楚「通過不是買賣建議」。

## 在 K 線圖上畫線（只能動助手畫的）

交易服務替每位使用者在每個市場（現貨／合約）、每個交易標的保存一份**繪圖板**，外掛轉達成 **3 件能力**（`internal/chartdrawing/`）：

| 能力 | 做什麼 |
| :--- | :--- |
| `trading_get_chart_drawings` | 看一份繪圖板：手畫與助手畫的都列（`source` 是 `manual`／`assistant`）、附版本；從沒畫過是版本 0 的空板 |
| `trading_add_chart_drawings` | 新增一批**助手繪圖**（1–20 個）：說出刻度（1m／5m／15m／1h／4h／1d），每個錨點的時間必須正好是那個刻度上一根已存在 K 線的起始時間，價格給 `price` 或 `snapTo`（開高低收）二選一 |
| `trading_remove_chart_drawings` | 移除**助手畫的**：`ids`（逗號分隔）只移除指名的，不給即移除助手畫的全部 |

- **整份存回（`PUT`）刻意不在清單裡**：那只有使用者在網頁上能做，外掛的授權去做也會被拒。這就是外掛**動不到使用者手畫繪圖**的原因——指名到手畫的會被整次拒絕，也沒有任何能力能移動或改色。`TestToolCatalog_NoToolCanRewriteAWholeChartDrawingBoard` 守著這條界線。
- 說明引導助理**先用 K 線能力找真正的起始時間與高低點、優先用吸附**，不要編價位；被拒時照拒絕說的第幾個繪圖第幾個錨點改一改再送。
- 一份最多 200 個、一次最多 20 個，規則全由交易服務決定，外掛不檢查。
- **奇異筆（`kind` 是 `brush`）只有使用者能畫**：讀繪圖板時照常讀得到，`anchors` 是沿筆跡的一連串點（2–200 個），`openTime` 不一定是 K 線起始時間；新增助手繪圖不收 `brush`，送了由交易服務整批拒絕（外掛不自己擋）。
- 使用者要**回到網頁的看盤工作區（或重新聚焦那一頁）**才看得到新畫的線。
- 能力名稱不帶 `assistant`：`TestToolCatalog_NoToolLetsOneAssistantSpendAnothersBudget` 以名稱守住「不代理行情對話助手」，「只動助手畫的」由路由與說明保證。

## 新增一件能力

交易服務多了一個端點時，**只要在它的 feature 的 `delivery.go` 補一筆**
（例：回測是 `internal/backtest/delivery.go`；名稱在整個外掛裡只能出現一次）：

```go
{
    Name:        "trading_do_the_new_thing",
    Description: "它做什麼、什麼時候用（這段是寫給助理看的）",
    Verb:        apitool.RequestVerbSubmit,
    Path:        "/the/new/{id}",
    Parameters: []apitool.ToolParameterVo{
        apitool.NewPathParameterVo("id", "哪一個"),
        apitool.NewRequiredBodyParameterVo("amount", apitool.ToolParameterKindString, "多少"),
    },
},
```

等比較久的加 `WaitTier`，回答要精簡的加 `Condense`，要附怎麼讀的加 `ReadingHint`。

**不必新增 handler、不必改 use case、不必改 proxy。**
114 件能力共用同一段流程，差異全部收在這些宣告裡。

`cmd/server/tool_catalog_test.go` 有一份**手寫的**「交易服務有什麼」清單守著這件事：
那邊多一個端點，測試就會紅，直到這邊也補上為止。

### 說明要寫在哪裡

說明的每個字，每次載入能力清單都要付一次。依序問：

1. 交易服務拒絕時會自己說，或回覆裡看得出來？**不寫**（除非踩到的代價很大或會誤導）。
2. 是「怎麼讀結果」？寫進那份回覆的 `readingHint`。
3. 三件以上能力都需要？寫進系統說明（`cmd/server/instructions.go`）。
4. 其餘寫在收下這個請求的那一件能力上，**只寫一次**；參數說明以一句為限。

真的動到錢、金鑰、刪除使用者紀錄的警告，一律留在看得到的地方。

| 預算 | 上限 |
| :--- | ---: |
| 整份 `tools/list` | 96 KiB（98,304 bytes） |
| 整份 gzip 後 | 24 KiB（24,576 bytes） |
| 單一能力 | 5 KiB（5,120 bytes） |
| 系統說明 | 2,048 字 |
| 一段 `readingHint` | 1,000 字 |
| **一個功能新增的清單文字** | **3,000 bytes** |

放不下時先照上面四問搬走，**不要調高上限**，也不要刪別的功能的說明來騰位子。
單一能力真的放不下時，下一步是新增一件「讀說明」的能力，另開一份規格。

## Commands

| 指令 | 用途 |
| :--- | :--- |
| `make start` | 啟動（`go run ./cmd/server`） |
| `make build` | 編譯到 `bin/server` |
| `make test` | 跑全部單元測試（含 `-race`） |
| `make acceptance` | 編譯外掛、啟動它，從外部呼叫並比對助理看到的每一個位元組 |
| `make lint` | `golangci-lint run`（v2.15.0，需自行安裝） |
| `make singleuse` | 找出只被一處使用的 private function / method |
| `make mock` | 重新產生 mock（mockery，設定在 `.mockery.yml`） |
| `make vet` | 靜態檢查 |
| `go run ./tools/backendanswers -backend ../go-trading -commit <commit> -check` | 交易服務的回答跟錄下的還一不一樣（需要 Docker） |

mockery 由 `go run` 以固定版本執行，不需要另外安裝，也不進 `go.mod`。

commit 前請自行跑過 `go build ./... && go vet ./... && go test ./...`，交出去之前再跑 `make lint singleuse acceptance`。

## 專案結構

```
Dockerfile               多階段建置：靜態編譯 → alpine，非 root
docker-compose.yml       預設交易服務在宿主機上

cmd/server/
├── main.go                 進入點與有序關機
├── server_settings.go      環境變數
├── dependencies.go         組裝根：手動 DI、掛上 HTTP，一個 feature 一行
└── instructions.go         系統說明（三件以上能力共用的規則）

internal/
├── apitool/                引擎：宣告一件能力、組出請求、轉交回答
├── connectorauthorization/ 確認外掛授權、授權說明的端點
├── <feature>/              ★ 一個業務領域一個資料夾：宣告的能力（delivery.go）、精簡回答的規則（domain.go）、測試
├── domainerror/            多個 feature 都要認得的錯誤
├── utilities/              純技術性的工具：不解碼數字的 JSON、gzip
└── infrastructure/
    ├── tradingservice/     ★ 唯一呼叫交易服務的地方（含即時跟盤那條線）
    └── memory/             外掛授權確認結果的短暫記憶（只記指紋）

test/acceptance/            驗收測試：從外部呼叫編譯好的外掛
tools/                      singleuse（CI 檢查）、backendanswers（錄下交易服務的回答）
```

依賴方向一律指向業務核心：`infrastructure/` 認得 feature，feature 不認得它。每個資料夾是什麼見
[架構規範](.claude/rules/architecture/go-package-by-feature.md#目錄結構)。規範見 [`.claude/rules/`](.claude/rules/)，入口是 [`CLAUDE.md`](CLAUDE.md)。
需求與設計見 [`.sdd/`](.sdd/)。
