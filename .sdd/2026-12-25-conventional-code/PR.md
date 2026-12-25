# Pull request

The text of the pull request is https://github.com/CodeMachine0121/go-trading-mcp/pull/55. This file holds what a
reviewer needs before the merge.

## Risk: High

It touches Sensitive paths (`.sdd/REVIEW.md`): the authorization, the proxy, the composition root, CI and `.mockery.yml`.
It is also far over 800 changed lines, most of them moves.

## Where to look first

1. `internal/connectorauthorization/`: who is let in.
2. `internal/infrastructure/tradingservice/`: what is sent under whose token, and how failures are read.
3. `cmd/server/dependencies.go`: every feature is registered, and the guard wraps the MCP endpoint.
4. `internal/apitool/`: the engine behind all 114 tools.

## Before the merge

- An independent review of the whole range `c751ce0..HEAD`. Waves 6 and 7 are reviewed: PASS, and their three nits are
  fixed (`REVIEW-REPORT.md`, final fix round).
- `tools/backendanswers -check` against the deployed commit of go-trading.
- `docker build .`, and the image answers `/health`.

## Merge and revert

The lead merges with a merge commit, never a squash. Merging deploys: check `/health`, `tools/list` and one read-only
tool. To go back: `git revert -m 1 <merge commit>`. Nothing is stored, so no data has to be restored.
