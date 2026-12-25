# Architecture — Go Package-by-Feature（業務領域分層）

> 先讀 [../architecture.md](../architecture.md) 的共用原則（依賴方向、禁 static、三步搬家）。本檔只寫這個架構特有的部分。

適用：產品 / 平台等級的 Go 專案。本專案（go-trading-mcp）是把交易服務接給助理的 MCP 伺服器（streamable HTTP，go-sdk）：
宣告能力、組出請求、帶著使用者的授權轉交，再把回答交還。它沒有資料庫，也不算任何交易數字。

**同一個業務模組的資料模型、商業邏輯、介面定義與測試集中在同一個資料夾**。高內聚、低耦合，不用跨資料夾跳轉，也避免循環依賴。

## 遷移狀態

> **本檔描述的是目標結構，程式碼還沒搬。** `internal/{application,controller,domain}` 與 `cmd/server/tool_catalog*.go`
> 是搬移前的分層結構：在裡面修改時維持現有的放法與後綴，不要在舊資料夾裡先建立新結構。命名、寫法、測試斷言與
> 重構規則**現在就適用**於所有新寫的程式碼。每搬完一個 feature，就從這段刪掉它。

**怎麼判斷一段程式碼搬了沒：看路徑。** 在 `internal/<feature>/`（下面目錄結構列出的 feature）裡就是已搬；在舊的資料夾裡就是未搬。

| 規則 | 未搬的資料夾 | 已搬的資料夾 |
| :--- | :--- | :--- |
| 能力的宣告 | `cmd/server/tool_catalog*.go` 的 `xxxApiTools` | feature 自己的 `delivery.go` |
| 角色後綴 | `Service`、`Application`、`Controller` | `UseCase`、`Handler` |
| 介面 | `internal/domain/interface/`，一介面一檔 | 消費它的 feature 的 `repository.go` |
| mock | gomock，`internal/domain/interface/mocks/` | gomock，同資料夾的 `repository_mock.go`（Phase 7 改 testify/mock） |
| 測試 | 該層的 `tests/`，外部 `<pkg>_test` package；能力宣告的測試在 `cmd/server/` | 同資料夾、同一個 package |
| 其他共用規則（命名、寫法、註解、五件事、`private` 門檻） | 新寫與改到的程式碼照做；沒碰到的舊程式碼不順手改 | 全部照做 |

未搬的資料夾裡，新檔案放這裡：

| 東西 | 位置 |
| :--- | :--- |
| Domain Model / DTO / VO | `internal/domain/models/` 的 `domains/` / `dto/` / `vo/` |
| Domain Service（application 的唯一入口） | `internal/domain/service/` |
| 用例編排，只拿得到 DTO | `internal/application/` |
| MCP 與授權的入口、gzip | `internal/controller/` |
| 授權確認結果的短暫記憶 | `internal/infrastructure/persistence/` |
| 呼叫交易服務 | `internal/infrastructure/tradingservice/` |

搬遷期間的規則：

- **舊的層可以 import 已搬的 feature；已搬的 feature 絕不 import 舊的層。** 所以先搬引擎（`apitool`、`connectorauthorization`），再搬其他 feature。
- 搬的 PR 只搬：程式碼、測試、mock、註冊與 `.sdd/REVIEW.md` 的路徑一起走。行為整理留在另外的 commit。
- 搬動時 `test/acceptance/testdata/golden/` 一個位元組都不能變。
- 全部搬完就刪掉本節。

## 目錄結構

