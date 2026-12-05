<!-- Title (one line, Conventional Commit style, English):
perf(connector): pool proxy connections, coalesce auth introspection, and align timeouts
-->

## Risk: High

- More than 800 changed lines outside `.sdd/` (+850 / −145 across 37 files, majority in new/updated unit tests)
- Auth & proxy hot-path changes — `internal/domain/service/connector_authorization_service.go`, `internal/infrastructure/persistence/connector_authorization_verdict_repository.go`, `internal/infrastructure/tradingservice/trading_service_proxy.go`, `internal/controller/connector_authorization_controller.go`
- Dependency manifest and runtime configuration changes — `go.mod` (promoting `golang.org/x/sync` from indirect to direct), `cmd/server/config.go`, `.env.example`, `docker-compose.yml`
- Owners required: none found (no `CODEOWNERS` file in repository)

## Summary

Eliminates three P0 bottlenecks between `go-trading-mcp` and `go-trading`: single-host HTTP connection churn, OAuth introspection stampedes / O(N²) negative-cache lock stalls, and premature 30s timeouts that misreported slow backend work as "unreachable" and triggered LLM retry storms.

- **Proxy pooling & keep-alive reuse**: `TradingServiceProxy` now uses a dedicated `*http.Transport` (`MaxIdleConns=100`, `MaxIdleConnsPerHost=64`, `IdleConnTimeout=90s`) and drains up to `64 KiB` of residual response body before `Close()` on normal/error/introspection replies (without draining live 200 SSE streams).
- **Introspection anti-stampede & bounded cache**: concurrent cache-miss introspections for the same token coalesce via `singleflight.Group` (keyed by SHA-256, detached from single-caller cancellation); the verdict cache uses `sync.RWMutex`, computes `[32]byte` SHA-256 outside the lock, and isolates active (`10,000` cap, 60s TTL) and inactive (`2,000` cap, 15s TTL) verdicts in O(1) bounded buckets.
- **Timeout alignment, error distinction & server hardening**: `context.DeadlineExceeded` now maps to `ErrTradingServiceTimedOut` (`tradingServiceTimedOut`) instead of `ErrTradingServiceUnreachable`; 7 long synchronous tools wait up to `TRADING_SERVICE_LONG_REQUEST_TIMEOUT_SECONDS` (default 210s) and 4 replay/wait tools wait up to `TRADING_SERVICE_REPLAY_TIMEOUT_SECONDS` (default 300s); MCP `Instructions` forbid verbatim retries on timeout; `http.Server` sets `ReadHeaderTimeout=10s` and `IdleTimeout=120s` (omitting `WriteTimeout` for SSE/long tools) and `StreamableHTTPOptions` enables `PropagateRequestCancellation: true`.

## Changes

| Area | What changed | Lines |
|---|---|---|
| `internal/infrastructure/tradingservice/` | Dedicated `*http.Transport`, bounded `64 KiB` `drainAndClose`, `ErrTradingServiceTimedOut` distinction, keep-alive/drain/timeout tests | +271 / −10 |
| `internal/domain/service/` & `internal/infrastructure/persistence/` | `singleflight` introspection coalescing (`DoChan` + `context.WithoutCancel`), `sync.RWMutex` two-bucket O(1) bounded verdict repository, concurrency/flood tests | +222 / −40 |
| `internal/domain/models/` & `internal/controller/` | `ErrTradingServiceTimedOut`, `ToolOutcomeTradingServiceTimedOut`, `FailureReasonDomain` timeout mapping, `ConnectorAuthorizationDomain.IsActive()` + 15s inactive TTL, non-401 timeout handling in auth controller | +197 / −9 |
| `cmd/server/` | `TRADING_SERVICE_LONG_REQUEST_TIMEOUT_SECONDS` (210s), `TRADING_SERVICE_REPLAY_TIMEOUT_SECONDS` (300s), 7 long tools wired to `.Waiting(longRequestWaitLimit)`, non-retry timeout `Instructions`, `buildHttpServer` (`ReadHeaderTimeout`/`IdleTimeout`), `PropagateRequestCancellation: true` | +160 / −79 |
| `go.mod`, `.env.example`, `docker-compose.yml`, `README.md`, `.sdd/` | Direct `golang.org/x/sync`, updated env defaults and docs | +102 / −20 |

## Testing

- `gofmt -l ./cmd ./internal` on `3ffbbbe`: clean (0 files)
- `go build ./...` on `3ffbbbe`: passed
- `go vet ./...` on `3ffbbbe`: passed
- `go test ./... -count=1 -race` on `3ffbbbe`: all 6 test packages passed (`cmd/server`, `internal/application/tests`, `internal/controller/tests`, `internal/domain/models/domains/tests`, `internal/infrastructure/persistence/tests`, `internal/infrastructure/tradingservice/tests`)
- Independent review: 1 round (`s2-review`, `VERDICT: PASS`); 0 Important / 0 security findings, 3 Nits noted below

## How to revert

No database schema or persistent state changes. Reverting the merge commit cleanly restores previous behavior. Timeout values can also be adjusted at runtime without a code revert via `TRADING_SERVICE_LONG_REQUEST_TIMEOUT_SECONDS` and `TRADING_SERVICE_REPLAY_TIMEOUT_SECONDS`.

## Where to look first

1. `internal/infrastructure/tradingservice/trading_service_proxy.go:55-150` (~95 lines) — verify dedicated `Transport` settings, bounded `drainAndClose` (especially that 200 SSE in `peekLiveUpdates` is not drained), and `ErrTradingServiceTimedOut` vs `ErrTradingServiceUnreachable` classification.
2. `internal/domain/service/connector_authorization_service.go:35-85` (~50 lines) — verify `singleflight.DoChan` + `context.WithoutCancel(ctx)` cancellation isolation, cache double-check, and that transient errors are never saved.
3. `internal/infrastructure/persistence/connector_authorization_verdict_repository.go:25-145` (~120 lines) — verify SHA-256 hashing outside lock, zero mutation under `RLock`, cross-bucket deletion on state flip, and O(1) eviction caps (`10,000` active / `2,000` inactive).

## Known issues (not introduced here / open Nits)

- **Nit** (`internal/controller/connector_authorization_controller.go:64-74`): if a caller's own context hits `context.DeadlineExceeded` while waiting on `singleflight`, `verify` returns `ErrTradingServiceUnreachable` instead of `ErrTradingServiceTimedOut` (still non-401 HTTP 500, so safe).
- **Nit** (`internal/infrastructure/tradingservice/trading_service_proxy.go:255-261`): with `PropagateRequestCancellation: true`, client disconnects produce `context.Canceled`, which is logged under `outcome="tradingServiceUnreachable"` (no client impact).
- **Nit** (`internal/infrastructure/persistence/connector_authorization_verdict_repository.go:124-131`): active tokens with wrong `aud` are cached in `activeVerdicts` (10k, 60s) rather than `inactiveVerdicts` (2k, 15s); matches design and is not a DoS vector since minting active tokens requires auth-server issuance.
