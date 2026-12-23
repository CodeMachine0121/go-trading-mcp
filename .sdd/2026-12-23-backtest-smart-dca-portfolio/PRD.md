# Product Requirements Document (PRD) — Smart DCA & Portfolio Backtest (assistant connector)

**Status:** Finalized (autonomous run; assumptions are in `BRIEF.md`)
**Version:** v1.1 (after the ability list was slimmed and the trading service's contract was final)
**Owner:** James Hsueh
**Stakeholders:** Engineering, QA

---

## 1. Background & Goal (Why & Goal)

- **Problem Statement:** The trading service can replay a Smart DCA (定期定額累積) and a portfolio (投資組合回測), but the assistant cannot ask for either. It would also misread the report, for example by counting deposits as profit.
- **Expected Outcome:**
  - The assistant submits both through the spot replay abilities it already has.
  - It reads the finished report correctly and leads with the right figures.
  - No ability is added, and the ability list grows by at most 3,000 bytes.
- **Out of Scope:** contract replays, sweeps and walk-forward validation over Smart DCA or portfolios; any calculation or verdict by the connector; cash-dividend restoration; charts.

---

## 2. User Personas

- **Primary Role(s):** a signed-in user working through an AI assistant.
- **Usage Context:** asks "would monthly DCA with this signal have beaten buying on the 1st?", and comes back later for the answer.

---

## 3. User Stories & Acceptance Criteria

### US-01 — [priority: P0] Submit a Smart DCA backtest
**As a** user, **I want** the assistant to submit a Smart DCA backtest, **so that** I need not fill in the form myself.

```gherkin
Scenario: A Smart DCA is submitted
  Given a monthly deposit of 10000 and 5000 per purchase, with no starting capital
  When the assistant submits the spot backtest
  Then the trading service receives those settings exactly as given
  And the answer is a backtest run with its number and status, and no report

Scenario: Settings left unsaid are not filled in
  Given a Smart DCA that does not say whether scaling in is allowed or when orders fill
  When the assistant submits it
  Then neither setting is sent

Scenario: An ordinary backtest is unchanged
  Given a backtest with none of the new settings
  When the assistant submits it
  Then what is sent is identical to what was sent before this feature

Scenario: Amounts the user has not given
  Given the user asks for a Smart DCA without a deposit amount or purchase size
  When the assistant reads the ability's description
  Then the description tells it to ask the user first

Scenario: Contract backtests do not offer it
  When the assistant looks at the contract replay abilities
  Then they offer neither Smart DCA nor portfolio settings
  And they still demand a symbol and starting capital
```

### US-02 — [priority: P0] Read a Smart DCA report
**As a** user, **I want** the assistant to explain the report without counting deposits as profit, **so that** I can trust its conclusion.

```gherkin
Scenario: The figures arrive unchanged with a reading guide
  Given a finished Smart DCA with a time-weighted return of 14.25% and a money-weighted return of 16.8%
  When the assistant looks at the run
  Then both figures, the total deposited capital, the monthly win rate, the first-day DCA comparison and every monthly line are exactly as the trading service gave them
  And the report carries a guide saying to lead with the two returns and the first-day comparison
  And the guide says not to divide final equity by deposited capital

Scenario: Many purchases
  Given a finished Smart DCA with 130 purchases and 60 deposits
  When the assistant looks at the run
  Then it gets the latest 100 purchases and is told there were 130
  And it gets all 60 deposits with no total added

Scenario: Exactly 100 purchases
  Given a finished Smart DCA with 100 purchases
  When the assistant looks at the run
  Then it gets all 100 and no total is added

Scenario: A figure that cannot be worked out
  Given a finished Smart DCA whose money-weighted return cannot be worked out
  When the assistant looks at the run
  Then that figure is empty
  And the guide says empty means it cannot be worked out, not 0

Scenario: Splits and dividends
  When the assistant reads the guide of a finished Smart DCA or portfolio
  Then it says Taiwan stock splits are restored and cash dividends are not

Scenario: An ordinary report
  Given a finished single-position backtest short enough not to be shortened
  When the assistant looks at the run
  Then every figure is identical to the trading service's
  And the report carries the ordinary guide, exactly as before this feature
  And that guide mentions neither Smart DCA nor portfolios

Scenario: Not finished yet
  Given a Smart DCA that is still running
  When the assistant looks at the run
  Then the answer is identical to the trading service's, with no guide

Scenario: Smart DCA in the run list
  Given a Smart DCA run and a single-position run
  When the assistant lists backtest runs
  Then each run's execution mode is exactly as the trading service gave it
  And the list's description says which mode is a Smart DCA
```

### US-03 — [priority: P1] Submit and read a portfolio backtest
**As a** user, **I want** the assistant to backtest several weighted symbols at once, **so that** I get enough trades from one run.

```gherkin
Scenario: A portfolio is submitted
  Given the symbols 0050, 2330 and 2454 with weights 0.5, 0.3 and 0.2, and no single symbol
  When the assistant submits the spot backtest
  Then the trading service receives the symbols and weights exactly as given
  And the answer is one backtest run

Scenario: A portfolio of Smart DCA
  Given that portfolio with a monthly deposit of 10000 and 5000 per purchase
  When the assistant submits it
  Then both groups of settings are sent together in one backtest run

Scenario: The combined report
  Given a finished portfolio of 3 symbols
  When the assistant looks at the run
  Then the total trade count, the per-symbol results and the 3 by 3 correlation matrix are unchanged
  And the guide says the matrix follows the order of the portfolio's symbols
  And without Smart DCA it also carries the ordinary guide, because the combined figures are read the same way

Scenario: The first-day comparison in a portfolio of Smart DCA
  Given a finished portfolio of Smart DCA
  When the assistant looks at the run
  Then the guide says to read the first-day comparison symbol by symbol

Scenario: Portfolios in the run list
  When the assistant lists backtest runs
  Then the list's description says a portfolio shows its symbols joined by commas
```

### US-04 — [priority: P0] Clear refusals
**As a** user, **I want** to hear exactly why a backtest was refused, **so that** I can fix it.

```gherkin
Scenario Outline: The trading service's refusal is passed on word for word
  Given the trading service refuses <problem>
  When the assistant submits the backtest
  Then the assistant gets the trading service's sentence and the setting it names, unchanged
  And there is no backtest run number

  Examples:
    | problem                                     |
    | weights that add up to 0.9                  |
    | a forced purchase of -1 days                |
    | a Smart DCA with starting capital           |
    | a single position without starting capital  |
    | no symbol and no portfolio                  |

Scenario: A refusal that names no setting
  Given the trading service refuses with a sentence only
  When the assistant submits the backtest
  Then the assistant gets that sentence unchanged
```

### US-05 — [priority: P0] The ability list stays lean
**As a** user, **I want** the list to stay small, **so that** the assistant keeps room for my work.

```gherkin
Scenario: Size limits
  When the ability list is handed to an assistant
  Then it has as many abilities as before
  And the whole list is at most 98,304 bytes, 24,576 compressed, and each ability at most 5,120
  And this feature added at most 3,000 bytes to the list
  And no sentence of 30 or more characters appears on more than two abilities
```

---

## 4. Business Flow & Logic

- **Flow:** the assistant collects amounts and weights → submits → tells the user the run number → looks at the run → explains it, guide first.
- **Core Business Rules:**
  - The connector relays settings and refusals untouched, and fills in nothing.
  - Only deposits, purchases, trades and the equity curve are shortened. Figures never change.
  - A guide appears on every finished result the connector recognises, and nowhere else. A guide is at most 1,000 characters.
- **Edge Cases:**
  - An answer the connector does not recognise is passed on untouched.
  - An unreachable trading service, or a wait that runs out, is reported as today.

---

## 5. UI/UX Design & Interaction

- Descriptions and guides are in Traditional Chinese, like every other ability.
- The settings' meaning and format are described once, on the ability that reads a run; the settings themselves point there.

---

## 6. Non-Functional Requirements

- **Performance:** the size limits for one ability, the whole list and one guide are unchanged.
- **Security:** acts as the authorised user, as today.
- **Compatibility:** ordinary backtests are sent and answered as before.

---

## 7. Dependencies & Risks

- **Dependencies:** the trading service's Smart DCA and portfolio backtests must be live first. An older one may ignore the new settings.
- **Known Risks:** the guide of a portfolio carries the ordinary guide too and is close to 1,000 characters.

---

## 8. Appendix

- `BRIEF.md`; `go-trading/.sdd/2026-12-23-backtest-smart-dca-portfolio/`
