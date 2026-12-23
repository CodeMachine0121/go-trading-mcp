# Review Rules

Project policy for `/review` and `/pr-prep`. Every reviewer reads this file, whichever
model or AI provider runs the review. Keep it short and concrete; add a rule when a
human finds a class of bug the review missed, or when the review keeps raising the same
false alarm.

**Last updated:** 2026-12-18

---

## Fail conditions

A hit on any of these is always `Important`, even if the code otherwise works.

- **Dependency direction broken:** `internal/domain/` imports HTTP, ORM, external SDK, or any outer layer (`controller`, `application`, `infrastructure`, `cmd`).
- **Entity / Domain boundary broken:** Business logic or calculation methods placed on an entity (`internal/domain/models/entities/`), or an entity / domain model returned across the domain → application boundary instead of a DTO.
- **Floating-point money:** Prices, amounts, or stop-loss monetary fields computed or stored with `float32`/`float64` instead of an exact decimal type.
- **Untyped polymorphic data:** `any` / `interface{}` used for domain/application data polymorphism outside generic type parameters or third-party SDK boundaries confined to `internal/infrastructure/`.
- **Raw boundary errors leaked:** External API errors returned directly without wrapping/mapping into domain-recognizable sentinel errors.
- **Concurrency / race hazards:** Unsynchronized shared mutable state across goroutines, leaked goroutines, or locks not safely released on all exit paths.
- **Invalid test doubles or stale mocks:** Hand-written fake/stub repository or proxy types instead of generated mocks, or mocks under `internal/domain/interface/mocks/` out of sync with `internal/domain/interface/`.
- **Interface / abstraction violations:** `interface` declared inside an implementation file or used to abstract pure data instead of behavior; external service interface named after a provider rather than a capability (`I{Capability}Proxy`).
- **Catalogue budget:** a size limit raised, or how-to-read text added to a tool description instead of a `readingHint`.

## Do not report

Never raised, at any grade. Usually what linters and formatters already enforce.

- Formatting issues covered by `gofmt -l ./cmd ./internal` (enforced by CI).
- Diagnostics already enforced by `go vet ./...` (enforced by CI).
- Missing comments or docstrings on self-explanatory code.
- Naming taste or import ordering that does not violate `.claude/rules/naming.md` or `.sdd/UL-MAP.md`.

## Ignore paths

Excluded from the reviewed diff and from the size count in `/pr-prep`.

- `internal/domain/interface/mocks/**`
- `go.sum`
- `.sdd/**`

## Evidence

- Every finding cites `file:line` and one concrete failing scenario (given this input or state → this wrong result).

## Sensitive paths

Any change under these paths makes the pull request `High` risk in `/pr-prep` and should
be covered by CODEOWNERS (or the platform's equivalent).

- `internal/controller/connector_authorization_controller.go`
- `internal/controller/mcp_caller.go`
- `internal/application/connector_authorization_application.go`
- `internal/domain/service/connector_authorization_service.go`
- `internal/domain/models/domains/connector_authorization_domain.go`
- `internal/infrastructure/persistence/connector_authorization_verdict_repository.go`
- `internal/infrastructure/tradingservice/connector_authorization_inspection_wire.go`
- `internal/infrastructure/tradingservice/trading_service_proxy.go`
- `cmd/server/config.go`
- `cmd/server/tool_catalog_binance_trading_key.go`
- `.env.example`
- `.github/workflows/**`
- `Dockerfile`
- `docker-compose.yml`

## Security scanners

Scanners are configured in `.sdd/security-scanners.json` (see the review skill's
`references/security-scanners.example.json`). Without it, `/review` uses the common
scanners it finds installed plus built-in secret checks on added lines.

## Risk thresholds

Used by `/pr-prep`. Counted on changed lines outside Ignore paths.

| Level | Rule |
|---|---|
| High | Touches a Sensitive path, **or** more than 800 changed lines |
| Medium | Changes a domain interface (`internal/domain/interface/**`), MCP tool catalog schema (`cmd/server/tool_catalog*.go`), `go.mod`, or configuration, **or** more than 300 changed lines |
| Low | Everything else |

---

## Lessons

One line per rule added after an escaped bug or a recurring false alarm, so the reason
survives.

| Date | Rule added or changed | Why |
|---|---|---|
| 2026-12-18 | Initial rules | Derived from `CLAUDE.md`, `.claude/rules/`, `Makefile`, and `.github/workflows/ci.yml` |
