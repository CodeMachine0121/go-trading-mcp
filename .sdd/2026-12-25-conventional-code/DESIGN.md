# Design: Conventional Code

Read [BRIEF.md](BRIEF.md) first. Findings F1–F12 and T1–T9 and the full list of tools are in `MCP.md`, in
`works/2026-12-25-conventional-refactor/`. Where this file differs from it, this one holds.
"Tried" means it was run on a scratch copy of `c751ce0` on 2026-12-25.

## 1. Target

### 1.1 Tree

```text
cmd/server/
├── main.go                 start and ordered shutdown
├── server_settings.go      environment → settings
├── instructions.go         the server instructions
└── dependencies.go         composition root: newConnector(), registerFeatures()
internal/
├── apitool/                engine: declare a tool, build its request, relay the answer
├── connectorauthorization/ guard, metadata, remembered verdicts
├── domainerror/            errors more than one package recognises
├── health/                 GET /health of the connector, and trading_health
├── user/  kcandle/  contractkcandle/  contractmarketdata/  tradingsymbol/  watchlist/
├── indicator/  strategyscript/  tradingstrategy/  backtest/  strategybot/  symbolscreening/
├── chartdrawing/  tradejournal/  telegramdelivery/  binancetradingkey/
├── utilities/rawjson/      raw JSON lists and objects, copied without decoding figures
├── utilities/httpgzip/     gzip response middleware
└── infrastructure/
    ├── tradingservice/     TradingServiceProxy: the only code that calls the trading service
    └── memory/             ConnectorAuthorizationVerdictRepository
test/acceptance/  tools/backendanswers/  tools/singleuse/      as today
```

### 1.2 Features, with the trading service's names

| Package | Tools | Files besides `delivery.go` | Trading service | In `MCP.md` |
|---|---|---|---|---|
| `apitool` | 0 | `domain.go`, `tool_arguments_domain.go`, `reading_hint_domain.go`, `failure_reason_domain.go`, `vo.go`, `dto.go`, `repository.go`, `usecase.go` | – | same |
| `connectorauthorization` | 0 | `domain.go`, `dto.go`, `vo.go`, `repository.go`, `usecase.go`, `verdict_inspections.go` | same | `authorization` |
| `health` | 1 | – | – | same |
| `user` | 2 | – | same | `account` |
| `kcandle` | 10 | `domain.go` | same | `marketdata` |
| `contractkcandle` | 10 | – | same | `contractmarketdata` |
| `contractmarketdata` | 3 | – | same: funding, position statistics, margin tiers | `contractmarketdata` |
| `tradingsymbol` | 2 | – | same | both market packages |
| `watchlist` | 4 | – | same | both market packages |
| `indicator` | 2 | – | same | same |
| `chartdrawing` | 3 | `domain.go` | same | same |
| `strategyscript` | 10 | `domain.go` | same, with the marketplace | same |
| `tradingstrategy` | 5 | – | same | same |
| `backtest` | 7 | `domain.go`, `record_list_domain.go`, `parameter_sweep_domain.go`, `walk_forward_validation_domain.go`, `reading_hint_domain.go` | same | same |
| `strategybot` | 9 | `domain.go` | same | same |
| `symbolscreening` | 9 | – | same | same |
| `tradejournal` | 32 | `contract_trade_delivery.go`, `spot_trade_delivery.go` | same: one journal, both kinds | three packages |
| `telegramdelivery` | 4 | – | same | same |
| `binancetradingkey` | 1 | – | same | same |

Sum: 114. A package that declares tools has no use case. Mocks (`repository_mock.go`) exist in `apitool` and
`connectorauthorization` only.

### 1.3 Imports allowed

```text
cmd/server → every package
infrastructure/tradingservice → apitool, connectorauthorization, domainerror
infrastructure/memory         → connectorauthorization
feature                       → apitool, utilities
apitool, connectorauthorization → domainerror, utilities
domainerror, utilities        → nothing of ours
```

No feature imports another feature. The one rule two share, shortening a candle series, belongs to `kcandle`;
`contractkcandle` receives it through its `Deps` from the composition root.

### 1.4 How a tool is declared

```go
// internal/watchlist/delivery.go
var tools = []apitool.APIToolVo{
	{
		Name: "trading_add_to_watchlist", Description: "…",
		Verb: apitool.RequestVerbSubmit, Path: "/watchlist", WaitTier: apitool.WaitTierLong,
		Parameters: []apitool.ToolParameterVo{
			apitool.NewRequiredBodyParameterVo("symbol", apitool.ToolParameterKindString, "…"),
		},
	},
}

// Deps is what the composition root hands over.
type Deps struct {
	ToolHandler *apitool.Handler
}

// Register offers the tools of the watchlists on the server.
func Register(server *mcp.Server, deps Deps) {
	deps.ToolHandler.Register(server, tools...)
}
```

