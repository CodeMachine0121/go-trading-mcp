# Where each test went

`28cfa9f` had 454 test functions, now there are 458. None was removed or merged. 217 moved to another file, 192 of the others were only renamed,
and 45 are as they were.

## Added

| Test | File |
|---|---|
| `TestInstructions_SayOnceWhatSeveralToolsRelyOn` | `cmd/server/instructions_test.go` |
| `TestConnectorAuthorizationUseCase_UsesARememberedVerdictWithoutAsking` | `internal/connectorauthorization/usecase_test.go` |
| `TestConnectorAuthorizationUseCase_UsesAVerdictThatArrivedWhileItWasAboutToAsk` | `internal/connectorauthorization/usecase_test.go` |
| `TestTradingServiceProxy_GivesUpOnceItsWaitIsOver` | `internal/infrastructure/tradingservice/trading_service_proxy_test.go` |

## `cmd/server/dependencies_test.go`

| Was | Is | In |
|---|---|---|
| `TheAssembledConnectorOffersEveryAbilityOverTheWire` | `Connector_TheAssembledConnectorOffersEveryToolOverTheWire` | the same file |
| `TheAssembledConnectorTurnsAwayACallWithoutAConnectorAuthorization` | `Connector_TheAssembledConnectorTurnsAwayACallWithoutAConnectorAuthorization` | the same file |
| `TheAssembledConnectorServesTheSameMetadataAtBothAddresses` | `Connector_TheAssembledConnectorServesTheSameMetadataAtBothAddresses` | the same file |
| `TheConnectorSaysItIsAliveWithoutAnAuthorizationOrTheTradingService` | `Connector_TheConnectorSaysItIsAliveWithoutAnAuthorizationOrTheTradingService` | the same file |
| `TheConnectorInstructionsKeepBinanceTradingKeysAndAutoOrderOnTheWeb` | `Instructions_KeepBinanceTradingKeysAndAutoOrderOnTheWeb` | `cmd/server/instructions_test.go` |
| `TheConnectorInstructionsSayItDrawsOnlyAssistantLines` | `Instructions_SayTheConnectorDrawsOnlyAssistantLines` | `cmd/server/instructions_test.go` |
| `TheAssembledConnectorAnswersACallThatCarriesNoSession` | `Connector_TheAssembledConnectorAnswersACallThatCarriesNoSession` | the same file |
| `TheConnectorInstructionsNeverTellAnAssistantToBlindlyResendATimedOutAsk` | `Instructions_NeverTellAnAssistantToBlindlyResendATimedOutRequest` | `cmd/server/instructions_test.go` |
| `TheHTTPServerGuardsAgainstSlowHeadersWithoutCuttingLongAnswersShort` | `Connector_TheHTTPServerGuardsAgainstSlowHeadersWithoutCuttingLongAnswersShort` | the same file |
| `TheAssembledConnectorServesJSONAndGzipOverTheWireWithinBudget` | `Connector_TheAssembledConnectorServesJSONAndGzipOverTheWireWithinBudget` | the same file |

## `cmd/server/server_settings_test.go`

| Was | Is | In |
|---|---|---|
| `TheConnectorRunsWithNoSettingsAtAll` | `ServerSettings_TheConnectorRunsWithNoSettingsAtAll` | the same file |
| `ASettingThatWasActuallySaidIsUsed` | `ServerSettings_ASettingThatWasActuallySaidIsUsed` | the same file |
| `ATimingThatMakesNoSenseFallsBackRatherThanStoppingTheConnector` | `ServerSettings_ATimingThatMakesNoSenseFallsBackRatherThanStoppingTheConnector` | the same file |
| `TheConnectorOnlyListensOnLoopbackUnlessTheOperatorSaysOtherwise` | `ServerSettings_TheConnectorOnlyListensOnLoopbackUnlessTheOperatorSaysOtherwise` | the same file |
| `ThePublicAddressesComeFromConfigurationWithoutATrailingSlash` | `ServerSettings_ThePublicAddressesComeFromConfigurationWithoutATrailingSlash` | the same file |
| `OpeningItUpIsPossibleButHasToBeSaidOutLoud` | `ServerSettings_OpeningItUpIsPossibleButHasToBeSaidOutLoud` | the same file |

## `cmd/server/tool_catalog_auto_order_limit_entry_test.go`

| Was | Is | In |
|---|---|---|
| `WritingAStrategyBotOffersAnOptionalEntrySlippageTolerance` | `Tools_WritingAStrategyBotOffersAnOptionalEntrySlippageTolerance` | `internal/strategybot/auto_order_delivery_test.go` |
| `AGivenEntrySlippageToleranceTravelsAsGiven` | `Tools_AGivenEntrySlippageToleranceTravelsAsGiven` | `internal/strategybot/auto_order_delivery_test.go` |
| `AnUngivenEntrySlippageToleranceIsNotSentSoTheTradingServiceDefaultsOrKeepsIt` | `Tools_AnUngivenEntrySlippageToleranceIsNotSentSoTheTradingServiceDefaultsOrKeepsIt` | `internal/strategybot/auto_order_delivery_test.go` |
| `TheEntrySlippageToleranceSaysWhatItMeansBeforeAnythingIsSent` | `Tools_TheEntrySlippageToleranceSaysWhatItMeansBeforeAnythingIsSent` | `internal/strategybot/auto_order_delivery_test.go` |
| `RewritingAStrategyBotSaysTheEntrySlippageToleranceIsKeptWhenNotGiven` | `Tools_RewritingAStrategyBotSaysTheEntrySlippageToleranceIsKeptWhenNotGiven` | `internal/strategybot/auto_order_delivery_test.go` |
| `ReadingABotsRoundsSaysHowEachAutoOrderEntryWent` | `Tools_ReadingABotsRoundsSaysHowEachAutoOrderEntryWent` | `internal/strategybot/auto_order_delivery_test.go` |
| `DeletingABotSaysWhatToDoWhileItsEntryOrderStillRests` | `Tools_DeletingABotSaysWhatToDoWhileItsEntryOrderStillRests` | `internal/strategybot/auto_order_delivery_test.go` |

## `cmd/server/tool_catalog_backtest_run_test.go`

| Was | Is | In |
|---|---|---|
| `EveryBacktestTeachesSubmittingThenLookingAtTheRun` | `Tools_EveryBacktestTeachesSubmittingThenLookingAtTheRun` | `internal/backtest/backtest_run_delivery_test.go` |
| `EveryBacktestStillSendsWhatItSentBefore` | `Tools_EveryBacktestStillSendsWhatItSentBefore` | `internal/backtest/backtest_run_delivery_test.go` |
| `LookingAtABacktestRunCanWaitAWhile` | `Tools_LookingAtABacktestRunCanWaitAWhile` | `internal/backtest/backtest_run_delivery_test.go` |
| `LookingAtABacktestRunWithoutWaitingSendsNoWait` | `Tools_LookingAtABacktestRunWithoutWaitingSendsNoWait` | `internal/backtest/backtest_run_delivery_test.go` |
| `LookingAtABacktestRunTeachesHowToReadIt` | `Tools_LookingAtABacktestRunTeachesHowToReadIt` | `internal/backtest/backtest_run_delivery_test.go` |
| `ListingBacktestRunsFiltersOnlyWhatWasAsked` | `Tools_ListingBacktestRunsFiltersOnlyWhatWasAsked` | `internal/backtest/backtest_run_delivery_test.go` |
| `CancellingABacktestRunNamesTheRun` | `Tools_CancellingABacktestRunNamesTheRun` | `internal/backtest/backtest_run_delivery_test.go` |

## `cmd/server/tool_catalog_binance_auto_order_test.go`

| Was | Is | In |
|---|---|---|
| `EveryAbilityThatAnswersWithAStrategyBotSaysAutoOrderReallyTrades` | `Tools_EveryToolThatAnswersWithAStrategyBotSaysAutoOrderReallyTrades` | `internal/strategybot/auto_order_delivery_test.go` |
| `NoAbilitySaysAutoOrderDoesNotPlaceOrdersYet` | `ToolCatalog_NoToolSaysAutoOrderDoesNotPlaceOrdersYet` | the same file |
| `ReadingTheBinanceTradingKeyStatusAsksTheStatusViewOnly` | `Tools_ReadingTheBinanceTradingKeyStatusAsksTheStatusViewOnly` | `internal/binancetradingkey/delivery_test.go` |
| `ReadingTheBinanceTradingKeyStatusSaysHowToReportEachAnswer` | `Tools_ReadingTheBinanceTradingKeyStatusSaysHowToReportEachAnswer` | `internal/binancetradingkey/delivery_test.go` |
| `NoAbilityWritesABinanceTradingKeyOrSwitchesAutoOrder` | `ToolCatalog_NoToolWritesABinanceTradingKeyOrSwitchesAutoOrder` | the same file |
| `WritingAStrategyBotNeverForwardsAutoOrder` | `Tools_WritingAStrategyBotNeverForwardsAutoOrder` | `internal/strategybot/auto_order_delivery_test.go` |
| `WritingAStrategyBotSaysAutoOrderIsSwitchedOnlyOnTheWeb` | `Tools_WritingAStrategyBotSaysAutoOrderIsSwitchedOnlyOnTheWeb` | `internal/strategybot/auto_order_delivery_test.go` |

## `cmd/server/tool_catalog_bot_trading_direction_test.go`

| Was | Is | In |
|---|---|---|
| `EveryTradingStrategyAbilitySaysTheDirectionMovedToBotsAndBacktests` | `Tools_EveryTradingStrategyToolSaysTheDirectionMovedToBotsAndBacktests` | `internal/tradingstrategy/delivery_test.go` |
| `WritingAStrategyBotForwardsItsDirectionAndNotificationsAsGiven` | `Tools_WritingAStrategyBotForwardsItsDirectionAndNotificationsAsGiven` | `internal/strategybot/trading_direction_delivery_test.go` |
| `WritingAStrategyBotWithoutDirectionOrNotificationsSendsNeither` | `Tools_WritingAStrategyBotWithoutDirectionOrNotificationsSendsNeither` | `internal/strategybot/trading_direction_delivery_test.go` |
| `WritingAStrategyBotDeclaresItsDirectionAndNotifications` | `Tools_WritingAStrategyBotDeclaresItsDirectionAndNotifications` | `internal/strategybot/trading_direction_delivery_test.go` |
| `WritingAStrategyBotSaysWhatItsDirectionMeansAndWhenItCannotChange` | `Tools_WritingAStrategyBotSaysWhatItsDirectionMeansAndWhenItCannotChange` | `internal/strategybot/trading_direction_delivery_test.go` |
| `WritingAStrategyBotSaysANotificationOnlySilencesTheMessage` | `Tools_WritingAStrategyBotSaysANotificationOnlySilencesTheMessage` | `internal/strategybot/trading_direction_delivery_test.go` |
| `CreatingAContractBotSaysItReadsItsOwnDirection` | `Tools_CreatingAContractBotSaysItReadsItsOwnDirection` | `internal/strategybot/trading_direction_delivery_test.go` |
| `RewritingAStrategyBotSaysTheDirectionAndNotificationsAreKept` | `Tools_RewritingAStrategyBotSaysTheDirectionAndNotificationsAreKept` | `internal/strategybot/trading_direction_delivery_test.go` |
| `EveryAbilityAnsweringWithABotSaysHowToReadItsDirectionAndNotifications` | `Tools_EveryToolAnsweringWithABotSaysHowToReadItsDirectionAndNotifications` | `internal/strategybot/trading_direction_delivery_test.go` |
| `TheInstructionsSayADirectionCannotChangeWhileAutoOrderIsOn` | `Tools_RewritingAStrategyBotSaysTheDirectionCannotChangeWhileAutoOrderIsOn` | `internal/strategybot/trading_direction_delivery_test.go` |
| `AScreeningProfileStillSaysItsOwnTradingMode` | `Tools_AScreeningProfileStillSaysItsOwnTradingMode` | `internal/symbolscreening/delivery_test.go` |

