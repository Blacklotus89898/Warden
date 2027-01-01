---
generated_by: calltree
---
# Warden · internal/server/server_test.go

## fakeRunner.Run
Warden · `internal/server/server_test.go:23` · go
- Calls: `Alert.Name` (internal/alert/alert.go:44), `Alert.Namespace` (internal/alert/alert.go:47)
- Tests: `TestArgoForbiddenStillErrors`?? (internal/investigate/argo_absent_test.go:44), `TestArgoNotInstalledIsSkipped`?? (internal/investigate/argo_absent_test.go:29), `TestBundleFromACrashLoop`?? (internal/investigate/investigate_test.go:124), `TestChecksOneListFailsOthersStillRun`?? (internal/investigate/checks_test.go:90), `TestClusterWideAlertSkipsNamespaceCollectors`?? (internal/investigate/investigate_test.go:202), `TestCollectorFailureIsRecordedNotFatal`?? (internal/investigate/investigate_test.go:190), `TestDeploymentsListedOncePerInvestigation`?? (internal/investigate/checks_test.go:120), `TestFrontDoorAlertResolvesToItsNamespace`?? (internal/investigate/investigate_test.go:219), `TestUnknownDoorSaysSo`?? (internal/investigate/investigate_test.go:247)
- Libraries: sync

## fakeNotify.Send
Warden · `internal/server/server_test.go:36` · go
- Libraries: sync

## fakeNotify.count
Warden · `internal/server/server_test.go:44` · go
- Tests: `TestBuildSummary`?? (internal/server/summary_test.go:52), `TestDailyCap`?? (internal/server/server_test.go:158), `TestDedupStormCommentsHourly`?? (internal/fixer/fixer_test.go:232), `TestDigestHasButtons`?? (internal/server/summary_test.go:90), `TestDisabledJournalsAndDoesNothing`?? (internal/server/server_test.go:145), `TestEachFiringIsInvestigatedOnce`?? (internal/server/server_test.go:118), `TestFixerErrorStillJournalsAndNotifies` (internal/server/server_test.go:235), `TestOpensOnePR`?? (internal/fixer/fixer_test.go:168), `TestPreApprovedLabel`?? (internal/fixer/fixer_test.go:214), `TestSameNamespaceIsGrouped`?? (internal/server/server_test.go:178), `TestStormIsOneNotice`?? (internal/server/server_test.go:193), `TestTextOnlyWhenNoManifest`?? (internal/fixer/fixer_test.go:191)
- Libraries: sync

## clock.now
Warden · `internal/server/server_test.go:55` · go
- Tests: `setupClock` (registers) (internal/server/server_test.go:68)
- Libraries: sync

## clock.add
Warden · `internal/server/server_test.go:56` · go
- Tests: `TestEachFiringIsInvestigatedOnce`? (internal/server/server_test.go:118), `TestOperatorInvestigation`? (internal/server/console_test.go:69), `TestSameNamespaceIsGrouped`? (internal/server/server_test.go:178), `TestStormIsOneNotice`? (internal/server/server_test.go:193)
- Libraries: sync, time

## fakeNotify.last
Warden · `internal/server/server_test.go:58` · go
- Tests: `TestBuildSummary`? (internal/server/summary_test.go:52), `TestStormIsOneNotice`? (internal/server/server_test.go:193)
- Libraries: sync

## setupClock
Warden · `internal/server/server_test.go:68` · go
- Calls: `setupWith`
- Registers: `clock.now`
- Tests: `TestDailyCap` (internal/server/server_test.go:158), `TestEachFiringIsInvestigatedOnce` (internal/server/server_test.go:118), `TestSameNamespaceIsGrouped` (internal/server/server_test.go:178), `TestStormIsOneNotice` (internal/server/server_test.go:193), `consoleServer` (internal/server/console_test.go:25)
- Libraries: testing, time

## setup
Warden · `internal/server/server_test.go:75` · go
- Calls: `setupWith`
- Tests: `TestBuildSummary` (internal/server/summary_test.go:52), `TestConsoleOffWithoutBuilder` (internal/server/console_test.go:177), `TestDigestHasButtons` (internal/server/summary_test.go:90), `TestDisabledJournalsAndDoesNothing` (internal/server/server_test.go:145), `TestPushLinksToTheConsole` (internal/server/console_test.go:166), `tokenServer` (internal/server/token_test.go:13)

## setupWith
Warden · `internal/server/server_test.go:79` · go
- Calls: `Open` (internal/journal/journal.go:72), `Server.Start` (internal/server/server.go:175)
- Tests: `setupClock` (internal/server/server_test.go:68), `setup` (internal/server/server_test.go:75)
- Libraries: context, path, testing

## firing
Warden · `internal/server/server_test.go:94` · go
- Tests: `TestBuildSummary` (internal/server/summary_test.go:52), `TestDailyCap` (internal/server/server_test.go:158), `TestDigestHasButtons` (internal/server/summary_test.go:90), `TestDisabledJournalsAndDoesNothing` (internal/server/server_test.go:145), `TestEachFiringIsInvestigatedOnce` (internal/server/server_test.go:118), `TestFixerErrorStillJournalsAndNotifies` (internal/server/server_test.go:235), `TestSameNamespaceIsGrouped` (internal/server/server_test.go:178), `TestStormIsOneNotice` (internal/server/server_test.go:193)