| Field of `APIToolVo` | Replaces |
|---|---|
| `Name`, `Description`, `Verb`, `Path`, `Parameters` | the constructor's five arguments |
| `WaitTier`: `Usual` (zero value), `Long`, `Backtest`, `LiveUpdate` | `Waiting(limit)`, `Watching(limit)` |
| `Condense func(content string) string`; `nil` hands the answer on untouched | `CondensingXxx()`, `ResponseCondensationKind` and the switch in `Relayed` |
| `ReadingHint ReadingHintVo{Text, RecognisedByField, NeedsFinishedRun}` | `ExplainedBy`, `ExplainedOnceFinishedBy` |

- `apitool.NewAPIToolUseCase(proxy, WaitLimitsVo{Long, Backtest, LiveUpdate})` turns a tier into a duration.
- `apitool.Handler.Register(server, tools...)` is called once per feature. The use case remembers every name, so a name
  **another feature** already used is noticed too (required by Phase 0, §7). It panics at start, as today.
- Declaring ends before the server listens; after that the names are only read. This is written on the method.
- The raw `server.AddTool` stays. The generic `mcp.AddTool` would generate other schemas and refusals.
- Tables are package variables that nothing changes. Shared parameter lists are combined with `slices.Concat`, never
  `append`, which could write into a shared array.
- `health` and `connectorauthorization` also take the mux.

### 1.5 Interfaces

| Interface | Consumer file | Method | Implemented by |
|---|---|---|---|
| `IToolRequestProxy` | `apitool/repository.go` | `Send` | `TradingServiceProxy` |
| `IConnectorAuthorizationProxy` | `connectorauthorization/repository.go` | `Inspect` | `TradingServiceProxy` |
| `IConnectorAuthorizationVerdictRepository` | `connectorauthorization/repository.go` | `Find`, `Save` | `memory.ConnectorAuthorizationVerdictRepository` |

`ITradingServiceProxy`, `IClock` and `Clock` go away; time is a `now func() time.Time` given to the constructor (D8).

## 2. Every file and its target

### 2.1 Production code and mocks

`models` is `internal/domain/models`. W is the wave in which the file leaves its place.

| Current file | Target | W |
|---|---|---|
| `cmd/server/main.go` | stays; `buildHttpServer` becomes part of `newConnector` | 3c |
| `cmd/server/config.go` | `cmd/server/server_settings.go`, `serverSettings` | 4 |
| `cmd/server/dependencies.go` | stays; instructions → `instructions.go`; `/health` → `health/delivery.go` | 3a, 3c |
| `cmd/server/tool_catalog.go` | parameter constructors → `apitool/vo.go`; `kCandlePriceParameters` → `kcandle`; script parameters → `strategyscript`; `backtestParameters` → `backtest`; `systemApiTools` → `health`; `accountApiTools` → `user`; `apiToolCatalog` → `registerFeatures` | 2–3c |
| `cmd/server/tool_catalog_market.go` | `kcandle`, `tradingsymbol`, `watchlist`, `indicator` | 3a |
| `cmd/server/tool_catalog_contract.go` | `contractkcandle`, `contractmarketdata`, `tradingsymbol`, `watchlist` | 3a |
| `cmd/server/tool_catalog_chart_drawing.go` | `chartdrawing` | 3a |
| `cmd/server/tool_catalog_strategy.go` | `strategyscript`, `tradingstrategy`, `backtest` | 3b |
| `cmd/server/tool_catalog_automation.go` | `strategybot`; Telegram → `telegramdelivery` | 3b, 3c |
| `cmd/server/tool_catalog_symbol_screening.go` | `symbolscreening` | 3b |
| `cmd/server/tool_catalog_trade_journal.go` | `tradejournal/contract_trade_delivery.go`; fee rates and tags → `tradejournal/delivery.go` | 3c |
| `cmd/server/tool_catalog_spot_trade_journal.go` | `tradejournal/spot_trade_delivery.go` | 3c |
| `cmd/server/tool_catalog_binance_trading_key.go` | `binancetradingkey` | 3c |
| `internal/application/*.go` (2) | deleted: they only forward | 2 |
| `internal/controller/{api_tool_controller,assistant_reply,attempt_record,mcp_caller}.go` | `apitool/delivery.go` | 2 |
| `internal/controller/connector_authorization_controller.go` | `connectorauthorization/delivery.go` | 2 |
| `internal/controller/gzip_response_middleware.go` | `utilities/httpgzip/middleware.go` | 2 |
| `internal/domain/interface/i_clock.go`, `internal/infrastructure/clock/clock.go` | deleted | 2 |
| `internal/domain/interface/i_trading_service_proxy.go` | split: `apitool/repository.go`, `connectorauthorization/repository.go` | 2 |
| `internal/domain/interface/i_connector_authorization_verdict_repository.go` | `connectorauthorization/repository.go` | 2 |
| `internal/domain/interface/mocks/*` (3) | `repository_mock.go` of the two consumers by mockgen (W2), by mockery (W6); the clock mock is deleted | 2, 6 |
| `internal/domain/service/api_tool_service.go` | `apitool/usecase.go` | 2 |
| `internal/domain/service/connector_authorization_service.go` | `connectorauthorization/usecase.go`, `verdict_inspections.go` | 2 |
| `models/domains/api_tool_domain.go` | `apitool/domain.go` | 2 |
| `models/domains/{tool_arguments,failure_reason,reading_hint}_domain.go` | `apitool/`, same names; inserting text → `utilities/rawjson` | 1, 2 |
| `models/domains/trading_service_errors.go` | `domainerror/domainerror.go` | 2 |
| `models/domains/connector_authorization_errors.go` | `ErrConnectorAuthorizationRejected` → `connectorauthorization/domain.go`; `ErrReconnectRequired` → `apitool/failure_reason_domain.go` | 2 |
| `models/domains/connector_authorization_domain.go` | `connectorauthorization/domain.go` | 2 |
| `models/domains/k_candle_series_response_domain.go` | `kcandle/domain.go` | 3a |
| `models/domains/chart_drawing_board_response_domain.go` | `chartdrawing/domain.go` | 3a |
| `models/domains/strategy_script_list_response_domain.go` | `strategyscript/domain.go` | 3b |
| `models/domains/strategy_bot_runs_response_domain.go` | `strategybot/domain.go` | 3b |
| `models/domains/replay_result_domain.go` | `backtest/domain.go`, `backtest/record_list_domain.go` | 1, 3b |
| `models/domains/replay_reading_hint_domain.go` | `backtest/reading_hint_domain.go` | 3b |
| `models/domains/{parameter_sweep,walk_forward_validation}_result_domain.go` | `backtest/{parameter_sweep,walk_forward_validation}_domain.go` | 3b |
| `models/dto/tool_*.go` (3) | `apitool/dto.go`; `ToolDefinitionDto` is deleted once `APIToolVo` is what gets listed | 2 |
| `models/dto/connector_authorization_dto.go` | `connectorauthorization/dto.go` | 2 |
| `models/vo/{request_verb,tool_parameter,trading_service_request,trading_service_response}_vo.go` | `apitool/vo.go` | 2 |
| `models/vo/response_condensation_kind_vo.go` | deleted, replaced by `Condense` | 1 |
| `models/vo/connector_authorization_inspection_vo.go` | `connectorauthorization/vo.go` | 2 |
| `internal/infrastructure/persistence/connector_authorization_verdict_repository.go` | `infrastructure/memory/`, same name | 2 |
| `internal/infrastructure/tradingservice/*.go` (2; 3 with `live_answer.go` of wave 1) | stay | – |

