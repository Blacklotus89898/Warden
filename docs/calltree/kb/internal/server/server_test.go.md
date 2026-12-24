---
generated_by: calltree
---
# Warden · internal/server/server_test.go

## fakeRunner.Run
Warden · `internal/server/server_test.go:22` · go
- Guessed: `Alert.Name`? (internal/alert/alert.go:44)
- Ambiguous: `internal/alert/alert.go::Alert.Namespace`??, `internal/door/door.go::Resolver.Namespace`??
- Tests: `TestBundleFromACrashLoop`?? (internal/investigate/investigate_test.go:101), `TestClusterWideAlertSkipsNamespaceCollectors`?? (internal/investigate/investigate_test.go:171), `TestCollectorFailureIsRecordedNotFatal`?? (internal/investigate/investigate_test.go:159), `TestFrontDoorAlertResolvesToItsNamespace`?? (internal/investigate/investigate_test.go:188), `TestUnknownDoorSaysSo`?? (internal/investigate/investigate_test.go:216)

## fakeNotify.Send
Warden · `internal/server/server_test.go:35` · go
- Tests: `TestSendPublishesJSONWithButtons`?? (internal/notify/notify_test.go:11)

## fakeNotify.count
Warden · `internal/server/server_test.go:43` · go
- Tests: `TestBuildSummary`? (internal/server/summary_test.go:52), `TestDailyCap`? (internal/server/server_test.go:157), `TestDigestHasButtons`? (internal/server/summary_test.go:90), `TestDisabledJournalsAndDoesNothing`? (internal/server/server_test.go:144), `TestEachFiringIsInvestigatedOnce`? (internal/server/server_test.go:117), `TestSameNamespaceIsGrouped`? (internal/server/server_test.go:177), `TestStormIsOneNotice`? (internal/server/server_test.go:192)

## clock.now
Warden · `internal/server/server_test.go:54` · go

## clock.add
Warden · `internal/server/server_test.go:55` · go
- Tests: `TestEachFiringIsInvestigatedOnce`? (internal/server/server_test.go:117), `TestOperatorInvestigation`? (internal/server/console_test.go:66), `TestSameNamespaceIsGrouped`? (internal/server/server_test.go:177), `TestStormIsOneNotice`? (internal/server/server_test.go:192)

## fakeNotify.last
Warden · `internal/server/server_test.go:57` · go
- Tests: `TestBuildSummary`? (internal/server/summary_test.go:52), `TestStormIsOneNotice`? (internal/server/server_test.go:192)

## setupClock
Warden · `internal/server/server_test.go:67` · go
- Calls: `setupWith`
- Tests: `TestDailyCap` (internal/server/server_test.go:157), `TestEachFiringIsInvestigatedOnce` (internal/server/server_test.go:117), `TestSameNamespaceIsGrouped` (internal/server/server_test.go:177), `TestStormIsOneNotice` (internal/server/server_test.go:192), `consoleServer` (internal/server/console_test.go:22)
- Libraries: time

## setup
Warden · `internal/server/server_test.go:74` · go
- Calls: `setupWith`
- Tests: `TestBuildSummary` (internal/server/summary_test.go:52), `TestConsoleOffWithoutBuilder` (internal/server/console_test.go:174), `TestDigestHasButtons` (internal/server/summary_test.go:90), `TestDisabledJournalsAndDoesNothing` (internal/server/server_test.go:144), `TestPushLinksToTheConsole` (internal/server/console_test.go:163)

## setupWith
Warden · `internal/server/server_test.go:78` · go
- Calls: `Open` (internal/journal/journal.go:55)
- Guessed: `Server.Start`? (internal/server/server.go:142)
- Tests: `setupClock` (internal/server/server_test.go:67), `setup` (internal/server/server_test.go:74)
- Libraries: context, path

## firing
Warden · `internal/server/server_test.go:93` · go
- Tests: `TestBuildSummary` (internal/server/summary_test.go:52), `TestDailyCap` (internal/server/server_test.go:157), `TestDigestHasButtons` (internal/server/summary_test.go:90), `TestDisabledJournalsAndDoesNothing` (internal/server/server_test.go:144), `TestEachFiringIsInvestigatedOnce` (internal/server/server_test.go:117), `TestSameNamespaceIsGrouped` (internal/server/server_test.go:177), `TestStormIsOneNotice` (internal/server/server_test.go:192)

## waitFor
Warden · `internal/server/server_test.go:98` · go
- Tests: `TestBuildSummary` (internal/server/summary_test.go:52), `TestDailyCap` (internal/server/server_test.go:157), `TestDigestHasButtons` (internal/server/summary_test.go:90), `TestEachFiringIsInvestigatedOnce` (internal/server/server_test.go:117), `TestSameNamespaceIsGrouped` (internal/server/server_test.go:177), `TestStormIsOneNotice` (internal/server/server_test.go:192)
- Libraries: time

## kindCount
Warden · `internal/server/server_test.go:109` · go
- Ambiguous: `internal/console/console_test.go::fakeJournal.List`??, `internal/journal/journal.go::Journal.List`??
- Tests: `TestDailyCap` (internal/server/server_test.go:157), `TestDisabledJournalsAndDoesNothing` (internal/server/server_test.go:144), `TestEachFiringIsInvestigatedOnce` (internal/server/server_test.go:117), `TestOperatorInvestigation` (internal/server/console_test.go:66), `TestSameNamespaceIsGrouped` (internal/server/server_test.go:177), `TestStormIsOneNotice` (internal/server/server_test.go:192)
- Libraries: context

## TestEachFiringIsInvestigatedOnce
Warden · `internal/server/server_test.go:117` · go
- Calls: `firing`, `kindCount`, `setupClock`, `waitFor`
- Guessed: `Server.Accept`? (internal/server/server.go:187), `clock.add`?, `fakeNotify.count`?
- Libraries: context, time

## TestDisabledJournalsAndDoesNothing
Warden · `internal/server/server_test.go:144` · go
- Calls: `firing`, `kindCount`, `setup`
- Guessed: `Server.Accept`? (internal/server/server.go:187), `fakeNotify.count`?
- Libraries: context, time

## TestDailyCap
Warden · `internal/server/server_test.go:157` · go
- Calls: `firing`, `kindCount`, `setupClock`, `waitFor`
- Guessed: `Server.Accept`? (internal/server/server.go:187), `fakeNotify.count`?
- Libraries: context, time

## TestSameNamespaceIsGrouped
Warden · `internal/server/server_test.go:177` · go
- Calls: `firing`, `kindCount`, `setupClock`, `waitFor`
- Guessed: `Server.Accept`? (internal/server/server.go:187), `clock.add`?, `fakeNotify.count`?
- Libraries: context, time

## TestStormIsOneNotice
Warden · `internal/server/server_test.go:192` · go
- Calls: `firing`, `kindCount`, `setupClock`, `waitFor`
- Guessed: `Server.Accept`? (internal/server/server.go:187), `clock.add`?, `fakeNotify.count`?, `fakeNotify.last`?
- Libraries: context, strings, time
