# Smart DCA & Portfolio Backtest (assistant connector) — Architecture Design

**Status:** Confirmed (autonomous run; decisions are in `BRIEF.md` A1–A13 and §8)
**Source PRD:** `.sdd/2026-12-23-backtest-smart-dca-portfolio/PRD.md`
**Tech context:** Go MCP connector · declarative tool catalog (`cmd/server/tool_catalog*.go`) · verbatim relay + `ReplayResultDomain` condensing · backend contract: go-trading `ARCH.md` §5

---

## 1. Design Goal & Guiding Principle

- **In one sentence:** the two spot replay tools declare five more optional body parameters, and `trading_get_backtest_run` shortens the two new long lists and attaches a `readingHint` to results that need explaining.
- **Guiding principle:** **explain how to ask in the catalog; explain how to read on the result.** Catalog text is paid for in every conversation, a hint only when such a result is read. The catalog has 145 gzip bytes left, so this is also what makes the feature fit.
- The connector still validates nothing and calculates nothing.

---

## 2. Change Scope

| Area | Action | What / Why |
| :--- | :--- | :--- |
| `cmd/server/tool_catalog.go` | **Modify** | `symbol` and `initialCapital` leave `backtestParameters()`, because spot and contract now disagree on whether they are required |
| `cmd/server/tool_catalog_strategy.go` | **Modify** | Add `spotBacktestParameters()`; `contractBacktestParameters()` declares its own required `symbol` and `initialCapital`; description changes in §4 |
| `internal/domain/models/domains/replay_reading_hint_domain.go` | **Add** | Chooses the hint for a finished result |
| `replay_result_domain.go` | **Modify** | Cap `deposits` and `orders`; attach the hint |
| `parameter_sweep_result_domain.go`, `walk_forward_validation_result_domain.go` | **Modify** | Write their own `readingHint` as the last key |
| `cmd/server/dependencies.go` | **Modify** | One clause in the server instructions' condensing paragraph: `depositTotalCount`, `orderTotalCount` (not counted in the `tools/list` budget) |
| `README.md`, `.sdd/UL-MAP.md` | **Modify** | Usage; vocabulary (the map is updated with this document) |
| `ApiToolDomain`, `ApiToolService`, `ApiToolController`, `TradingServiceProxy` | **Not touched** | Objects and booleans are relayed as raw JSON; refusals are relayed verbatim |
| Contract replay inputs | **Not touched** | The backend refuses these settings there |
| Size budgets in the tests | **Not touched** | 8 KiB per tool, 140 KiB raw, 35 KiB gzip |

No new tool, endpoint, wait tier or environment variable.

---

## 3. New Classes / Modules

| Name | Kind | Responsibility | Collaborators | Satisfies |
| :--- | :--- | :--- | :--- | :--- |
| `ReplayReadingHintDomain` | Domain model | Built from a result's raw fields. `Hint() (string, bool)`: recognises Smart DCA by the key `twr` and a portfolio by the key `symbolResults`; returns one hint, the other, or both joined; `false` for anything else | Used by `ReplayResultDomain` | US-02, US-03 |

### Hint content (Traditional Chinese, one constant each)