### 2.2 Tests

T is the number of test functions on `c751ce0`. `…x` is `cmd/server/tool_catalog_x_test.go`.

| Current file | T | Target | W |
|---|---|---|---|
| `internal/domain/models/domains/tests/` (13 files) | 67 | beside the domain file each one tests, same package | with it |
| `internal/application/tests/` | 18 | `apitool/usecase_test.go`, `connectorauthorization/usecase_test.go`; the 3 replay tests → `backtest` in W3b | 2, 3b |
| `internal/controller/tests/` | 24 | `apitool/delivery_test.go`, `connectorauthorization/delivery_test.go`, `utilities/httpgzip/middleware_test.go` | 2 |
| `internal/infrastructure/persistence/tests/` | 7 | `infrastructure/memory/` | 2 |
| `internal/infrastructure/tradingservice/tests/` | 22 | `infrastructure/tradingservice/` | 2 |
| `cmd/server/config_test.go` | 6 | `cmd/server/server_settings_test.go` | 4 |
| `cmd/server/dependencies_test.go` | 10 | stays; instruction tests → `instructions_test.go`. What an acceptance test already proves stays here too | 6 |
| `cmd/server/tool_catalog_test.go` | 31 | whole-catalogue tests stay; the others → `backtest`, `strategybot`, `tradingstrategy`, `strategyscript`, `user` | 6 |
| `…budget`, `…reading_hint` | 1, 3 | stay: whole catalogue | – |
| `…backtest_run`, `…parameter_sweep`, `…walk_forward_validation`, `…smart_dca_portfolio` | 7, 4, 4, 8 | `backtest` | 6 |
| `…contract_backtest` | 14 | `backtest`; 2 → `tradingstrategy` | 6 |
| `…short_term_replay` | 12 | `backtest`; waiting and condensing over all tools stay | 6 |
| `…auto_order_limit_entry`, `…capital_allocation`, `…contract_bot_run_details`, `…contract_strategy_bot`, `…multi_symbol_strategy_bot` | 7, 6, 5, 10, 11 | `strategybot`; strategies → `tradingstrategy`; the watchlist warnings → `watchlist` | 6 |
| `…bot_trading_direction` | 11 | `strategybot`; 1 each → `tradingstrategy`, `symbolscreening` | 6 |
| `…binance_auto_order` | 7 | `strategybot`, `binancetradingkey`; "no tool …" tests stay | 6 |
| `…contract` | 12 | `contractkcandle`, `contractmarketdata`, `watchlist`; the spot/contract separation stays | 6 |
| `…contract_live_peek`, `…market_history_sync` | 4, 1 | `contractkcandle`, `kcandle` | 6 |
| `…contract_script` | 15 | `strategyscript`, `indicator` | 6 |
| `…strategy_script_usage` | 13 | `strategyscript`; the rest by tool | 6 |
| `…order_flow` | 6 | `strategyscript`; over several features stays | 6 |
| `…trade_journal`, `…spot_trade_journal` | 19, 13 | `tradejournal` | 6 |
| `…symbol_screening`, `…chart_drawing` | 10, 11 | `symbolscreening`, `chartdrawing` | 6 |
| `tools/…` | 5 | stay | – |

