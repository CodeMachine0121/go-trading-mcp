# Slimming the Tool Catalogue — Architecture Design

**Status:** Confirmed (autonomous run; decisions are in `BRIEF.md` A1–A9 and §5)
**Source PRD:** `.sdd/2026-12-23-mcp-catalog-slimming/PRD.md`
**Tech context:** Go MCP connector · declarative tool catalogue (`cmd/server/tool_catalog*.go`) · verbatim relay with response condensing

---

## 1. Design Goal & Guiding Principle

- **In one sentence:** rewrite the catalogue's text to at most 79,000 bytes, move reading guidance onto results as `readingHint`, and guard both with tighter tests.
- **Guiding principle:** **the catalogue explains how to ask; the result explains how to read.** A new backtest figure then costs nothing in `tools/list`.

A prototype replaced every text (`WORDING.md`) in a throwaway copy and ran the real size test:

| | Today | Prototype | Commit to |
| :--- | ---: | ---: | ---: |
| Raw `tools/list` | 131,604 | 75,939 | ≤ 79,000 |
| Go gzip | 35,695 | 18,390 | ≤ 20,000 |
| Approximate tokens | 38,912 | 21,534 | ≤ 23,000 |
| — tool descriptions (bytes) | 59,114 | 21,101 | |
| — parameter descriptions (bytes) | 35,838 | 18,376 | |
| — names and schema (bytes) | 36,652 | 36,462 | cannot shrink without merging tools |
| Server instructions (characters) | 2,576 | 1,344 | ≤ 2,048 |

All 114 names, parameter names, types and required lists were compared and are identical. The gap between prototype and commitment, 3,061 bytes, is for wording the implementer decides to put back.

| Ten largest today | Before | Prototype | |
| :--- | ---: | ---: | ---: |
| `trading_create_strategy_bot` | 8,047 | 2,905 | −64% |
| `trading_backtest_contract_strategy_script` | 8,043 | 3,685 | −54% |
| `trading_backtest_strategy_script` | 7,846 | 3,072 | −61% |
| `trading_update_strategy_bot` | 6,473 | 2,934 | −55% |
| `trading_backtest_contract_trading_strategy` | 5,285 | 2,664 | −50% |
| `trading_backtest_trading_strategy` | 4,534 | 2,397 | −47% |
| `trading_create_strategy_script` | 4,261 | 2,223 | −48% |
| `trading_get_backtest_run` | 4,153 | 1,704 | −59% |
| `trading_list_strategy_bot_runs` | 2,559 | 1,175 | −54% |
| `trading_calculate_contract_indicator` | 2,517 | 1,256 | −50% |

---

## 2. Change Scope

| Area | Action | What / Why |
| :--- | :--- | :--- |
| `cmd/server/tool_catalog*.go` | **Modify** | Texts only, from `WORDING.md`. Remove the note constants that end up unused. Bot and screening entries declare their hint |
| `cmd/server/dependencies.go` | **Modify** | Instructions replaced by the version in `WORDING.md` §1 |
| `internal/domain/models/domains/` | **Add / Modify** | `ReadingHintDomain`, `ReplayReadingHintDomain`; `ReplayResultDomain` and `ApiToolDomain` attach hints |
| `cmd/server/*_test.go`, `domains/tests/` | **Modify** | §7 and §8 |
| `README.md`, `.sdd/REVIEW.md` | **Modify** | The convention (§6). `UL-MAP.md` is updated with this document |
| Tool names, parameters, types, required lists, paths, wait tiers | **Not touched** | PRD US-02 |
| `ToolParameterVo`, `ApiToolService`, `ApiToolController`, `TradingServiceProxy` | **Not touched** | Relay and refusals stay as they are |
| Condensing limits (200 points, 100 trades, 50 runs…) | **Not touched** | Out of scope |

---

## 3. New Classes / Modules

| Name | Kind | Responsibility | Collaborators | Satisfies |
| :--- | :--- | :--- | :--- | :--- |
| `ReadingHintDomain` | Domain model | Built from a reply and a hint. Adds `readingHint` as the last key of a JSON object, leaving every existing byte as it was. Anything that is not an object comes back untouched | — | US-03 |
| `ReplayReadingHintDomain` | Domain model | Built from a finished replay's raw `result`. `Hint() (string, bool)` picks the text; `false` when it recognises nothing. Holds the replay hint texts | `ReplayResultDomain` | US-03 |

