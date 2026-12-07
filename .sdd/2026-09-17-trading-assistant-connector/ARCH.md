# 交易助理外掛 — Architecture Design

**Status:** Confirmed
**Source PRD:** `.sdd/2026-09-17-trading-assistant-connector/PRD.md`
**Tech context:** Go 1.26 · Clean / Onion Architecture · MCP over Streamable HTTP（`github.com/modelcontextprotocol/go-sdk`）· 無資料庫

---

## 1. Design Goal & Guiding Principle

- **In one sentence**
  交易服務對外開放的每一件事，都成為助理呼叫得到的一個 MCP tool；外掛只負責**保管身分**與**轉達**，一條業務規則都不重述。

- **Guiding principle**
  **能力是資料，不是程式碼。** 每一件事寫成 `ApiToolDomain` 的一列宣告（名稱、說明、動詞、路徑樣板、欄位落點、要不要身分），由**同一段**流程執行。因此「交易服務新增一件事」＝ 在 `cmd/server/tool_catalog.go` 補一列，**不新增 handler、不改 service、不改 controller**。五十幾件事若各寫一支 handler，就是五十幾個可以各自寫錯的地方，而它們做的其實是同一件事。

  次要原則：**所有「怎麼跟交易服務說話」的細節（含即時更新那條持續連線）都關在 `TradingServiceProxy` 裡**，domain 拿到的一律是「送出一個請求、收回一個回應」這一種形狀。

---

## 2. Change Scope

這是一個全新專案，`.claude/rules/` 之外沒有既有程式碼。

| Area | Action | What / Why |
| :--- | :--- | :--- |
| `cmd/server/` | **Add** | 進入點、設定讀取、手動 DI、**能力清單**（唯一列出五十幾件事的地方） |
| `internal/domain/models/domains/` | **Add** | `ApiToolDomain`（一件能力怎麼變成一個請求）、`SignedInSessionDomain`（一份身分還能不能用） |
| `internal/domain/models/vo/` | **Add** | 能力欄位、請求、回應、憑證對、連線鍵等不可變值 |
| `internal/domain/models/dto/` | **Add** | domain 對 application 的回傳形狀 |
| `internal/domain/service/` | **Add** | `ApiToolService`（代辦一件事）、`AuthenticationService`（保管與續用身分）、`sessionRenewalGate`（讓一份續用憑證只被換一次的機制） |
| `internal/domain/interface/` | **Add** | `ITradingServiceProxy`、`ISignedInSessionRepository`、`IClock` |
| `internal/application/` | **Add** | `ApiToolApplication`、`AuthenticationApplication` |
| `internal/controller/` | **Add** | `ApiToolController`、`AuthenticationController`——只做 MCP 請求／回應轉換 |
| `internal/infrastructure/` | **Add** | `TradingServiceProxy`、`SignedInSessionRepository`（記憶體）、`Clock` |
| `internal/domain/models/entities/` | **Not created** | 外掛沒有資料庫。沒有東西要持久化，就沒有 entity——建一個空資料夾只會讓人以為漏了什麼 |
| 交易服務（`go-trading`） | **Not touched** | 業務規則的唯一擁有者。外掛一行都不改它 |
| 背景工作 | **Not created** | 外掛沒有任何自己要定時做的事 |

---

## 3. New Classes / Modules

