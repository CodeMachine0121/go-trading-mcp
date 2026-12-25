# Brief: MCP safety net (Phase 0, package 0D)

**Status:** designed on 2026-12-25 in a non-interactive run; judgement calls are under Assumptions
**Base:** go-trading-mcp `2d19f8f`, go-trading (backend) `4065d8e`, Cajex `56d5148`
**Design:** [DESIGN.md](DESIGN.md)

## Goal

Before any code of go-trading-mcp moves, make every change an assistant could notice fail a check, and bring in the
rules and tools the refactor follows. **Nothing outside the process changes**: tools, schemas, texts, routes,
environment variables, headers and log keys stay as they are.

## Scope

| # | Content |
|---|---|
| 1 | Go 1.27.5 in `go.mod`, the Dockerfile and CI; module upgrades that change no byte on the wire |
| 2 | Cajex's `.golangci.yml`, all 64 findings resolved, lint and govulncheck in CI |
| 3 | `tools/singleuse` with a baseline of today's 31 findings that may only shrink, in CI |
| 4 | Cajex's rules and `CLAUDE.md`, adapted to the MCP's 18 packages |
| 5 | Byte-exact goldens of `tools/list`, `initialize`, every answer condenser and the request each tool sends |
| 6 | Fixtures recorded from the real backend, and a command that compares them with a later backend |
| 7 | The first acceptance tests, `test/acceptance`, build tag `acceptance` |
| 8 | A repeated tool name stops the program at start instead of silently replacing a tool |

## Out of scope

- Moving or renaming production code, splitting long functions, `IAnswerCondenser` (Phase 2).
- gomock to testify/mock (Phase 7).
- The 16 MiB truncation and the `null` path value (Phase 1, D13). No golden pins either, so that fix touches no golden.
- README tree and `UL-MAP.md` (last MCP wave), except the commands this package adds.
- Any change to go-trading. Badly reading external names (D6) stay.

## Owner decisions that apply

| Id | Decision |
|---|---|
| D1 | gomock stays for now |
| D5 | Traditional Chinese text for people stays; written into the rules as an exception |
| D6 | No external name is renamed |
| D11 | Every commit is kept; never squash |
| D13 | Truncation and `null` path values are fixed in Phase 1 |

## Assumptions

Decided here without asking. The lead may overturn any of them.

| # | Judgement call | Why |
|---|---|---|
| A1 | **go-sdk stays at v1.8.0.** | Tried: v1.9.1 adds `error="invalid_token"` to the `WWW-Authenticate` header of a refused call. That is an external change, and one existing test fails on it. govulncheck reports nothing for v1.8.0 |
| A2 | testify, `x/sync` and `x/sys` are upgraded | Tried: all tests pass, `tools/list` and `initialize` are byte-identical, the mocks regenerate unchanged. `x/sys` removes the one advisory left in the module list (Windows only, never called) |
| A3 | `go 1.27.4` plus `toolchain go1.27.5`, as Cajex | One form in all repositories. A CI step fails when the compiler in CI and the one in the Dockerfile differ |
| A4 | Goldens are compared through the built binary, not inside a package | They then survive every move: they know only `./cmd/server`, environment variables and HTTP |
| A5 | A golden of the request each of the 114 tools sends is added | `tools/list` does not show verb, path or where a parameter goes, so a tool could lose its route in a move with every other golden green |
| A6 | A repeated name panics | Only a programming mistake can cause it, before the server listens. `http.ServeMux` does the same. An error result would change a constructor that Phase 2 deletes |
| A7 | Fixtures come from the real backend program on a throwaway database with made-up candles, not from production | No private data, no network, repeatable. Tried: see DESIGN §6.1 |
| A8 | Comparing fixtures with a newer backend is a command the lead runs, not a CI job | It needs the other repository, Docker, and the same processor type |
| A9 | The backend stand-in of the acceptance tests is an `httptest` server | The backend is an external service here; no interface of our own is faked |
| A10 | The 18 package names follow `MCP.md` §2.1, not the shorter tree in `RULES-TOOLING.md` §3.3 | The task says so. The names are aligned with the backend's features before MCP wave 3 |
| A11 | Actions are pinned to the commit their tag points at today; no major version is raised | Same behaviour, and the deploy key is no longer exposed to a moved tag |
| A12 | Package 0C had committed nothing when this was written | Whichever package merges second copies the shared rule files of the first (DESIGN §5) |