## `cmd/server/tool_catalog_budget_test.go`

| Was | Is | In |
|---|---|---|
| `NoLongSentenceIsRepeatedAcrossAbilities` | `ToolCatalog_NoLongSentenceIsRepeatedAcrossTools` | the same file |

## `cmd/server/tool_catalog_capital_allocation_test.go`

| Was | Is | In |
|---|---|---|
| `WritingAStrategyBotForwardsTheCapitalAllocationsAsGiven` | `Tools_WritingAStrategyBotForwardsTheCapitalAllocationsAsGiven` | `internal/strategybot/capital_allocation_delivery_test.go` |
| `WritingAStrategyBotWithoutCapitalAllocationsSendsNone` | `Tools_WritingAStrategyBotWithoutCapitalAllocationsSendsNone` | `internal/strategybot/capital_allocation_delivery_test.go` |
| `WritingAStrategyBotSaysHowToGiveCapitalAllocations` | `Tools_WritingAStrategyBotSaysHowToGiveCapitalAllocations` | `internal/strategybot/capital_allocation_delivery_test.go` |
| `WritingAStrategyBotSaysTheCapitalIsTheBotsTotalSplitAcrossItsSymbols` | `Tools_WritingAStrategyBotSaysTheCapitalIsTheBotsTotalSplitAcrossItsSymbols` | `internal/strategybot/capital_allocation_delivery_test.go` |
| `RewritingAStrategyBotSaysWhenTheAllocationIsKeptOrSplitAgain` | `Tools_RewritingAStrategyBotSaysWhenTheAllocationIsKeptOrSplitAgain` | `internal/strategybot/capital_allocation_delivery_test.go` |
| `EveryAbilityAnsweringWithABotSaysHowToReadEachSymbolsAllocation` | `Tools_EveryToolAnsweringWithABotSaysHowToReadEachSymbolsAllocation` | `internal/strategybot/capital_allocation_delivery_test.go` |

## `cmd/server/tool_catalog_chart_drawing_test.go`

| Was | Is | In |
|---|---|---|
| `EveryChartDrawingAbilityAsksTheRightBoard` | `Tools_EveryChartDrawingToolAsksTheRightBoard` | `internal/chartdrawing/delivery_test.go` |
| `ReadingOrRemovingSendsNothingInTheContents` | `Tools_ReadingOrRemovingSendsNothingInTheContents` | `internal/chartdrawing/delivery_test.go` |
| `AddingDrawingsHandsTheIntervalAndEveryDrawingOverUntouched` | `Tools_AddingDrawingsHandsTheIntervalAndEveryDrawingOverUntouched` | `internal/chartdrawing/delivery_test.go` |
| `EveryChartDrawingAbilityNeedsItsBoxesFilledIn` | `Tools_EveryChartDrawingToolNeedsItsRequiredParameters` | `internal/chartdrawing/delivery_test.go` |
| `RemovingNamesWhichDrawingsAsOptionalText` | `Tools_RemovingNamesWhichDrawingsAsOptionalText` | `internal/chartdrawing/delivery_test.go` |
| `NoAbilityCanRewriteAWholeChartDrawingBoard` | `ToolCatalog_NoToolCanRewriteAWholeChartDrawingBoard` | the same file |
| `ChartDrawingAbilitiesTeachTheAssistantToDrawOnlyItsOwnLines` | `Tools_ChartDrawingToolsTeachTheAssistantToDrawOnlyItsOwnLines` | `internal/chartdrawing/delivery_test.go` |
| `AddingDrawingsPointsOnlyAtSeriesThatHonourTheInterval` | `Tools_AddingDrawingsPointsOnlyAtSeriesThatHonourTheInterval` | `internal/chartdrawing/delivery_test.go` |
| `AddingDrawingsSpellsOutEveryAllowedValue` | `Tools_AddingDrawingsSpellsOutEveryAllowedValue` | `internal/chartdrawing/delivery_test.go` |
| `EveryChartDrawingAbilityNamesTheBoardByMarketAndSymbol` | `Tools_EveryChartDrawingToolNamesTheBoardByMarketAndSymbol` | `internal/chartdrawing/delivery_test.go` |
| `ChartDrawingAbilitiesWaitOnlyTheUsualTime` | `Tools_ChartDrawingToolsWaitOnlyTheUsualTime` | `internal/chartdrawing/delivery_test.go` |

## `cmd/server/tool_catalog_contract_backtest_test.go`

| Was | Is | In |
|---|---|---|
| `TheContractScriptBacktestForwardsTheContractConditions` | `Tools_TheContractScriptBacktestForwardsTheContractConditions` | `internal/backtest/contract_backtest_delivery_test.go` |
| `TheContractScriptBacktestSendsNothingForWhatWasLeftBlank` | `Tools_TheContractScriptBacktestSendsNothingForWhatWasLeftBlank` | `internal/backtest/contract_backtest_delivery_test.go` |
| `TheContractBacktestsHoldBackAMissingSymbol` | `Tools_TheContractBacktestsHoldBackAMissingSymbol` | `internal/backtest/contract_backtest_delivery_test.go` |
| `TheContractTradingStrategyBacktestIsToldItsTradingModeByTheRun` | `ToolCatalog_TheContractTradingStrategyBacktestIsToldItsTradingModeByTheRun` | the same file |
| `BothContractBacktestsOfferTheThreeTradingModes` | `Tools_BothContractBacktestsOfferTheThreeTradingModes` | `internal/backtest/contract_backtest_delivery_test.go` |
| `BothContractBacktestsShareOneListExtendingTheSpotOne` | `Tools_BothContractBacktestsShareOneListExtendingTheSpotOne` | `internal/backtest/contract_backtest_delivery_test.go` |
| `BothContractBacktestsSayHowTheContractAccountIsBacktested` | `Tools_BothContractBacktestsSayHowTheContractAccountIsBacktested` | `internal/backtest/contract_backtest_delivery_test.go` |
| `TheSpotBacktestsTakeNoneOfTheContractBoxes` | `Tools_TheSpotBacktestsTakeNoneOfTheContractParameters` | `internal/backtest/contract_backtest_delivery_test.go` |
| `EveryBacktestDeclaresTheSameSingleSlippageBox` | `Tools_EveryBacktestDeclaresTheSameSingleSlippageParameter` | `internal/backtest/contract_backtest_delivery_test.go` |
| `WritingATradingStrategySaysItsKindAndOffersNoTradingMode` | `Tools_WritingATradingStrategySaysItsKindAndOffersNoTradingMode` | `internal/tradingstrategy/delivery_test.go` |
| `TheContractBacktestsSayWhatTheyRefuseAndWhereItGoes` | `Tools_TheContractBacktestsSayWhatTheyRefuseAndWhereItGoes` | `internal/backtest/contract_backtest_delivery_test.go` |
| `RewritingATradingStrategySaysOnlyTheKindIsKept` | `Tools_RewritingATradingStrategySaysOnlyTheKindIsKept` | `internal/tradingstrategy/delivery_test.go` |
| `TradingStrategyToolsExplainSourcesOnDifferentIntervals` | `ToolCatalog_TradingStrategyToolsExplainSourcesOnDifferentIntervals` | the same file |
| `BacktestToolsSayEachRunSeesOnlyItsLookback` | `Tools_BacktestToolsSayEachRunSeesOnlyItsLookback` | `internal/backtest/contract_backtest_delivery_test.go` |

## `cmd/server/tool_catalog_contract_bot_run_details_test.go`

| Was | Is | In |
|---|---|---|
| `WritingABotSaysAContractSuggestionFollowsTheVenuesRules` | `Tools_WritingABotSaysAContractSuggestionFollowsTheVenuesRules` | `internal/strategybot/contract_strategy_bot_delivery_test.go` |
| `WritingABotNamesWhenTheVenueRefusesAContractSuggestion` | `Tools_WritingABotNamesWhenTheVenueRefusesAContractSuggestion` | `internal/strategybot/contract_strategy_bot_delivery_test.go` |
| `ReadingABotsRoundsNamesTheContractRunDetails` | `Tools_ReadingABotsRoundsNamesTheContractRunDetails` | `internal/strategybot/contract_strategy_bot_delivery_test.go` |
| `RunningABotNowPointsToTheRoundsRecord` | `Tools_RunningABotNowPointsToTheRoundsRecord` | `internal/strategybot/contract_strategy_bot_delivery_test.go` |
| `WritingABotKeepsTheSpotSentences` | `Tools_WritingABotKeepsTheSpotSentences` | `internal/strategybot/contract_strategy_bot_delivery_test.go` |

## `cmd/server/tool_catalog_contract_live_peek_test.go`

| Was | Is | In |
|---|---|---|
| `PeekingAtAContractAsksItsOwnLiveLineForTheFirstUpdate` | `ToolCatalog_PeekingAtAContractAsksItsOwnLiveLineForTheFirstUpdate` | the same file |
| `PeekingAtAContractNeedsTheContractNamed` | `Tools_PeekingAtAContractNeedsTheContractNamed` | `internal/contractkcandle/delivery_test.go` |
| `PeekingAtAContractSaysWhatItShowsAndWhatGetsItRefused` | `Tools_PeekingAtAContractSaysWhatItShowsAndWhatGetsItRefused` | `internal/contractkcandle/delivery_test.go` |
| `PeekingAtSpotIsUnchangedByTheContractTwin` | `Tools_PeekingAtSpotIsUnchangedByTheContractTwin` | `internal/kcandle/delivery_test.go` |

## `cmd/server/tool_catalog_contract_script_test.go`