| Name | Kind | Responsibility (purpose) | Collaborators | Satisfies (PRD scenario) |
| :--- | :--- | :--- | :--- | :--- |
| `ApiToolDomain` | Domain Model | 一件能力**怎麼變成一個給交易服務的請求**：套路徑樣板、分配欄位到查詢字串或內文、檢查必填、說出自己的輸入形狀與要不要身分 | `ToolParameterVo`、`ToolArgumentsVo` | US-09 全部、US-07 少必填欄位 |
| `SignedInSessionDomain` | Domain Model | 一份身分**還能不能用**：登入是否過期、續用是否還在、換到新憑證之後長什麼樣 | `TokenPairVo`、`IClock` | US-03 全部、US-01 換帳號 |
| `ToolParameterVo` | VO | 一格欄位：名字、型別、說明、必不必填、**放到哪裡**（path / query / body） | — | US-09 每件事說得出要填什麼 |
| `ToolArgumentsVo` | VO | 助理這次填進來的那些格子（名稱 → 一段 JSON）。提供「取這一格」「除了這些之外還剩哪些」 | — | US-09 |
| `ToolInputSchemaVo` | VO | 一件能力的輸入形狀，由 `ApiToolDomain` 依欄位算出來 | `ToolParameterVo` | US-09 |
| `TradingServiceRequestVo` | VO | 要送給交易服務的一個請求：動詞、路徑、查詢字串、內文、要不要帶身分、**即時更新等待上限**（為零表示一般請求） | — | 全部 |
| `TradingServiceResponseVo` | VO | 交易服務回了什麼：狀態、內容 | — | US-07 全部 |
| `TokenPairVo` | VO | 一對憑證與各自的到期時刻 | — | US-01、US-03 |
| `SessionKeyVo` | VO | 一個連線的身分保管位置 | — | US-05 |
| `LiveUpdatePeekVo` | VO | 看一眼即時更新的條件：哪一檔、最長等多久 | — | US-08 |
| `ApiToolService` | Domain Service | **代辦一件事**：找出能力、取得可用身分、組出請求、送出、把結果或拒絕原因帶回。401 時續用一次再重試 | `AuthenticationService`、`ITradingServiceProxy`、`ApiToolDomain` | US-02、US-06、US-07、US-08、US-09 |
| `AuthenticationService` | Domain Service | **保管身分**：登入、登出、交出一份可用的登入憑證（過期就自己續用）、強制續用一次 | `ITradingServiceProxy`、`ISignedInSessionRepository`、`IClock`、`sessionRenewalGate` | US-01、US-03、US-04、US-05 |
| `sessionRenewalGate` | 機制（住在 service 旁） | 讓**同一個連線同時撞上過期時，那份續用憑證只被換一次**，其餘等這一次的結果 | `SessionKeyVo` | US-03 同一份續用不會被換兩次 |
| `ITradingServiceProxy` | 介面 | 跟交易服務說話的唯一出口：送一個請求、收一個回應（**即時更新那條持續連線也收在這裡面**） | — | US-07、US-08 |
| `ISignedInSessionRepository` | 介面 | 一個連線的身分存在哪、讀得回來、清得掉 | — | US-01、US-04、US-05 |
| `IClock` | 介面 | 現在幾點。讓「過期了沒」測得出來 | — | US-03 |
| `ApiToolApplication` | Application | 用例編排：列出會做的事、代辦一件事 | `ApiToolService` | US-02、US-07、US-08、US-09 |
| `AuthenticationApplication` | Application | 用例編排：登入、登出、強制續用 | `AuthenticationService` | US-01、US-03、US-04 |
| `ApiToolController` | Controller | 把 MCP 的一次 tool 呼叫轉成用例輸入，把結果轉回 MCP 的回覆 | `ApiToolApplication` | 全部 |
| `AuthenticationController` | Controller | 登入／登出／續用這三件**外掛自己做**的事的 MCP 轉換 | `AuthenticationApplication` | US-01、US-03、US-04 |
| `TradingServiceProxy` | Proxy | 真的去打交易服務：組網址、帶身分、讀回應；等待上限不為零時改走持續連線、收到第一則或等滿即收線 | — | US-07、US-08 |
| `SignedInSessionRepository` | Repository | 把身分放在記憶體裡，以連線為鍵，讀寫加鎖 | — | US-05 |
| `Clock` | — | 系統時鐘 | — | US-03 |

### 為什麼 `ApiToolDomain` 是深的

