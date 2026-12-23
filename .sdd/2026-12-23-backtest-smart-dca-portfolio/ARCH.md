# Smart DCA & Portfolio Backtest (assistant connector) — Architecture Design

**Status:** Confirmed (autonomous run; decisions are in `BRIEF.md` A1–A14 and §8). Revised after the catalogue slimming was merged and the backend contract was final
**Source PRD:** `.sdd/2026-12-23-backtest-smart-dca-portfolio/PRD.md`
**Tech context:** Go MCP connector · declarative tool catalog (`cmd/server/tool_catalog*.go`) · verbatim relay + `ReplayResultDomain` condensing · backend contract: go-trading `ARCH.md` §5 at `0041d77`

---

## 1. Design Goal & Guiding Principle

- **In one sentence:** the two spot replay tools declare five more optional body parameters, and `trading_get_backtest_run` shortens the two new long lists and picks the right `readingHint` for the two new kinds of report.
- **Guiding principle:** **explain how to ask in the catalog; explain how to read on the result.** Catalog text is paid for in every conversation, a hint only when such a result is read. This is the README's 「說明要寫在哪裡」 convention, which also allows one feature at most 3,000 bytes of catalog text.
- The connector still validates nothing and calculates nothing.

---

## 2. Change Scope

| Area | Action | What / Why |
| :--- | :--- | :--- |
| `cmd/server/tool_catalog.go` | **Modify** | `symbol` and `initialCapital` leave `backtestParameters()`, because spot and contract now disagree on whether they are required |
| `cmd/server/tool_catalog_strategy.go` | **Modify** | Add `spotBacktestParameters()`; `contractBacktestParameters()` declares its own required `symbol` and `initialCapital`; description changes in §4 |
| `internal/domain/models/domains/replay_reading_hint_domain.go` | **Modify** | Recognise Smart DCA and portfolio reports, before the ordinary case |
| `replay_result_domain.go` | **Modify** | Cap `deposits` and `orders`. It already attaches the hint |
| `cmd/server/dependencies.go` | **Not touched** | The instructions' general `*TotalCount` rule already covers `depositTotalCount` and `orderTotalCount` |
| `README.md`, `.sdd/UL-MAP.md` | **Modify** | Usage; vocabulary (the map is updated with this document) |
| `ApiToolDomain`, `ApiToolService`, `ApiToolController`, `TradingServiceProxy` | **Not touched** | Objects and booleans are relayed as raw JSON; refusals are relayed verbatim |
| Contract replay inputs | **Not touched** | The backend refuses these settings there |
| Size budgets in the tests | **Not touched** | 5,120 bytes per tool, 98,304 raw, 24,576 gzip, 1,000 characters per hint |

No new tool, endpoint, wait tier or environment variable.

---

## 3. New Classes / Modules

None. `ReplayReadingHintDomain` gains two cases, checked **before** the ordinary one because both kinds of report also have a `summary`:

| Result has | Hint |
| :--- | :--- |
| `twr` | Smart DCA + prices |
| `symbolResults` | Ordinary + portfolio + prices |
| both | Smart DCA + portfolio + both together + prices |

### Hint content (Traditional Chinese, one constant each, at most 1,000 characters once joined)

