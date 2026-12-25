# Design: MCP safety net

Read [BRIEF.md](BRIEF.md) first. Sources: `MCP.md` §2, §5, §7, §8 and `RULES-TOOLING.md` §2, §3.3, in
`works/2026-12-25-conventional-refactor/`. "Tried" means it was run on a scratch copy of `2d19f8f` on 2026-12-25.

## 1. Baseline

| Measure | Value | Command |
|---|---|---|
| Test functions | 395 | `go test -list . ./... \| grep -c '^Test'` |
| Coverage | 95.6% | `go test ./... -coverpkg=./...` |
| Lint findings | 64: 49 goimports, 10 bodyclose, 2 gocritic, 1 errcheck, 1 unconvert, 1 unused | golangci-lint v2.15.0 |
| `singleuse` findings | 31 | §4 |
| `tools/list` body | 78,785 bytes, sha256 `88537f0157b9510e7607d13ae133990eae6488b81461d43995bf06c95d63973d` | request in §6.2 |
| `initialize` body | 3,248 bytes, sha256 `91eacac4c6918ac0c158a05f7b89a7bc7f5d668e8b9eefc3c63feb5696116935` | request in §6.2 |

The last two are the check that the first goldens were recorded from unchanged behaviour.

## 2. Go and modules

| File | Change |
|---|---|
| `go.mod` | `go 1.27.4`, `toolchain go1.27.5` |
| | `testify` v1.9.0 → v1.12.1, `golang.org/x/sync` v0.20.0 → v0.25.0, `golang.org/x/sys` v0.41.0 → v0.51.0 (indirect) |
| | **`go-sdk` stays v1.8.0** (A1), `go.uber.org/mock` stays v0.6.0 |
| `Dockerfile` | `golang:1.26-alpine` → `golang:1.27.5-alpine` (the image exists) |
| `.dockerignore` | add `test` and `tools`: a new fixture must not invalidate the build layer |

Tried: with exactly these versions all tests pass, both wire bodies equal the baseline, `go generate ./...` changes no
mock, govulncheck reports nothing.

Do not run `go get -u ./...`: it would pull in go-sdk v1.9.1.

## 3. Lint

### 3.1 `.golangci.yml`

Cajex's file with two differences:

1. `local-prefixes`: `github.com/CodeMachine0121/go-trading-mcp`.
2. The `exclusions.rules` entry about `Marked as deprecated in cajex/` is removed, and the `gen/` comment now names
   mockgen.

The `acceptance` build tag stays. `generated: strict` already skips the mocks.

### 3.2 Findings

| Finding | Where | Fix |
|---|---|---|
| goimports, 49 files | everywhere | `golangci-lint fmt`; one commit with nothing else in it |
| bodyclose, 2 | `trading_service_proxy.go:96`, `:128` | False alarms: `drainAndClose` closes the body. `//nolint:bodyclose // closed by drainAndClose` on each line |
| bodyclose, 4 | `cmd/server/dependencies_test.go:184`, `:188`, `:251`, `:273` | The two request closures read and close the body themselves and return status, header and bytes |
| bodyclose, 4 | `connector_authorization_controller_test.go:107`, `:130`, `:158`, `:211` | The same in `callConnector` |
| errcheck, 1 | `trading_service_proxy.go:182` | `defer func() { _ = httpResponse.Body.Close() }()`. It must **not** drain: the comment above it says why |
| unconvert, 1 | `replay_result_domain.go:152` | Drop the conversion |
| gocritic, 1 | `tool_catalog_test.go:402` | `strings.Cut` with `require.True` on the marker |
| gocritic, 1 | `connector_authorization_verdict_repository_test.go:152` | `if`/`else if` → `switch` |
| unused, 1 | `tool_catalog_binance_auto_order_test.go:15` | Delete the variable |

No expected value in a test changes. errorlint has no finding here, so no error chain is touched.

## 4. `tools/singleuse`

Copy the folder from Cajex, its test included, and change:

- `main.go`: patterns `./cmd/...`, `./internal/...`, `./tools/...`; exceptions are `agreedExceptions` plus
  `baselineExceptions`.