呼叫端只說一句 `apiTool.BuildRequest(arguments)`，就拿到一個可以直接送出的請求。藏在裡面的是：路徑樣板上的每一格怎麼填、哪些欄位進查詢字串、剩下的怎麼組成內文、必填的少了要怎麼講。**呼叫端不必依序做四件事**，而且新增一件能力不會讓這個介面多一個參數。

### 為什麼即時更新不在 domain 分岔

「看一眼」與「問一句」對 domain 而言是同一件事：**送一個請求、收一個回應**。差別只在「那條線要開多久、收到什麼算收完」——那是**怎麼說話**，不是**說什麼**，所以它整個關在 `TradingServiceProxy` 裡。domain 只在請求上寫一個等待上限，其餘一無所知。少掉的那個分岔，就是少一個以後會忘記同步的地方。

---

## 4. Modified Components

無。全新專案。

---

## 5. Component Relationships

```mermaid
flowchart TD
    MCP[助理（MCP 用戶端）] -->|tools/list · tools/call| CTRL
    subgraph Controller
      CTRL[ApiToolController]
      ACTRL[AuthenticationController]
    end
    CTRL --> APP[ApiToolApplication]
    ACTRL --> AAPP[AuthenticationApplication]
    APP --> SVC[ApiToolService]
    AAPP --> ASVC[AuthenticationService]
    SVC --> ASVC
    SVC --> TOOL[ApiToolDomain]
    ASVC --> SESS[SignedInSessionDomain]
    ASVC --> GATE[sessionRenewalGate]
    SVC --> IPROXY[[ITradingServiceProxy]]
    ASVC --> IPROXY
    ASVC --> IREPO[[ISignedInSessionRepository]]
    ASVC --> ICLOCK[[IClock]]
    SESS --> ICLOCK
    IPROXY -.實作.-> PROXY[TradingServiceProxy]
    IREPO -.實作.-> REPO[SignedInSessionRepository（記憶體）]
    ICLOCK -.實作.-> CLK[Clock]
    PROXY -->|HTTP| BE[(交易服務 go-trading)]
    CAT[[能力清單 tool_catalog.go]] -.組裝時注入.-> SVC
```

### 代辦一件事的流程

```mermaid
sequenceDiagram
    participant A as 助理
    participant C as ApiToolController
    participant S as ApiToolService
    participant U as AuthenticationService
    participant P as TradingServiceProxy
    A->>C: tools/call（能力名稱＋欄位）
    C->>S: 代辦（含連線鍵與呼叫端自備的憑證）
    S->>S: 清單上有這件事嗎／必填齊了嗎
    alt 這件事要身分
        alt 呼叫端自備
            S->>S: 用自備的那一份（不替它續用）
        else 用連線保管的
            S->>U: 給我一份可用的登入憑證
            U->>U: 過期了嗎
            U-->>P: 過期 → 續用（同一份只換一次）
        end
    end
    S->>P: 送出請求
    P-->>S: 狀態＋內容
    alt 身分不被認得（401）且身分是連線保管的
        S->>U: 強制續用一次
        S->>P: 再送一次
    end
    S-->>C: 成功內容／拒絕原話／連不到／請先登入
    C-->>A: 回覆（做不成時標成錯誤）
```

---

## 6. Extensibility & Handoff Notes

- **Most likely next requirement:** 交易服務新增一個端點（或改掉一個欄位）。
- **Where it lands:** `cmd/server/tool_catalog.go` 的能力清單。
- **How to add it:** 補一個 `ApiToolDomain`：名稱、給助理看的說明、動詞、路徑樣板、欄位與各自的落點、要不要身分。**不新增 handler、不改 service、不改 controller、不改 proxy。**
- **第二個可能的變更：換一個後端或多一個後端。** 落點是 `ITradingServiceProxy`——再寫一個實作、組裝根換一行。
- **Patterns applied & why**
  - **宣告式目錄（catalog）取代 handler-per-endpoint**：五十幾件事共用同一段流程，把差異收進資料。
  - **Adapter（`TradingServiceProxy`）**：把「持續連線」與「一般請求」兩種說話方式收成同一種形狀。
  - **Single-flight（`sessionRenewalGate`）**：續用憑證只能用一次，所以並行續用必須收斂成一次。