**Total: 404.** A test that names tools of several features stays in `cmd/server`.

## 3. How "nothing changed" is proved

### 3.1 The check of every commit

```bash
go build ./... && go vet ./... && go vet -tags acceptance ./test/acceptance/... \
  && golangci-lint run && go run ./tools/singleuse && go test ./... \
  && go test -tags acceptance ./test/acceptance -count=1 \
  && git diff --exit-code c751ce0 -- test/acceptance/testdata
```

At the end of a wave also: `go test -race ./...`, `go generate ./...` (from wave 6: `make mock`) followed by
`git diff --exit-code`, the coverage of §3.3, and the list of tests before and after.

### 3.2 What each guard sees

| Guard | Sees | Does not see |
|---|---|---|
| `golden/catalogue/tools_list.json`, sha256 `88537f01…` | names, descriptions, schemas, their order | where a request goes |
| `golden/catalogue/initialize.json`, sha256 `91eacac4…` | instructions, server name | – |
| `golden/catalogue/requests.txt`, sha256 `3e5cdf40…` | verb, path, query, body, headers of all 114 tools | **how long a tool waits** |
| `golden/condenser/*` (60) | every shortened or explained answer, byte for byte | broken JSON the recorded answers do not hold |
| acceptance scenarios | refusals, timeouts, live peek, 401, metadata, shutdown | load |
| unit tests with `-race` | coalescing, cancelling, capacity | – |

**Gap found and closed first.** Tried: with `Waiting` taken off one tool, every golden and acceptance test stays green;
one unit test fails, and that test skips a tool whose required parameters it cannot fill in.
`TestOnlyWatchingAnAbilityStaysOnTheLine` fills in none, so it skips both tools it is about. Wave 1 starts with a test
that fills in every required parameter from the declaration and compares both wait limits of **all 114** tools with a
written table.

### 3.3 Numbers that may only move one way

| Number | Start | Rule |
|---|---|---|
| Unit test functions | 404 | Never fewer, except merges of wave 6 (listed by name) and tests of deleted types (named in the commit) |
| Acceptance test functions | 24 | Never fewer |
| Coverage: `go test ./cmd/... ./internal/... -coverpkg=./cmd/...,./internal/...` | 95.6% (18 uncovered in hand-written code after wave 1; 34 with mocks) | The number of uncovered statements in hand-written code may not grow at the end of a wave; generated mocks (mockery output) are excluded, and coverage % may drop when code becomes data |
| `singleuse` baseline and its ceiling | 31 | 29 → 5 → 5 → 5 → 1 → 0, after waves 1, 2, 3a, 3b, 3c, 4 |

An expected value in a test changes only in a `fix` commit. Constructor calls, imports and helpers of a test may change
in a refactoring commit; its assertions may not.

### 3.4 Prove that the guards bite

Once, at the start of wave 1 and again after wave 3c, by hand and undone afterwards. Record the results in the review
report.

| Break | Must fail |
|---|---|
| Take the long wait off `trading_add_to_watchlist` | the new wait table |
| Swap two verbs | `requests.txt` |
| Leave one feature out of `registerFeatures` | `tools_list.json` and the hand-written list of names |
| Escape HTML in `rawjson` | condenser goldens |
| Declare one name in two features | the program does not start |

## 4. Rules for all waves

- **One wave, one commit range, one review.** The review names `<last commit of the wave before>..<last commit>` and
  adds a round to `REVIEW-REPORT.md` in this folder. The next wave starts after PASS. Findings are fixed in new commits.
- Reviewer: another model than the author.
- **A commit that moves only moves.** `git mv`, package clause, imports, and what the compiler needs. Check it with
  `git diff -M --stat`. Behaviour and names change in other commits.
- A moved package never imports an old layer. The old layers may import moved packages.
- Each commit that moves a file also updates, where they name it: `.sdd/REVIEW.md` (Sensitive paths),
  `tools/singleuse/baseline.go` with its ceiling, 「遷移狀態」 of the architecture rules.
- Author and committer `CodeMachine0121 <CodeMachine0121@gmail.com>`, no `Co-Authored-By`. No squash, no rebase, no
  force.