### How a hint is chosen

| Reply | Recognised by | Hint (`WORDING.md` §2) |
| :--- | :--- | :--- |
| `trading_get_backtest_run` → `result` | `windows` | Walk-forward |
| | `axes` and `cells` | Sweep |
| | `summary` | Ordinary; with `summary.liquidationExitCount`, the contract text is added |
| `trading_get_strategy_bot`, `_create_`, `_update_`, `trading_run_strategy_bot_now` | `watchedSymbols` | Strategy bot |
| `trading_get_symbol_screening_run` | `candidates`, and `status` is neither `queued` nor `running` | Screening |

- For backtests the hint goes **inside `result`**, once. `inSample` and `validation` do not get their own.
- Bots and screenings get it at the top level. They declare it on the catalogue entry with one new step beside `Waiting` and the `Condensing…` steps: `ExplainedBy(hint, recognisedByField)` for a bot, `ExplainedOnceFinishedBy(hint, recognisedByField)` for a screening. The queued/running check applies only to run replies (backtests and screenings); a bot is explained in every state.
- `Relayed` condenses first, then attaches. It already returns early on a refusal, so refusals never get a hint.
- **Plain arrays get no hint** (`trading_list_strategy_bots`, short `trading_list_strategy_bot_runs`), because a wrapper would change their shape. Their short explanation stays in the description.
- `trading_start_strategy_bot` and `trading_stop_strategy_bot` get none, to avoid repeating about 500 tokens on every switch.

---

## 4. Rewriting the Text

Start from `WORDING.md`. When changing it, apply the PRD §4 questions in order. What went where:

| Text today | New home |
| :--- | :--- |
| Admin-only sentence (×9) | Instructions; each tool starts with 【管理員】 |
| Parameter kinds and `{"name":…}` shapes (×6), usage meanings (×4), interval lists, "exact decimal string", RFC3339 | Instructions, 欄位通則 |
| "負值或 >100 拒絕（正好 100 可以）" and other numeric limits | Dropped; the refusal says it |
| Report card, ratios, buy-and-hold, costs, sweep matrix, walk-forward | Replay hints |
| Contract account figures | Contract hint. Rules that affect the request stay on `trading_backtest_contract_strategy_script` |
| `watchedSymbols`, the two kinds of halt, order suggestions | Bot hint |
| Screening verdicts | Screening hint |
| Sweep and walk-forward shapes, contract candle fields, order-flow reach | Stay once, on the tool that already holds them, shortened |

Two rules for the wording:

- **Money and credentials stay visible.** The web-only rule and "never ask for the key" are in the instructions **and** on `trading_get_binance_trading_key_status`. "Confirm which one first" stays on both delete-trade tools.
- **Shared parameter lists stay shared in code.** Do not fork a list to save bytes.

### Why the instructions have a limit