```text
go-trading-mcp/
├── cmd/server/
│   ├── main.go                 進入點與有序關機
│   ├── server_settings.go      環境變數 → 設定
│   ├── dependencies.go         組裝根：registerFeatures()，一個 feature 一行
│   └── instructions.go         系統說明（三個以上 feature 共用的規則）
├── internal/
│   ├── apitool/                引擎：宣告一個能力、組出請求、轉交回答
│   ├── connectorauthorization/ 確認外掛授權、授權說明的端點、記住的結果
│   ├── health/                 外掛自己的 GET /health 與 trading_health
│   ├── user/                   目前的使用者、改密碼
│   ├── kcandle/                現貨 K 線
│   ├── contractkcandle/        合約 K 線
│   ├── contractmarketdata/     合約的資金費率、持倉統計、保證金級距
│   ├── tradingsymbol/          現貨與合約的交易標的
│   ├── watchlist/              現貨與合約的觀察清單
│   ├── indicator/              指標計算
│   ├── strategyscript/         策略腳本與市集
│   ├── tradingstrategy/        交易策略
│   ├── backtest/               回測、參數掃描、滾動驗證、回測輪次
│   ├── strategybot/            策略機器人與執行紀錄
│   ├── symbolscreening/        標的篩選
│   ├── chartdrawing/           圖表畫線
│   ├── tradejournal/           合約與現貨的交易日誌，和它們共用的費率與標籤
│   ├── telegramdelivery/       Telegram 推送設定
│   ├── binancetradingkey/      幣安交易金鑰的狀態
│   ├── domainerror/            多個 feature 都要認得的錯誤
│   ├── utilities/              rawjson（不解碼數字的 JSON 清單與物件）、httpgzip
│   └── infrastructure/
│       ├── tradingservice/     TradingServiceProxy：唯一呼叫交易服務的程式碼
│       └── memory/             授權確認結果的短暫記憶
├── test/acceptance/            從外部驅動組裝好的程式（build tag: acceptance）
└── tools/
    ├── singleuse/              CI 檢查：只被一處使用的 private function / method
    └── backendanswers/         從真的交易服務錄下測試用的回答
```

feature 的名字跟著交易服務（go-trading）的 package 走，同一件事在兩邊叫同一個名字。

## 角色

| 檔案 | 角色 | 規則 |
| :--- | :--- | :--- |
| `domain.go` | Domain Model | `XxxDomain` 後綴，哨兵錯誤也放這裡。**所有計算、驗證、精簡回答的規則都放這裡**。用 `NewXxxDomain(...)` 建立，正規化 / clamp 寫在裡面。不為它定介面 |
| `dto.go` | 進出形狀 | 資料，加上只讀自身欄位的查詢；業務規則仍屬 Domain Model |
| `vo.go` | 值物件 | `XxxVo` 後綴，不可變。很少時可以放在 `domain.go` |
| `repository.go` | 消費端介面 | 由**消費端（UseCase）**定義：Repository、Proxy、跨 feature 介面（命名見 [../naming.md](../naming.md)「跨 feature 的消費端介面」） |
| `usecase.go` | 商業邏輯 | **struct + method**，用 `NewXxxUseCase(...)` 注入依賴與設定。由原本的 Application 與 Domain Service 合併而來 |
| `delivery.go` | 對外入口（MCP tool） | 宣告這個 feature 的能力，把業務錯誤轉成 MCP 的回答。go-sdk 的型別只留在這裡。每個 feature 自帶 `Register(server *mcp.Server, deps Deps)`，組裝根一行呼叫一個；`connectorauthorization` 與 `health` 另外收 mux |
| `cmd/server/dependencies.go` | 組裝根 | 啟動時由下往上組一次：`Repository / Proxy → UseCase → Handler`，最後由授權確認包住 MCP 的入口 |

- **一個角色檔混了幾種職責時，依職責拆成 `<職責>_<角色>.go`**（例：`parameter_sweep_domain.go`、`reading_hint_domain.go`），
  測試檔跟著拆（`<職責>_<角色>_test.go`）。依職責拆，不依行數拆。
- **Handler 內嚴禁直接 `new` UseCase 或 Proxy。** 一律從建構子注入。
- 一次呼叫的路徑：

```
delivery.go 收到呼叫 → apitool 的 UseCase 檢查參數、組出請求 → Proxy 帶著使用者的授權送出
                    → 該 feature 的 Domain Model 精簡回答、附上怎麼讀 → 轉 DTO → 回給助理
```

- **domain model 不直接回給 Handler**，一律先轉成 DTO。
- `internal/infrastructure/` 實作 feature 定義的介面；依賴方向是 infrastructure → feature，不能反過來。

