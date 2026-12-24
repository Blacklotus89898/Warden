---
generated_by: calltree
---
# Warden · internal/server/server.go

## Server.Start
Warden · `internal/server/server.go:142` · go
- Called by: `main` (cmd/warden-demo/main.go:40), `main` (main.go:40)
- Calls: `Server.investigate`, `Server.summaryLoop` (internal/server/summary.go:66), `Summary.enabled` (internal/server/summary.go:32)
- Tests: `setupWith` (internal/server/server_test.go:78)
- Libraries: context

## newID
Warden · `internal/server/server.go:160` · go
- Called by: `Server.Accept` (internal/server/server.go:187), `Server.handleInvestigate` (internal/server/console.go:308)
- Libraries: crypto, encoding

## Server.cap
Warden · `internal/server/server.go:166` · go
- Called by: `Server.Accept` (internal/server/server.go:187), `Server.handleInvestigate` (internal/server/console.go:308), `Server.send` (internal/server/server.go:315)

## Server.now
Warden · `internal/server/server.go:173` · go
- Called by: `Server.Accept` (internal/server/server.go:187), `Server.BuildSummary` (internal/server/summary.go:98), `Server.consoleRoutes` (internal/server/console.go:44), `Server.credMetrics` (internal/server/console.go:424), `Server.handleInvestigate` (internal/server/console.go:308), `Server.hold` (internal/server/server.go:255), `Server.investigate` (internal/server/server.go:222), `Server.send` (internal/server/server.go:315), `Server.summaryLoop` (internal/server/summary.go:66)
- Libraries: time

## Server.skip
Warden · `internal/server/server.go:180` · go
- Called by: `Server.Accept` (internal/server/server.go:187)
- Calls: `Alert.Key` (internal/alert/alert.go:35), `Alert.Name` (internal/alert/alert.go:44), `Alert.Namespace` (internal/alert/alert.go:47), `Journal.Append` (internal/journal/journal.go:74)

## Server.Accept
Warden · `internal/server/server.go:187` · go
- Called by: `Server.Routes` (internal/server/server.go:369)
- Calls: `Journal.Append` (internal/journal/journal.go:74), `Journal.Claim` (internal/journal/journal.go:92), `Journal.CountSince` (internal/journal/journal.go:121), `Server.cap`, `Server.now`, `Server.skip`, `newID`
- Guessed: `Alert.Key`? (internal/alert/alert.go:35)
- Tests: `TestBuildSummary`? (internal/server/summary_test.go:52), `TestDailyCap`? (internal/server/server_test.go:157), `TestDigestHasButtons`? (internal/server/summary_test.go:90), `TestDisabledJournalsAndDoesNothing`? (internal/server/server_test.go:144), `TestEachFiringIsInvestigatedOnce`? (internal/server/server_test.go:117), `TestSameNamespaceIsGrouped`? (internal/server/server_test.go:177), `TestStormIsOneNotice`? (internal/server/server_test.go:192)
- Libraries: errors, fmt

## Server.investigate
Warden · `internal/server/server.go:222` · go
- Called by: `Server.Start` (internal/server/server.go:142)
- Calls: `Alert.Name` (internal/alert/alert.go:44), `Alert.Namespace` (internal/alert/alert.go:47), `Journal.Append` (internal/journal/journal.go:74), `Server.digestActions`, `Server.hold`, `Server.now`, `Server.send`, `groupKey`
- Guessed: `Bundle.Digest`? (internal/investigate/digest.go:16), `Investigator.Run`? (internal/investigate/investigate.go:137)
- Libraries: log

## groupKey
Warden · `internal/server/server.go:246` · go
- Called by: `Server.hold` (internal/server/server.go:255), `Server.investigate` (internal/server/server.go:222)
- Calls: `Alert.Name` (internal/alert/alert.go:44)

