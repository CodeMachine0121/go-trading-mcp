<!-- Title (one line, Conventional Commit style, English):
perf(connector): slim tool catalog, add JSON gzip transport, and condense large responses
-->

## Risk: High

- More than 800 changed lines outside `.sdd/` (`+2,413 / −1,496` across 42 files: tool catalog deduplication across 114 abilities, HTTP gzip compression middleware, 4 new response condenser domains, and updated/new tests)
- Public MCP transport & wire response shape changes — `cmd/server/dependencies.go` (`JSONResponse: true`, `CompressGzip` wrapped inside auth `Guard`), `internal/controller/gzip_response_middleware.go`, and 5 response condensers under `internal/domain/models/domains/` (affecting `trading_list_strategy_scripts`, `trading_list_strategy_bot_runs`, `trading_get_k_candle_series`, `trading_get_contract_k_candle_series`, and `trading_get_chart_drawings` when payloads exceed limits)
- Owners required: none found (no `CODEOWNERS` file in repository)

## Summary

Eliminates P1 MCP payload bloat across `tools/list`, HTTP transport, and unbounded tool responses without dropping domain rules or breaking existing `go-trading` contracts:

- **`tools/list` deduplication & size budgets**: Consolidated cross-tool global policies (strategy script `usage`/`parameters`, admin-only symbol screening, trade journal defaults, large-response condensation conventions) into `ServerOptions.Instructions` and applied a canonical-once + short cross-reference pattern across the 114 abilities in `cmd/server/tool_catalog*.go`. Raw `tools/list` JSON dropped from ~245 KiB to **124.0 KiB** (budget ≤ 140 KiB), max single tool dropped from ~20.3 KiB to **8,174 B** (budget ≤ 8 KiB), and all negative safety guards (no copyable `tradingDirections`/`notifications` examples, no `"成交"` in contract journal, web-only Binance keys/auto-order, assistant-only chart drawings) remain intact.
- **`JSONResponse: true` & HTTP gzip compression**: Enabled `JSONResponse: true` on `mcp.StreamableHTTPOptions` (alongside `Stateless: true` and `PropagateRequestCancellation: true`) and added `controller.CompressGzip` wrapped inside `connectorAuthorizationController.Guard`. Responses compress to **33.3 KiB** gzipped for `tools/list` (~86% wire reduction vs ~245 KiB uncompressed SSE), always set `Vary: Accept-Encoding`, respect `Accept-Encoding` quality values (`0 < q <= 1`), pool `*gzip.Writer` via `sync.Pool`, commit headers cleanly before `Flush()`, and bypass `text/event-stream`, `HEAD`, pre-encoded, and `1xx`/`204`/`304` responses.
- **`ReplayResultDomain` byte-level optimization & large response condensers**: Refactored `ReplayResultDomain` to recurse directly over `[]byte` with pre-sized buffers (eliminating repeated `string`↔`[]byte` copies across `inSample`/`validation`/`result`), introduced `vo.ResponseCondensationKind` on `ApiToolDomain`, and added 4 `json.RawMessage` condensers (`SetEscapeHTML(false)`, zero float conversion, untouched passthrough on refusals / under-limit / unrecognized JSON):
  - `trading_list_strategy_scripts` (`StrategyScriptListResponseDomain`): omits non-empty `script` source bodies, attaches `scriptOmitted`, `scriptByteLength`, and `scriptSourceHint` pointing to `trading_get_strategy_script`.
  - `trading_list_strategy_bot_runs` (`StrategyBotRunsResponseDomain`): caps runs > 50 to newest 50 wrapped with `totalCount`, `returnedCount`, `truncated`, and `hint`.
  - `trading_get_k_candle_series` & `trading_get_contract_k_candle_series` (`KCandleSeriesResponseDomain`): caps series > 200 to latest contiguous 200 candles verbatim with `kCandleTotalCount`, `kCandleReturnedCount`, `kCandlesTruncated`, and `hint`.
  - `trading_get_chart_drawings` (`ChartDrawingBoardResponseDomain`): evenly samples `kind == "brush"` drawings > 20 anchors down to 20 (first and last preserved) with `anchorTotalCount`; leaves all non-brush drawings and metadata untouched.

