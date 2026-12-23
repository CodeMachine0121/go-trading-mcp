# Slimming the Ability List — Requirements Brief

## Goal

Every assistant that connects reads the ability list (能力清單) before it can help. The list has grown until it is 145 bytes from its size limit, because each new backtest feature adds its explanations to the same few abilities. Slim it once, by enough that the next features fit, and change where explanations live so that it does not fill up again. Nothing the user can do through the assistant changes.

## Requirements

### 1. A large, measured reduction

- The whole list becomes at least 40% smaller. The largest ability becomes about half its present size.
- The reduction is reported before and after, in bytes and approximate tokens.

### 2. Explanations live where they are used

- **A rule shared by many abilities** is said once, in the general guidance given when an assistant connects.
- **How to ask** stays with the ability that takes the request.
- **How to read an answer** arrives with the answer, as a reading guide (讀法提示).
- **What the trading service will refuse** is left to its own refusal, which already says what is wrong. The exceptions are refusals that are costly or misleading to run into.
- Warnings about real money, credentials and deleting a user's records stay in plain sight.

### 3. Nothing is lost

- The same 114 abilities, names and settings, with the same settings required.
- What is sent to the trading service is the same. Its refusals are passed on word for word.
- Figures in answers are unchanged. The only addition is the reading guide.

### 4. It stays slim

- New, lower size limits, with stated room for future features.
- A written rule for adding explanations, including how much one feature may add.

## Examples (Specification by Example)

### Rule: the list is much smaller and leaves room
| # | Given (only relevant data) | When | Then |
|---|---|---|---|
| 1 (happy) | The list is 131,604 bytes | It is slimmed | At most 79,000 bytes |
| 2 (happy) | The largest ability is 8,047 bytes | It is slimmed | No ability is over 4,096 bytes |
| 3 (boundary) | An ability of exactly 5,120 bytes | The size check runs | Accepted |
| 4 (exception) | An ability of 5,121 bytes | The size check runs | Refused, naming the ability and its size |
| 5 (boundary) | Smart DCA and portfolio settings are added to the slimmed list | The size check runs | Accepted, with no other text removed |

### Rule: a shared rule is said once
| # | Given | When | Then |
|---|---|---|---|
| 1 (happy) | The administrator-only rule, now on nine abilities | An assistant connects | The full rule is in the general guidance; each of the nine carries only a short mark |
| 2 (boundary) | The same long sentence on two abilities | The check runs | Accepted |
| 3 (exception) | The same long sentence on three abilities | The check runs | Refused, naming the sentence and the abilities |

### Rule: how to read arrives with the answer
| # | Given | When | Then |
|---|---|---|---|
| 1 (happy) | A finished backtest | The assistant looks at the run | Every figure as before, plus a guide to judge by excess return first |
| 2 (happy) | A finished contract backtest | Looked at | The guide also covers liquidations and funding fees |
| 3 (happy) | A finished parameter sweep or walk-forward validation | Looked at | The guide for that kind only |
| 4 (happy) | A strategy bot; a symbol screening | Looked at | Their own guide |
| 5 (boundary) | A backtest that is still running | Looked at | Exactly the trading service's answer, no guide |
| 6 (exception) | A refusal | Any of these | Exactly the trading service's words, no guide |
| 7 (exception) | An answer the connector does not recognise | Looked at | Passed on untouched, no guide |

### Rule: nothing else changes
| # | Given | When | Then |
|---|---|---|---|
| 1 (happy) | Any request that worked before | Sent again | The trading service receives the same thing |
| 2 (boundary) | A setting the user did not mention | Sent | It is still not sent |
| 3 (exception) | A user asks to switch on automatic orders or offers an exchange key | The assistant reads its guidance | It is still told that only the website can do this, and never to ask for the key |

## Assumptions and Decisions

There was nobody to ask, so each question was settled conventionally.

| # | Question | Decision | Why |
|---|---|---|---|
| A1 | Merge near-duplicate abilities (spot and contract)? | No. All 114 names stay | Merging saves at most 19,000 bytes, and only if every merged ability cost nothing. It would break connected assistants, saved permissions and tests, and put two sets of rules in one form. The target is met without it |
| A2 | Does the trading website or its built-in assistant depend on these names? | No | Neither uses any of them; the built-in assistant has its own abilities. The dependants are outside: connected assistants and the users' saved permissions |
| A3 | Add one ability that hands out guides on request? | Not now | It costs an extra step that an assistant can skip, and the target is met without it. It is the next step if an ability can no longer fit |
| A4 | Do ordinary backtests get a guide too? | Yes | Their guide is the largest text in the list. The Smart DCA specification says they get none, so it must change |
| A5 | Answers that are plain lists? | No guide; their short explanation stays with the ability | Adding one would change the shape of the answer |
| A6 | May the general guidance grow freely? | No, it gets a limit too | It is paid for in every conversation, and some assistants cut it off when it is long |
| A7 | How is "approximate tokens" counted? | One per Chinese or full-width character, one per four other characters | Repeatable without any outside tool. It is an estimate |
| A8 | Drop explanations of limits the trading service checks? | Yes, unless being refused is costly or misleading | The refusal names the limit. The price is one more round trip |
| A9 | Which language? | Traditional Chinese, as today | It is the users' language |

## Out of Scope

- New abilities, settings or trading rules.
- Merging, renaming or removing abilities.
- The Smart DCA and portfolio feature itself.
- Shortening answers further than today.

## Open Decisions

None. A1 and A4 are the ones worth a second look.

## Context / Background

- The previous slimming was on 2026-12-06. Five backtest features have since filled the room it made.
- Recommended stages: clarify → prd → architecture → implement → contract.