| Was | Is | In |
|---|---|---|
| `WritingAStrategyScriptForwardsTheMarketKindOnlyWhenGiven` | `Tools_WritingAStrategyScriptForwardsTheMarketKindOnlyWhenGiven` | `internal/strategyscript/contract_script_delivery_test.go` |
| `TheMarketKindBoxSaysWhatLeavingItOutMeans` | `Tools_TheMarketKindParameterSaysWhatLeavingItOutMeans` | `internal/strategyscript/contract_script_delivery_test.go` |
| `RewritingAStrategyScriptSaysTheKindIsKept` | `Tools_RewritingAStrategyScriptSaysTheKindIsKept` | `internal/strategyscript/contract_script_delivery_test.go` |
| `TheScriptBoxTeachesBothEntryPoints` | `Tools_TheScriptParameterTeachesBothEntryPoints` | `internal/strategyscript/contract_script_delivery_test.go` |
| `TheContractScriptNoteNamesEveryFigure` | `Tools_TheContractScriptNoteNamesEveryFigure` | `internal/strategyscript/contract_script_delivery_test.go` |
| `TheContractScriptNoteSaysWhereItCanGo` | `ToolCatalog_TheContractScriptNoteSaysWhereItCanGo` | the same file |
| `TheContractScriptShapeIsTaughtOnceInBothPlaces` | `ToolCatalog_TheContractScriptShapeIsTaughtOnceInBothPlaces` | the same file |
| `EveryStrategyScriptReadSaysItCarriesTheKind` | `Instructions_SayWhatTheKindOfAStrategyScriptMeans` | `cmd/server/instructions_test.go` |
| `TheContractIndicatorCalculationAsksTheContractLine` | `Tools_TheContractIndicatorCalculationAsksTheContractLine` | `internal/indicator/delivery_test.go` |
| `TheContractIndicatorCalculationCarriesABroughtAlongScript` | `Tools_TheContractIndicatorCalculationCarriesABroughtAlongScript` | `internal/indicator/delivery_test.go` |
| `BothIndicatorCalculationsTakeTheSameBoxes` | `Tools_BothIndicatorCalculationsTakeTheSameParameters` | `internal/indicator/delivery_test.go` |
| `TheContractIndicatorCalculationStopsAMissingBox` | `Tools_TheContractIndicatorCalculationStopsAMissingParameter` | `internal/indicator/delivery_test.go` |
| `TheContractIndicatorCalculationSaysWhatWillGetItRefused` | `Tools_TheContractIndicatorCalculationSaysWhatWillGetItRefused` | `internal/indicator/delivery_test.go` |
| `TheSpotCalculationSaysAContractScriptIsRefused` | `Tools_TheSpotCalculationSaysAContractScriptIsRefused` | `internal/indicator/delivery_test.go` |
| `TheSpotCalculationStillAsksWhereItAlwaysDid` | `Tools_TheSpotCalculationStillAsksWhereItAlwaysDid` | `internal/indicator/delivery_test.go` |

## `cmd/server/tool_catalog_contract_strategy_bot_test.go`

| Was | Is | In |
|---|---|---|
| `WritingAStrategyBotSaysWhichKindItIs` | `Tools_WritingAStrategyBotSaysWhichKindItIs` | `internal/strategybot/contract_strategy_bot_delivery_test.go` |
| `WritingAStrategyBotForwardsTheKindOnlyWhenGiven` | `Tools_WritingAStrategyBotForwardsTheKindOnlyWhenGiven` | `internal/strategybot/contract_strategy_bot_delivery_test.go` |
| `RewritingAStrategyBotSaysTheKindIsKept` | `Tools_RewritingAStrategyBotSaysTheKindIsKept` | `internal/strategybot/contract_strategy_bot_delivery_test.go` |
| `AContractBotsLeverageTravelsInsideItsPlan` | `Tools_AContractBotsLeverageTravelsInsideItsPlan` | `internal/strategybot/contract_strategy_bot_delivery_test.go` |
| `ListingStrategyBotsCanAskForOneKind` | `Tools_ListingStrategyBotsCanAskForOneKind` | `internal/strategybot/contract_strategy_bot_delivery_test.go` |
| `ReadingAStrategyBotSaysItCarriesItsKind` | `Tools_ReadingAStrategyBotSaysItCarriesItsKind` | `internal/strategybot/contract_strategy_bot_delivery_test.go` |
| `CreatingATradingStrategySaysAContractOneFitsAContractBot` | `Tools_CreatingATradingStrategySaysAContractOneFitsAContractBot` | `internal/tradingstrategy/delivery_test.go` |
| `ReadingABotsRoundsSaysAContractBotsHoldsMayBeSkippedRounds` | `Tools_ReadingABotsRoundsSaysAContractBotsHoldsMayBeSkippedRounds` | `internal/strategybot/contract_strategy_bot_delivery_test.go` |
| `RemovingAContractFromTheWatchlistWarnsOfTheBotsWatchingIt` | `Tools_RemovingAContractFromTheWatchlistWarnsOfTheBotsWatchingIt` | `internal/watchlist/delivery_test.go` |
| `CreatingABotNamesTheBacktestEachKindReconcilesWith` | `ToolCatalog_CreatingABotNamesTheBacktestEachKindReconcilesWith` | the same file |

## `cmd/server/tool_catalog_contract_test.go`

| Was | Is | In |
|---|---|---|
| `ContractAbilitiesOnlyEverReachTheContractLine` | `ToolCatalog_ContractToolsOnlyEverReachTheContractLine` | the same file |
| `EveryContractAbilityAsksTheRightWayAtTheRightAddress` | `ToolCatalog_EveryContractToolAsksTheRightWayAtTheRightAddress` | the same file |
| `WritingAContractCandleAsksForEveryFigure` | `Tools_WritingAContractCandleAsksForEveryFigure` | `internal/contractkcandle/delivery_test.go` |
| `AWrittenContractCandleCarriesItsPriceLines` | `Tools_AWrittenContractCandleCarriesItsPriceLines` | `internal/contractkcandle/delivery_test.go` |
| `AContractCandleMissingALineNeverLeavesTheConnector` | `Tools_AContractCandleMissingALineNeverLeavesTheConnector` | `internal/contractkcandle/delivery_test.go` |
| `TheContractSeriesAreAskedForOneContractOverOneStretch` | `Tools_TheContractSeriesAreAskedForOneContractOverOneStretch` | `internal/contractmarketdata/delivery_test.go` |
| `JoiningTheContractWatchlistNamesTheContract` | `Tools_JoiningTheContractWatchlistNamesTheContract` | `internal/watchlist/delivery_test.go` |
| `TheContractAbilitiesSayWhatCannotBeDiscoveredBySending` | `ToolCatalog_TheContractToolsSayWhatCannotBeDiscoveredBySending` | the same file |
| `ReadingCandlesAsksTheRightLineForTheRightStretch` | `ToolCatalog_ReadingCandlesAsksTheRightLineForTheRightStretch` | the same file |
| `TheContractSeriesAsksForAnIntervalTheWayTheSpotOneDoes` | `Tools_TheContractSeriesAsksForAnIntervalTheWayTheSpotOneDoes` | `internal/contractkcandle/delivery_test.go` |
| `EveryContractReadSaysWhatWillGetItRefused` | `Tools_EveryContractReadSaysWhatWillGetItRefused` | `internal/contractkcandle/delivery_test.go` |
| `SyncingAContractHistoryStillAsksForOnlyTheSymbolAndTheLookback` | `Tools_SyncingAContractHistoryStillAsksForOnlyTheSymbolAndTheLookback` | `internal/contractkcandle/delivery_test.go` |

## `cmd/server/tool_catalog_market_history_sync_test.go`

| Was | Is | In |
|---|---|---|
| `TheSpotHistorySyncAbilitiesSayWhatAPresumedClosedDayIs` | `ToolCatalog_TheSpotHistorySyncToolsSayWhatAPresumedClosedDayIs` | the same file |

## `cmd/server/tool_catalog_multi_symbol_strategy_bot_test.go`

| Was | Is | In |
|---|---|---|
| `WritingAStrategyBotAsksForARequiredListOfSymbols` | `Tools_WritingAStrategyBotAsksForARequiredListOfSymbols` | `internal/strategybot/watched_symbols_delivery_test.go` |
| `WritingAStrategyBotForwardsTheSymbolListAsGiven` | `Tools_WritingAStrategyBotForwardsTheSymbolListAsGiven` | `internal/strategybot/watched_symbols_delivery_test.go` |
| `WritingAStrategyBotNeverForwardsASingleSymbol` | `Tools_WritingAStrategyBotNeverForwardsASingleSymbol` | `internal/strategybot/watched_symbols_delivery_test.go` |
| `WritingAStrategyBotWithoutSymbolsIsNotSent` | `Tools_WritingAStrategyBotWithoutSymbolsIsNotSent` | `internal/strategybot/watched_symbols_delivery_test.go` |
| `CreatingAStrategyBotSaysItWatchesUpToTenSymbols` | `Tools_CreatingAStrategyBotSaysItWatchesUpToTenSymbols` | `internal/strategybot/watched_symbols_delivery_test.go` |
| `RewritingAStrategyBotSaysTheListIsCompleteAndWhyARemovalIsRefused` | `Tools_RewritingAStrategyBotSaysTheListIsCompleteAndWhyARemovalIsRefused` | `internal/strategybot/watched_symbols_delivery_test.go` |
| `EveryAbilityAnsweringWithABotSaysHowToReadEachWatchedSymbol` | `Tools_EveryToolAnsweringWithABotSaysHowToReadEachWatchedSymbol` | `internal/strategybot/watched_symbols_delivery_test.go` |
| `ReadingABotsRoundsCanAskForOneSymbol` | `Tools_ReadingABotsRoundsCanAskForOneSymbol` | `internal/strategybot/watched_symbols_delivery_test.go` |
| `ReadingABotsRoundsSaysTheirOrderAndHowManyAreKept` | `Tools_ReadingABotsRoundsSaysTheirOrderAndHowManyAreKept` | `internal/strategybot/watched_symbols_delivery_test.go` |
| `ASkippedContractRoundIsOnlyThatSymbols` | `Tools_ASkippedContractRoundIsOnlyThatSymbols` | `internal/strategybot/watched_symbols_delivery_test.go` |
| `RemovingAContractFromTheWatchlistBlindsOnlyThatWatchedSymbol` | `Tools_RemovingAContractFromTheWatchlistBlindsOnlyThatWatchedSymbol` | `internal/watchlist/delivery_test.go` |

## `cmd/server/tool_catalog_order_flow_test.go`

| Was | Is | In |
|---|---|---|
| `EveryParameterBoxNamesTheFourKindsTheSameWay` | `ToolCatalog_EveryParameterParameterNamesTheFourKindsTheSameWay` | the same file |
| `OnlyARunsParameterBoxTalksAboutThisTimesValues` | `ToolCatalog_OnlyARunsParameterParameterTalksAboutThisTimesValues` | the same file |
| `TheContractScriptNoteNamesTheFootprint` | `Tools_TheContractScriptNoteNamesTheFootprint` | `internal/strategyscript/contract_script_delivery_test.go` |
| `TheOrderFlowReachIsExplainedWhereverItCanRefuse` | `ToolCatalog_TheOrderFlowReachIsExplainedWhereverItCanRefuse` | the same file |
| `AnOrderFlowPriceStepIsForwardedUntouched` | `Tools_AnOrderFlowPriceStepIsForwardedUntouched` | `internal/strategyscript/contract_script_delivery_test.go` |
| `TheTradeComparisonSaysWhereAnOrderFlowLimitShowsUp` | `Tools_TheTradeComparisonSaysWhereAnOrderFlowLimitShowsUp` | `internal/tradejournal/contract_trade_delivery_test.go` |

## `cmd/server/tool_catalog_parameter_sweep_test.go`

| Was | Is | In |
|---|---|---|
| `EveryBacktestCanSendAParameterSweep` | `Tools_EveryBacktestCanSendAParameterSweep` | `internal/backtest/parameter_sweep_delivery_test.go` |
| `LookingAtABacktestRunTeachesReadingASweepWithoutClaimingABest` | `Tools_LookingAtABacktestRunTeachesReadingASweepWithoutClaimingABest` | `internal/backtest/parameter_sweep_delivery_test.go` |
| `ARefusedSweepReachesTheAssistantInTheTradingServicesOwnWords` | `Tools_ARefusedSweepReachesTheAssistantInTheTradingServicesOwnWords` | `internal/backtest/parameter_sweep_delivery_test.go` |
| `AnAcceptedSweepRunReachesTheAssistantAsTheTradingServiceAnswered` | `Tools_AnAcceptedSweepRunReachesTheAssistantAsTheTradingServiceAnswered` | `internal/backtest/parameter_sweep_delivery_test.go` |