## Server.hold
Warden · `internal/server/server.go:255` · go
- Called by: `Server.investigate` (internal/server/server.go:222)
- Calls: `Alert.Name` (internal/alert/alert.go:44), `Builder.Build` (internal/statusmap/statusmap.go:177), `Journal.Append` (internal/journal/journal.go:74), `Server.now`, `Server.pageActions`, `Server.send`, `String` (internal/redact/redact.go:22), `Truncate` (internal/redact/redact.go:34), `groupKey`
- Libraries: context, fmt, strings

## Server.send
Warden · `internal/server/server.go:315` · go
- Called by: `Server.hold` (internal/server/server.go:255), `Server.investigate` (internal/server/server.go:222)
- Calls: `Journal.Append` (internal/journal/journal.go:74), `Journal.CountSince` (internal/journal/journal.go:121), `Server.InvestigationURL`, `Server.cap`, `Server.now`
- Guessed: `Ntfy.Send`? (internal/notify/notify.go:65)
- Libraries: context, fmt

## Server.InvestigationURL
Warden · `internal/server/server.go:334` · go
- Called by: `Server.digestActions` (internal/server/server.go:351), `Server.send` (internal/server/server.go:315)
- Tests: `TestPushLinksToTheConsole`? (internal/server/console_test.go:163)
- Libraries: strings

## Server.page
Warden · `internal/server/server.go:342` · go
- Called by: `Server.BuildSummary` (internal/server/summary.go:98), `Server.digestActions` (internal/server/server.go:351), `Server.pageActions` (internal/server/server.go:360)
- Libraries: strings

## Server.digestActions
Warden · `internal/server/server.go:351` · go
- Called by: `Server.investigate` (internal/server/server.go:222)
- Calls: `Server.InvestigationURL`, `Server.page`, `ValidNamespace` (internal/console/console.go:79)

## Server.pageActions
Warden · `internal/server/server.go:360` · go
- Called by: `Server.BuildSummary` (internal/server/summary.go:98), `Server.hold` (internal/server/server.go:255)
- Calls: `Server.page`

## Server.Routes
Warden · `internal/server/server.go:369` · go
- Called by: `main` (cmd/warden-demo/main.go:40), `main` (main.go:40)
- Calls: `Journal.ByRef` (internal/journal/journal.go:116), `Journal.Counts` (internal/journal/journal.go:129), `Journal.List` (internal/journal/journal.go:101), `Server.Accept`, `Server.consoleRoutes` (internal/server/console.go:44), `Server.credMetrics` (internal/server/console.go:424), `Server.historyJSON`, `Server.mapJSON`, `Server.servicesJSON`, `writeJSON`
- Guessed: `Alert.Name`? (internal/alert/alert.go:44)
- Tests: `TestConsoleOffWithoutBuilder`? (internal/server/console_test.go:174), `consoleServer`? (internal/server/console_test.go:22)
- Libraries: encoding, fmt, net, sort, strconv

## Server.mapJSON
Warden · `internal/server/server.go:525` · go
- Called by: `Server.Routes` (internal/server/server.go:369)
- Calls: `Alert.Name` (internal/alert/alert.go:44), `Builder.Build` (internal/statusmap/statusmap.go:177), `Journal.List` (internal/journal/journal.go:101)
- Guessed: `Map.Attach`? (internal/statusmap/statusmap.go:483)
- Libraries: context, encoding, sync, time

## Server.servicesJSON
Warden · `internal/server/server.go:560` · go
- Called by: `Server.Routes` (internal/server/server.go:369), `Server.consoleRoutes` (internal/server/console.go:44)
- Calls: `Builder.Build` (internal/services/services.go:160)
- Libraries: context, encoding, sync, time

## Server.historyJSON
Warden · `internal/server/server.go:587` · go
- Called by: `Server.Routes` (internal/server/server.go:369)
- Calls: `Builder.History` (internal/services/history.go:63)
- Libraries: context, encoding, sync, time

## writeJSON
Warden · `internal/server/server.go:614` · go
- Called by: `Server.Routes` (internal/server/server.go:369), `Server.consoleRoutes` (internal/server/console.go:44), `Server.handleDiagnosis` (internal/server/console.go:377), `Server.handleInvestigate` (internal/server/console.go:308)
- Libraries: encoding, net