- **Smart DCA:** lead with `twr` (deposits removed), `xirr` (annualised, deposit dates counted) and `dcaBaselineComparison` (`costReductionPct`: how much cheaper the average cost is; `excessShares`: extra shares against buying in full on each period's first trading day). Never divide `finalEquity` by `totalDepositedCapital`. Rates are fractions: 0.02 is 2%. `summary.totalReturnRate` equals `twr`. `monthlyStats` has complete months only. `closedTrades` is empty because nothing is sold; purchases are in `orders`, where `forceDeployAtPeriodEnd` is a forced period-end purchase. `currentMonthRemainingBudget` is the week's budget for weekly deposits.
- **Portfolio:** `summary` and `equityCurve` are combined; `totalTradeCount` counts all symbols; `correlationMatrix` rows and columns follow `portfolio.symbols`; per-symbol figures are in `symbolResults`.
- **Both together:** the top-level `dcaBaselineComparison` is null by design; read it in each `symbolResults[]`.
- **Shared ending:** null means it cannot be worked out, not 0. Taiwan splits are restored; **cash dividends are not**.
- **Sweep and walk-forward:** the sentences removed from the tool description in §4.3, unchanged in meaning.

---

## 4. Modified Components

### 4.1 Tool inputs

On `trading_backtest_strategy_script` and `trading_backtest_trading_strategy` only:

| Parameter | Kind | Required | Description (kept to a few words) |
| :--- | :--- | :--- | :--- |
| `symbol` | string | **no** (was yes) | May be left out with `portfolio` |
| `initialCapital` | string | **no** (was yes) | Not for `dcaAccumulation`; needed otherwise |
| `executionMode` | string | no | `singlePosition` (default) or `dcaAccumulation`; points to `trading_get_backtest_run` |
| `recurringDeposit` | object | no | Deposit, for `dcaAccumulation` |
| `orderSizing` | object | no | Size of each purchase, for `dcaAccumulation` |
| `allowScaleIn` | boolean | no | Buy again while holding |
| `portfolio` | object | no | Points to `trading_get_backtest_run` |

Shapes, as the backend defines them:

```json
{
  "executionMode": "dcaAccumulation",
  "allowScaleIn": true,
  "recurringDeposit": { "amount": "10000", "interval": "monthly", "depositDay": "firstTradingDay", "forceDeployDaysBeforeEnd": 2 },
  "orderSizing": { "mode": "fixedAmount", "value": "5000" },
  "portfolio": { "symbols": ["0050", "2330", "2454"], "weights": ["0.5", "0.3", "0.2"] }
}
```

`depositDay` has one possible value and is left out of the description. Amounts and weights are shown as strings, like every amount in this catalog; the backend also accepts numbers.

### 4.2 Submission guide

Two paragraphs on `trading_get_backtest_run`, where the sweep and walk-forward guides already live. `trading_backtest_strategy_script` has no room.

- **Smart DCA:** spot only; starts empty; deposits on each period's first trading day; one purchase per buy signal; **never sells**; required objects with one example each; `weekly`, `halfRemainingBudget`; forced days, 0 = none; defaults (`allowScaleIn` true, `fillTiming` `nextOpen`); not accepted: `initialCapital`, `positionSizingMode`, stop-loss, take-profit.
- **Portfolio:** spot only; may be combined with Smart DCA; at most 10 symbols of one market; weights add up to 1; money is split by weight; one run.
- **Both:** not with `validationStartTime`, `parameterSweep` or `walkForwardValidation`; **ask first** when amounts or weights were not given; how to read it is in `result.readingHint`.

`trading_list_backtest_runs` gains one clause: a portfolio's `symbol` is its symbols joined by commas.

### 4.3 Making room

Measured with a throwaway prototype against the existing budget test:

| | gzip `tools/list` (limit 35,840) | `trading_backtest_strategy_script` (limit 8,192) |
| :--- | ---: | ---: |
| Today | 35,695 | 7,846 |
| Inputs and guide added, nothing removed | 36,400 | 8,383 |
| After the moves and trims below | **35,795** | **8,164** |

1. Move from `trading_get_backtest_run` to `readingHint`: "矩陣怎麼讀" with the buy-and-hold sentence after it, and "完成時 result 每窗格一列…".
2. Trim words repeated elsewhere: in `shortTermReplayNote`, the fill-timing aside (already on `fillTiming`), the pointer to condensing, the ratios' Chinese names and the per-ratio null list; in `trading_get_backtest_run`, the echoed run fields and the repeated "do not count trades".

The margin is thin (45 and 28 bytes). If final wording goes over, trim further; do not raise the limits.

### 4.4 `ReplayResultDomain`

- Replace the `closedTrades` block with one loop over (list, total key): `closedTrades`/`closedTradeTotalCount`, `deposits`/`depositTotalCount`, `orders`/`orderTotalCount`. Same limit of 100, latest kept, elements copied byte for byte. They are oldest first in the backend report; confirm this for portfolio reports when P2 lands (§8).
- When handling `result`: walk-forward, then sweep (as now), otherwise condense, then ask `ReplayReadingHintDomain`. With a hint, add `readingHint` to the result and mark it changed.
- No hint and nothing too long still returns the original text untouched. `null` results get no hint.

### 4.5 Refusals

No code change. The backend answers `400` with `{"message", "field"}`, or `message` only for a value of the wrong type. The relay hands on the whole body, so `field` (such as `portfolio.weights` or `recurringDeposit.forceDeployDaysBeforeEnd`) reaches the assistant. Tests pin this.

### 4.6 Tests to add or change

| Test | Change |
| :--- | :--- |
| `tool_catalog_smart_dca_portfolio_test.go` (new) | Spot tools declare and relay the inputs unchanged; unsaid ones are absent from the body; contract tools declare none; guide phrases; refusals verbatim |
| `replay_reading_hint_domain_test.go` (new) | Smart DCA, portfolio, both, neither |
| `replay_result_domain_test.go` | 100 and 130 orders, 60 deposits; figures intact; ordinary, running and unrecognised answers byte-identical |
| Sweep and walk-forward result tests | Expect `readingHint` |
| `TestEveryReplayStillSendsWhatItSentBefore`, `TestBothContractReplaysShareOneListExtendingTheSpotOne` | `symbol` and `initialCapital` required on contract only; spot-only inputs excluded from the comparison |
| `TestLookingAtABacktestRunTeachesReadingASweepWithoutClaimingABest`, `TestLookingAtABacktestRunTeachesWalkForwardValidation`, `TestLookingAtABacktestRunSaysAMissingBenchmarkWasNeverComputed` | Reading phrases are now asserted on the result |

---

## 5. Component Relationships

```mermaid
flowchart TD
    Spot[trading_backtest_strategy_script / trading_backtest_trading_strategy] -->|body as given| Proxy[TradingServiceProxy] --> API[(Trading service)]
    API -->|refusal, verbatim| Spot
    Get[trading_get_backtest_run] --> RR[ReplayResultDomain]
    RR -->|windows| WF[WalkForwardValidationResultDomain + readingHint]
    RR -->|axes + cells| PS[ParameterSweepResultDomain + readingHint]
    RR -->|other reports| Cap[cap equityCurve, closedTrades, deposits, orders]
    Cap --> RH[ReplayReadingHintDomain]
```

### Backend fields depended on

| Where | Fields | If renamed |
| :--- | :--- | :--- |
| Requests | `executionMode`, `allowScaleIn`, `recurringDeposit.{amount, interval, forceDeployDaysBeforeEnd}`, `orderSizing.{mode, value}`, `portfolio.{symbols, weights}` | The guide teaches a wrong shape |
| **Read by code** | `result`, `result.twr`, `result.symbolResults`, `result.deposits`, `result.orders` | No hint or no shortening; still relayed |
| Named in hints | `xirr`, `totalDepositedCapital`, `dcaBaselineComparison.{costReductionPct, excessShares}`, `monthlyStats`, `orders[].reason`, `currentMonthRemainingBudget`, `totalTradeCount`, `correlationMatrix`, `portfolio.symbols`, `summary.{totalReturnRate, finalEquity}` | The hint names a missing field |
| Relayed only | `monthlyWinRate`, `baselineAvgEntryPrice`, `strategyAvgEntryPrice` and everything else | No effect |
| Refusals | `message`, `field` | Relayed anyway |

---

## 6. Extensibility & Handoff Notes

- **Most likely next requirement:** another tranche rule or deposit day, or another figure on the report.
- **Where it lands:** a new value is a word in the submission guide; a new figure passes through by itself and needs at most a word in a hint; another long list is one more pair in the capping loop.
- **Another kind of report:** add its recognising key and text to `ReplayReadingHintDomain`.
- **Do not hardcode:** backend limits as checks. They appear in text only.
- **Known debt:** undeclared arguments are dropped without a word, as for every tool. An assistant that invents `executionMode` on a contract tool gets an ordinary contract replay.

---

## 7. Traceability

| PRD scenario | Fulfilled by |
| :--- | :--- |
| US-01 A Smart DCA is submitted | `spotBacktestParameters()`, existing relay |
| US-01 Settings left unsaid are not filled in | `ApiToolDomain.BuildRequest` (existing) |
| US-01 An ordinary backtest is unchanged | Same; existing body tests |
| US-01 Amounts the user has not given | Submission guide (§4.2) |
| US-01 Contract backtests do not offer it | `contractBacktestParameters()` |
| US-02 The figures arrive unchanged with a reading guide | `ReplayResultDomain`, `ReplayReadingHintDomain` |
| US-02 Many purchases; Exactly 100 purchases | Capping loop (§4.4) |
| US-02 A figure that cannot be worked out; Splits and dividends | Shared hint ending |
| US-02 An ordinary report; Not finished yet | `ReplayResultDomain` untouched path |
| US-03 A portfolio is submitted; A portfolio of Smart DCA | `spotBacktestParameters()` |
| US-03 The combined report; The first-day comparison in a portfolio of Smart DCA | `ReplayReadingHintDomain` |
| US-03 Portfolios in the run list | `trading_list_backtest_runs` description |
| US-04 The trading service's refusal is passed on word for word; A refusal that names no setting | `ApiToolDomain.Relayed` (existing) |
| US-05 Size limits | §4.3, existing budget tests |
| US-05 Sweep and walk-forward guides move onto their results | `ParameterSweepResultDomain`, `WalkForwardValidationResultDomain` |

---

## 8. Risks & Open Decisions

- **Deploy the backend first.** An older backend ignores unknown fields. With `initialCapital` present, a portfolio request could run as an ordinary backtest.
- **Portfolio output was not committed when this was written** (backend at `fd7f0ba`). Smart DCA fields were checked against its code; portfolio fields come from its `ARCH.md` §5. Recheck `symbolResults`, `correlationMatrix` and the order of merged `deposits` and `orders` before building US-03.
- **Loosened inputs:** a forgotten `symbol` or `initialCapital` is now refused by the backend rather than here. It costs one round trip and leaves no run.
- **The run list does not show the execution mode.** Fixing that needs a backend field.
- **Open decisions:** none.