- Commit messages say what changed, without wave numbers.

## 5. Waves

### Wave 1: behaviour in place

Files stay where they are. Long functions are split into objects that own their data.

| # | Commit | Content |
|---|---|---|
| 1 | `test(catalog): compare how long each of the tools waits` | §3.2 |
| 2 | `fix(api-tool): refuse a name that was never declared` | R1-1. `CallApiTool` checks the lookup and answers `invalidArguments` with 「外掛沒有這個能力」 before anything is sent. Not reachable over MCP, so nothing outside changes and no new outcome is needed. Test: the proxy mock expects no call |
| 3 | `perf(trading-service): refuse an answer that is too large without copying it` | R1-2. `Send` decides by status and length first and builds the string only for an answer it hands on. 401 and refusals over the limit keep today's cut text; the existing tests for all three stay as they are |
| 4 | `fix(backendanswers): limit how long the health question may take` | R1-3. A client with a 1 s limit and a request that carries `ctx`. Test: a stand-in that accepts and never answers; `Start` returns once `ctx` ends |
| 5 | `refactor(rawjson): keep raw lists and objects in one place` | New `internal/utilities/rawjson`, §5.1, with its own tests |
| 6 | `refactor(k-candle): shorten a series with rawjson` | The simplest condenser proves the API |
| 7 | `refactor(strategy-bot): shorten the runs with rawjson` | |
| 8 | `refactor(strategy-script): let an entry leave out its own source` | `scriptEntry` |
| 9 | `refactor(chart-drawing): let a drawing sample its own anchors` | `boardDrawing` |
| 10 | `refactor(backtest): let a list of records shorten itself` | `ReplayResultDomain.condense`: `recordList`, and a type for the `result` part instead of three questions for its name |
| 11 | `refactor(backtest): let a sweep check its shape and its cells give their figures` | `sweepMatrix`, `sweepSegment`, `sweepCell`; no closures left |
| 12 | `refactor(backtest): let a walk-forward window write its own row` | `walkForwardWindow` |
| 13 | `refactor(backtest): add the reading hint without the engine's model` | The text goes in through `rawjson`; the run answers itself whether it has finished |
| 14 | `refactor(api-tool): declare how an answer is shortened, not its kind` | `Condense` field; the switch and `ResponseCondensationKind` go |
| 15 | `refactor(trading-service): let a live answer find its first event` | `peekLiveUpdates`; its baseline entry goes |
| 16 | `refactor(gzip): let the accepted encodings say whether gzip is one` | `CompressGzip` |
| 17 | `refactor(connector-authorization): let one object ask once per authorization` | `verdictInspections` holds the singleflight group, the proxy and the repository; `verify` goes into `Guard` |

#### 5.1 `rawjson`

| Function | Does | Must keep |
|---|---|---|
| `ParseObject(content) (Object, bool)` | false for anything that is not an object, `null` included | the last of two equal keys wins, as today |
| `Object.Encode()` | one line, no HTML escaping, no line break at the end | **keys sorted** and whitespace removed: today they come out of a Go map through `json.Encoder` |
| `ParseList(raw) (List, bool)` | false for anything that is not a list; `null` is an empty list | |
| `List.Encode()` | joins the elements with commas | **every element byte for byte** |
| `List.Sampled(limit)`, `List.Last(limit)` | evenly, both ends kept: `index*last/(limit-1)`; the end of the list | the integer division |
| `List.Equal(list)` | the same values, written the same way | |
| `ParseFields(content)`, `Fields.Encode()` | an object with its keys in the order they were written, or are given | every value byte for byte |
| `Encode(value)`, `Text(string)`, `Count(int)` | one encoded value; `Encode` is for a struct whose keys have an order | no HTML escaping |
| `IsPresent(value)`, `OrNull(value)` | whether a value is there and not null; null for one left out | |
| `AppendField(content, name, value)` | adds the last key to an object as text | every other byte, the spaces between them too |

The package decodes no number. Do not take Cajex's `orderedjson`: it keeps the original order of keys, so the answers
would change.

**Done when:** no function in `internal/` is nested deeper than 3 or does more than five things, except those wave 4
names; baseline 29; goldens untouched.

### Wave 2: the engine