## `cmd/server/tool_catalog_reading_hint_test.go`

| Was | Is | In |
|---|---|---|
| `EveryExplainedAnswerKeepsItsFiguresAndGainsAShortGuide` | `ToolCatalog_EveryExplainedAnswerKeepsItsFiguresAndGainsAShortGuide` | the same file |
| `AStrategyBotIsExplainedWhateverStateItIsIn` | `Tools_AStrategyBotIsExplainedWhateverStateItIsIn` | `internal/strategybot/delivery_test.go` |
| `AnswersWithNothingToExplainAreHandedOnUntouched` | `ToolCatalog_AnswersWithNothingToExplainAreHandedOnUntouched` | the same file |

## `cmd/server/tool_catalog_short_term_replay_test.go`

| Was | Is | In |
|---|---|---|
| `EveryBacktestForwardsTheFillTimingAndTheValidationStart` | `Tools_EveryBacktestForwardsTheFillTimingAndTheValidationStart` | `internal/backtest/short_term_backtest_delivery_test.go` |
| `ABacktestWithNeitherSendsWhatItSentBefore` | `Tools_ABacktestWithNeitherSendsWhatItSentBefore` | `internal/backtest/short_term_backtest_delivery_test.go` |
| `EachAbilityWaitsAsLongAsItsTierSaysAndNoLonger` | `ToolCatalog_EachToolWaitsAsLongAsItsTierSaysAndNoLonger` | the same file |
| `OnlyLookingAtABacktestRunCondensesWhatItHandsOn` | `ToolCatalog_OnlyLookingAtABacktestRunCondensesWhatItHandsOn` | the same file |
| `EveryBacktestTeachesShortTermBacktesting` | `Tools_EveryBacktestTeachesShortTermBacktesting` | `internal/backtest/short_term_backtest_delivery_test.go` |
| `TheSpotScriptBacktestNoLongerSaysItHasNoEquityCurve` | `Tools_TheSpotScriptBacktestNoLongerSaysItHasNoEquityCurve` | `internal/backtest/short_term_backtest_delivery_test.go` |
| `TheSpotScriptBacktestTeachesRiskAdjustedReturns` | `Tools_TheSpotScriptBacktestTeachesRiskAdjustedReturns` | `internal/backtest/short_term_backtest_delivery_test.go` |
| `TheOtherBacktestsPointBackToTheRiskAdjustedReturnRules` | `Tools_TheOtherBacktestsPointBackToTheRiskAdjustedReturnRules` | `internal/backtest/short_term_backtest_delivery_test.go` |
| `LookingAtABacktestRunSaysTheRatiosCameFromTheFullCurve` | `Tools_LookingAtABacktestRunSaysTheRatiosCameFromTheFullCurve` | `internal/backtest/short_term_backtest_delivery_test.go` |
| `CondensingABacktestRunLeavesTheRiskAdjustedReturnsAlone` | `Tools_CondensingABacktestRunLeavesTheRiskAdjustedReturnsAlone` | `internal/backtest/short_term_backtest_delivery_test.go` |
| `TheSpotScriptBacktestTeachesTheBuyAndHoldBenchmark` | `Tools_TheSpotScriptBacktestTeachesTheBuyAndHoldBenchmark` | `internal/backtest/short_term_backtest_delivery_test.go` |
| `LookingAtABacktestRunSaysAMissingBenchmarkWasNeverComputed` | `Tools_LookingAtABacktestRunSaysAMissingBenchmarkWasNeverComputed` | `internal/backtest/short_term_backtest_delivery_test.go` |

## `cmd/server/tool_catalog_smart_dca_portfolio_test.go`

| Was | Is | In |
|---|---|---|
| `TheSpotBacktestsSendExactlyTheSettingsTheyAreGiven` | `Tools_TheSpotBacktestsSendExactlyTheSettingsTheyAreGiven` | `internal/backtest/smart_dca_portfolio_delivery_test.go` |
| `OnlyTheSpotBacktestsOfferSmartDCAAndPortfolios` | `Tools_OnlyTheSpotBacktestsOfferSmartDCAAndPortfolios` | `internal/backtest/smart_dca_portfolio_delivery_test.go` |
| `AContractBacktestWithoutStartingCapitalIsHeldBack` | `Tools_AContractBacktestWithoutStartingCapitalIsHeldBack` | `internal/backtest/smart_dca_portfolio_delivery_test.go` |
| `LookingAtABacktestRunTeachesSubmittingASmartDCAAndAPortfolio` | `Tools_LookingAtABacktestRunTeachesSubmittingASmartDCAAndAPortfolio` | `internal/backtest/smart_dca_portfolio_delivery_test.go` |
| `ListingBacktestRunsTellsASmartDCAAndAPortfolioApart` | `Tools_ListingBacktestRunsTellsASmartDCAAndAPortfolioApart` | `internal/backtest/smart_dca_portfolio_delivery_test.go` |
| `AFinishedSmartDCAOrPortfolioKeepsEveryFigureAndGainsItsGuide` | `Tools_AFinishedSmartDCAOrPortfolioKeepsEveryFigureAndGainsItsGuide` | `internal/backtest/smart_dca_portfolio_delivery_test.go` |
| `ASmartDCAThatIsNotFinishedOrOnlySubmittedIsHandedOnUntouched` | `Tools_ASmartDCAThatIsNotFinishedOrOnlySubmittedIsHandedOnUntouched` | `internal/backtest/smart_dca_portfolio_delivery_test.go` |
| `ARefusedSmartDCAOrPortfolioReachesTheAssistantWordForWord` | `Tools_ARefusedSmartDCAOrPortfolioReachesTheAssistantWordForWord` | `internal/backtest/smart_dca_portfolio_delivery_test.go` |

## `cmd/server/tool_catalog_spot_trade_journal_test.go`

| Was | Is | In |
|---|---|---|
| `EverySpotAbilityAsksTheRightWayAtTheRightAddress` | `Tools_EverySpotToolAsksTheRightWayAtTheRightAddress` | `internal/tradejournal/spot_trade_delivery_test.go` |
| `RecordingASpotTradeSendsTheFirstBuyNested` | `Tools_RecordingASpotTradeSendsTheFirstBuyNested` | `internal/tradejournal/spot_trade_delivery_test.go` |
| `ASpotTradeOffersNoDirectionAndNoLeverage` | `Tools_ASpotTradeOffersNoDirectionAndNoLeverage` | `internal/tradejournal/spot_trade_delivery_test.go` |
| `EachSpotAbilityRequiresOnlyWhatTheTradingServiceRequires` | `Tools_EachSpotToolRequiresOnlyWhatTheTradingServiceRequires` | `internal/tradejournal/spot_trade_delivery_test.go` |
| `EverySpotAbilitySaysWhatWillGetItRefusedAndWhatToDo` | `Tools_EverySpotToolSaysWhatWillGetItRefusedAndWhatToDo` | `internal/tradejournal/spot_trade_delivery_test.go` |
| `SpotQuantitiesPricesAndFeesSayWhatTheAssistantMustKnow` | `Tools_SpotQuantitiesPricesAndFeesSayWhatTheAssistantMustKnow` | `internal/tradejournal/spot_trade_delivery_test.go` |
| `ASpotPlanSaysWhichSideTheStopBelongsOn` | `Tools_ASpotPlanSaysWhichSideTheStopBelongsOn` | `internal/tradejournal/spot_trade_delivery_test.go` |
| `ASpotTradeFollowsOnlyASpotStrategy` | `Tools_ASpotTradeFollowsOnlyASpotStrategy` | `internal/tradejournal/spot_trade_delivery_test.go` |
| `ASpotStrategyBoxSaysOnlyASpotStrategyFits` | `Tools_ASpotStrategyParameterSaysOnlyASpotStrategyFits` | `internal/tradejournal/spot_trade_delivery_test.go` |
| `SpotDefaultsAreLeftToTheTradingService` | `Tools_SpotDefaultsAreLeftToTheTradingService` | `internal/tradejournal/spot_trade_delivery_test.go` |
| `NoSpotAbilityLetsTheAssistantNameAnOwner` | `Tools_NoSpotToolLetsTheAssistantNameAnOwner` | `internal/tradejournal/spot_trade_delivery_test.go` |
| `OnlyTheSpotBacktestComparisonWaitsLikeABacktest` | `Tools_OnlyTheSpotBacktestComparisonWaitsLikeABacktest` | `internal/tradejournal/spot_trade_delivery_test.go` |
| `AFeeTheUserGaveIsForwardedAsGiven` | `Tools_AFeeTheUserGaveIsForwardedAsGiven` | `internal/tradejournal/spot_trade_delivery_test.go` |

## `cmd/server/tool_catalog_strategy_script_usage_test.go`

| Was | Is | In |
|---|---|---|
| `CreatingAStrategyScriptForwardsTheUsageOnlyWhenGiven` | `Tools_CreatingAStrategyScriptForwardsTheUsageOnlyWhenGiven` | `internal/strategyscript/usage_delivery_test.go` |
| `CreatingAStrategyScriptSaysWhatTheUsageIs` | `Tools_CreatingAStrategyScriptSaysWhatTheUsageIs` | `internal/strategyscript/usage_delivery_test.go` |
| `RewritingAStrategyScriptNeverCarriesAUsage` | `Tools_RewritingAStrategyScriptNeverCarriesAUsage` | `internal/strategyscript/usage_delivery_test.go` |
| `SwitchingAStrategyScriptsUsageSendsOnlyTheUsage` | `Tools_SwitchingAStrategyScriptsUsageSendsOnlyTheUsage` | `internal/strategyscript/usage_delivery_test.go` |
| `SwitchingAStrategyScriptsUsageHoldsBackAMissingUsage` | `Tools_SwitchingAStrategyScriptsUsageHoldsBackAMissingUsage` | `internal/strategyscript/usage_delivery_test.go` |
| `SwitchingAStrategyScriptsUsageSaysWhenItIsRefusedAndWhatItKeeps` | `Tools_SwitchingAStrategyScriptsUsageSaysWhenItIsRefusedAndWhatItKeeps` | `internal/strategyscript/usage_delivery_test.go` |
| `EveryAbilityAboutAScriptsUsageSaysWhereEachUsageGoes` | `Instructions_SayWhereEachUsageOfAScriptGoes` | `cmd/server/instructions_test.go` |
| `TheMarketplaceSaysScriptsCarryTheirUsageIntoCopies` | `Tools_TheMarketplaceSaysScriptsCarryTheirUsageIntoCopies` | `internal/strategyscript/usage_delivery_test.go` |
| `BothTradingStrategyWritesSayOnlyCalculationScriptsMayBeSignalSources` | `Tools_BothTradingStrategyWritesSayOnlyCalculationScriptsMayBeSignalSources` | `internal/tradingstrategy/delivery_test.go` |
| `BothScriptBacktestsSayTheNamedScriptMustBeACalculationOne` | `Tools_BothScriptBacktestsSayTheNamedScriptMustBeACalculationOne` | `internal/backtest/backtest_run_delivery_test.go` |
| `BothScreeningProfileWritesSayTheScriptMustBeACalculationOne` | `Tools_BothScreeningProfileWritesSayTheScriptMustBeACalculationOne` | `internal/symbolscreening/delivery_test.go` |
| `BothIndicatorCalculationsSayEitherUsageCalculates` | `Tools_BothIndicatorCalculationsSayEitherUsageCalculates` | `internal/indicator/delivery_test.go` |
| `EveryUsageBoxSpellsTheSameTwoUsages` | `Tools_EveryUsageParameterSpellsTheSameTwoUsages` | `internal/strategyscript/usage_delivery_test.go` |