### 加或改一個能力

1. 宣告在它的 feature（未搬時：對應的 `cmd/server/tool_catalog*.go`）。**名稱在整個外掛裡只能出現一次**，重複時外掛不會啟動。
2. 說明只寫「做什麼、什麼時候用」。回答怎麼讀寫在 `readingHint`，不放進說明：說明在每一次對話都要付費。長度上限由測試守著。
3. 回答會隨資料變長時，要精簡並附上總數。沒有被精簡的部分照交易服務的原文轉交。
4. 更新 golden（做法見 [../testing/go-package-by-feature.md](../testing/go-package-by-feature.md)），並在 commit 說明助理看到的有什麼不同。

## 介面：什麼要抽，什麼不抽

遵循 Go 的 **"Accept interfaces, return structs"**，不過度設計。

| 東西 | 抽介面？ | 怎麼注入 |
| :--- | :--- | :--- |
| 碰外部的元件（Repository、Proxy） | **要**，定義在消費端 | 實作由組裝根注入；測試注入 mock |
| 另一個 feature 的能力 | **要**，定義在消費端，小而專 | 提供端由組裝根注入；測試注入 mock |
| 引擎（`apitool.Handler`） | **不要**，只有一種實作 | 由組裝根放進每個 feature 的 `Deps` |
| 內部純業務邏輯（精簡回答的規則） | **不要** | 直接注入**真實實例** |

被注入的內部元件**必須無狀態（stateless）**，避免並發請求時 data race。

## 與共用規則的差異（本架構覆寫）

採用本架構時，以下以本檔為準：

| 共用規則（[../naming.md](../naming.md) 等） | 本架構改成 |
| :--- | :--- |
| 介面集中在 `domain/interface/`、一介面一檔 | 介面放在消費它的 feature 的 `repository.go` |
| `Application` / `Controller` 後綴 | `UseCase` / `Handler` |
| 檔名對齊主型別 | feature 內用角色當檔名 |
| `Request` 是 HTTP endpoint 的 body | 輸入 schema 由能力的宣告產生，不另立 `Request`；**不用**會自動產生 schema 的 `mcp.AddTool` 泛型函式 |
| 一個 feature 自帶 entity 與資料表 | 沒有資料庫也沒有 entity；`Repository` 只用於行程內的短暫記憶 |
| 每個 feature 都有 UseCase | 只宣告能力的 feature 只有 `delivery.go` 與它的測試 |
| 另一個 feature 的能力一律經過消費端介面 | feature 可以直接收 `*apitool.Handler`（引擎只有一種實作） |
| 給人看的文字用英文 | 能力說明、回覆與日誌訊息用繁體中文；交易服務的回答原文照轉 |
| 對外名稱指 CLI 參數、proto | 對外名稱是能力名稱、輸入 schema、外掛加進回答的欄位、環境變數、HTTP 路徑與標頭、日誌鍵 |
| 金額用精確小數 | 不計算金額；數字以原文轉交，不經過 `float64` |
| mock 用 testify/mock | 搬移期間沿用 gomock，Phase 7 一次換掉 |
| `utilities/plural`、`utilities/terminaltext` | 本專案沒有，不適用 |
| Code First、背景 job | 沒有資料庫也沒有背景 job；[../persistence.md](../persistence.md) 與 [../background-jobs.md](../background-jobs.md) 目前沒有適用的地方 |
| 測試替身、測試檔位置 | 見 [../testing/go-package-by-feature.md](../testing/go-package-by-feature.md) |

共用規則裡舉的 Cajex 例子在這裡的對應：`cmd/cajex/daemon.go` → `cmd/server/dependencies.go`；`git`、PTY → 交易服務；Daemon → 外掛的
server；Worktree、Agent、Board 沒有對應，只當命名的例子看。沒列在表上的共用規則（禁 static、`toXxx()` 轉換、Proxy 命名…）照常適用。

## 測試

見 [../testing/go-package-by-feature.md](../testing/go-package-by-feature.md)。
