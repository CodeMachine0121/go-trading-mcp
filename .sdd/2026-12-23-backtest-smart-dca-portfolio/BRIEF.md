# Smart DCA & Portfolio Backtest (assistant connector) — Requirements Brief

## Goal

The trading service can now replay a Smart DCA (定期定額累積) and a weighted portfolio of symbols (投資組合回測). The connector must let the assistant submit both on the user's behalf and explain the finished report correctly: returns that do not count deposits as profit, the comparison with buying on each period's first trading day, the monthly lines, every deposit and purchase, and how a portfolio's symbols move together. The trading service owns every rule and every figure; the connector relays, shortens and explains.

## Requirements

### 1. Submitting

- The two spot replay abilities gain the new settings. No new ability is added.
- A Smart DCA needs a deposit (amount, monthly or weekly, optional forced purchase days) and a size for each purchase. Scaling in may be switched off.
- A portfolio needs symbols and weights. It works with or without Smart DCA.
- The answer is a backtest run, as today; the report is read later.
- A single symbol is no longer demanded when a portfolio is given, and starting capital is no longer demanded for a Smart DCA. The trading service judges whether something is missing.
- A backtest that asks for nothing new is submitted exactly as before.
- When the user has not said the deposit amount, the purchase size or the weights, the assistant asks first.

### 2. Refusals

- Every refusal reaches the assistant in the trading service's own words, together with the setting it is about when the trading service names one. Nothing is judged or reworded by the connector.

### 3. Reading the report

- Looking at a finished run brings every new figure back unchanged.
- Deposits and purchases are long lists: only the latest 100 of each are shown, with the total count.
- Every finished report already carries a short reading guide. A Smart DCA or portfolio report gets one of its own, so the assistant leads with the right figures and never treats deposits as profit.
- A figure that cannot be worked out is said to be so, never given as 0.
- The run list says which runs are a Smart DCA, and shows a portfolio as its symbols joined by commas.

### 4. A lean catalogue

- The ability list stays within its size limits, and this feature adds at most 3,000 bytes to it. How to ask is written on the abilities; how to read is written on the results.

## Examples (Specification by Example)

Each example lists **only** the data that affects the behavior.

### Rule: submitting answers with a backtest run
| # | Given (only relevant data) | When | Then |
|---|---|---|---|
| 1 (happy) | Smart DCA: 10,000 monthly, 5,000 per purchase, no starting capital | The assistant submits it | A backtest run number and status, no report |
| 2 (happy) | Portfolio of 0050, 2330, 2454 at 0.5, 0.3, 0.2, no single symbol | The assistant submits it | One backtest run |
| 3 (happy) | Both together | The assistant submits it | One backtest run |
| 4 (boundary) | None of the new settings | The assistant submits it | What is sent is identical to before |
| 5 (boundary) | "Do a Smart DCA on 0050", no amounts | The user asks | The assistant asks for the amounts first |
| 6 (exception) | Contract replay | The user asks for Smart DCA or a portfolio | The assistant says only spot supports it |

### Rule: refusals arrive in the trading service's words
| # | Given | When | Then |
|---|---|---|---|
| 1 (exception) | Weights add up to 0.9 | Submitted | The trading service's sentence and the setting "weights"; no run |
| 2 (exception) | Forced purchase days −1 | Submitted | The trading service's sentence and that setting; no run |
| 3 (exception) | Single position without starting capital | Submitted | The trading service's refusal; no run |
| 4 (exception) | A refusal that names no setting | Submitted | The sentence alone, unchanged |

### Rule: long lists are shortened
| # | Given | When | Then |
|---|---|---|---|
| 1 (happy) | 130 purchases, 60 deposits | The run is looked at | The latest 100 purchases and "130 in total"; all 60 deposits and no total |
| 2 (boundary) | Exactly 100 purchases | Looked at | All 100, no total |
| 3 (boundary) | 24 monthly lines | Looked at | All 24 |

### Rule: the report says how to read it
| # | Given | When | Then |
|---|---|---|---|
| 1 (happy) | Finished Smart DCA, time-weighted return 14.25%, money-weighted 16.8% | Looked at | Both figures unchanged, with a guide to lead with them and with the first-day comparison |
| 2 (happy) | Finished portfolio | Looked at | Combined figures, per-symbol results and correlation matrix unchanged, with a guide to their order |
| 3 (happy) | Finished portfolio Smart DCA | Looked at | Both guides; the first-day comparison is read per symbol |
| 4 (boundary) | Money-weighted return cannot be worked out | Looked at | It is left empty, and the guide says that is not 0 |
| 5 (boundary) | An ordinary single-position report | Looked at | Exactly as before this feature, with the ordinary guide |
| 6 (boundary) | A Smart DCA still running | Looked at | Exactly as the trading service answered, no guide |

## Assumptions and Decisions

There was nobody to ask, so each question was settled conventionally.

| # | Question | Decision | Why |
|---|---|---|---|
| A1 | New abilities or extended ones? | Extend the two spot replay abilities and the run-reading ones | Same routes and answers; the parameter sweep and walk-forward did the same |
| A2 | Offer the settings on contract replays, only to be refused? | No | The trading service always refuses them; the list has almost no room |
| A3 | Check weights, amounts or missing settings here? | No | The trading service refuses on the spot with a clear sentence; a copy would drift |
| A4 | Symbol and starting capital are demanded today | Optional on spot replays, still demanded on contract replays | Smart DCA refuses starting capital; a portfolio needs no single symbol |
| A5 | Fill in defaults (execution mode, scale-in, fill timing)? | No; what is not said is not sent | The trading service's defaults differ by mode |
| A6 | How many deposits and purchases are shown? | Latest 100 each, plus the total | The existing rule for trades |
| A7 | Shorten the monthly lines, correlation matrix or per-symbol results? | No | One line a month; at most 10 symbols |
| A8 | Rename or reword empty figures? | No; the guide explains them | The same as the Sharpe, Sortino and Calmar ratios |
| A9 | Where does the reading guide live? | On the result, in the `readingHint` every finished report already carries | The written convention of the slimmed ability list: a guide there is paid for only when it is read |
| A10 | Raise the size limit instead? | No | A limit raised for each feature is no limit |
| A11 | User gives no amounts or weights? | Ask first | Same rule as walk-forward lengths |
| A12 | Cash dividends? | Not restored; the guide says so | Product-owner decision; splits only |
| A13 | Recognise Smart DCA runs in the run list? | Yes, by the execution mode the trading service now puts on every run; portfolios show as comma-joined symbols | It is passed on as it is; one sentence on the list ability says what it means |
| A14 | Does a single-position portfolio lose the ordinary guide? | No; it gets the ordinary guide and the portfolio one | Its combined figures are an ordinary report's |

## Out of Scope

- Smart DCA or portfolios for contract replays, sweeps or walk-forward validation.
- Any calculation, ranking or verdict by the connector.
- Restoring cash dividends.
- Charts, and comparing recorded trades with a Smart DCA.

## Open Decisions

None. A4 is the one worth a second look.

## Context / Background

- Rules and figures: `go-trading/.sdd/2026-12-23-backtest-smart-dca-portfolio/` (ignore any dividend restoration there).
- Reused: background backtest runs, shortened replay results, reading guides on results (`.sdd/2026-12-23-mcp-catalog-slimming/`).
- Recommended stages: clarify → prd → architecture → implement → contract.