## `cmd/server/tool_catalog_symbol_screening_test.go`

| Was | Is | In |
|---|---|---|
| `EveryScreeningAbilitySaysOnlyAdministratorsMayUseItAndNotToRetry` | `ToolCatalog_EveryScreeningToolSaysOnlyAdministratorsMayUseItAndNotToRetry` | the same file |
| `EveryScreeningAbilityAsksTheRightPlace` | `Tools_EveryScreeningToolAsksTheRightPlace` | `internal/symbolscreening/delivery_test.go` |
| `SubmittingAScreeningSendsThePastedListUntouched` | `Tools_SubmittingAScreeningSendsThePastedListUntouched` | `internal/symbolscreening/delivery_test.go` |
| `SubmittingAScreeningNeedsAProfileAndSymbols` | `Tools_SubmittingAScreeningNeedsAProfileAndSymbols` | `internal/symbolscreening/delivery_test.go` |
| `LookingAtAScreeningCanWaitAWhile` | `Tools_LookingAtAScreeningCanWaitAWhile` | `internal/symbolscreening/delivery_test.go` |
| `CreatingAProfileSendsOnlyWhatTheUserSaid` | `Tools_CreatingAProfileSendsOnlyWhatTheUserSaid` | `internal/symbolscreening/delivery_test.go` |
| `BothProfileWritesTakeTheSameBoxes` | `Tools_BothProfileWritesTakeTheSameParameters` | `internal/symbolscreening/delivery_test.go` |
| `LookingAtAScreeningTeachesHowToReadTheVerdicts` | `Tools_LookingAtAScreeningTeachesHowToReadTheVerdicts` | `internal/symbolscreening/delivery_test.go` |
| `AskingWhoIAmSaysWhetherIAmAnAdministrator` | `Tools_AskingWhoIAmSaysWhetherIAmAnAdministrator` | `internal/user/delivery_test.go` |
| `EveryScreeningAbilityHandsBackWhatTheTradingServiceSaidWordForWord` | `Tools_EveryScreeningToolHandsBackWhatTheTradingServiceSaidWordForWord` | `internal/symbolscreening/delivery_test.go` |

## `cmd/server/tool_catalog_test.go`

| Was | Is | In |
|---|---|---|
| `TheCatalogueCoversEveryThingTheTradingServiceOffersAndNothingElse` | `ToolCatalog_TheCatalogueCoversEveryThingTheTradingServiceOffersAndNothingElse` | the same file |
| `NoTwoAbilitiesShareAName` | `ToolCatalog_NoTwoToolsShareAName` | the same file |
| `EveryAbilityTellsTheAssistantWhatItIsForAndWhatEachBoxMeans` | `ToolCatalog_EveryToolTellsTheAssistantWhatItIsForAndWhatEachParameterMeans` | the same file |
| `EveryAbilityRefusesAValueThatWouldNameSomethingElseInItsAddress` | `ToolCatalog_EveryToolRefusesAValueThatWouldNameSomethingElseInItsAddress` | the same file |
| `OnlyWatchingAnAbilityStaysOnTheLine` | `ToolCatalog_OnlyWatchingAToolStaysOnTheLine` | the same file |
| `NoAbilityLetsOneAssistantSpendAnothersBudget` | `ToolCatalog_NoToolLetsOneAssistantSpendAnothersBudget` | the same file |
| `NoAbilityOffersATradingModeToChoose` | `Tools_NoToolOffersATradingModeToChoose` | `internal/backtest/spot_backtest_delivery_test.go` |
| `WritingATradingStrategyStillAsksForEverythingItAlwaysDid` | `Tools_WritingATradingStrategyStillAsksForEverythingItAlwaysDid` | `internal/tradingstrategy/delivery_test.go` |
| `BothBacktestsReadTheSameConditionsOutOfOneList` | `Tools_BothBacktestsReadTheSameConditionsOutOfOneList` | `internal/backtest/spot_backtest_delivery_test.go` |
| `WritingAStrategyBotSaysHowToSizeAPosition` | `Tools_WritingAStrategyBotSaysHowToSizeAPosition` | `internal/strategybot/delivery_test.go` |
| `BothBacktestsTakeTheSameTwoExitDistances` | `Tools_BothBacktestsTakeTheSameTwoExitDistances` | `internal/backtest/spot_backtest_delivery_test.go` |
| `TheExitDistancesSayWhatCannotBeDiscoveredBySending` | `Tools_TheExitDistancesSayWhatCannotBeDiscoveredBySending` | `internal/backtest/spot_backtest_delivery_test.go` |
| `BacktestingAScriptSaysWhyTheStopCountMatters` | `Tools_BacktestingAScriptSaysWhyTheStopCountMatters` | `internal/backtest/spot_backtest_delivery_test.go` |
| `BothBacktestsTakeTheSameTwoCostRates` | `Tools_BothBacktestsTakeTheSameTwoCostRates` | `internal/backtest/spot_backtest_delivery_test.go` |
| `TheCostRatesSayWhatCannotBeDiscoveredBySending` | `Tools_TheCostRatesSayWhatCannotBeDiscoveredBySending` | `internal/backtest/spot_backtest_delivery_test.go` |
| `BothBacktestsSayHowToReadACostedReportCard` | `Tools_BothBacktestsSayHowToReadACostedReportCard` | `internal/backtest/spot_backtest_delivery_test.go` |
| `PuttingABotLiveSaysHowToReconcileTheExits` | `Tools_PuttingABotLiveSaysHowToReconcileTheExits` | `internal/strategybot/delivery_test.go` |
| `WritingAStrategyBotStillAsksForEverythingItAlwaysDid` | `Tools_WritingAStrategyBotStillAsksForEverythingItAlwaysDid` | `internal/strategybot/delivery_test.go` |
| `NeitherBacktestTakesALeverage` | `Tools_NeitherBacktestTakesALeverage` | `internal/backtest/spot_backtest_delivery_test.go` |
| `AFilledInLeverageNeverLeavesTheConnector` | `Tools_AFilledInLeverageNeverLeavesTheConnector` | `internal/backtest/spot_backtest_delivery_test.go` |
| `TheEntryCostIsTakenOfWhatWasPutDown` | `Tools_TheEntryCostIsTakenOfWhatWasPutDown` | `internal/backtest/spot_backtest_delivery_test.go` |
| `BothBacktestsSayTheyOnlyEverTradeSpot` | `Tools_BothBacktestsSayTheyOnlyEverTradeSpot` | `internal/backtest/spot_backtest_delivery_test.go` |
| `NoBacktestPromisesAWipeOutCount` | `Tools_NoBacktestPromisesAWipeOutCount` | `internal/backtest/spot_backtest_delivery_test.go` |
| `AdoptingSaysItHandsOverACopyThatTheAuthorCanNoLongerChange` | `Tools_AdoptingSaysItHandsOverACopyThatTheAuthorCanNoLongerChange` | `internal/strategyscript/delivery_test.go` |
| `BothTradingStrategyWritesSayOnlyOnesOwnScriptsMayBeNamed` | `ToolCatalog_BothTradingStrategyWritesSayOnlyOnesOwnScriptsMayBeNamed` | the same file |
| `ChangingThePasswordWarnsThatThisConnectorMustBeReconnected` | `Tools_ChangingThePasswordWarnsThatThisConnectorMustBeReconnected` | `internal/user/delivery_test.go` |
| `TheCatalogStaysWithinPayloadSizeBudgets` | `ToolCatalog_TheCatalogStaysWithinPayloadSizeBudgets` | the same file |
| `OnlyTheSixDesignatedAbilitiesCondenseTheirOwnShapesAndNeverRefusals` | `ToolCatalog_OnlyTheSixDesignatedToolsCondenseTheirOwnShapesAndNeverRefusals` | the same file |
| `BothSpotBacktestsOfferSlippageWithoutDemandingIt` | `Tools_BothSpotBacktestsOfferSlippageWithoutDemandingIt` | `internal/backtest/spot_backtest_delivery_test.go` |
| `TheSlippageBoxSaysWhatCannotBeDiscoveredBySending` | `Tools_TheSlippageParameterSaysWhatCannotBeDiscoveredBySending` | `internal/backtest/spot_backtest_delivery_test.go` |
| `TheSpotBacktestsForwardSlippageOnlyWhenGiven` | `Tools_TheSpotBacktestsForwardSlippageOnlyWhenGiven` | `internal/backtest/spot_backtest_delivery_test.go` |

## `cmd/server/tool_catalog_trade_journal_test.go`

| Was | Is | In |
|---|---|---|
| `TheTagAndFeeRateAbilitiesAskTheRightWayAtTheRightAddress` | `Tools_TheTagAndFeeRateToolsAskTheRightWayAtTheRightAddress` | `internal/tradejournal/delivery_test.go` |
| `RecordingATradeSendsTheFirstEntryFillNested` | `Tools_RecordingATradeSendsTheFirstEntryFillNested` | `internal/tradejournal/contract_trade_delivery_test.go` |
| `RecordingATradeRequiresOnlyWhatTheTradingServiceRequires` | `Tools_RecordingATradeRequiresOnlyWhatTheTradingServiceRequires` | `internal/tradejournal/contract_trade_delivery_test.go` |
| `EachAbilityRequiresOnlyWhatTheTradingServiceRequires` | `Tools_EachToolRequiresOnlyWhatTheTradingServiceRequires` | `internal/tradejournal/contract_trade_delivery_test.go` |
| `RecordingATradeTellsTheAssistantWhatToReportBack` | `Tools_RecordingATradeTellsTheAssistantWhatToReportBack` | `internal/tradejournal/contract_trade_delivery_test.go` |
| `RecordingATradeForwardsTheTradingStrategyItFollowed` | `Tools_RecordingATradeForwardsTheTradingStrategyItFollowed` | `internal/tradejournal/contract_trade_delivery_test.go` |
| `LeavingOutTheFillTimeLeavesItToTheTradingService` | `Tools_LeavingOutTheFillTimeLeavesItToTheTradingService` | `internal/tradejournal/contract_trade_delivery_test.go` |
| `GivenFillTimeIsForwarded` | `Tools_GivenFillTimeIsForwarded` | `internal/tradejournal/contract_trade_delivery_test.go` |
| `TheFillTimeSaysNowIsTheDefaultAndHowToReportIt` | `Tools_TheFillTimeSaysNowIsTheDefaultAndHowToReportIt` | `internal/tradejournal/contract_trade_delivery_test.go` |
| `EveryPriceBoxWarnsThatAReferencePriceIsNotTheRecordedPrice` | `Tools_EveryPriceParameterWarnsThatAReferencePriceIsNotTheRecordedPrice` | `internal/tradejournal/contract_trade_delivery_test.go` |
| `JournalAbilitiesThatNameASymbolAskWhichJournalFirst` | `Instructions_SayToAskWhichJournalFirst` | `cmd/server/instructions_test.go` |
| `EveryAbilitySaysWhatWillGetItRefused` | `Tools_EveryToolSaysWhatWillGetItRefused` | `internal/tradejournal/contract_trade_delivery_test.go` |
| `TheDefaultsTheDescriptionsPromiseAreLeftToTheTradingService` | `Tools_TheDefaultsTheDescriptionsPromiseAreLeftToTheTradingService` | `internal/tradejournal/contract_trade_delivery_test.go` |
| `NoTradeJournalAbilityLetsTheAssistantNameAnOwner` | `Tools_NoTradeJournalToolLetsTheAssistantNameAnOwner` | `internal/tradejournal/contract_trade_delivery_test.go` |
| `OnlyTheBacktestComparisonWaitsLikeABacktest` | `Tools_OnlyTheBacktestComparisonWaitsLikeABacktest` | `internal/tradejournal/contract_trade_delivery_test.go` |
| `RecordingATradeShowsAnEntryRecordAndItsRequiredFields` | `Tools_RecordingATradeShowsAnEntryRecordAndItsRequiredFields` | `internal/tradejournal/contract_trade_delivery_test.go` |
| `NoContractJournalAbilitySpeaksOfFills` | `Tools_NoContractJournalToolSpeaksOfFills` | `internal/tradejournal/contract_trade_delivery_test.go` |
| `ContractRecordsAreCalledByTheirPositionNames` | `Tools_ContractRecordsAreCalledByTheirPositionNames` | `internal/tradejournal/contract_trade_delivery_test.go` |
| `LeavingLiquidityOutIsSaidToMeanTaker` | `Tools_LeavingLiquidityOutIsSaidToMeanTaker` | `internal/tradejournal/contract_trade_delivery_test.go` |