- **Do not hardcode**
  - 交易服務的網址、請求逾時、即時更新等待上限、服務埠號——全部走設定。
  - 「哪些事要身分」寫在能力清單那一列上，**不寫成 service 裡的 if**。
  - 交易服務的拒絕訊息**原話帶回**，不在外掛翻譯或改寫。
- **Known debt / deferred**
  - 身分只活在記憶體裡，服務重啟即需重新登入。這是刻意的（外掛沒有自己的資料庫）。要改的訊號是：外掛變成多台一起跑，使用者開始抱怨重連就要重登。
  - 沒有速率限制、沒有稽核記錄。訊號是：外掛開始對外開放給本人以外的人用。
  - 只支援一種連線方式（Streamable HTTP）。要加 stdio 時落點是組裝根多掛一個 transport，domain 以下一行不動。

---

## 7. Traceability

| PRD Scenario | Fulfilled by |
| :--- | :--- |
| US-01 電子郵件與密碼對得上 | `AuthenticationService.SignIn` + `SignedInSessionDomain` + `AuthenticationController`（回覆不含憑證） |
| US-01 密碼打錯 / 簽不出登入 | `AuthenticationService.SignIn` + `TradingServiceResponseVo` 原話 |
| US-01 換一個帳號登入 | `SignedInSessionRepository` 以連線鍵覆蓋 |
| US-02 已登入代辦要身分的事 | `ApiToolService.CallApiTool` + `ApiToolDomain.RequiresSignIn` |
| US-02 未登入代辦要身分的事 | `ApiToolService` → `signInRequired` |
| US-02 未登入代辦不需要身分的事 / 未登入，建立一位使用者 | `ApiToolDomain.RequiresSignIn` 為否（後由瀏覽器登入改為全面要求授權並移除建立使用者） |
| US-03 登入還沒過期 | `SignedInSessionDomain.IsAccessTokenUsable` |
| US-03 過期但續用還有效 | `AuthenticationService.UsableAccessToken` 自動續用 |
| US-03 續用也失效 | `AuthenticationService` → `signInExpired` |
| US-03 換新登入時連不到 | `AuthenticationService` → `tradingServiceUnreachable`（**不**說成請重新登入） |
| US-03 同一份續用不會被換兩次 | `sessionRenewalGate` |
| US-04 登出 / 本來就沒登入 | `AuthenticationService.SignOut` + `SignedInSessionRepository.Clear` |
| US-05 各自的連線各自的身分 | `SessionKeyVo` + `SignedInSessionRepository` |
| US-05 沒登入的連線借不到別人的身分 | 同上 |
| US-06 自備身分 / 優先 / 已失效 | `ApiToolService` 讀 `ToolCallDto.SuppliedAccessToken`，且不替它續用 |
| US-07 一切正常 / 回溯天數超過上限 / 沒登錄過的交易標的 / 讀不屬於自己也沒上架的策略腳本 | `ApiToolService` + `TradingServiceResponseVo` 原話帶回 |
| US-07 整個連不上 | `TradingServiceProxy` → `ErrTradingServiceUnreachable` → `FailureReasonDomain` (`tradingServiceUnreachable`) |
| US-07 等待交易服務回覆逾時 | `TradingServiceProxy` (`context.DeadlineExceeded`) → `ErrTradingServiceTimedOut` → `FailureReasonDomain` (`tradingServiceTimedOut`) |
| US-08 看一眼即時更新（三種） | `TradingServiceProxy` 的等待上限收線 + `LiveUpdatePeekVo` |
| US-09 能力清單涵蓋每一件事 | `cmd/server/tool_catalog.go` 的 `apiToolCatalog` |
| US-09 每件事說得出要不要身分與要填什麼 | `ApiToolDomain.ToDefinitionDto` + `ToolInputSchemaVo` |

---

## 8. Risks & Open Decisions