They are paid for in every conversation. Claude Code also cuts them off, at 4,096 characters, and at 2,048 before v2.1.296 ([documentation](https://code.claude.com/docs/en/mcp), read 2026-12-23). Today's 2,576 characters are therefore already cut on older versions. With tool search on, which is Claude Code's default, tool descriptions load only when needed but instructions always load. So a rule moves there only when at least three tools need it.

---

## 5. Consolidation Decision: Keep All 114 Tools

| | Merge spot and contract pairs | **Keep (chosen)** |
| :--- | :--- | :--- |
| Saving | At most 19,172 bytes over 29 pairs, if the smaller tool of each pair vanished completely. Real savings are lower: merged tools need a market parameter and both sets of rules | 0 |
| Breaks | Connected assistants, saved permissions by tool name, `everyAbilityTheTradingServiceOffers`, the external acceptance suite's count of 114 | Nothing |
| Risk | Required fields differ by market, so the schema would have to loosen them. The wrong market gives a plausible but wrong answer | None |

`UL-MAP.md` already keeps the two lines apart on purpose. Tracked non-`.sdd` files of `go-trading`, `go-trading-frontend`, `go-trading-deploy`, `Go-Trading-Landing` and `go-trading-market-data` were searched: none uses an MCP tool name. The in-app assistant has its own abilities (such as `create_trading_strategy`), so the dependants are external AI clients.

Reconsider only if names and schema alone (36 KB) become the problem.

---

## 6. The Written Convention

Goes into `README.md` under 「新增一件能力」, in Traditional Chinese like the rest of that file. `.sdd/PROJECT.md` does not exist here and the README already holds this repository's conventions.

```markdown
### 說明要寫在哪裡

說明的每個字，每次載入能力清單都要付一次。依序問：

1. 交易服務拒絕時會自己說，或回覆裡看得出來？**不寫**（除非踩到的代價很大或會誤導）。
2. 是「怎麼讀結果」？寫進那份回覆的 `readingHint`。
3. 三件以上能力都需要？寫進系統說明（`dependencies.go` 的 `Instructions`）。
4. 其餘寫在收下這個請求的那一件能力上，**只寫一次**；參數說明以一句為限。

真的動到錢、金鑰、刪除使用者紀錄的警告，一律留在看得到的地方。

| 預算 | 上限 |
| :--- | ---: |
| 整份 `tools/list` | 96 KiB（98,304 bytes） |
| 整份 gzip 後 | 24 KiB（24,576 bytes） |
| 單一能力 | 5 KiB（5,120 bytes） |
| 系統說明 | 2,048 字 |
| 一段 `readingHint` | 1,000 字 |
| **一個功能新增的清單文字** | **3,000 bytes** |

放不下時先照上面四問搬走，**不要調高上限**，也不要刪別的功能的說明來騰位子。
單一能力真的放不下時，下一步是新增一件「讀說明」的能力，另開一份規格。
```

Replace the README's two mentions of the 8 KiB and 35 KiB limits (parameter sweep and walk-forward sections), and say there that the reading guides are now on the result. Add one line to `.sdd/REVIEW.md` under *Fail conditions*: "Catalogue budget: a size limit raised, or how-to-read text added to a tool description instead of a `readingHint`."

---

## 7. Budget Tests

In `TestTheCatalogStaysWithinPayloadSizeBudgets`:

| Check | Old | New | Prototype | Headroom above commitment |
| :--- | ---: | ---: | ---: | ---: |
| Raw | 143,360 | **98,304** | 75,939 | 19,304 (24%) |
| Gzip | 35,840 | **24,576** | 18,390 | 4,576 (23%) |
| Single tool | 8,192 | **5,120** | 3,685 | 1,024 (25%) |
| Instructions, characters | — | **2,048** | 1,344 | — |

- Move the limits to one shared set of test constants. `TestTheAssembledConnectorServesJsonAndGzipOverTheWireWithinBudget` repeats 35 KiB and 140 KiB today and must use the same ones.
- Extend its log line with approximate tokens and the ten largest tools. That log, run before and after, **is the before/after report**; paste both into `CONTRACT.md`.
- New `TestNoLongSentenceIsRepeatedAcrossAbilities`: split descriptions on `。`, `；` and line breaks; a sentence of 30 or more characters may appear in at most two tools. Today 11 sentences break this; the prototype breaks none.
- New check that every reading hint is at most 1,000 characters. The longest, ordinary plus contract, is 832.

Smart DCA and portfolio inputs with their guide were added to the prototype: +2,018 raw and about +560 gzip. `trading_get_backtest_run` became 2,647 bytes and `trading_backtest_strategy_script` 3,583. Everything fits.

---

## 8. Pinned Tests That Change

With the prototype wording, 104 of 208 top-level tests in `cmd/server` fail. **All of them check wording.** The tests of names, parameters, requests, refusals and wait tiers stay green. If a test outside this list goes red, treat it as a behaviour change and stop.

How to update each one: keep what it protects, and assert it where the text now lives. Delete an assertion only when the fact was dropped under PRD §4 question 1, and say so in the commit. Also reread the `NotContains` assertions, because they pass on any shorter text.

| Test file | Tests | Where the assertion goes |
| :--- | :--- | :--- |
| `tool_catalog_test.go` (1) | `TestWritingAStrategyBotSaysHowToSizeAPosition` | Same tool, shorter wording |
| `tool_catalog_auto_order_limit_entry_test.go` (4) | `TestDeletingABotSaysWhatToDoWhileItsEntryOrderStillRests`<br>`TestReadingABotsRoundsSaysHowEachAutoOrderEntryWent`<br>`TestRewritingAStrategyBotSaysTheEntrySlippageToleranceIsKeptWhenNotGiven`<br>`TestTheEntrySlippageToleranceSaysWhatItMeansBeforeAnythingIsSent` | Same tools |
| `tool_catalog_backtest_run_test.go` (3) | `TestEveryReplayTeachesSubmittingThenLookingAtTheRun`<br>`TestListingBacktestRunsFiltersOnlyWhatWasAsked`<br>`TestLookingAtABacktestRunTeachesHowToReadIt` | Same tools; submit rules on `trading_backtest_strategy_script` |
| `tool_catalog_binance_auto_order_test.go` (3) | `TestEveryAbilityThatAnswersWithAStrategyBotSaysAutoOrderReallyTrades`<br>`TestReadingTheBinanceTradingKeyStatusSaysHowToReportEachAnswer`<br>`TestWritingAStrategyBotSaysAutoOrderIsSwitchedOnlyOnTheWeb` | Instructions, bot hint, `trading_get_binance_trading_key_status` |
| `tool_catalog_bot_trading_direction_test.go` (8) | `TestCreatingAContractBotSaysItReadsItsOwnDirection`<br>`TestEveryAbilityAnsweringWithABotSaysHowToReadItsDirectionAndNotifications`<br>`TestEveryTradingStrategyAbilitySaysTheDirectionMovedToBotsAndReplays`<br>`TestRewritingAStrategyBotSaysTheDirectionAndNotificationsAreKept`<br>`TestTheInstructionsSayADirectionCannotChangeWhileAutoOrderIsOn`<br>`TestWritingAStrategyBotDeclaresItsDirectionAndNotifications`<br>`TestWritingAStrategyBotSaysANotificationOnlySilencesTheMessage`<br>`TestWritingAStrategyBotSaysWhatItsDirectionMeansAndWhenItCannotChange` | Bot hint for reading; same tools for writing; the auto-order restriction on `trading_update_strategy_bot` |
| `tool_catalog_capital_allocation_test.go` (4) | `TestEveryAbilityAnsweringWithABotSaysHowToReadEachSymbolsAllocation`<br>`TestRewritingAStrategyBotSaysWhenTheAllocationIsKeptOrSplitAgain`<br>`TestWritingAStrategyBotSaysHowToGiveCapitalAllocations`<br>`TestWritingAStrategyBotSaysTheCapitalIsTheBotsTotalSplitAcrossItsSymbols` | Bot hint for reading; `positionPlan` for writing |
| `tool_catalog_chart_drawing_test.go` (3) | `TestAddingDrawingsSpellsOutEveryAllowedValue`<br>`TestChartDrawingAbilitiesTeachTheAssistantToDrawOnlyItsOwnLines`<br>`TestEveryChartDrawingAbilityNamesTheBoardByMarketAndSymbol` | Instructions and same tools |
| `tool_catalog_contract_test.go` (2) | `TestEveryContractReadSaysWhatWillGetItRefused`<br>`TestTheContractAbilitiesSayWhatCannotBeDiscoveredBySending` | Same tools |
| `tool_catalog_contract_backtest_test.go` (8) | `TestBothContractReplaysOfferTheThreeTradingModes`<br>`TestBothContractReplaysSayHowTheContractAccountIsReplayed`<br>`TestReplayToolsSayEachRunSeesOnlyItsLookback`<br>`TestRewritingATradingStrategySaysOnlyTheKindIsKept`<br>`TestTheContractReplaysSayWhatTheyRefuseAndWhereItGoes`<br>`TestTheContractTradingStrategyReplayIsToldItsTradingModeByTheRun`<br>`TestTradingStrategyToolsExplainSourcesOnDifferentIntervals`<br>`TestWritingATradingStrategySaysItsKindAndOffersNoTradingMode` | Contract hint; pointers on the two contract tools |
| `tool_catalog_contract_bot_run_details_test.go` (9) | `TestReadingABotsRoundsNamesTheContractRunDetails`<br>`TestRunningABotNowPointsToTheRoundsRecord`<br>`TestWritingABotComparesTheStopWithTheEstimatedLiquidationPrice`<br>`TestWritingABotKeepsTheSpotSentences`<br>`TestWritingABotNamesWhenTheVenueRefusesAContractSuggestion`<br>`TestWritingABotSaysAContractSuggestionFollowsTheVenuesRules`<br>`TestWritingABotSaysALongThatCannotBeLiquidatedGetsNoPrice`<br>`TestWritingABotSaysTheWarningComparesTheUnroundedEstimate`<br>`TestWritingABotSaysWhatHappensWithoutATradingSpecification` | Bot hint (order suggestions); same tool for run records |
| `tool_catalog_contract_live_peek_test.go` (2) | `TestPeekingAtAContractSaysWhatItShowsAndWhatGetsItRefused`<br>`TestPeekingAtSpotIsUnchangedByTheContractTwin` | Same tools |
| `tool_catalog_contract_script_test.go` (8) | `TestEveryStrategyScriptReadSaysItCarriesTheKind`<br>`TestRewritingAStrategyScriptSaysTheKindIsKept`<br>`TestTheContractIndicatorCalculationSaysWhatWillGetItRefused`<br>`TestTheContractScriptShapeIsTaughtOnceInBothPlaces`<br>`TestTheMarketKindBoxSaysWhatLeavingItOutMeans`<br>`TestTheScriptBoxTeachesBothEntryPoints`<br>`TestTheSpotCalculationSaysAContractScriptIsRefused`<br>`TestTheSpotCalculationStillAsksWhereItAlwaysDid` | Instructions (market kinds); `trading_create_strategy_script` |
| `tool_catalog_contract_strategy_bot_test.go` (8) | `TestCreatingABotNamesTheReplayEachKindReconcilesWith`<br>`TestCreatingATradingStrategySaysAContractOneFitsAContractBot`<br>`TestListingStrategyBotsCanAskForOneKind`<br>`TestReadingABotsRoundsSaysAContractBotsHoldsMayBeSkippedRounds`<br>`TestReadingAStrategyBotSaysItCarriesItsKind`<br>`TestRemovingAContractFromTheWatchlistWarnsOfTheBotsWatchingIt`<br>`TestRewritingAStrategyBotSaysTheKindIsKept`<br>`TestWritingAStrategyBotSaysWhichKindItIs` | Instructions, bot hint, same tools |
| `tool_catalog_market_history_sync_test.go` (1) | `TestTheSpotHistorySyncAbilitiesSayWhatAPresumedClosedDayIs` | `trading_get_k_candle_history_sync` |
| `tool_catalog_multi_symbol_strategy_bot_test.go` (8) | `TestASkippedContractRoundIsOnlyThatSymbols`<br>`TestCreatingAStrategyBotSaysItWatchesUpToTenSymbols`<br>`TestEveryAbilityAnsweringWithABotSaysHowToReadEachWatchedSymbol`<br>`TestReadingABotsRoundsCanAskForOneSymbol`<br>`TestReadingABotsRoundsSaysTheirOrderAndHowManyAreKept`<br>`TestRemovingAContractFromTheWatchlistBlindsOnlyThatWatchedSymbol`<br>`TestRewritingAStrategyBotSaysTheListIsCompleteAndWhyARemovalIsRefused`<br>`TestWritingAStrategyBotAsksForARequiredListOfSymbols` | Bot hint for reading; `symbols` for writing |
| `tool_catalog_order_flow_test.go` (4) | `TestEveryParameterBoxNamesTheFourKindsTheSameWay`<br>`TestOnlyARunsParameterBoxTalksAboutThisTimesValues`<br>`TestTheOrderFlowReachIsExplainedWhereverItCanRefuse`<br>`TestTheTradeComparisonSaysWhereAnOrderFlowLimitShowsUp` | Instructions (parameter kinds); `trading_backtest_contract_strategy_script` |
| `tool_catalog_parameter_sweep_test.go` (2) | `TestEveryReplayCanSendAParameterSweep`<br>`TestLookingAtABacktestRunTeachesReadingASweepWithoutClaimingABest` | Sweep hint; the shape stays on `trading_get_backtest_run` |
| `tool_catalog_short_term_replay_test.go` (7) | `TestEveryReplayTeachesShortTermReplaying`<br>`TestLookingAtABacktestRunSaysAMissingBenchmarkWasNeverComputed`<br>`TestLookingAtABacktestRunSaysTheRatiosCameFromTheFullCurve`<br>`TestTheOtherReplaysPointBackToTheBuyAndHoldBenchmarkRules`<br>`TestTheOtherReplaysPointBackToTheRiskAdjustedReturnRules`<br>`TestTheSpotScriptReplayTeachesRiskAdjustedReturns`<br>`TestTheSpotScriptReplayTeachesTheBuyAndHoldBenchmark` | Ordinary hint |
| `tool_catalog_spot_trade_journal_test.go` (4) | `TestASpotPlanSaysWhichSideTheStopBelongsOn`<br>`TestASpotStrategyBoxSaysOnlyASpotStrategyFits`<br>`TestEverySpotAbilitySaysWhatWillGetItRefusedAndWhatToDo`<br>`TestSpotQuantitiesPricesAndFeesSayWhatTheAssistantMustKnow` | Instructions and same tools |
| `tool_catalog_strategy_script_usage_test.go` (10) | `TestBothIndicatorCalculationsSayEitherUsageCalculates`<br>`TestBothScreeningProfileWritesSayTheScriptMustBeACalculationOne`<br>`TestBothScriptReplaysSayTheNamedScriptMustBeACalculationOne`<br>`TestBothTradingStrategyWritesSayOnlyCalculationScriptsMayBeSignalSources`<br>`TestCreatingAStrategyScriptSaysWhatTheUsageIs`<br>`TestEveryAbilityAboutAScriptsUsageSaysWhereEachUsageGoes`<br>`TestEveryUsageBoxSpellsTheSameTwoUsages`<br>`TestRewritingAStrategyScriptNeverCarriesAUsage`<br>`TestSwitchingAStrategyScriptsUsageSaysWhenItIsRefusedAndWhatItKeeps`<br>`TestTheMarketplaceSaysScriptsCarryTheirUsageIntoCopies` | Instructions; same tools |
| `tool_catalog_symbol_screening_test.go` (3) | `TestEveryScreeningAbilitySaysOnlyAdministratorsMayUseItAndNotToRetry`<br>`TestLookingAtAScreeningTeachesHowToReadTheVerdicts`<br>`TestSubmittingAScreeningNeedsAProfileAndSymbols` | Instructions and 【管理員】; screening hint |
| `dependencies_test.go` (2) | `TestTheConnectorInstructionsKeepBinanceTradingKeysAndAutoOrderOnTheWeb`<br>`TestTheConnectorInstructionsSayItDrawsOnlyAssistantLines` | Instructions, new wording |

`TestLookingAtABacktestRunTeachesWalkForwardValidation` and other tests that stayed green need a change only if their wording is moved further.

**Added during implementation: 22 more, all wording.** `TestWritingAStrategyBotSaysHowToSizeAPosition` panicked on the new wording and ended the run, so the 44 tests after it never ran and 19 were missed. The other three read `contractKCandleScriptNote`, which §2 removes. The dispatching agent approved updating them by the rule above. "Refusal relayed" means the sentence was dropped because the trading service says it, so the test checks that the refusal arrives untouched.

| Test file | Test | Where the assertion goes |
| :--- | :--- | :--- |
| `tool_catalog_contract_script_test.go` | `TestTheContractScriptNoteNamesEveryFigure` | `trading_create_strategy_script`: description and `script` box |
| `tool_catalog_contract_script_test.go` | `TestTheContractScriptNoteSaysWhereItCanGo` | `trading_calculate_contract_indicator`, `trading_backtest_contract_strategy_script`, `trading_create_trading_strategy`, `trading_create_strategy_script`; the outdated sentences are now barred from every ability |
| `tool_catalog_order_flow_test.go` | `TestTheContractScriptNoteNamesTheFootprint` | `trading_create_strategy_script` |
| `tool_catalog_test.go` | `TestTheExitDistancesSayWhatCannotBeDiscoveredBySending` | Same boxes; over 100%: **refusal relayed** |
| `tool_catalog_test.go` | `TestReplayingAScriptSaysWhyTheStopCountMatters` | Ordinary hint |
| `tool_catalog_test.go` | `TestTheCostRatesSayWhatCannotBeDiscoveredBySending` | Same boxes; over 100%: **refusal relayed** |
| `tool_catalog_test.go` | `TestBothReplaysSayHowToReadACostedReportCard` | Ordinary hint; both replays point to that report card |
| `tool_catalog_test.go` | `TestPuttingABotLiveSaysHowToReconcileTheExits` | `trading_create_strategy_bot`, shorter wording |
| `tool_catalog_test.go` | `TestTheEntryCostIsTakenOfWhatWasPutDown` | Same box |
| `tool_catalog_test.go` | `TestBothReplaysSayTheyOnlyEverTradeSpot` | Same tools; also checks that neither has a `tradingMode` or `leverage` box |
| `tool_catalog_test.go` | `TestNoReplayPromisesAWipeOutCount` | Both descriptions and the ordinary hint |
| `tool_catalog_test.go` | `TestAdoptingSaysItHandsOverACopyThatTheAuthorCanNoLongerChange` | `trading_adopt_strategy_script`, shorter wording |
| `tool_catalog_test.go` | `TestBothTradingStrategyWritesSayOnlyOnesOwnScriptsMayBeNamed` | `signalSources` box; `trading_adopt_strategy_script` |
| `tool_catalog_test.go` | `TestTheSlippageBoxSaysWhatCannotBeDiscoveredBySending` | Same box; negative or over 100%: **refusal relayed** |
| `tool_catalog_trade_journal_test.go` | `TestRecordingATradeTellsTheAssistantWhatToReportBack` | `trading_record_contract_trade`, shorter wording |
| `tool_catalog_trade_journal_test.go` | `TestRecordingATradeForwardsTheTradingStrategyItFollowed` | `tradingStrategyId` box; wrong kind of strategy: **refusal relayed**. The forwarding check is untouched |
| `tool_catalog_trade_journal_test.go` | `TestTheFillTimeSaysNowIsTheDefaultAndHowToReportIt` | `filledAt` boxes, the `firstEntryFill` example, instructions (time format) |
| `tool_catalog_trade_journal_test.go` | `TestEveryPriceBoxWarnsThatAReferencePriceIsNotTheRecordedPrice` | `price` and `firstEntryFill` boxes; instructions |
| `tool_catalog_trade_journal_test.go` | `TestJournalAbilitiesThatNameASymbolAskWhichJournalFirst` | Instructions |
| `tool_catalog_trade_journal_test.go` | `TestEveryAbilitySaysWhatWillGetItRefused` | Same tools; instructions (whole rewrites); closed trade and tag in use: **refusal relayed** |
| `tool_catalog_trade_journal_test.go` | `TestRecordingATradeShowsAnEntryRecordAndItsRequiredFields` | `firstEntryFill` example shows `"kind":"entry"` |
| `tool_catalog_trade_journal_test.go` | `TestLeavingLiquidityOutIsSaidToMeanTaker` | `liquidity` and `firstEntryFill` boxes |

Facts no longer stated anywhere, following `WORDING.md`: that a missing `kind` on the first record means an opening, that leaving `filledAt` out of `firstEntryFill` means now, the pointer to `trading_delete_strategy_script` when an adopted name is taken, that order flow is not stored, and the five default mistake tags.

These also change, because of the hint or the limits. The prototype did not attach hints, so this list comes from reading the tests:

| Test | Change |
| :--- | :--- |
| `TestNestedReplayResultCondensationPreservesExactDecimalsAndReturnsUntouchedWhenShort` | A short finished result now gains `readingHint`; everything else in it is identical |
| `TestABacktestRunDetailWithoutAMatrixIsPassedOnAsBefore` | Same, for the short single replay; the running sweep stays identical |
| Sweep and walk-forward result tests | Their assertions hold; add one for `readingHint` |
| `TestTheCatalogStaysWithinPayloadSizeBudgets`, `TestTheAssembledConnectorServesJsonAndGzipOverTheWireWithinBudget` | New limits (§7) |

New tests: `reading_hint_domain_test.go` (object, array, text, existing bytes kept) and `replay_reading_hint_domain_test.go` (ordinary, contract, sweep, walk-forward, unrecognised). Relay tests cover the bot and screening hints, a queued or running reply, and a refusal.

---

## 9. What the Smart DCA & Portfolio Specification Should Change

For `.sdd/2026-12-23-backtest-smart-dca-portfolio/`, once this has landed:

1. **Ordinary reports do get a guide.** Change PRD US-02 "An ordinary report", BRIEF "the report says how to read it" #5 and A9, the PRD §4 rule on where guides appear, and its `UL-MAP.md` row 成績單讀法提示 (merge it into 讀法提示). The external test `TestUS02_Scenario6_OrdinaryShortReportIdenticalWithNoReadingHint` must expect one.
2. **`ReplayReadingHintDomain` already exists.** Add the `twr` and `symbolResults` cases instead of creating it. A Smart DCA or portfolio result also has a `summary`, so check the new keys **before** the ordinary case.
3. **Drop ARCH §4.3 "Making room"** and the sweep and walk-forward part of US-05. Both are done here.
4. **Use the new limits**, not 8 / 140 / 35 KiB, plus the 3,000-byte allowance. The estimate is about 2,000 bytes.
5. **Restore wording cut only for space.** The guide on `trading_get_backtest_run` has about 3,400 bytes free, and parameter descriptions can say what they mean.
6. **Skip the added clause in the instructions.** The general `*TotalCount` rule already covers `depositTotalCount` and `orderTotalCount`.
7. **Rebase its test list** (§4.6): the reading assertions it planned to move have already moved.

Its input design, the capping of `deposits` and `orders`, and its refusal handling stay as they are.

---

## 10. Component Relationships

```mermaid
flowchart TD
    Catalogue[tool_catalog*.go: how to ask] -->|tools/list| Assistant
    Instructions[Server instructions: shared rules] -->|on connect| Assistant
    API[(Trading service)] --> Relayed[ApiToolDomain.Relayed]
    Relayed -->|refusal, verbatim| Assistant
    Relayed --> Replay[ReplayResultDomain]
    Replay --> Pick[ReplayReadingHintDomain]
    Pick --> Hint[ReadingHintDomain]
    Relayed -->|ExplainedBy, ExplainedOnceFinishedBy| Hint
    Hint -->|figures + readingHint| Assistant
```

---

## 11. Extensibility & Handoff Notes

- **Most likely next requirement:** another backtest setting and another report figure.
- **Where it lands:** the setting is a parameter with one sentence; the figure is a sentence in a replay hint, with no cost in `tools/list`.
- **Another kind of report:** a new case in `ReplayReadingHintDomain`. **Another reply that needs explaining:** `ExplainedBy` on its entry, or `ExplainedOnceFinishedBy` when the reply is a run that can still be queued or running.
- **Suggested order of work:** hints first (nothing is lost while the old text is still there), then instructions, then tool texts file by file with their tests, then the new limits, README and `REVIEW.md`.
- **Do not hardcode:** figure names beyond the recognition keys in §3.
- **Known debt:** the four backtest tools each repeat about 1 KB of shared parameter text. Removing it means merging tools (§5).

---

## 12. Traceability

| PRD scenario | Fulfilled by |
| :--- | :--- |
| US-01 The targets are met | `WORDING.md`, §7 |
| US-01 The change is reported | Extended log of the budget test, pasted into `CONTRACT.md` (§7) |
| US-01 The next feature fits | Limits and headroom (§7) |
| US-02 The same abilities | `everyAbilityTheTradingServiceOffers`; a one-off comparison of names, types and required lists against `d822477`, recorded with the report |
| US-02 The same requests; A setting left unsaid | `ApiToolDomain.BuildRequest` (unchanged); existing request tests |
| US-02 Refusals | Early return in `Relayed` |
| US-02 Real money and credentials | Instructions, `trading_get_binance_trading_key_status`, bot hint (§4) |
| US-03 A finished backtest; A finished contract backtest | `ReplayReadingHintDomain`, `ReplayResultDomain` |
| US-03 Other kinds of result carry their own guide | `ReplayReadingHintDomain`; `ExplainedOnceFinishedBy` for screening |
| US-03 A strategy bot | `ExplainedBy` with the bot hint |
| US-03 Not finished yet | Status check (§3); a `null` result is not recognised |
| US-03 An answer the connector does not recognise | `ReadingHintDomain`, `ReplayReadingHintDomain` returning `false` |
| US-04 The size of one ability is checked; The whole list is over its limit | `TestTheCatalogStaysWithinPayloadSizeBudgets` |
| US-04 A long sentence on two abilities; on three abilities | `TestNoLongSentenceIsRepeatedAcrossAbilities` |
| US-04 The written rule | README section (§6) |
| US-05 Administrator-only abilities; Setting formats | Instructions; 【管理員】 marks |

---

## 13. Risks & Open Decisions

- **Clients that do not show server instructions** lose the shared formats. Examples in the parameters and the refusals still teach them. Try one bot, one script and one backtest by hand before release.
- **Fewer warnings, more first-try refusals.** Accepted for limits the trading service checks at once. Put a sentence back if a refusal turns out unclear; 3,061 bytes are kept for that.
- **Results get longer** by up to 832 characters for a finished backtest, paid only when one is read.
- **The prototype measured size, not how well assistants perform** with the shorter text.
- **Approximate tokens are an estimate**, not a tokenizer's count.
- **Merge order:** land this before Smart DCA. Both edit the same catalogue entries.
- **Open decisions:** none.