## `cmd/server/tool_catalog_waiting_test.go`

| Was | Is | In |
|---|---|---|
| `EveryToolWaitsAsLongAsWrittenHere` | `ToolCatalog_EveryToolWaitsAsLongAsWrittenHere` | the same file |

## `cmd/server/tool_catalog_walk_forward_validation_test.go`

| Was | Is | In |
|---|---|---|
| `EveryBacktestCanSendAWalkForwardValidation` | `Tools_EveryBacktestCanSendAWalkForwardValidation` | `internal/backtest/walk_forward_validation_delivery_test.go` |
| `LookingAtABacktestRunTeachesWalkForwardValidation` | `Tools_LookingAtABacktestRunTeachesWalkForwardValidation` | `internal/backtest/walk_forward_validation_delivery_test.go` |
| `ARefusedWalkForwardValidationReachesTheAssistantInTheTradingServicesOwnWords` | `Tools_ARefusedWalkForwardValidationReachesTheAssistantInTheTradingServicesOwnWords` | `internal/backtest/walk_forward_validation_delivery_test.go` |
| `AnAcceptedWalkForwardValidationRunReachesTheAssistantAsTheTradingServiceAnswered` | `Tools_AnAcceptedWalkForwardValidationRunReachesTheAssistantAsTheTradingServiceAnswered` | `internal/backtest/walk_forward_validation_delivery_test.go` |

## `internal/apitool/delivery_test.go`

| Was | Is | In |
|---|---|---|
| `TheAssistantIsShownEveryAbilityWithItsFormAndNoSignInNote` | `Handler_TheAssistantIsShownEveryToolWithItsFormAndNoSignInNote` | the same file |
| `EveryAbilityForwardsTheCallersConnectorAuthorization` | `Handler_EveryToolForwardsTheCallersConnectorAuthorization` | the same file |
| `AnAuthorizationTheTradingServiceDoesNotRecognizeAsksToReconnectFromClaudeCode` | `Handler_AnAuthorizationTheTradingServiceDoesNotRecognizeAsksToReconnectFromClaudeCode` | the same file |
| `AnAuthorizationThatIsNotABearerProofIsNotForwarded` | `Handler_AnAuthorizationThatIsNotABearerProofIsNotForwarded` | the same file |
| `AnAccountNobodyHasLetInYetIsRefusedInTheTradingServicesOwnWords` | `Handler_AnAccountNobodyHasLetInYetIsRefusedInTheTradingServicesOwnWords` | the same file |
| `EveryAttemptLeavesATraceThatNamesNoSecret` | `Handler_EveryAttemptLeavesATraceThatNamesNoSecret` | the same file |
| `AHalfFilledFormIsAnsweredWithoutTroublingTheTradingService` | `Handler_AMissingParameterIsAnsweredWithoutAskingTheTradingService` | the same file |
| `AnAbilityThisConnectorDoesNotHaveIsNotOfferedAtAll` | `Handler_AToolThisConnectorDoesNotHaveIsNotOfferedAtAll` | the same file |
| `BoxesThatAreNotEvenASetOfBoxesAreAnsweredRatherThanCrashed` | `Handler_ArgumentsThatAreNoObjectAreAnsweredRatherThanCrashed` | the same file |
| `ATraceSaysWhichKindOfFailureItWas` | `Handler_ATraceSaysWhichKindOfFailureItWas` | the same file |
| `AnAbilityWithNoLiveSlotSaysSoAndSaysItWillNotFixItself` | `Handler_AToolWithNoLiveSlotSaysSoAndSaysItWillNotFixItself` | the same file |
| `ARefusalReachesTheAssistantInTheTradingServicesOwnWordsAndIsMarkedAsOne` | `Handler_ARefusalReachesTheAssistantInTheTradingServicesOwnWordsAndIsMarkedAsOne` | the same file |

## `internal/apitool/domain_test.go`

| Was | Is | In |
|---|---|---|
| `BuildRequestPlacesEachValueWhereItsDeclarationSays` | `APIToolDomain_BuildRequestPlacesEachValueWhereItsDeclarationSays` | the same file |
| `BuildRequestEscapesAValueThatWouldOtherwiseNameSomethingElse` | `APIToolDomain_BuildRequestEscapesAValueThatWouldOtherwiseNameSomethingElse` | the same file |
| `BuildRequestRefusesAPathValueThatWouldNameSomethingElse` | `APIToolDomain_BuildRequestRefusesAPathValueThatWouldNameSomethingElse` | the same file |
| `BuildRequestLeavesOutBoxesThatWereNotFilledIn` | `APIToolDomain_BuildRequestLeavesOutParametersThatWereNotGiven` | the same file |
| `BuildRequestSendsNoContentsWhenNothingBelongsInside` | `APIToolDomain_BuildRequestSendsNoContentsWhenNothingBelongsInside` | the same file |
| `BuildRequestNamesTheRequiredBoxThatWasLeftEmpty` | `APIToolDomain_BuildRequestNamesTheRequiredParameterThatWasLeftEmpty` | the same file |
| `BuildRequestRefusesARequiredPathValueThatWouldLeaveTheAddressUnfinished` | `APIToolDomain_BuildRequestRefusesARequiredPathValueThatWouldLeaveTheAddressUnfinished` | the same file |
| `BuildRequestWritesNumbersAndTextIntoTheAddressTheSameWayTheyRead` | `APIToolDomain_BuildRequestWritesNumbersAndTextIntoTheAddressTheSameWayTheyRead` | the same file |
| `WatchingSetsHowLongToStayOnTheLine` | `APIToolDomain_WatchingSetsHowLongToStayOnTheLine` | the same file |
| `AnAbilityAnsweringWithARunExplainsOnlyFinishedSuccessfulAnswers` | `APIToolDomain_AToolAnsweringWithARunExplainsOnlyFinishedSuccessfulAnswers` | the same file |

## `internal/apitool/failure_reason_domain_test.go`

| Was | Is | In |
|---|---|---|
| `EachWayOfFailingAsksTheReaderForSomethingDifferent` | `FailureReasonDomain_EachWayOfFailingAsksTheReaderForSomethingDifferent` | the same file |
| `AFailureWrappedInContextIsStillRecognisedForWhatItIs` | `FailureReasonDomain_AFailureWrappedInContextIsStillRecognizedForWhatItIs` | the same file |
| `NotBeingAbleToReachTheTradingServiceNeverReadsAsReconnecting` | `FailureReasonDomain_NotBeingAbleToReachTheTradingServiceNeverReadsAsReconnecting` | the same file |
| `TheReasonIsSaidOnceRatherThanOnceForEveryLayerItPassedThrough` | `FailureReasonDomain_TheReasonIsSaidOnceRatherThanOnceForEveryLayerItPassedThrough` | the same file |
| `ATimeoutNeverReadsAsUnreachableAndSaysTheReasonOnce` | `FailureReasonDomain_ATimeoutNeverReadsAsUnreachableAndSaysTheReasonOnce` | the same file |

## `internal/apitool/reading_hint_domain_test.go`

| Was | Is | In |
|---|---|---|
| `AReadingHintIsTheLastKeyAndNothingElseMoves` | `ReadingHintDomain_AReadingHintIsTheLastKeyAndNothingElseMoves` | the same file |
| `AReplyThatIsNotARunIsExplainedInAnyState` | `ReadingHintDomain_AReplyThatIsNotARunIsExplainedInAnyState` | the same file |
| `OnlyAFinishedReplyOfTheRightKindIsExplained` | `ReadingHintDomain_OnlyAFinishedReplyOfTheRightKindIsExplained` | the same file |

## `internal/apitool/tool_arguments_domain_test.go`

| Was | Is | In |
|---|---|---|
| `AValueReadsInAnAddressTheWayAPersonWroteIt` | `ToolArgumentsDomain_AValueReadsInAnAddressTheWayAPersonWroteIt` | the same file |
| `ABoxNobodyFilledInIsEmptyRatherThanAnything` | `ToolArgumentsDomain_AParameterThatWasNotGivenIsEmptyRatherThanAnything` | the same file |
| `GatheringContentsTakesOnlyWhatWasNamedAndOnlyWhatWasFilledIn` | `ToolArgumentsDomain_GatheringContentsTakesOnlyWhatWasNamedAndOnlyWhatWasFilledIn` | the same file |
| `NothingToGatherIsNothingAtAllRatherThanAnEmptySet` | `ToolArgumentsDomain_NothingToGatherIsNothingAtAllRatherThanAnEmptySet` | the same file |

## `internal/apitool/usecase_test.go`

| Was | Is | In |
|---|---|---|
| `EveryAbilityTravelsUnderTheConnectorAuthorizationTheCallerBrought` | `APIToolUseCase_EveryToolTravelsUnderTheConnectorAuthorizationTheCallerBrought` | the same file |
| `AConnectorAuthorizationTheTradingServiceDoesNotRecognizeAsksToReconnectWithoutRetrying` | `APIToolUseCase_AConnectorAuthorizationTheTradingServiceDoesNotRecognizeAsksToReconnectWithoutRetrying` | the same file |
| `ARefusalComesBackInTheTradingServicesOwnWords` | `APIToolUseCase_ARefusalComesBackInTheTradingServicesOwnWords` | the same file |
| `NotReachingTheTradingServiceIsNotToldAsTheCallersMistake` | `APIToolUseCase_NotReachingTheTradingServiceIsNotToldAsTheCallersMistake` | the same file |
| `AHalfFilledFormNamesTheMissingBoxAndIsNotSent` | `APIToolUseCase_ACallNamesTheMissingParameterAndIsNotSent` | the same file |
| `AnAbilityNeverDeclaredIsRefusedAndNothingIsSent` | `APIToolUseCase_AToolNeverDeclaredIsRefusedAndNothingIsSent` | the same file |
| `ListingAbilitiesDescribesEveryOneOfThem` | `APIToolUseCase_ListingToolsDescribesEveryOneOfThem` | the same file |
| `AnAbilityDeclaredTwiceStopsTheConnectorFromStarting` | `APIToolUseCase_AToolDeclaredTwiceStopsTheConnectorFromStarting` | the same file |
| `AnAbilityAnotherFeatureDeclaredStopsTheConnectorFromStarting` | `APIToolUseCase_AToolAnotherFeatureDeclaredStopsTheConnectorFromStarting` | the same file |
| `AbilitiesOfDifferentNamesAreAllOffered` | `APIToolUseCase_ToolsOfDifferentNamesAreAllOffered` | the same file |