| # | Commit | Content |
|---|---|---|
| 1 | `refactor(catalog): let the assembled server take the proxy as an interface` | `buildMcpServer` receives `ITradingServiceProxy` |
| 2 | `test(catalog): reach each tool the way an assistant does` | The helpers behind the 261 tests (`abilityNamed`, `apiToolNamed`, …) ask the assembled server over an in-memory MCP session: `toolNamed`, `requestOf`, `answerOf`. **Production code is untouched, so green here proves the helpers.** They then survive waves 2 to 5 unchanged |
| 3 | `docs(rules): name the feature folders after the trading service` | A1: tree and tables in `.claude/rules/architecture/go-package-by-feature.md` |
| 4 | `refactor(domain-error): move the errors several packages recognise` | `domainerror` |
| 5 | `refactor(connector-authorization): move it to its feature folder` | domain, dto, vo, service, controller, tests; `REVIEW.md` |
| 6 | `refactor(connector-authorization): declare the proxy where it is used` | `IConnectorAuthorizationProxy`; mockgen into `repository_mock.go` |
| 7 | `refactor(connector-authorization): merge the layers into one use case` | the forwarding application goes; `Handler` with `Register(mux, Deps)` and `Guard` |
| 8 | `refactor(connector-authorization): take the time from a function` | `IClock`, `Clock` and its mock go |
| 9 | `refactor(memory): move the remembered verdicts` | `infrastructure/memory`; `REVIEW.md` |
| 10 | `refactor(gzip): move the middleware to utilities` | `httpgzip` |
| 11 | `refactor(api-tool): move the engine to its feature folder` | domain, dto, vo, service, controller parts, tests |
| 12 | `refactor(api-tool): declare the proxy where it is used` | `IToolRequestProxy`; the old interface and mock folders go |
| 13 | `refactor(api-tool): merge the layers into one use case and one handler` | inlines `handle`, `callerOn`, `recordAttempt`, `firstMissingRequiredName`; `toMcpTool` → `APIToolVo.ToMcpTool` in `delivery.go` |
| 14 | `refactor(api-tool): describe a tool as data with a wait tier` | `APIToolVo`, `WaitLimitsVo`, `ReadingHintVo`; the builder methods stay for the tables not yet converted |
| 15–21 | `refactor(<subject>): declare the tools as data` | one commit per `tool_catalog*.go` table file, in place. Parameter constructors with a name replace the `true` / `false` argument here, so each line changes once |
| 22 | `refactor(api-tool): drop the builder methods` | nothing uses them any more |

**Three test files keep an external `<feature>_test` package until wave 6**: `mcp_controller_test.go` and the two about
the authorization (use case and controller). They build the real proxy or the real memory, which import the feature, so
inside the same package they would be an import cycle. Wave 6 gives them mocks instead.

Commits 5 and 11 are large but pure moves. In commit 13 the check for repeated names moves to
`Handler.Register`; its test registers two features with one name.

**Done when:** `internal/{application,controller,domain}`, `infrastructure/{clock,persistence}` hold nothing but the
seven condensers, the backtest hint and their tests; baseline 5; every Sensitive path in `REVIEW.md` exists; `go test
-race` green.

### Waves 3a, 3b, 3c: the tools

One commit per feature: its table, its shared parameters, its domain files and their tests move; `Register` appears; one
line joins the composition root. Message: `refactor(<feature>): move it to its feature folder`.

| Wave | Commits | Done when |
|---|---|---|
| 3a, market | `health`, `user`, `kcandle`, `contractkcandle`, `contractmarketdata`, `tradingsymbol`, `watchlist`, `indicator`, `chartdrawing` | `tool_catalog_{market,contract,chart_drawing}.go` are gone; baseline 5 |
| 3b, strategies | `strategyscript`, `tradingstrategy`, `backtest`, `strategybot`, `symbolscreening` | `tool_catalog_{strategy,symbol_screening}.go` and `internal/domain` are gone; baseline 5 |
| 3c, journal and settings | `tradejournal`, `telegramdelivery`, `binancetradingkey`, then the two below | no `tool_catalog*.go` in production; baseline 1 |

The last commits of 3c:

1. `refactor(server): register every feature in one place`: `registerFeatures(server, mux, toolHandler, …)` has one
   statement per feature; `newConnector(settings)` builds proxy, use cases, guard, gzip and listener. `apiToolCatalog`
   and the three `build…` functions go. `registerFeatures` enters `exceptions.go` (A2, agreed).
2. `refactor(server): keep the instructions in a file of their own`.

Details:

- `contractRangeParameters` serves tools of two packages. Each gets its own three lines; a shared package for three
  descriptions would couple them.
- `backtest` holds all four submissions, as in the trading service. `spotBacktestParameters` and
  `contractBacktestParameters` stay, each used twice.
- `binancetradingkey/**` replaces the old path in `REVIEW.md`.
- 3a, 3b and 3c run one after the other: each is reviewed before the next.

### Wave 4: function shape

| # | Commit | Content |
|---|---|---|
| 1 | `refactor(server): read the settings in their constructor` | `config.go` → `server_settings.go`, `newServerSettings()`; the last baseline entry goes |
| 2 | `refactor(api-tool): describe the input schema with a type` | the five `any` go. `required` stays `[]`, never `null`; `properties` keep their sorted keys |
| 3 | `refactor(api-tool): let a parameter place its own value` | `BuildRequest` |
| 4 | `refactor(api-tool): look the outcome of a failure up` | `FailureReasonDomain`: order matters, `ErrTradingServiceTimedOut` before `context.DeadlineExceeded` |
| 5 | `refactor(trading-service): share how a question is sent and refused` | `Send`, `Inspect`, `send` |
| 6 | `refactor(backendanswers): split the walk through the plan` | `planWalk.Take` (62 lines), `answers`, `Check`, `Start` |
| 7 | `refactor(singleuse): …` | only if a function there does more than five things |
| 8 | `build(singleuse): drop the empty baseline` | `baseline.go` and its test go; `main.go` and `REVIEW.md` follow |

