# Review Rules

Project policy for `/review` and `/pr-prep`. Every reviewer reads this file, whichever
model or AI provider runs the review. Keep it short and concrete; add a rule when a
human finds a class of bug the review missed, or when the review keeps raising the same
false alarm.

**Last updated:** 2026-12-28

> The commit that moves a file also updates the paths below: a path left behind silently lowers the risk of a security
> change.

---

## Fail conditions

A hit on any of these is always `Important`, even if the code otherwise works.

- **Dependency direction broken:** a `domain.go`, `*_domain.go`, `usecase.go` or `vo.go` file imports HTTP, ORM, an external SDK, `internal/infrastructure/` or `cmd`; or a feature imports the Domain Model of another one.
- **Domain boundary broken:** a business rule outside a Domain Model (`domain.go`, `*_domain.go`), such as in `delivery.go` or `internal/infrastructure/`, or a domain model handed to a `Handler` instead of a DTO.
- **Floating-point money:** Prices, amounts, or stop-loss monetary fields computed or stored with `float32`/`float64` instead of an exact decimal type.
- **Untyped polymorphic data:** `any` / `interface{}` used for data polymorphism outside generic type parameters or third-party SDK boundaries confined to `internal/infrastructure/`.
- **Raw boundary errors leaked:** External API errors returned directly without wrapping/mapping into domain-recognizable sentinel errors.
- **Concurrency / race hazards:** Unsynchronized shared mutable state across goroutines, leaked goroutines, or locks not safely released on all exit paths.
- **Invalid test doubles or stale mocks:** Hand-written fake/stub repository or proxy types instead of generated mocks, a `repository_mock.go` out of sync with its `repository.go`, or an expectation without `Once()` or `Times(n)`, which accepts any number of calls.
- **Interface / abstraction violations:** `interface` declared inside an implementation file or used to abstract pure data instead of behavior; external service interface named after a provider rather than a capability (`I{Capability}Proxy`).
- **Catalogue budget:** a size limit raised, or how-to-read text added to a tool description instead of a `readingHint`.
- **What the assistant sees changed without saying so:** a golden (`test/acceptance/testdata/golden/**`) or a recorded answer (`test/acceptance/testdata/backend/**`) differs, and the commit does not state the external change that caused it. A commit that claims to move or tidy code never changes one. The recorded answers are kept by hand and nothing compares them with the real service, so the reviewer compares a changed one with the trading service's change.
- **A check that needs Docker or a real PostgreSQL:** a test or a tool that starts or requires either one.
- **An exception nobody agreed to:** an entry added to `tools/singleuse/exceptions.go` without the owner's agreement.
- **A test that no longer runs:** a move leaves fewer tests than before (`go test -list . ./...`), or an expected value was edited to make a refactor pass.

## Do not report

Never raised, at any grade. Usually what linters and formatters already enforce.

- Anything `golangci-lint run` reports, formatting and import groups included (enforced by CI).
- Diagnostics already enforced by `go vet ./...`, `tools/singleuse` or `govulncheck` (enforced by CI).
- Missing comments or docstrings on self-explanatory code.
- Naming taste or import ordering that does not violate `.claude/rules/naming.md` or `.sdd/UL-MAP.md`.

## Ignore paths

Excluded from the reviewed diff and from the size count in `/pr-prep`.

- `**/repository_mock.go`
- `go.sum`
- `.sdd/**`

Left out of the **size count only**; reviewers still read its diff:

- `test/acceptance/testdata/**`

## Evidence

- Every finding cites `file:line` and one concrete failing scenario (given this input or state → this wrong result).

## Sensitive paths

Any change under these paths makes the pull request `High` risk in `/pr-prep` and should
be covered by CODEOWNERS (or the platform's equivalent).

- `internal/connectorauthorization/**`
- `internal/apitool/delivery.go`
- `internal/infrastructure/memory/**`
- `internal/infrastructure/tradingservice/**`
- `cmd/server/server_settings.go`
- `cmd/server/dependencies.go`
- `internal/binancetradingkey/**`
- `.env.example`
- `.github/workflows/**`
- `Dockerfile`
- `docker-compose.yml`
- `.golangci.yml`
- `.mockery.yml`
- `tools/singleuse/exceptions.go`
- `test/acceptance/testdata/**`

## Security scanners

Scanners are configured in `.sdd/security-scanners.json` (see the review skill's
`references/security-scanners.example.json`). Without it, `/review` uses the common
scanners it finds installed plus built-in secret checks on added lines.

## Risk thresholds

Used by `/pr-prep`. Counted on changed lines outside Ignore paths.

| Level | Rule |
|---|---|
| High | Touches a Sensitive path, **or** more than 800 changed lines |
| Medium | Changes an interface a feature declares (`internal/*/repository.go`), MCP tool catalog schema (`internal/*/*delivery.go`), `go.mod`, or configuration, **or** more than 300 changed lines |
| Low | Everything else |

---

## Lessons

One line per rule added after an escaped bug or a recurring false alarm, so the reason
survives.

| Date | Rule added or changed | Why |
|---|---|---|
| 2026-12-18 | Initial rules | Derived from `CLAUDE.md`, `.claude/rules/`, `Makefile`, and `.github/workflows/ci.yml` |
| 2026-12-25 | Goldens, recorded answers and the `singleuse` exceptions: fail conditions and Sensitive paths; lint replaces `gofmt` | They are what proves that the move to feature folders changes nothing, so a quiet edit to them hides exactly what they are there to show |
| 2026-12-26 | Paths and conditions follow the feature folders; the composition root and `.mockery.yml` are Sensitive; mock expectations say how often | `dependencies.go` decides what is guarded, `.mockery.yml` what is mocked, and testify accepts any number of calls where gomock accepted one |
| 2026-12-28 | Recorded answers are kept by hand; no check may need Docker or a real PostgreSQL | Owner decision: the tool that recorded and compared them ran the trading service on PostgreSQL in Docker, and was removed |