## `internal/apitool/vo_test.go`

| Was | Is | In |
|---|---|---|
| `ToMCPToolTellsTheAssistantEverythingItHasToKnowToChoose` | `APIToolVo_ToMCPToolTellsTheAssistantEverythingItHasToKnowToChoose` | the same file |
| `EachParameterConstructorSaysWhereTheValueGoesAndWhetherItHasToBeGiven` | `ToolParameterVo_EachConstructorSaysWhereTheValueGoesAndWhetherItHasToBeGiven` | the same file |
| `EachWaitTierWaitsAsLongAsTheConnectorWasSetUpTo` | `WaitLimitsVo_EachTierWaitsAsLongAsTheConnectorWasSetUpTo` | the same file |

## `internal/backtest/delivery_test.go`

| Was | Is | In |
|---|---|---|
| `ABacktestWaitsLongerAndReachesTheAssistantCondensed` | `Tools_ABacktestWaitsLongerAndReachesTheAssistantCondensed` | the same file |
| `ARefusedBacktestReachesTheAssistantInTheTradingServicesWords` | `Tools_ARefusedBacktestReachesTheAssistantInTheTradingServicesWords` | the same file |
| `ARefusedSlippageReachesTheAssistantInTheTradingServicesWords` | `Tools_ARefusedSlippageReachesTheAssistantInTheTradingServicesWords` | the same file |
| `ABacktestAbilityWaitsLongerAndCondensesOnlyWhatSucceeded` | `Tools_ABacktestToolWaitsLongerAndCondensesOnlyWhatSucceeded` | the same file |
| `AnOrdinaryAbilityNeitherWaitsLongerNorCondenses` | `Tools_AnOrdinaryToolNeitherWaitsLongerNorCondenses` | the same file |

## `internal/backtest/domain_test.go`

| Was | Is | In |
|---|---|---|
| `ALongEquityCurveIsSampledKeepingBothEnds` | `BacktestResultDomain_ALongEquityCurveIsSampledKeepingBothEnds` | the same file |
| `AShortBacktestResultIsHandedOnExactlyAsItArrived` | `BacktestResultDomain_AShortBacktestResultIsHandedOnExactlyAsItArrived` | the same file |
| `OnlyTheMostRecentTradesAreKeptAndTheTotalIsSaid` | `BacktestResultDomain_OnlyTheMostRecentTradesAreKeptAndTheTotalIsSaid` | the same file |
| `OnlyTheMostRecentDepositsAndPurchasesAreKeptAndTheTotalIsSaid` | `BacktestResultDomain_OnlyTheMostRecentDepositsAndPurchasesAreKeptAndTheTotalIsSaid` | the same file |
| `TheInSampleAndValidationPartsAreCondensedByTheSameRules` | `BacktestResultDomain_TheInSampleAndValidationPartsAreCondensedByTheSameRules` | the same file |
| `TheReportCardIsNeverTouched` | `BacktestResultDomain_TheReportCardIsNeverTouched` | the same file |
| `WhatIsNotABacktestResultIsHandedOnUntouched` | `BacktestResultDomain_WhatIsNotABacktestResultIsHandedOnUntouched` | the same file |
| `CondensingDoesNotEscapeWhatTheTradingServiceWrote` | `BacktestResultDomain_CondensingDoesNotEscapeWhatTheTradingServiceWrote` | the same file |
| `ABacktestRunDetailIsCondensedInsideItsResult` | `BacktestResultDomain_ABacktestRunDetailIsCondensedInsideItsResult` | the same file |
| `ABacktestRunDetailsPartsAreCondensedByTheSameRules` | `BacktestResultDomain_ABacktestRunDetailsPartsAreCondensedByTheSameRules` | the same file |
| `ABacktestRunWithoutAResultIsHandedOnUntouched` | `BacktestResultDomain_ABacktestRunWithoutAResultIsHandedOnUntouched` | the same file |
| `NestedBacktestResultCondensationPreservesExactDecimalsAndReturnsUntouchedWhenShort` | `BacktestResultDomain_NestedBacktestResultCondensationPreservesExactDecimalsAndReturnsUntouchedWhenShort` | the same file |
| `CondensingLeavesEveryPartsBuyAndHoldBenchmarkAlone` | `BacktestResultDomain_CondensingLeavesEveryPartsBuyAndHoldBenchmarkAlone` | the same file |
| `BacktestResultIsCondensedOnlyWhenSucceeded` | `BacktestResultDomain_BacktestResultIsCondensedOnlyWhenSucceeded` | the same file |

## `internal/backtest/parameter_sweep_domain_test.go`

| Was | Is | In |
|---|---|---|
| `AParameterSweepIsLaidOutAsOneTablePerFigure` | `ParameterSweepResultDomain_AParameterSweepIsLaidOutAsOneTablePerFigure` | the same file |
| `AnythingButAReadableMatrixIsNotLaidOut` | `ParameterSweepResultDomain_AnythingButAReadableMatrixIsNotLaidOut` | the same file |
| `ABacktestRunDetailCarryingAMatrixIsLaidOut` | `ParameterSweepResultDomain_ABacktestRunDetailCarryingAMatrixIsLaidOut` | the same file |
| `ABacktestRunDetailWithoutAMatrixIsPassedOnAsBefore` | `ParameterSweepResultDomain_ABacktestRunDetailWithoutAMatrixIsPassedOnAsBefore` | the same file |
| `AHundredCellSplitContractSweepComesBackAsOneSmallerAnswer` | `ParameterSweepResultDomain_AHundredCellSplitContractSweepComesBackAsOneSmallerAnswer` | the same file |

## `internal/backtest/reading_hint_domain_test.go`

| Was | Is | In |
|---|---|---|
| `EachKindOfBacktestResultCarriesItsOwnGuide` | `BacktestReadingHintDomain_EachKindOfBacktestResultCarriesItsOwnGuide` | the same file |
| `AResultItDoesNotRecogniseHasNoGuide` | `BacktestReadingHintDomain_AResultItDoesNotRecognizeHasNoGuide` | the same file |
| `ABacktestRunThatIsNotFinishedOrNotRecognisedIsHandedOnWithoutAGuide` | `BacktestReadingHintDomain_ABacktestRunThatIsNotFinishedOrNotRecognizedIsHandedOnWithoutAGuide` | the same file |
| `OnlyTheWholeResultCarriesTheGuide` | `BacktestReadingHintDomain_OnlyTheWholeResultCarriesTheGuide` | the same file |

## `internal/backtest/walk_forward_validation_domain_test.go`

| Was | Is | In |
|---|---|---|
| `AFinishedWalkForwardValidationBecomesOneRowPerWindowThenItsTwoFigures` | `WalkForwardValidationResultDomain_AFinishedWalkForwardValidationBecomesOneRowPerWindowThenItsTwoFigures` | the same file |
| `AWalkForwardFigureThatCannotBeWorkedOutSaysSo` | `WalkForwardValidationResultDomain_AWalkForwardFigureThatCannotBeWorkedOutSaysSo` | the same file |
| `AWindowWithoutAValidationResultSaysWhy` | `WalkForwardValidationResultDomain_AWindowWithoutAValidationResultSaysWhy` | the same file |
| `WhatIsNotAWalkForwardValidationResultIsLeftAlone` | `WalkForwardValidationResultDomain_WhatIsNotAWalkForwardValidationResultIsLeftAlone` | the same file |
| `ABacktestRunDetailLaysOutAWalkForwardValidationAndLeavesASweepToItsTables` | `WalkForwardValidationResultDomain_ABacktestRunDetailLaysOutAWalkForwardValidationAndLeavesASweepToItsTables` | the same file |
| `TwoAxesKeepOnlyTheirNamesInOrder` | `WalkForwardValidationResultDomain_TwoAxesKeepOnlyTheirNamesInOrder` | the same file |

## `internal/chartdrawing/domain_test.go`

| Was | Is | In |
|---|---|---|
| `ChartDrawingBoardSamplesOversizedBrushAndLeavesOtherDrawingsUntouched` | `ChartDrawingBoardResponseDomain_SamplesOversizedBrushAndLeavesOtherDrawingsUntouched` | the same file |
| `ChartDrawingBoardSamplesBrushAtLimitPlusOneKeepingBothEnds` | `ChartDrawingBoardResponseDomain_SamplesBrushAtLimitPlusOneKeepingBothEnds` | the same file |
| `ChartDrawingBoardHandsBackUntouchedWhenNoBrushExceedsLimitOrUnrecognized` | `ChartDrawingBoardResponseDomain_HandsBackUntouchedWhenNoBrushExceedsLimitOrUnrecognized` | the same file |
| `ChartDrawingBoardIsCondensedOnlyWhenSucceeded` | `ChartDrawingBoardResponseDomain_IsCondensedOnlyWhenSucceeded` | the same file |

## `internal/connectorauthorization/delivery_test.go`

| Was | Is | In |
|---|---|---|
| `ACallWithoutAValidConnectorAuthorizationIsTurnedAwayAndPointedAtTheMetadata` | `Handler_ACallWithoutAValidConnectorAuthorizationIsTurnedAwayAndPointedAtTheMetadata` | the same file |
| `AValidConnectorAuthorizationReachesTheConnectorAsItsUser` | `Handler_AValidConnectorAuthorizationReachesTheConnectorAsItsUser` | the same file |
| `ATradingServiceThatCannotBeReachedIsNotAnsweredAsARejectedAuthorization` | `Handler_ATradingServiceThatCannotBeReachedIsNotAnsweredAsARejectedAuthorization` | the same file |
| `TheMetadataSaysWhichResourceThisIsAndWhereToGetAnAuthorization` | `Handler_TheMetadataSaysWhichResourceThisIsAndWhereToGetAnAuthorization` | the same file |
| `ATimedOutIntrospectionIsNotAnsweredAsARejectedAuthorizationOrUnreachable` | `Handler_ATimedOutIntrospectionIsNotAnsweredAsARejectedAuthorizationOrUnreachable` | the same file |

## `internal/connectorauthorization/domain_test.go`

| Was | Is | In |
|---|---|---|
| `AConnectorAuthorizationCountsOnlyWhenLiveAndIssuedForThisConnector` | `ConnectorAuthorizationDomain_AConnectorAuthorizationCountsOnlyWhenLiveAndIssuedForThisConnector` | the same file |
| `ThisConnectorsAddressWithATrailingSlashIsStillTheSameConnector` | `ConnectorAuthorizationDomain_ThisConnectorsAddressWithATrailingSlashIsStillTheSameConnector` | the same file |
| `AJudgementIsRememberedForAMinuteAtMostAndNeverPastTheExpiry` | `ConnectorAuthorizationDomain_AVerdictIsRememberedForAMinuteAtMostAndNeverPastTheExpiry` | the same file |
| `ACountingAuthorizationSaysWhoseItIsAndUntilWhen` | `ConnectorAuthorizationDomain_ACountingAuthorizationSaysWhoseItIsAndUntilWhen` | the same file |