Then read every remaining function once: at most five things, five parameters, three results, nesting of 3. The author
lists in the review report the functions with more than five outermost statements and why each may stay.

`any` stays in `sync.Pool` and `singleflight`, whose signatures ask for it.

**Done when:** `go run ./tools/singleuse` passes with one agreed exception and no baseline.

### Wave 5: names

| # | Commit | Names |
|---|---|---|
| 1 | `docs(ul-map): settle the names of the code` | first the glossary, then the code. Dead entries go: `contractKCandleScriptNote`, `LiveUpdateSnapshotDto`, `sharedReplayPointerNote`, `shortTermReplayNote` |
| 2 | `refactor(backtest): call a backtest a backtest` | `Replay…` → `Backtest…` |
| 3 | `refactor(api-tool): name actions with verbs` | `Relayed` → `Relay`, `responseOf` → `toResponse`, `ToCondensedContent` → `Condense`, `ListApiTools` / `CallApiTool` → `List` / `Call` where they survive |
| 4 | `refactor: let yes-or-no names read as questions` | `headerWritten` → `isHeaderWritten`, `Truncated` → `IsTruncated` (tag kept), `ExplainsReplyWith` → `CanExplain` |
| 5 | `refactor: spell initialisms and maps as Go does` | `BaseUrl` → `BaseURL`, `McpPath` → `MCPPath`, `apiToolsPerNames` → `toolsByName`, `methodsPerVerbs` → `methodsByVerb` |
| 6 | `refactor(connector-authorization): call a lifetime a lifetime` | `…VerdictMemoryLimit` → `activeVerdictLifetime`, `inactiveVerdictLifetime` |
| 7 | `refactor: name errors err and receivers by one letter` | by script, alone in its commit |
| 8 | `docs(code): say in comments what the code cannot` | English, up to 120 columns; `ability`, `box`, `ask` → `tool`, `parameter`, `request`; no more "fifty"; the doc of `Name` that sits on `Waiting`; docs for `Guard`, `Find`, `Save` and other exported names without one |

Not touched, because they are seen from outside: JSON tags, the log keys `ability`, `succeeded`, `outcome`, `error` and
the values of `outcome`, environment variables, every Chinese text.

**Done when:** `git grep -nE 'Replay|apiToolsPerNames|methodsPerVerbs' -- '*.go'` finds nothing but
`TRADING_SERVICE_REPLAY_TIMEOUT_SECONDS` and text for people; goldens untouched.

### Wave 6: tests

| # | Commit | Content |
|---|---|---|
| 1 | `test: share the assembled engine between the features` | `internal/apitool/apitooltest`: the helpers of wave 2 for any `Register` function, over the real handler and use case and the mocked proxy |
| 2–13 | `test(<feature>): move the tests of its tools beside them` | §2.2. Names by subject, not by past requirement. Assertions unchanged |
| 14 | `test: generate the mocks with mockery` | §5.2. The two `repository_mock.go` and their four users in one commit: both kinds of mock would have the same type names |
| 15 | `test: mock the proxy and the memory in the tests of the engine` | The three files with an external package (wave 2) join the package of their feature. The way through the real proxy stays covered: 401, timeout and refusal are acceptance scenarios, and the proxy has its own tests |
| 16 | `build: drop gomock` | `go.uber.org/mock` and the `tool` line in `go.mod`, `go:generate` lines |
| 17 | `test(connector-authorization): wait for the callers instead of the clock` | the two 30 ms sleeps → `testing/synctest`. Tried with `singleflight` and `-race`: works |
| 18 | `test(trading-service): show that a call returns while the body is still open` | replaces `time.Since < 2s` with a channel: the server is released only after the call returned. The acceptance test at `connector_test.go:169` alike |
| 19 | `test(trading-service): hold slow answers with a channel` | the remaining sleeps, which only have to outlast a time limit |
| 20… | `test(<feature>): …` | neighbours that differ in input only, merged into tables (A6); test names in English, `TestType_Behaviour` |

#### 5.2 mockery

Tried with v3.9.2: writes `repository_mock.go` beside the interface, type `MockToolRequestProxy`, header
`Code generated … DO NOT EDIT.`, which lint and `singleuse` skip.

```yaml
# .mockery.yml
template: testify
dir: "{{.InterfaceDir}}"
filename: repository_mock.go
pkgname: "{{.SrcPackageName}}"
structname: 'Mock{{.InterfaceName | trimPrefix "I"}}'
formatter: goimports
packages:
  github.com/CodeMachine0121/go-trading-mcp/internal/apitool:
    config: {all: true}
  github.com/CodeMachine0121/go-trading-mcp/internal/connectorauthorization:
    config: {all: true}
```