- **Risks / trade-offs**
  - **能力清單是手寫的**，所以它可能與交易服務不同步。換來的是助理看得到**為它寫的說明**——自動產生的清單只會有端點路徑，助理據此挑錯工具的代價遠高於手寫一列。守門的方式是清單的涵蓋度測試（US-09）。
  - **自備身分不替它續用。** 續用憑證不在外掛手上，硬續會拿不到東西。代價是自備身分的人過期時要自己換。
  - **記憶體保管身分**：換來零維運，代價是重啟即失憶。

- **Open decisions（實作時定案）**
  - 即時更新等待上限預設 10 秒、收到第一則即回，兩者皆可設定。
  - 服務埠號預設 `8090`（避開交易服務的 `8080`）；MCP 掛在 `/mcp`。
  - 交易服務網址預設 `http://localhost:8080`，一般請求逾時預設 30 秒。

---

## 9. Hardening & Timeout Alignment Update (2026-12-04)

為消除單一後端 Host 的連線池瓶頸、逾時誤判成連不上導致的 LLM 重試風暴，以及伺服器資源保護缺口，補齊以下設計（不改動既有 Clean / Onion 分層與宣告式目錄原則）：

1. **`TradingServiceProxy` 專屬連線池與有界 Body Drain**（`internal/infrastructure/tradingservice/trading_service_proxy.go`）：
   - 以複製自 `http.DefaultTransport` 的專屬 `*http.Transport` 取代裸 `&http.Client{}`：`MaxIdleConns = 100`、`MaxIdleConnsPerHost = 64`、`IdleConnTimeout = 90s`（維持 `http.Client.Timeout = 0`，仍由每次呼叫的 `context.WithTimeout` 控制逾時）。
   - `Send`、`InspectConnectorAuthorization` 與 `peekLiveUpdates` 非 200 分支在 `Close()` 前先以有界上限（`64 KiB`）排空殘餘 `Body`（`io.Copy(io.Discard, io.LimitReader(body, 64<<10))`），確保 HTTP/1.1 Keep-Alive 連線重用，同時避免失控超大串流拖垮記憶體或頻寬。`peekLiveUpdates` 200 SSE 串流刻意不排空，收到第一則即關閉。
2. **區分逾時與連不上**（`trading_service_errors.go`、`failure_reason_domain.go`、`tool_result_dto.go`、`trading_service_proxy.go`）：
   - 新增哨兵錯誤 `ErrTradingServiceTimedOut` 與結果分類 `dto.ToolOutcomeTradingServiceTimedOut`（`tradingServiceTimedOut`）。
   - `TradingServiceProxy` 在 `context.DeadlineExceeded`（包含 `askCtx` 逾時）時包裝為 `ErrTradingServiceTimedOut`，不再包裝成 `ErrTradingServiceUnreachable`；一般網路連線／讀寫失敗維持 `ErrTradingServiceUnreachable`；`peekLiveUpdates` 等待期滿仍維持正常結果。
   - `FailureReasonDomain` 辨識 `ErrTradingServiceTimedOut` 與 `context.DeadlineExceeded`，明確回傳逾時結果，提醒呼叫端交易服務可能仍在處理中、勿直接原樣重送。
3. **能力等級等待上限對齊**（`cmd/server/config.go`、`cmd/server/tool_catalog*.go`）：
   - 保留 `TRADING_SERVICE_REQUEST_TIMEOUT_SECONDS`（預設 `30s`）供一般能力與授權確認使用。
   - 新增 `TRADING_SERVICE_LONG_REQUEST_TIMEOUT_SECONDS`（預設 `210s`），套用 `.Waiting(longRequestWaitLimit)` 於 7 件長耗時同步能力：`trading_calculate_indicator`、`trading_calculate_contract_indicator`（後端含訂單流歷史下載可達 180s）、`trading_run_strategy_bot_now`（後端單輪上限 120s）、`trading_add_to_contract_watchlist`（5 段同步抓取）、`trading_add_to_watchlist`、`trading_backfill_k_candles`、`trading_backfill_contract_k_candles`。
   - 調整 `TRADING_SERVICE_REPLAY_TIMEOUT_SECONDS` 預設值由 `120s` 提高為 `300s`，持續套用於 `trading_compare_contract_trades_with_backtest`、`trading_compare_spot_trades_with_backtest`（多標的循序每標的 90s）、`trading_get_backtest_run`、`trading_get_symbol_screening_run`。
