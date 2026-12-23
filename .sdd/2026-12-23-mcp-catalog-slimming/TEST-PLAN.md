# Test Plan — Slimming the Ability List

**Mode:** code-first. Expected outcomes pinned from `PRD.md` before the tests were written.

| ID | Story | Case | Expected outcome | Status |
|----|-------|------|------------------|--------|
| C1 | US-01 | Targets | raw ≤ 79,000; gzip ≤ 20,000; approximate tokens ≤ 23,000; every ability ≤ 4,096; instructions ≤ 2,048 characters | done |
| C2 | US-01 | Before/after report | bytes, gzip, approximate tokens and the ten largest abilities, both sides, in the feature folder | done |
| C3 | US-02 | Same abilities | the same 114 names; every parameter name, type and required list identical to `d822477` | done |
| C4 | US-02 | Same requests; a setting left unsaid | existing request tests pass unedited; an unsaid setting is not sent | done |
| C5 | US-02 | Refusals | the refusal reaches the assistant byte for byte, no `readingHint` | done |
| C6 | US-02 | Real money and credentials | instructions say: only the user, on the website; never ask for the key, do not repeat it; a contract bot with automatic orders on really trades | done |
| C7 | US-03 | Finished spot backtest | result unchanged except a last key `readingHint`: judge by `excessReturn` first, by `validation` when there is one, null is not 0 | done |
| C8 | US-03 | Finished contract backtest | the guide also explains `liquidationExitCount`, `totalFundingFee`, `blockedOpeningCount` | done |
| C9 | US-03 | Sweep, walk-forward, screening | describe the matrix, no best cell; lead with efficiency and combined validation return; passing is not advice | done |
| C10 | US-03 | Strategy bot (get, create, update, run now) | the guide tells a whole-bot halt from one symbol's halt | done |
| C11 | US-03 | Still queued or running | identical to the trading service's answer | done |
| C12 | US-03 | Unrecognised shape | identical to the trading service's answer | done |
| C13 | US-04 | Limits | raw 98,304; gzip 24,576; one ability 5,120 accepted, 5,121 refused naming it and its size; instructions 2,048 | done |
| C14 | US-04 | Long sentence (30+ characters) | on two abilities accepted; on three refused naming the sentence and the abilities | done |
| C15 | US-04 | Written rule | README says where each explanation belongs, 3,000 bytes per feature, the limits, what to do when text does not fit | done |
| C16 | US-05 | Administrator-only | instructions: relay as is, no retry, do not explain how to become one; nine abilities start with 【管理員】 | done |
| C17 | US-05 | Setting formats | instructions give amounts, percentages, times, intervals, market kinds and script parameters | done |
| C18 | §6 | Guide length | every guide ≤ 1,000 characters | done |

## Result

- All tests pass. Changed functions in `internal/domain/models/domains` have 100% statement coverage (`go test -cover`; Go does not measure branches).
- 35 mutations made by hand in an isolated copy, all caught by a test. The single-ability limit was checked at 5,120 (accepted) and 5,121 bytes (refused by name and size).
- C3 was a one-off comparison of both `tools/list` answers without descriptions: identical.