## `internal/connectorauthorization/usecase_test.go`

| Was | Is | In |
|---|---|---|
| `AConnectorAuthorizationIsLetInOnlyWhenTheTradingServiceSaysItCountsHere` | `ConnectorAuthorizationUseCase_AConnectorAuthorizationIsLetInOnlyWhenTheTradingServiceSaysItCountsHere` | the same file |
| `ALetInAuthorizationSaysWhoseItIs` | `ConnectorAuthorizationUseCase_ALetInAuthorizationSaysWhoseItIs` | the same file |
| `ATradingServiceThatCannotBeReachedIsNotToldAsARejectedAuthorization` | `ConnectorAuthorizationUseCase_ATradingServiceThatCannotBeReachedIsNotToldAsARejectedAuthorization` | the same file |
| `TheSameAuthorizationIsAskedAboutAgainOnlyOnceItsJudgementRunsOut` | `ConnectorAuthorizationVerdictRepository_TheSameAuthorizationIsAskedAboutAgainOnlyOnceItsVerdictRunsOut` | `internal/infrastructure/memory/remembered_verdict_test.go` |
| `NotBeingAbleToAskIsNeverRemembered` | `ConnectorAuthorizationUseCase_NotBeingAbleToAskIsNeverRemembered` | the same file |
| `ConcurrentCacheMissesCoalesceIntoASingleIntrospection` | `ConnectorAuthorizationUseCase_ConcurrentCacheMissesCoalesceIntoASingleIntrospection` | the same file |
| `OneCanceledCallerDoesNotAbortSiblingCallersSharingIntrospection` | `ConnectorAuthorizationUseCase_OneCanceledCallerDoesNotAbortSiblingCallersSharingIntrospection` | the same file |

## `internal/infrastructure/memory/connector_authorization_verdict_repository_test.go`

| Was | Is | In |
|---|---|---|
| `AJudgementIsFoundOnlyUntilItsTimeRunsOut` | `ConnectorAuthorizationVerdictRepository_AVerdictIsFoundOnlyUntilItsTimeRunsOut` | the same file |
| `AJudgementBelongsOnlyToTheTokenItWasMadeAbout` | `ConnectorAuthorizationVerdictRepository_AVerdictBelongsOnlyToTheTokenItWasMadeAbout` | the same file |
| `SavingAgainAfterOthersRanOutKeepsTheFreshOne` | `ConnectorAuthorizationVerdictRepository_SavingAgainAfterOthersRanOutKeepsTheFreshOne` | the same file |
| `RanOutJudgementsStayUnfoundWhetherOrNotManyAreRemembered` | `ConnectorAuthorizationVerdictRepository_RanOutVerdictsStayUnfoundWhetherOrNotManyAreRemembered` | the same file |
| `InvalidTokenFloodIsBoundedAndNeverEvictsActiveVerdicts` | `ConnectorAuthorizationVerdictRepository_InvalidTokenFloodIsBoundedAndNeverEvictsActiveVerdicts` | the same file |
| `ReplacingAVerdictAcrossBucketsDoesNotLeaveAStaleCopyBehind` | `ConnectorAuthorizationVerdictRepository_ReplacingAVerdictAcrossBucketsDoesNotLeaveAStaleCopyBehind` | the same file |
| `ConcurrentFindAndSaveAreRaceFree` | `ConnectorAuthorizationVerdictRepository_ConcurrentFindAndSaveAreRaceFree` | the same file |

## `internal/infrastructure/tradingservice/trading_service_proxy_test.go`

| Was | Is | In |
|---|---|---|
| `EachVerbLeavesAsTheMethodThatMeansIt` | `TradingServiceProxy_EachVerbLeavesAsTheMethodThatMeansIt` | the same file |
| `AnAskArrivesWordedTheWayItWasBuilt` | `TradingServiceProxy_ARequestArrivesAsItWasBuilt` | the same file |
| `AnAskWithNoProofCarriesNoAuthorizationAtAll` | `TradingServiceProxy_ARequestWithoutATokenCarriesNoAuthorizationAtAll` | the same file |
| `TheVerdictFollowsWhatTheTradingServiceAnswered` | `TradingServiceProxy_TheVerdictFollowsWhatTheTradingServiceAnswered` | the same file |
| `SomethingDoneWithNothingToShowStillSaysItWasDone` | `TradingServiceProxy_SomethingDoneWithNothingToShowStillSaysItWasDone` | the same file |
| `ATradingServiceThatIsNotThereIsNotARefusal` | `TradingServiceProxy_ATradingServiceThatIsNotThereIsNotARefusal` | the same file |
| `WatchingStopsAtTheFirstUpdate` | `TradingServiceProxy_WatchingStopsAtTheFirstUpdate` | the same file |
| `WatchingAQuietMarketIsNotAFailure` | `TradingServiceProxy_WatchingAQuietMarketIsNotAFailure` | the same file |
| `WatchingSomethingTheTradingServiceRefusesIsStillARefusal` | `TradingServiceProxy_WatchingSomethingTheTradingServiceRefusesIsStillARefusal` | the same file |
| `WatchingSomethingThatIsNotThereIsNotARefusalEither` | `TradingServiceProxy_WatchingSomethingThatIsNotThereIsNotARefusalEither` | the same file |
| `AnAddressThatCannotBeBuiltIsSaidRatherThanSent` | `TradingServiceProxy_AnAddressThatCannotBeBuiltIsSaidRatherThanSent` | the same file |
| `AStreamThatBreaksMidWayIsNotReportedAsAQuietMarket` | `TradingServiceProxy_AStreamThatBreaksMidWayIsNotReportedAsAQuietMarket` | the same file |
| `AnAnswerOverTheCeilingIsNeverHandedOnCutAsASuccess` | `TradingServiceProxy_AnAnswerOverTheCeilingIsNeverHandedOnCutAsASuccess` | the same file |
| `AnAskThatWaitsLongerOutlastsTheUsualWait` | `TradingServiceProxy_ARequestThatWaitsLongerOutlastsTheUsualWait` | the same file |
| `InspectingAConnectorAuthorizationPostsTheTokenAsAFormAndReadsTheJudgement` | `TradingServiceProxy_InspectingAConnectorAuthorizationPostsTheTokenAsAFormAndReadsTheVerdict` | the same file |
| `AnInactiveJudgementIsAJudgementRatherThanAFailure` | `TradingServiceProxy_AnInactiveVerdictIsAVerdictRatherThanAFailure` | the same file |
| `NotGettingAJudgementIsBeingUnableToReachTheTradingService` | `TradingServiceProxy_NotGettingAVerdictIsBeingUnableToReachTheTradingService` | the same file |
| `InspectingWhenTheTradingServiceIsNotThereIsNotAJudgement` | `TradingServiceProxy_InspectingWhenTheTradingServiceIsNotThereIsNotAVerdict` | the same file |
| `KeepAliveConnectionsAreReusedAcrossConcurrentRequests` | `TradingServiceProxy_KeepAliveConnectionsAreReusedAcrossConcurrentRequests` | the same file |
| `Non200IntrospectionResponseDrainsBodyAndReusesConnection` | `TradingServiceProxy_Non200IntrospectionResponseDrainsBodyAndReusesConnection` | the same file |
| `AnOversizedAnswerStopsDrainingAtTheCeiling` | `TradingServiceProxy_AnOversizedAnswerStopsDrainingAtTheCeiling` | the same file |
| `TimeoutIsDistinguishedFromUnreachableOnSendAndIntrospection` | `TradingServiceProxy_TimeoutIsDistinguishedFromUnreachableOnSendAndIntrospection` | the same file |

## `internal/kcandle/domain_test.go`

| Was | Is | In |
|---|---|---|
| `KCandleSeriesKeepsLatestTwoHundredContiguousCandles` | `KCandleSeriesResponseDomain_KeepsLatestTwoHundredContiguousCandles` | the same file |
| `KCandleSeriesHandsBackUntouchedWhenAtOrUnderLimitOrUnrecognized` | `KCandleSeriesResponseDomain_HandsBackUntouchedWhenAtOrUnderLimitOrUnrecognized` | the same file |
| `KCandleSeriesIsCondensedOnlyWhenSucceeded` | `KCandleSeriesResponseDomain_IsCondensedOnlyWhenSucceeded` | the same file |

## `internal/strategybot/domain_test.go`

| Was | Is | In |
|---|---|---|
| `StrategyBotRunsCondensesArraysLongerThanFifty` | `StrategyBotRunsResponseDomain_CondensesArraysLongerThanFifty` | the same file |
| `StrategyBotRunsHandsBackUntouchedWhenAtOrUnderLimitOrUnrecognized` | `StrategyBotRunsResponseDomain_HandsBackUntouchedWhenAtOrUnderLimitOrUnrecognized` | the same file |
| `StrategyBotRunsAreCondensedOnlyWhenSucceeded` | `StrategyBotRunsResponseDomain_AreCondensedOnlyWhenSucceeded` | the same file |

## `internal/strategyscript/domain_test.go`

| Was | Is | In |
|---|---|---|
| `StrategyScriptListOmitsNonEmptyScriptsAndAddsMetadata` | `StrategyScriptListResponseDomain_OmitsNonEmptyScriptsAndAddsMetadata` | the same file |
| `StrategyScriptListHandsBackUntouchedWhenNothingToOmitOrUnrecognized` | `StrategyScriptListResponseDomain_HandsBackUntouchedWhenNothingToOmitOrUnrecognized` | the same file |
| `StrategyScriptListIsCondensedOnlyWhenSucceeded` | `StrategyScriptListResponseDomain_IsCondensedOnlyWhenSucceeded` | the same file |

## `internal/utilities/httpgzip/middleware_test.go`

| Was | Is | In |
|---|---|---|
| `CompressGzipCompressesJSONWhenClientAcceptsGzip` | `CompressGzip_CompressesJSONWhenClientAcceptsGzip` | the same file |
| `CompressGzipPassesThroughUncompressedWhenClientRejectsOrOmitsGzip` | `CompressGzip_PassesThroughUncompressedWhenClientRejectsOrOmitsGzip` | the same file |
| `CompressGzipSkipsEventStreamsPreEncodedHeadAndBodylessStatuses` | `CompressGzip_SkipsEventStreamsPreEncodedHeadAndBodylessStatuses` | the same file |
| `CompressGzipSupportsFlusherAndUnwrap` | `CompressGzip_SupportsFlusherAndUnwrap` | the same file |
| `CompressGzipCommitsTheFirstStatusAndNamesTheContentType` | `CompressGzip_CommitsTheFirstStatusAndNamesTheContentType` | the same file |
| `CompressGzipDoesNotDuplicateVaryAcceptEncoding` | `CompressGzip_DoesNotDuplicateVaryAcceptEncoding` | the same file |
| `CompressGzipFlushBeforeWriteCommitsHeadersAndCompressesCleanly` | `CompressGzip_FlushBeforeWriteCommitsHeadersAndCompressesCleanly` | the same file |
| `CompressGzipFlushBeforeWriteSkipsEventStream` | `CompressGzip_FlushBeforeWriteSkipsEventStream` | the same file |