4. **修正 MCP 伺服器 `Instructions` 重試指引**（`cmd/server/dependencies.go`）：
   - 明確區分三類失敗處置：交易服務拒絕（照原話改參數再試）、等待回覆逾時（交易服務可能仍在處理或已完成寫入，**絕不直接原樣重送**，寫入／觸發類先查狀態、重型查詢縮小範圍或稍候）、連不到交易服務（請求未送達，唯讀可稍候再試，不密集連打）。
5. **MCP HTTP 伺服器強化與取消傳遞**（`cmd/server/main.go`、`cmd/server/dependencies.go`）：
   - `http.Server` 設定 `ReadHeaderTimeout: 10s`、`IdleTimeout: 120s`，**刻意不設定全域 `WriteTimeout`**，避免切斷 Streamable HTTP SSE 與長耗時能力（210s–300s）。
   - `mcp.StreamableHTTPOptions` 啟用 `PropagateRequestCancellation: true`（與 `Stateless: true` 並存），使支援新版協定的用戶端斷線時立即取消進行中的後端代理請求。

---

## 10. Payload Slimming, Transport Compression & Response Condensation Update (2026-12-06)

為解決 `tools/list` 未壓縮高達 ~245 KiB、單發 MCP 回應以 `text/event-stream` 無壓縮傳輸，以及多項清單／序列／繪圖板回應無上限灌入 LLM Context 的效能問題，在不違反 Clean / Onion 分層與宣告式能力清單原則下新增以下設計：

1. **能力清單去重與體積預算**（`cmd/server/tool_catalog*.go`、`cmd/server/dependencies.go`）：
   - **跨工具通則進 `ServerOptions.Instructions`**：除既有帳號授權、三類錯誤區分、幣安自動下單網頁限定與助手繪圖限制外，精簡納入策略腳本用途（`usage`）與旋鈕參數種類（`parameters`）、標的篩選僅限管理員、交易日誌口述實際價／預設時間／同代號先問通則，以及大回應精簡慣例。
   - **同族群主檔＋短指向**：大型共用說明（策略機器人回傳欄位、機器人寫入與部位規則、機器人執行紀錄與自動下單細節、合約行情算式結構、訂單流 31 日／暖機上限、重演共通與合約帳戶規則）各自集中於該族群的代表能力（如 `trading_get_strategy_bot`、`trading_create_strategy_bot`、`trading_list_strategy_bot_runs`、`trading_create_strategy_script`、`trading_backtest_strategy_script`、`trading_backtest_contract_strategy_script`），其餘兄弟能力僅保留自身差異、關鍵拒收警語與一行指向，**不遺失任何領域規則與防呆警語**。
   - **體積守門測試**（`cmd/server/tool_catalog_test.go`）：釘住 `tools/list` 序列化 JSON 總大小（≤ 140 KiB）與單一工具大小上限（≤ 8 KiB），防止未來新增能力時再度回膨。
