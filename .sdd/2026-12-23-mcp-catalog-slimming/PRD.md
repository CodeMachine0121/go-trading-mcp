# Product Requirements Document (PRD) — Slimming the Ability List

**Status:** Finalized (autonomous run; assumptions are in `BRIEF.md`)
**Version:** v1.0
**Owner:** James Hsueh
**Stakeholders:** Engineering, QA

---

## 1. Background & Goal (Why & Goal)

- **Problem Statement:** Assistants read the ability list (能力清單) before they can help. It is 145 bytes from its size limit, because each backtest feature adds its explanations to the same few abilities. The next feature, Smart DCA and portfolio backtests, fits only by deleting other text.
- **Expected Outcome:** these targets, checked by a prototype that rewrote the whole list:

| | Today | Target | Prototype |
| :--- | ---: | ---: | ---: |
| Whole list, bytes | 131,604 | **≤ 79,000 (−40%)** | 75,939 (−42%) |
| Whole list, compressed bytes | 35,695 | **≤ 20,000 (−44%)** | 18,390 (−48%) |
| Whole list, approximate tokens | 38,912 | **≤ 23,000 (−41%)** | 21,534 (−45%) |
| Largest ability, bytes | 8,047 | **≤ 4,096 (−49%)** | 3,685 (−54%) |
| General guidance, characters | 2,576 | **≤ 2,048 (−20%)** | 1,344 (−48%) |

  Approximate tokens count one per Chinese or full-width character and one per four other characters.

- **New limits from then on:**

| | Old limit | New limit | Room above the target |
| :--- | ---: | ---: | ---: |
| Whole list, bytes | 143,360 | **98,304** | 19,304 |
| Whole list, compressed bytes | 35,840 | **24,576** | 4,576 |
| One ability, bytes | 8,192 | **5,120** | 1,024 |
| General guidance, characters | none | **2,048** | — |

  Smart DCA and portfolio backtests need about 2,000 bytes (about 560 compressed), so the room holds roughly eight features of that size.

- **Out of Scope:** new abilities, settings or trading rules; merging, renaming or removing abilities; the Smart DCA and portfolio feature; shortening answers further than today.

---

## 2. User Personas

- **Primary Role(s):** a signed-in user working through an AI assistant; the engineer who adds the next feature.
- **Usage Context:** every conversation in which the connector is switched on.

---

## 3. User Stories & Acceptance Criteria

### US-01 — [priority: P0] A much smaller list
**As a** user, **I want** the ability list to be small, **so that** the assistant keeps room for my work.

```gherkin
Scenario: The targets are met
  Given the list is 131,604 bytes and its largest ability is 8,047 bytes
  When the slimming is finished
  Then the list is at most 79,000 bytes, 20,000 bytes compressed and 23,000 approximate tokens
  And no ability is over 4,096 bytes
  And the general guidance is at most 2,048 characters

Scenario: The change is reported
  When the slimming is finished
  Then a report shows bytes, compressed bytes and approximate tokens before and after
  And it shows the ten largest abilities before and after

Scenario: The next feature fits
  Given the slimmed list
  When the Smart DCA and portfolio settings and their submission guide are added
  Then every size limit still holds without removing any other text
```

### US-02 — [priority: P0] Nothing the user can do is lost
**As a** user, **I want** everything to work as before, **so that** I notice nothing but the saving.

```gherkin
Scenario: The same abilities
  When an assistant asks what the connector can do
  Then it gets the same 114 abilities with the same names
  And each has the same settings, with the same ones required

Scenario: The same requests
  Given a request that worked before the slimming
  When the assistant sends it again
  Then the trading service receives exactly what it received before

Scenario: A setting left unsaid
  Given a backtest that does not say when orders fill
  When the assistant submits it
  Then that setting is not sent

Scenario: Refusals
  Given the trading service refuses a request
  When the refusal reaches the assistant
  Then it is the trading service's own sentence, unchanged, with no reading guide

Scenario: Real money and credentials
  Given a user asks to switch on automatic orders, or offers an exchange key
  When the assistant reads its guidance
  Then it is told that only the user can do this, on the website
  And it is told never to ask for the key and not to repeat it
  And it is told that a contract bot with automatic orders on really trades on the user's account
```

### US-03 — [priority: P0] How to read arrives with the answer
**As a** user, **I want** the assistant to get the reading guide together with the figures, **so that** it explains them correctly.