## Changes

| Area | What changed | Lines |
|---|---|---|
| `internal/controller/` | `CompressGzip` HTTP gzip middleware (`sync.Pool`, `Accept-Encoding` `q` parsing, `Vary`, SSE/bodyless bypass, `Flush` header commit, `Unwrap`) and unit tests | +434 / −0 |
| `internal/domain/` | `vo.ResponseCondensationKind`, `ReplayResultDomain` `[]byte` recursion, `StrategyScriptListResponseDomain`, `StrategyBotRunsResponseDomain`, `KCandleSeriesResponseDomain`, `ChartDrawingBoardResponseDomain`, `ApiToolDomain` `Condensing*` modifiers, and unit/boundary tests | +943 / −14 |
| `cmd/server/` | Extended `Instructions`, canonical-once deduplication across 10 `tool_catalog*.go` files, `JSONResponse: true` + `CompressGzip` wiring, 5 new tool condensers wired, updated sibling phrase tests, and `tools/list` size-budget + wire-gzip tests | +1,036 / −1,482 |
| `.sdd/` | Updated connector `PRD.md` / `ARCH.md` (§10), `2026-09-24-short-term-replays/ARCH.md`, `2026-10-22-chart-brush-drawing/ARCH.md`, and `UL-MAP.md` | +38 / −6 |

## Testing

- `gofmt -l ./cmd ./internal` on `c5e3c5c`: clean (0 files)
- `go build ./...` on `c5e3c5c`: passed
- `go vet ./...` on `c5e3c5c`: passed
- In-process race tests run on `c5e3c5c`: `go test -count=1 -race ./internal/domain/... ./internal/application/... ./internal/infrastructure/persistence/...`, `TestCompressGzip*`, and `cmd/server` catalog/budget tests all passed
- Full 6-package race suite (`go test ./... -count=1 -race`, including loopback `httptest` integration tests for `dependencies_test.go`, `controller/tests`, and `tradingservice/tests`) verified green on `c5e3c5c` by `s3-impl`
- Measured `tools/list` sizes: raw `126,936 B` (`124.0 KiB` ≤ 140 KiB), gzip `34,142 B` (`33.3 KiB` ≤ 35 KiB), max single tool `trading_create_strategy_bot` `8,174 B` (`8.0 KiB` ≤ 8 KiB)
- Independent review: 2 rounds (`s3-review`, `VERDICT: PASS` on `c5e3c5c`); round-1 Important finding (`gzipResponseWriter.Flush` before `WriteHeader`/`Write`) and both Nits (`q` range validation and `limit+1` boundary tests) resolved in `c5e3c5c`; 0 open findings
- Contract conformance: not separately re-audited via `/contract` (covered by existing `cmd/server/tool_catalog*_test.go` and new domain/middleware tests)

## How to revert

No database schema, persistent state, or dependency manifest changes. Reverting the merge commit cleanly restores previous `tools/list` wording, uncompressed SSE responses, and uncondensed tool outputs.

## Where to look first

1. `internal/controller/gzip_response_middleware.go:25-90` (~65 lines) — verify deferred `WriteHeader` compression gating (SSE / `204` / `304` / `1xx` / pre-encoded bypass), the round-1 review fix committing `WriteHeader(http.StatusOK)` in `Flush()`, `Accept-Encoding` `0 < q <= 1` parsing, and `sync.Pool` cleanup on `defer`.
2. `cmd/server/dependencies.go:30-55` (~25 lines) — verify `StreamableHTTPOptions{Stateless: true, JSONResponse: true, PropagateRequestCancellation: true}` and that `connectorAuthorizationController.Guard` wraps outside `controller.CompressGzip(mcpHandler)` so unauthenticated 401s and `WWW-Authenticate` headers bypass gzip.
3. `internal/domain/models/domains/api_tool_domain.go:88-153` (~65 lines) — verify `Relayed` only condenses `TradingServiceSucceeded` responses according to `vo.ResponseCondensationKind` and hands refusals through verbatim.

## Known issues (not introduced here / open Nits)

None — all Important, security, and Nit findings from independent review were resolved in `c5e3c5c`.