- `make mock` and the CI step "Mocks are fresh" both run `go run github.com/vektra/mockery/v3@v3.9.2`; then
  `git diff --exit-code`. Leaving `go generate` in CI would make that step pass without checking anything.
- **`testify/mock` needs `github.com/stretchr/objx`**, today not in `go.mod`. `go mod tidy` adds it as an indirect
  module (tried: v0.5.3). Run govulncheck after it.
- Use `NewMockXxx(t)`: it asserts the expectations at the end, as gomock does. `gomock.Any()` → `mock.Anything`,
  `DoAndReturn` → `RunAndReturn`, `Times(1)` → `Once()`, `Times(0)` → no expectation.
- gomock fails on a call nobody expected by stopping the test; testify panics or fails the same way when `Test(t)` is
  set, which the constructor does. Calls from other goroutines need a look under `-race`.

**Done when:** no `tests/` folder, no external `_test` package below `internal/`, and no `gomock` in `git grep` outside
`.sdd/`; every moved test is listed; coverage at least 95.6%; `go test -race ./... -count=3` green.

### Wave 7: documents

| # | Commit | Content |
|---|---|---|
| 1 | `docs(rules): the code now lives in feature folders` | 「遷移狀態」 and every "not moved" sentence go from both architecture and testing files, `refactoring.md`, `CLAUDE.md` and `rules/README.md`; gomock → mockery; the `singleuse` sentences without a baseline |
| 2 | `docs(review): follow the code to its new places` | fail conditions (`internal/domain/…`, mocks), Ignore paths (`**/repository_mock.go`), Sensitive paths (below), Medium paths (`internal/*/repository.go`, `internal/*/delivery.go`) |
| 3 | `docs(ul-map): name the types as they are called now` | technical names: `ITradingServiceProxy`, `apiToolCatalog`, `contractApiTools`, … |
| 4 | `docs: describe the new tree in the README` | nine places name an old path; "六十幾件" → 114; how to add a tool |
| 5 | `docs(refactor): record the reviews and the pull request` | `REVIEW-REPORT.md`, `PR.md` |

Sensitive paths afterwards: `internal/connectorauthorization/**`, `internal/apitool/delivery.go` (forwards the bearer),
`internal/infrastructure/{memory,tradingservice}/**`, `internal/binancetradingkey/**`, `cmd/server/server_settings.go`,
`cmd/server/dependencies.go`, `.mockery.yml`, and today's build, CI and golden entries.

**Done when:** `git grep -nE 'tool_catalog|internal/(application|controller|domain/)|gomock' -- ':!.sdd/2026-*'` finds
only `cmd/server/tool_catalog*_test.go`; every path named in `REVIEW.md` exists.

## 6. Merge

1. Last round of review over the whole range `c751ce0..HEAD`: goldens, dependency direction (§1.3), Sensitive paths.
2. `go run ./tools/backendanswers -backend ../go-trading -commit <deployed commit> -check`, on the machine type of the
   recording (arm64). It proves that the recorded answers are still what the trading service sends.
3. `docker build .`; the image answers `/health`.
4. The pull request is merged **with a merge commit**, by the lead. Merging deploys: check `/health`, `tools/list` and
   one read-only tool call afterwards.
5. To go back: `git revert -m 1 <merge commit>`. Nothing is stored, so there is no data to restore.

## 7. Risks

| Risk | Guard |
|---|---|
| A tool loses its longer wait in the move; no golden shows it | the wait table, wave 1 commit 1 |
| A tool is lost or declared twice | hand-written list of 114 names; panic in `Handler.Register` across features |
| Sorted keys turn into original order | §5.1 and the condenser goldens |
| A shared parameter list is changed by `append` | `slices.Concat`; `tools_list.json` |
| The guard, or the order guard → gzip → MCP, is wired differently | acceptance tests for 401, metadata and gzip; `internal/connectorauthorization/**` and `dependencies.go` are Sensitive |
| A moved test and what it builds import each other | three files wait for their mocks, see wave 2 |
| Coalescing breaks when `verdictInspections` is cut out | tests for joining, cancelling and forgetting failures, with `-race` |
| Tests get lost while 261 of them move | counts and names before and after each commit of wave 6 |
| Many commits, one large pull request | a review per wave; pure moves separate; each commit green |
| The trading service moves its DTOs meanwhile | `backendanswers -check` before the merge and before each of its waves that touches a DTO |

## 8. For the lead

All three were settled on 2026-12-25, see "Decisions of the lead" in [BRIEF.md](BRIEF.md):

1. `cmd/server.registerFeatures` may enter `tools/singleuse/exceptions.go` in wave 3c (A2).
2. The package names of §1.2 stand (A1).
3. A draft pull request is opened after wave 1 (A10). It publishes and deploys nothing.