```gherkin
Scenario: A finished backtest
  Given a finished spot backtest
  When the assistant looks at the run
  Then every figure is exactly as the trading service gave it
  And the guide says to judge by the excess return first, and by the validation part when there is one
  And the guide says an empty figure does not apply and is not 0

Scenario: A finished contract backtest
  Given a finished contract backtest
  When the assistant looks at the run
  Then the guide also explains liquidations, funding fees and openings blocked by the trading specification

Scenario Outline: Other kinds of result carry their own guide
  Given a finished <result>
  When the assistant looks at it
  Then its figures are as before
  And its guide says <point>

  Examples:
    | result                  | point                                                              |
    | parameter sweep         | describe the matrix and do not name a best cell                    |
    | walk-forward validation | lead with the efficiency and the combined validation return        |
    | symbol screening        | passing is not advice to buy or sell                               |

Scenario: A strategy bot
  Given a strategy bot
  When the assistant reads its settings and state
  Then the guide tells a halt of the whole bot from a halt of one watched symbol

Scenario: Not finished yet
  Given a backtest or symbol screening that is still running
  When the assistant looks at it
  Then the answer is identical to the trading service's, with no guide

Scenario: An answer the connector does not recognise
  Given an answer that is not in the expected shape
  When it reaches the assistant
  Then it is identical to the trading service's, with no guide
```

### US-04 — [priority: P0] The list stays slim
**As an** engineer adding a feature, **I want** clear limits and a rule for where text goes, **so that** nobody has to slim the list again.

```gherkin
Scenario Outline: The size of one ability is checked
  Given an ability of <size> bytes
  When the checks run
  Then it is <verdict>

  Examples:
    | size  | verdict                                       |
    | 5,120 | accepted                                      |
    | 5,121 | refused, naming the ability and its size      |

Scenario: The whole list is over its limit
  Given a list of 98,305 bytes
  When the checks run
  Then it is refused, stating its size and the limit

Scenario: A long sentence on two abilities
  Given the same sentence of 30 or more characters on two abilities
  When the checks run
  Then it is accepted

Scenario: A long sentence on three abilities
  Given the same sentence of 30 or more characters on three abilities
  When the checks run
  Then it is refused, naming the sentence and the abilities

Scenario: The written rule
  When an engineer opens the instructions for adding an ability
  Then they say where each kind of explanation belongs
  And they say one feature may add at most 3,000 bytes to the list
  And they give the limits and what to do when text does not fit
```

### US-05 — [priority: P0] Shared rules are said once
**As a** user, **I want** shared rules said once, **so that** I do not pay for them many times.

```gherkin
Scenario: Administrator-only abilities
  When an assistant connects
  Then the general guidance says to pass the refusal on as it is, not to retry, and not to explain how to become an administrator
  And each of the nine administrator abilities carries only a short mark

Scenario: Setting formats
  When an assistant connects
  Then the general guidance gives the formats of amounts, percentages, times, intervals, market kinds and script parameters once
```

---

## 4. Business Flow & Logic

- **Where an explanation belongs**, asked in this order:
  1. Does the trading service's refusal or the answer already say it? Leave it out, unless running into it is costly or misleading.
  2. Is it about reading an answer? Put it in that answer's reading guide.
  3. Do three or more abilities need it? Put it in the general guidance.
  4. Otherwise, put it once on the ability that takes the request.
- **Always in plain sight:** warnings about real money and credentials, and asking before a user's record is deleted.
- **Edge Cases:** an unreachable trading service, or a wait that runs out, is reported as today, with no guide.

---

## 5. UI/UX Design & Interaction

- All assistant-facing text stays in Traditional Chinese and uses the terms in `UL-MAP.md`.

---

## 6. Non-Functional Requirements

- **Performance:** the limits in §1. A reading guide is at most 1,000 characters.
- **Security:** acts as the authorised user, as today.
- **Compatibility:** assistants already connected, and permissions users have saved by ability name, keep working.

---

## 7. Dependencies & Risks

- **Dependencies:** none on the trading service. Smart DCA and portfolio backtests should follow this, and their specification needs the changes in `ARCH.md` §9.
- **Known Risks:**
  - An assistant that ignores the general guidance loses the shared formats and learns them from refusals.
  - Less advance warning means a few more refused first attempts.
  - Approximate tokens are an estimate; bytes are what is enforced.

---

## 8. Appendix

- `BRIEF.md`, `ARCH.md`, `WORDING.md` (draft texts)