## waitFor
Warden · `internal/server/server_test.go:99` · go
- Tests: `TestBuildSummary` (internal/server/summary_test.go:52), `TestDailyCap` (internal/server/server_test.go:158), `TestDigestHasButtons` (internal/server/summary_test.go:90), `TestEachFiringIsInvestigatedOnce` (internal/server/server_test.go:118), `TestFixerErrorStillJournalsAndNotifies` (internal/server/server_test.go:235), `TestSameNamespaceIsGrouped` (internal/server/server_test.go:178), `TestStormIsOneNotice` (internal/server/server_test.go:193)
- Libraries: testing, time

## kindCount
Warden · `internal/server/server_test.go:110` · go
- Calls: `Journal.List` (internal/journal/journal.go:118)
- Tests: `TestDailyCap` (internal/server/server_test.go:158), `TestDisabledJournalsAndDoesNothing` (internal/server/server_test.go:145), `TestEachFiringIsInvestigatedOnce` (internal/server/server_test.go:118), `TestOperatorInvestigation` (internal/server/console_test.go:69), `TestRejectedAlertsAreCountedNotJournaled` (internal/server/token_test.go:66), `TestSameNamespaceIsGrouped` (internal/server/server_test.go:178), `TestStormIsOneNotice` (internal/server/server_test.go:193)
- Libraries: context, testing

## TestEachFiringIsInvestigatedOnce
Warden · `internal/server/server_test.go:118` · go
- Calls: `firing`, `kindCount`, `setupClock`, `waitFor`
- Guessed: `Server.Accept`? (internal/server/server.go:234), `clock.add`?
- Ambiguous: `internal/fixer/fixer_test.go::fakeGH.count`??, `internal/server/server_test.go::fakeNotify.count`??
- Libraries: context, testing, time

## TestDisabledJournalsAndDoesNothing
Warden · `internal/server/server_test.go:145` · go
- Calls: `firing`, `kindCount`, `setup`
- Guessed: `Server.Accept`? (internal/server/server.go:234)
- Ambiguous: `internal/fixer/fixer_test.go::fakeGH.count`??, `internal/server/server_test.go::fakeNotify.count`??
- Libraries: context, testing, time

## TestDailyCap
Warden · `internal/server/server_test.go:158` · go
- Calls: `firing`, `kindCount`, `setupClock`, `waitFor`
- Guessed: `Server.Accept`? (internal/server/server.go:234)
- Ambiguous: `internal/fixer/fixer_test.go::fakeGH.count`??, `internal/server/server_test.go::fakeNotify.count`??
- Libraries: context, testing, time

## TestSameNamespaceIsGrouped
Warden · `internal/server/server_test.go:178` · go
- Calls: `firing`, `kindCount`, `setupClock`, `waitFor`
- Guessed: `Server.Accept`? (internal/server/server.go:234), `clock.add`?
- Ambiguous: `internal/fixer/fixer_test.go::fakeGH.count`??, `internal/server/server_test.go::fakeNotify.count`??
- Libraries: context, testing, time

## TestStormIsOneNotice
Warden · `internal/server/server_test.go:193` · go
- Calls: `firing`, `kindCount`, `setupClock`, `waitFor`
- Guessed: `Server.Accept`? (internal/server/server.go:234), `clock.add`?, `fakeNotify.last`?
- Ambiguous: `internal/fixer/fixer_test.go::fakeGH.count`??, `internal/server/server_test.go::fakeNotify.count`??
- Libraries: context, strings, testing, time

## fixRunner.Run
Warden · `internal/server/server_test.go:221` · go
- Calls: `Alert.Namespace` (internal/alert/alert.go:47)
- Tests: `TestArgoForbiddenStillErrors`?? (internal/investigate/argo_absent_test.go:44), `TestArgoNotInstalledIsSkipped`?? (internal/investigate/argo_absent_test.go:29), `TestBundleFromACrashLoop`?? (internal/investigate/investigate_test.go:124), `TestChecksOneListFailsOthersStillRun`?? (internal/investigate/checks_test.go:90), `TestClusterWideAlertSkipsNamespaceCollectors`?? (internal/investigate/investigate_test.go:202), `TestCollectorFailureIsRecordedNotFatal`?? (internal/investigate/investigate_test.go:190), `TestDeploymentsListedOncePerInvestigation`?? (internal/investigate/checks_test.go:120), `TestFrontDoorAlertResolvesToItsNamespace`?? (internal/investigate/investigate_test.go:219), `TestUnknownDoorSaysSo`?? (internal/investigate/investigate_test.go:247)

## failingFixer.Handle
Warden · `internal/server/server_test.go:228` · go
- Tests: `TestOnePreApprovedPerWorkload`?? (internal/fixer/fixer_test.go:473)

## failingFixer.Poll
Warden · `internal/server/server_test.go:233` · go
- Tests: `TestPollOutcomes`?? (internal/fixer/fixer_test.go:326)

## TestFixerErrorStillJournalsAndNotifies
Warden · `internal/server/server_test.go:235` · go
- Calls: `Open` (internal/journal/journal.go:72), `Server.Accept` (internal/server/server.go:234), `Server.Start` (internal/server/server.go:175), `fakeNotify.count`, `firing`, `waitFor`
- Ambiguous: `internal/console/console_test.go::fakeJournal.List`??, `internal/fixer/fixer_test.go::flakyJournal.List`??, `internal/journal/journal.go::Journal.List`??
- Libraries: context, path, strings, testing, time