- `exceptions.go`: `agreedExceptions` is empty. Its comment points to this file.
- `baseline.go`, new: `baselineExceptions`, the 31 below. The reason of each is the phase that removes it.
- The comment in `single_use_check.go` that names Cajex.

Tried: 31 findings, none in the tool itself.

| Folder | Functions |
|---|---|
| `cmd/server`, 19 catalogue functions | `accountApiTools`, `apiToolCatalog`, `backtestApiTools`, `backtestRunApiTools`, `binanceTradingKeyApiTools`, `chartDrawingApiTools`, `contractApiTools`, `contractBacktestApiTools`, `indicatorApiTools`, `kCandleApiTools`, `spotTradeJournalApiTools`, `strategyBotApiTools`, `strategyScriptApiTools`, `symbolScreeningApiTools`, `systemApiTools`, `telegramDeliveryApiTools`, `tradeJournalApiTools`, `tradingStrategyApiTools`, `tradingSymbolApiTools` |
| `cmd/server`, 5 others | `buildHttpHandler`, `buildHttpServer`, `buildMcpServer`, `contractTradePlanParameters`, `loadApplicationConfig` |
| `internal/controller` | `ApiToolController.handle`, `ApiToolController.toMcpTool`, `ConnectorAuthorizationController.verify`, `callerOn`, `recordAttempt` |
| `internal/domain/models/domains` | `ApiToolDomain.firstMissingRequiredName` |
| `internal/infrastructure/tradingservice` | `TradingServiceProxy.peekLiveUpdates` |

**How it only shrinks**

- The tool already fails on an exception that is no longer needed, so a fixed function must leave the list.
- A new single-use function fails, because it is not listed.
- A test holds the ceiling: `len(baselineExceptions) <= 31`. Lower it in the commit that removes entries.
- `.sdd/REVIEW.md`: an entry added to `baseline.go` is always Important. This covers swapping one entry for another,
  which the ceiling does not see.

## 5. Rules and `CLAUDE.md`

Documents only, in Traditional Chinese like the originals. Package 0C does the same for the backend. The shared files
must be **identical in both repositories**: if 0C is on `main` when this is implemented, copy its shared files and write
only the two architecture-specific ones, `CLAUDE.md` and `REVIEW.md` here. If not, write them as below and tell the
lead, so 0C can copy them.

### 5.1 Shared files

| File | Cajex text, plus |
|---|---|
| `README.md` | Drop the note about a desktop front end |
| `architecture.md` | Example `AgentDomain` → `KCandleDomain`; the `CloseBoard` example → a neutral one |
| `naming.md` | Examples `Agent`, `IWorktreeProxy`, `ISqliteAgentRepository` → `KCandle`, `IMarketDataProxy` (`BinanceMarketDataProxy`, `FugleMarketDataProxy`), `IPostgresKCandleRepository`; drop the `IWorktreeManager` history line |
| `code-style.md` | Keep the money rule (exact decimals). Text for people: the project's architecture file decides the language. Delete the bullets on `utilities/plural` and `utilities/terminaltext`; domain words follow `.sdd/UL-MAP.md` |
| `refactoring.md` | Delete "2026-12-24 整個專案依此重構過一次", the proto paragraph and `docs/cli.md`; external names are those the architecture file lists |
| `persistence.md`, `background-jobs.md`, `testing.md` | Cajex text; job examples and flags → environment variables; run records shortened, without `noData` |

### 5.2 `architecture/go-package-by-feature.md`

Cajex's sections "角色", "介面" and the call chain, with `Register(server *mcp.Server, deps Deps)` for
`Register(mux, Deps)` and go-sdk types for proto types. "TUI 的分工" is dropped.

**It opens with this notice**, because the code has not moved:

> 本檔描述的是**目標**結構，程式碼還沒搬。`internal/{application,controller,domain}` 與 `cmd/server/tool_catalog*.go`
> 是搬移前的分層結構：在裡面修改時維持現有的放法與後綴，不要在舊資料夾裡先建立新結構。命名、寫法、測試斷言與
> 重構規則**現在就適用**於所有新寫的程式碼。每搬完一個 feature，就從這段刪掉它。

Tree (18 packages, `MCP.md` §2.1):