- **Smart DCA:** lead with `twr` (deposits removed), `xirr` (annualised, deposit dates counted) and `dcaBaselineComparison` (`costReductionPct`: how much cheaper the average cost is; `excessShares`: extra shares against buying in full on each period's first trading day). Never divide `finalEquity` by `totalDepositedCapital`. Rates are fractions: 0.02 is 2%. `summary.totalReturnRate` equals `twr`, and `excessReturn` is `twr` minus buy-and-hold. null means it cannot be worked out, not 0. `monthlyStats` has complete months only. `closedTrades` is empty because nothing is sold; purchases are in `orders`, where `forceDeployAtPeriodEnd` is a forced period-end purchase. `currentMonthRemainingBudget` is the week's budget for weekly deposits.
- **Portfolio:** `summary` and `equityCurve` are combined; `totalTradeCount` counts all symbols; `correlationMatrix` rows and columns follow `portfolio.symbols`; per-symbol figures are in `symbolResults`. The ordinary hint comes first when it is not a Smart DCA.
- **Both together:** the top-level `dcaBaselineComparison` is null by design; read it in each `symbolResults[]`.
- **Prices:** Taiwan splits are restored; **cash dividends are not**.

---

## 4. Modified Components

### 4.1 Tool inputs

On `trading_backtest_strategy_script` and `trading_backtest_trading_strategy` only:

| Parameter | Kind | Required | Description (kept to a few words) |
| :--- | :--- | :--- | :--- |
| `symbol` | string | **no** (was yes) | May be left out with `portfolio` |
| `initialCapital` | string | **no** (was yes) | Not for `dcaAccumulation`; required otherwise |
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

Paragraphs on `trading_get_backtest_run`, where the sweep and walk-forward shapes already live, so both spot tools can point to one place. The two spot tools say in a few words that they take a Smart DCA and a portfolio, so a client that searches tools finds them.

- **Smart DCA:** spot only; starts empty; deposits on each period's first trading day; one purchase per buy signal; **never sells**; required objects with one example each; `weekly`, `halfRemainingBudget`; forced days, 0 = none; defaults (`allowScaleIn` true, `fillTiming` `nextOpen`); not accepted: `initialCapital`, `positionSizingMode`, stop-loss, take-profit.
- **Portfolio:** spot only; may be combined with Smart DCA; at most 10 symbols of one market; weights add up to 1; money is split by weight; one run.
- **Both:** not with `validationStartTime`, `parameterSweep` or `walkForwardValidation`; **ask first** when amounts or weights were not given; how to read it is in `result.readingHint`.

`trading_list_backtest_runs` gains one sentence: a portfolio's `symbol` is its symbols joined by commas, and `executionMode` `dcaAccumulation` marks a Smart DCA, whose return rate already leaves deposits out. The rows themselves are relayed untouched.

### 4.3 Budget

Before this feature: 76,161 bytes raw, 18,521 gzip, 1,344 characters of instructions. The allowance is 3,000 bytes raw; the estimate is 2,000 to 2,800. The measured result goes in `TEST-PLAN.md`. If the text goes over, apply the README's four questions; do not raise a limit or cut another feature's text.

### 4.4 `ReplayResultDomain`

- Replace the `closedTrades` block with one loop over (list, total key): `closedTrades`/`closedTradeTotalCount`, `deposits`/`depositTotalCount`, `orders`/`orderTotalCount`. Same limit of 100, latest kept, elements copied byte for byte. They are oldest first in the backend report; a portfolio's are merged and sorted by time (`BacktestPortfolioResultDomain`).
- Attaching the hint is unchanged: once, inside `result`, only when the run is finished.

### 4.5 Refusals

No code change. The backend answers `400` with `{"message", "field"}`, or `message` only for a value of the wrong type. The relay hands on the whole body, so `field` (such as `portfolio.weights` or `recurringDeposit.forceDeployDaysBeforeEnd`) reaches the assistant. Tests pin this.

### 4.6 Tests to add or change

| Test | Change |
| :--- | :--- |
| `tool_catalog_smart_dca_portfolio_test.go` (new) | Spot tools declare and relay the inputs unchanged; unsaid ones are absent from the body; contract tools declare none; guide phrases; refusals verbatim |
| `replay_reading_hint_domain_test.go` | Add Smart DCA, portfolio, both; the ordinary hint names neither |
| `replay_result_domain_test.go` | 100 and 130 orders, 60 and 130 deposits; figures intact; a running Smart DCA byte-identical |
| `TestEveryReplayStillSendsWhatItSentBefore`, `TestBothContractReplaysShareOneListExtendingTheSpotOne` | `symbol` and `initialCapital` required on contract only; spot-only inputs excluded from the comparison |

---

## 5. Component Relationships

```mermaid
flowchart TD
    Spot[trading_backtest_strategy_script / trading_backtest_trading_strategy] -->|body as given| Proxy[TradingServiceProxy] --> API[(Trading service)]
    API -->|refusal, verbatim| Spot
    Get[trading_get_backtest_run] --> RR[ReplayResultDomain]
    RR -->|windows| WF[WalkForwardValidationResultDomain]
    RR -->|axes + cells| PS[ParameterSweepResultDomain]
    WF --> RH
    PS --> RH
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
| Run rows, named in the list's description | `executionMode`, `symbol` | The description names a missing field |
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
| US-02 A figure that cannot be worked out | Smart DCA hint |
| US-02 Splits and dividends | Prices hint |
| US-02 Smart DCA in the run list | Relay (existing); `trading_list_backtest_runs` description |
| US-02 An ordinary report; Not finished yet | Ordinary case and the finished check (existing) |
| US-03 A portfolio is submitted; A portfolio of Smart DCA | `spotBacktestParameters()` |
| US-03 The combined report; The first-day comparison in a portfolio of Smart DCA | `ReplayReadingHintDomain` |
| US-03 Portfolios in the run list | `trading_list_backtest_runs` description |
| US-04 The trading service's refusal is passed on word for word; A refusal that names no setting | `ApiToolDomain.Relayed` (existing) |
| US-05 Size limits | §4.3, existing budget and repeated-sentence tests |

---

## 8. Risks & Open Decisions

- **Deploy the backend first.** An older backend ignores unknown fields. With `initialCapital` present, a portfolio request could run as an ordinary backtest.
- **Backend fields are checked** against its contract and code at `0041d77`, portfolio output and `executionMode` included. No name in this document had to change. That branch is not merged yet.
- **Loosened inputs:** a forgotten `symbol` or `initialCapital` is now refused by the backend rather than here. It costs one round trip and leaves no run.
- **Open decisions:** none.
