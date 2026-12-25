# Review Report: Conventional Code

One section per wave. The author records what was checked; the reviewer adds the round and its verdict.

## Wave 1: behaviour in place

**Range:** `eed6261..` up to the commit that adds this section. **Review:** not done yet.

### Checked by the author

| Check | Result |
|---|---|
| Every commit | build, vet, lint, `singleuse`, unit and acceptance tests green; `test/acceptance/testdata` identical to `c751ce0` |
| End of the wave | `go test -race ./...` green; `go generate ./...` changes nothing |
| Unit test functions | 404 → 420, none lost |
| Acceptance test functions | 24 → 24 |
| Coverage (§3.3) | 95.6% → 95.9% |
| `singleuse` baseline | 31 → 29 |
| Changed expected values | none. In tests that were there before, only the builder calls of the condensers changed, and cases were added |

Two comparisons with `c751ce0` go beyond the goldens. They were run by hand and are not in the repository:

- **Condensers and hints:** both versions got the same random answers, 20,000 before each commit from
  `refactor(k-candle)` on: spaces between the tokens, equal keys, wrong shapes, cut JSON, broken UTF-8, limits hit
  exactly. Every output was the same byte for byte.
- **gzip:** 300,000 random `Accept-Encoding` and `Vary` headers. Same headers and body.

### Do the guards bite? (`DESIGN.md` §3.4)

Each break was made in a copy of the sources.

| Break | What failed |
|---|---|
| The long wait taken off `trading_add_to_watchlist` | `TestEveryToolWaitsAsLongAsWrittenHere`; all goldens and acceptance tests stayed green, as the design says |
| The methods of replace and remove swapped | `TestRequestGolden` and the proxy's own test |
| One table left out of `apiToolCatalog` (there is no `registerFeatures` yet) | `TestCatalogueGolden` and the tests of those tools |
| HTML escaped in `rawjson` | 8 cases of `TestCondenserGolden`, and `TestCondenserGolden_Envelope` |
| One name declared twice | the connector does not start: `api tool "trading_health" is declared twice` |

### Where the code differs from the design

- `rawjson` has more than §5.1 first listed: `Fields`, `ParseFields`, `List.Last`, `List.Equal`, `Encode`, `IsPresent`,
  `OrNull`. The matrix, the windows and the runs of a bot have keys in a fixed order, which `Object` would sort.
  §5.1 is up to date.
- `verdictInspections` also holds the clock and looks into the memory first, so that finding, asking and remembering
  are in one place.

### Left for wave 4

`TradingServiceProxy.Send`, `InspectConnectorAuthorization` and `send`, `ApiToolDomain.BuildRequest` and
`FailureReasonDomain`. No function in `internal/` is nested deeper than 3.