2. **`JSONResponse: true` 與 HTTP Gzip 壓縮中介層**（`cmd/server/dependencies.go`、`internal/controller/gzip_response_middleware.go`）：
   - `mcp.StreamableHTTPOptions` 啟用 `JSONResponse: true`（與 `Stateless: true`、`PropagateRequestCancellation: true` 並存），使單發 MCP 請求依規範回傳 `application/json`，讓反向代理與中介層可正常壓縮且消除 SSE 封裝負擔。
   - 新增 `controller.CompressGzip(handler http.Handler) http.Handler`，掛在 `connectorAuthorizationController.Guard(controller.CompressGzip(mcpHandler))`：
     - 依請求 `Accept-Encoding` 正確解析 `gzip`（排除 `gzip;q=0`），一律補上 `Vary: Accept-Encoding`。
     - 延遲至 `WriteHeader`／首次 `Write` 判定：遇到 `Content-Type: text/event-stream`、已有 `Content-Encoding`、`HEAD` 請求或無內文狀態碼（`1xx`、`204`、`304`）一律略過壓縮、直通寫出。
     - 啟用壓縮時移除 `Content-Length`、設 `Content-Encoding: gzip`，以 `sync.Pool` 重用 `*gzip.Writer` 減少每次請求的 deflate 配置，並實作 `http.Flusher` 與 `Unwrap() http.ResponseWriter`。
3. **重演精簡零多餘拷貝與多能力大型回應精簡**（`internal/domain/models/vo/response_condensation_kind_vo.go`、`internal/domain/models/domains/`）：
   - **`ReplayResultDomain` 最佳化**：改以內部遞迴 `condense(raw []byte) ([]byte, bool)` 直接在 `[]byte` 上處理 `inSample`／`validation`／`result` 與預估容量 `bytes.Buffer.Grow`，消除多層 `[]byte`↔`string` 拷貝與全字串比對；公開簽章與輸出格式不變。
   - **統一精簡宣告機制**：新增值物件 `vo.ResponseCondensationKind` 取代單一布林旗標，`ApiToolDomain` 保留 `CondensingReplayResults()` 並擴充 `CondensingStrategyScriptList()`、`CondensingStrategyBotRuns()`、`CondensingKCandleSeries()`、`CondensingChartDrawingBoard()`；`ApiToolDomain.Relayed` 依舊僅對 `TradingServiceSucceeded` 執行對應精簡，`ApiToolService`／`Application`／`Controller`／`Proxy` 維持單一路徑不動。
   - **四個新增精簡 Domain Model**（皆使用 `json.RawMessage` 保留精確小數、`SetEscapeHTML(false)`、遇非預期格式或未超限一律原封回傳）：
     - `StrategyScriptListResponseDomain`（`trading_list_strategy_scripts`）：針對 `{"mine":[...],"adopted":[...]}` 中非空的 `script` 欄位予以刪除，於該筆補上 `scriptOmitted: true` 與 `scriptByteLength`，並於頂層補上 `scriptSourceHint` 指向 `trading_get_strategy_script`。（`trading_browse_marketplace` 後端 `PublishedStrategyScriptDto` 本身不含 `script` 欄位，不需額外裁切。）
     - `StrategyBotRunsResponseDomain`（`trading_list_strategy_bot_runs`）：輸入為由新到舊的 JSON 陣列；筆數超過 `50` 時取前 50 筆包成 `{"runs":[...],"totalCount":N,"returnedCount":50,"truncated":true,"hint":...}` 提示帶 `symbol` 篩選；≤ 50 筆原封回傳。
     - `KCandleSeriesResponseDomain`（`trading_get_k_candle_series`、`trading_get_contract_k_candle_series`）：針對 `{"symbol":...,"interval":...,"kCandles":[...]}`（由早到晚）；超過 `200` 根時保留最新連續 200 根（完整保留每根 OHLCV 與合約 `mark*`/`index*`/`premiumIndex*` 原值與 `null`），補上 `kCandleTotalCount`、`kCandleReturnedCount`、`kCandlesTruncated: true` 與 `hint`；≤ 200 根原封回傳。
     - `ChartDrawingBoardResponseDomain`（`trading_get_chart_drawings`）：針對 `{"market":...,"symbol":...,"revision":...,"drawings":[...]}` 中 `kind == "brush"` 且 `anchors` 超過 `20` 個的繪圖，等距取樣至 20 個（頭尾必留、不解讀小數）並於該繪圖補上 `anchorTotalCount`；非奇異筆繪圖與所有繪圖中繼資料完全不動。