```text
go-trading-mcp/
├── cmd/server/
│   ├── main.go                 進入點與有序關機
│   ├── server_settings.go      環境變數 → 設定
│   ├── dependencies.go         組裝根：registerFeatures()，一個 feature 一行
│   └── instructions.go         系統說明（三個以上 feature 共用的規則）
├── internal/
│   ├── apitool/                引擎：宣告一個能力、組出請求、轉交回答
│   ├── authorization/          確認外掛授權、授權說明的端點、記住的結果
│   ├── health/                 外掛自己的 GET /health 與 trading_health
│   ├── account/                目前的使用者、改密碼
│   ├── marketdata/             現貨 K 線、交易標的、觀察清單
│   ├── contractmarketdata/     合約 K 線、資金費率、持倉統計、保證金級距
│   ├── indicator/              指標計算
│   ├── strategyscript/         策略腳本與市集
│   ├── tradingstrategy/        交易策略
│   ├── backtest/               回測、參數掃描、滾動驗證、回測輪次
│   ├── strategybot/            策略機器人與執行紀錄
│   ├── telegramdelivery/       Telegram 推送設定
│   ├── binancetradingkey/      幣安交易金鑰的狀態
│   ├── contracttrade/          合約交易日誌
│   ├── spottrade/              現貨交易日誌
│   ├── tradejournal/           兩本日誌共用的費率與標籤
│   ├── symbolscreening/        標的篩選
│   ├── chartdrawing/           圖表畫線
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

Differences table:

| 共用規則 | 本架構改成 |
| :--- | :--- |
| 介面集中在 `domain/interface/`、一介面一檔 | 介面放在消費它的 feature 的 `repository.go` |
| `Application` / `Controller` 後綴 | `UseCase` / `Handler` |
| 檔名對齊主型別 | feature 內用角色當檔名 |
| `Request` 是 HTTP endpoint 的 body | 輸入 schema 由能力的宣告產生，不另立 `Request`；**不用**會自動產生 schema 的 `mcp.AddTool` 泛型函式 |
| 一個 feature 自帶 entity 與資料表 | 沒有資料庫也沒有 entity；`Repository` 只用於行程內的短暫記憶 |
| 每個 feature 都有 UseCase | 只宣告能力的 feature 只有 `delivery.go` 與它的測試 |
| 跨 feature 一律經過消費端介面 | feature 可以直接收 `*apitool.Handler`（引擎只有一種實作） |
| 給人看的文字用英文 | 能力說明、回覆與日誌訊息用繁體中文；交易服務的回答原文照轉 |
| 對外名稱指 CLI 參數、proto | 對外名稱是能力名稱、輸入 schema、外掛加進回答的欄位、環境變數、HTTP 路徑與標頭、日誌鍵 |
| 金額用精確小數 | 不計算金額；數字以原文轉交，不經過 `float64` |
| mock 用 testify/mock | 搬移期間沿用 gomock，Phase 7 一次換掉 |

### 5.3 The other documents

- **`testing/go-package-by-feature.md`**: Cajex's text, with these changes. SQLite, git, daemon and `testshards` are
  removed. The backend is an external service, so an `httptest` server stands in for it. Goldens follow §6.
  `tests/` folders stay until their package moves.
- **`CLAUDE.md`**: Cajex's shape. Must-read list, situation table without the TUI, SQLite and daemon rows but with "加或改一個能力"
  and "golden 測試失敗", the ten non-negotiables with rule 8 saying gomock until Phase 7, process tiers, roles, and test
  commands (§8). `PLAYBOOK.md` is not adopted; merging follows the Phase 0 brief.
- **`.sdd/REVIEW.md`**: paths stay, since no code moves. Changes:
  - Fail conditions: a changed golden or fixture without a stated external change; an entry added to `baseline.go`.
  - Do not report: golangci-lint replaces `gofmt`.
  - Sensitive paths: add `.golangci.yml`, `tools/singleuse/baseline.go`, `test/acceptance/testdata/**`.
  - Ignore paths for the **size count only**: `test/acceptance/testdata/**`. Reviewers still see its diff.
- **`README.md`**: only the command table.

## 6. Goldens, fixtures and acceptance tests

```text
test/acceptance/                         all files: //go:build acceptance
├── main_test.go                         TestMain builds ./cmd/server once into a temporary folder
├── connector_harness_test.go            starts the program, waits for /health, stops it in t.Cleanup
├── backend_stand_in_test.go             httptest server: introspection, route → answer, records requests
├── golden_test.go                       the byte comparison and -update
├── catalogue_golden_test.go             tools/list, initialize, requests
├── condenser_golden_test.go             one case per answer
├── backend_fixture_test.go              what the fixtures themselves must show (§6.4)
├── connector_test.go                    the scenarios of §6.5
└── testdata/
    ├── backend/*.json                   recorded answers, untouched bytes
    ├── backend/manifest.json            per file: route, request body, backend commit, GOARCH
    ├── edge/*.json                      small hand-written answers
    └── golden/{catalogue,condenser}/    expected bytes
```

`package main` cannot be imported, so the tests **start the real program**, as Cajex does. It gets a clean
environment and an empty working folder: `godotenv.Load()` would otherwise read a developer's `.env`. The harness takes
a free port and tries another when the program cannot bind it. On failure it logs the program's output.

### 6.1 Recording real answers

`tools/backendanswers` is a Go command:

```bash
go run ./tools/backendanswers -backend ../go-trading -commit 4065d8e          # record
go run ./tools/backendanswers -backend ../go-trading -commit <newer> -check   # compare only
```

1. `git archive <commit>` of the backend into a temporary folder; build `cmd/server` and `cmd/migrate`. The checkout is
   only read, and its `.env` is not in the archive.
2. Start its own `postgres:17-alpine` container on a free port; migrate.
3. Seed with SQL through `docker exec psql`: one-minute candles from a fixed formula and fixed dates, one contract with
   its specification, bot runs, a drawing board.
4. Start the backend with every market, Telegram and exchange address, **the two stream addresses included**, set to a
   closed local port.
5. Register a made-up user, enable it by SQL, sign in, create scripts, submit, `GET …?waitSeconds=45`, write the body
   bytes as received.
6. Stop its own program and container, also after a failure.

**Tried** with a throwaway prototype of steps 1 to 5: two users recorded side by side gave 13 of 13 answers equal after
masking ids and times. The 13 are spot, split, contract, Smart DCA, portfolio, portfolio with Smart DCA, three sweeps,
walk-forward, both candle series and the script list. **Not tried:** bot runs, drawing boards, screening runs, adopted
scripts, more than 100 trades, and the queued, running and failed states. When one of these cannot be recorded, write the file by hand under
`edge/` and say so in the pull request; never put it under `backend/`.

- Stored files are never masked or formatted. `-check` masks only `id`, `strategyScriptId`, `tradingStrategyId`,
  `submittedAt`, `startedAt`, `finishedAt`, `createdAt` and `updatedAt`, on both sides, then compares bytes.
- `-check` refuses to run on another `GOARCH` than the manifest names: arm64 fuses multiply and add, so the last digits
  of a ratio can differ from amd64.
- **When to run `-check`:** before merging each backend PR that touches a DTO, a controller or a JSON tag. A fixture
  alone cannot notice a backend change; this command does.
- A sweep's figures and trades are nonsense as trading results. Only their shape matters.

Tip from the prototype: a script asking for `LookbackCount("n")` gets exactly `n` candles. Waiting for `n+1` never
trades.

### 6.2 Recording and comparing bytes

- One helper: `assertGolden(t, "condenser/backtest_spot.json", actual []byte)`.
- It compares with `bytes.Equal`. No `JSONEq`, no re-encoding, no trimming, no added line break.
- On a difference it prints both lengths, the offset of the first differing byte and 80 bytes around it from each side.
  For `tools/list` it also names the tools that were added, removed or changed.
- `.gitattributes`: `test/acceptance/testdata/** -text`, so git never converts line endings.
- A golden or fixture file that no case uses fails the suite, so a deleted case cannot leave its file behind.

| Golden | What is compared |
|---|---|
| `catalogue/tools_list.json` | The HTTP body, with `Accept-Encoding: identity`. A second request with gzip must unpack to the same bytes |
| `catalogue/initialize.json` | The HTTP body |
| `catalogue/requests.txt` | One line per tool, by name: method, path, sorted query, body, `Accept`, `Content-Type` |
| `condenser/*.json` | The text of `result.content[0]`, so the file is the JSON the assistant reads |
| `condenser/envelope.json` | One whole HTTP body, to pin the envelope around the text |

Fixed requests, sent with `Accept: application/json, text/event-stream`:

```json
{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}
{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"t","version":"1"}}}
```

`requests.txt` fills each parameter from its listed type: `"text"`, `1`, `true`, `{"a":1}`, `[1]`. The live tools get one
`data:` line back. Wait limits are not visible there; the existing wait-limit tests keep guarding them.

**Changing a golden on purpose**

1. `go test -tags acceptance ./test/acceptance -run Golden -update`. With `CI` set, `-update` is refused.
2. Read the diff of every file.
3. Commit the goldens together with the change that causes them. The message says what an assistant now sees.

In a refactoring commit a golden never changes. If one does, the code is wrong.

### 6.3 Condenser cases

Every case is one tool call through the program, with the stand-in answering from a file.

| Condenser (tool) | From the real backend | Hand-written edges |
|---|---|---|
| Backtest (`trading_get_backtest_run`) | spot; split; contract; more than 100 trades; Smart DCA; portfolio; portfolio with Smart DCA; queued; running; failed | exactly 200 and 201 curve points; 100 and 101 trades, deposits, orders; `<`, `>`, `&` in a name; spaces between tokens; not JSON; a list; `"result":null` |
| Parameter sweep (same tool) | one axis; two axes; contract split into two parts; a failed cell | cells in another order; one cell missing; three axes; a figure only some cells have; a nested object in a summary |
| Walk-forward (same tool) | several windows | a window with nothing to choose; a window with a failure text; both figures `null`; no axis |
| Spot and contract candles (`trading_get_k_candle_series`, `trading_get_contract_k_candle_series`) | 360 hourly candles each | 200 and 201 candles; no `kCandles` |
| Strategy scripts (`trading_list_strategy_scripts`) | own and adopted scripts | empty source; source with multi-byte text (the length is in bytes) |
| Bot runs (`trading_list_strategy_bot_runs`) | more than 50 runs of two symbols | 50 and 51 runs |
| Drawing board (`trading_get_chart_drawings`) | a brush with more than 20 anchors beside a line | 20 and 21 anchors |
| Reading hints without a condenser | one bot (`trading_get_strategy_bot`); a finished screening run (`trading_get_symbol_screening_run`) | a running bot still gets its hint; a queued screening run gets none |
| Any | a refusal passes through word for word | an empty 200 |

Prototype results as a cross-check: `spot` 76 KB → 21 KB, two-axis sweep 5.8 KB → 3.9 KB, walk-forward 8.0 KB → 2.5 KB;
every curve had 984 points and `equityCurvePointTotalCount` said so.

Keep `testdata/backend` under 1.5 MB. The contract series alone is 172 KB.

### 6.4 The three traps of `MCP.md` §5.3

Two checks guard each: one on the fixture, which fails when a re-recorded backend differs, and one golden.

**1. `twr` and `symbolResults` are absent, not `null`.** The test looks at the raw keys of `result`:

| Fixture | `twr` | `symbolResults` | `summary.liquidationExitCount` |
|---|---|---|---|
| spot, split | absent | absent | absent |
| contract | absent | absent | present |
| Smart DCA | present | absent | absent |
| portfolio | absent | present | absent |
| portfolio with Smart DCA | present | present | absent |

Two edges pin today's reading of `"twr":null` and `"symbolResults":null`: they get the Smart DCA and the portfolio hint.
Their case names say this is a trap, not a wish.

**2. Field order of a summary.** The tables of a sweep follow it. The test reads the scalar names of the first summary
in order and compares them with a list:

- Spot, 21: `profitFactor, expectancy, averageHoldingSeconds, maximumConsecutiveLossCount, costToGrossProfitRatio,
  sharpeRatio, sortinoRatio, calmarRatio, buyAndHoldTotalReturnRate, buyAndHoldMaximumDrawdown, excessReturn,
  initialCapital, finalEquity, totalReturnRate, maximumDrawdown, winRate, positionOpenCount, stopLossExitCount,
  takeProfitExitCount, totalTransactionCost, conflictedCandleCount`
- Contract, 28: the same up to `takeProfitExitCount`, then `liquidationExitCount, totalTransactionCost, totalFundingFee,
  longTradeCount, longWinRate, shortTradeCount, shortWinRate, blockedOpeningCount, conflictedCandleCount`

**3. Order of sweep cells.** The first axis goes down, the second across. For axes `[2,5]` and `[2,3,5]` the recorded
cells are `(2,2) (2,3) (2,5) (5,2) (5,3) (5,5)`. The test derives the expected order from the axes. The edge with two
cells swapped must come back untouched and without a hint.

### 6.5 First acceptance tests

| Scenario | Expected |
|---|---|
| List the tools | 114, over HTTP |
| Call one tool | The backend sees the method, path, query and `Bearer` token; the assistant sees the answer |
| The backend refuses (400) | Its words unchanged, `isError: true` |
| The backend answers 401 to a call | The "reconnect" text, not the backend's words |
| The backend is too slow (limit 1 s) | "等待交易服務回覆逾時"; the backend saw one request |
| The backend is not there | "連不到交易服務" |
| Live peek, one event, connection left open | The first event, while the stand-in still holds the line |
| Live peek, silence (limit 1 s) | The "沒有收到任何即時更新" text, not an error |
| No token; a token for another service | HTTP 401 and the exact `WWW-Authenticate` value |
| Metadata at both addresses | The same body |
| `/health` with the backend down | `{"status":"Healthy"}` |
| SIGTERM during a call | The call is answered, then the program ends with code 0 |

Existing tests stay where they are; `dependencies_test.go` moves in Phase 2.

## 7. A repeated tool name

Today `NewApiToolService` puts the tools into a map, so the second of two equal names wins silently. The hand-written
list of 114 names is a set too and cannot notice it. The SDK also replaces.

- `NewApiToolService` panics with `api tool "<name>" is declared twice` when the name is already in the map. This is
  the first place that sees the whole catalogue.
- Test in `internal/application/tests`: two tools with one name panic with that text; different names do not.
- The catalogue has no repeated name today, so nothing changes at run time.
- In MCP wave 2 the check moves into `apitool.Handler.Register`, where it must also notice a name registered by
  **another feature**. That stays a requirement of wave 2.

## 8. CI and Makefile

`verify` is split into parallel jobs. `publish` needs all of them; `publish`, `prune` and `deploy` otherwise stay as
they are.

| Job | Steps |
|---|---|
| `static` | the compiler equals the one in the Dockerfile; build; vet, also with `-tags acceptance`; golangci-lint v2.15.0 (replaces `gofmt`); `go run ./tools/singleuse`; mocks are fresh (`go generate ./...`, then `git diff --exit-code` on the whole repository); govulncheck v1.10.0 |
| `test` | matrix: `go test ./...`; `go test -race ./...` |
| `acceptance` | `go test -tags acceptance ./test/acceptance -count=1`, then `git diff --exit-code` |

- Every job gets `timeout-minutes`: 15, and 10 for `prune` and `deploy`.
- Compiler check: `go env GOVERSION` must equal the version in the `FROM golang:` line. `setup-go` may otherwise settle
  for the `go` line and ignore `toolchain`.
- Pinned commits, resolved on 2026-12-25:

| Action | Commit |
|---|---|
| `actions/checkout` v5 | `fbc6f3992d24b796d5a048ff273f7fcc4a7b6c09` |
| `actions/setup-go` v6 | `924ae3a1cded613372ab5595356fb5720e22ba16` |
| `docker/setup-buildx-action` v3 | `8d2750c68a42422c14e847fe6c8ac0403b4cbd6f` |
| `docker/login-action` v3 | `c94ce9fb468520275223c153574b00df6fe4bcc9` |
| `docker/metadata-action` v5 | `c299e40c65443455700f0fdfc63efafe5b349051` |
| `docker/build-push-action` v6 | `10e90e3645eae34f1e60eeb005ba3a3d33f178e8` |
| `actions/delete-package-versions` v5 | `e5bc658cc4c965c472efe991f8beea3981499c55` |
| `golangci/golangci-lint-action` v9.3.0 (new, as Cajex) | `ba0d7d2ec06a0ea1cb5fa41b2e4a3ab91d21278a` |

Makefile: `test` gets `-race`; new targets `lint`, `singleuse`, `acceptance`; `mock` stays with gomock.

## 9. Commit plan

One pull request. Each commit passes `go build ./... && go vet ./... && go test ./...`, and the
acceptance tests. Author and committer as in the Phase 0 brief, no trailer.

| # | Commit | Content |
|---|---|---|
| 1 | `test(acceptance): drive the built server against a backend stand-in` | Harness, two scenarios (health, list) |
| 2 | `test(acceptance): pin tools/list and initialize byte for byte` | `assertGolden`, `.gitattributes`; hashes equal §1 |
| 3 | `test(acceptance): pin the request each tool sends` | `requests.txt` |
| 4 | `test: record answers from the real trading service` | `tools/backendanswers` |
| 5 | `test(acceptance): add the recorded backend answers` | `testdata/backend`, §6.4 fixture checks |
| 6 | `test(acceptance): pin every condensed answer byte for byte` | §6.3 |
| 7 | `test(acceptance): cover refusals, timeouts, live peeks and authorization` | §6.5 |
| 8 | `build: move to Go 1.27.5` | `go.mod`, Dockerfile, `.dockerignore` |
| 9 | `build: upgrade testify, x/sync and x/sys` | |
| 10 | `style: group imports with goimports` | Only imports; `.golangci.yml` |
| 11–15 | `test:` / `refactor:` | bodyclose in tests; bodyclose and errcheck in the proxy; unconvert; gocritic; unused |
| 16 | `fix(api-tool): refuse a tool name declared twice` | §7 |
| 17 | `build: check for private functions used once` | §4 |
| 18 | `ci: run lint, singleuse, govulncheck and the acceptance tests` | §8 |
| 19 | `ci: pin actions to commits and limit job time` | |
| 20–22 | `docs(rules):` / `docs:` | Shared rules; architecture and testing files; `CLAUDE.md`, `REVIEW.md`, README commands |

**The goldens come first**, recorded with today's Go, modules and code. Commits 8 to 19 are then checked by them.
Commit 1 to 7 must not touch a file outside `test/`, `tools/`, `.gitattributes` and the Makefile.

## 10. Done when

| Check | Expected |
|---|---|
| `git diff --stat <commit 7>..HEAD -- test/acceptance/testdata` | Empty: no golden moved with the toolchain, lint or guard |
| sha256 of the two catalogue goldens | As in §1 |
| `go test ./...` and `go test -race ./...` | Green; the 395 test functions of today plus the new ones, none removed |
| `go test -tags acceptance ./test/acceptance -count=3` | Green three times |
| `golangci-lint run` | 0 issues |
| `go run ./tools/singleuse` | Exit 0; 31 entries in the baseline |
| govulncheck | No vulnerabilities |
| `go run ./tools/backendanswers … -commit 4065d8e -check` | All equal, on the recording machine's `GOARCH` |
| `docker build .` | Builds; the image answers `/health` |
| `go version -m` of that binary | go1.27.5 |

Prove once, by hand, that the guards can fail. Undo each change and list the results in the pull request:

| Break | Must fail |
|---|---|
| One character in a tool description | `tools_list` |
| `RequestVerbReplace` → `RequestVerbSubmit` on one tool | `requests` |
| `SetEscapeHTML(true)` in one condenser | its goldens |
| Curve limit 200 → 199 | the backtest goldens |
| Swap two fields of `BacktestSummaryDto` in a scratch copy of the backend | `-check` |
| Declare one tool twice | the program does not start |
| Add a private function used once | `singleuse` |

## 11. For the lead

1. **go-sdk v1.9.1** changes the 401 header (A1). Take it later as a change of its own.
2. **Merge this before the backend moves any DTO** (`MCP.md` §8), and run `-check` before each backend wave that
   touches one.
3. **0C and 0D share eight rule files.** Whichever merges second copies the first (§5).
4. Merging to `main` deploys. This package ships a new Go version to production; check `/health` and one tool call
   after the deploy.
