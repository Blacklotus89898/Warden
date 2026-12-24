---
generated_by: calltree
---
# Warden · internal/server/server.go

## Server.Start
Warden · `internal/server/server.go:142` · go
- Called by: `main`? (cmd/warden-demo/main.go:40), `main`? (main.go:40)
- Calls: `Server.investigate`, `Server.summaryLoop` (internal/server/summary.go:66)
- Guessed: `Summary.enabled`? (internal/server/summary.go:32)
- Tests: `setupWith`? (internal/server/server_test.go:78)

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
- Guessed: `Alert.Key`? (internal/alert/alert.go:35), `Alert.Name`? (internal/alert/alert.go:44), `Journal.Append`? (internal/journal/journal.go:74)
- Ambiguous: `internal/alert/alert.go::Alert.Namespace`??, `internal/door/door.go::Resolver.Namespace`??

## Server.Accept
Warden · `internal/server/server.go:187` · go
- Called by: `Server.Routes` (internal/server/server.go:369)
- Calls: `Server.cap`, `Server.now`, `Server.skip`, `newID`
- Guessed: `Alert.Key`? (internal/alert/alert.go:35), `Journal.Append`? (internal/journal/journal.go:74), `Journal.Claim`? (internal/journal/journal.go:92), `Journal.CountSince`? (internal/journal/journal.go:121)
- Tests: `TestBuildSummary`? (internal/server/summary_test.go:52), `TestDailyCap`? (internal/server/server_test.go:157), `TestDigestHasButtons`? (internal/server/summary_test.go:90), `TestDisabledJournalsAndDoesNothing`? (internal/server/server_test.go:144), `TestEachFiringIsInvestigatedOnce`? (internal/server/server_test.go:117), `TestSameNamespaceIsGrouped`? (internal/server/server_test.go:177), `TestStormIsOneNotice`? (internal/server/server_test.go:192)
- Libraries: errors, fmt

## Server.investigate
Warden · `internal/server/server.go:222` · go
- Called by: `Server.Start` (internal/server/server.go:142)
- Calls: `Server.digestActions`, `Server.hold`, `Server.now`, `Server.send`, `groupKey`
- Guessed: `Alert.Name`? (internal/alert/alert.go:44), `Bundle.Digest`? (internal/investigate/digest.go:16), `Investigator.Run`? (internal/investigate/investigate.go:131), `Journal.Append`? (internal/journal/journal.go:74)
- Ambiguous: `internal/alert/alert.go::Alert.Namespace`??, `internal/door/door.go::Resolver.Namespace`??

## groupKey
Warden · `internal/server/server.go:246` · go
- Called by: `Server.hold` (internal/server/server.go:255), `Server.investigate` (internal/server/server.go:222)
- Guessed: `Alert.Name`? (internal/alert/alert.go:44)

## Server.hold
Warden · `internal/server/server.go:255` · go
- Called by: `Server.investigate` (internal/server/server.go:222)
- Calls: `Server.now`, `Server.pageActions`, `Server.send`, `String` (internal/redact/redact.go:22), `Truncate` (internal/redact/redact.go:34), `groupKey`
- Guessed: `Alert.Name`? (internal/alert/alert.go:44), `Journal.Append`? (internal/journal/journal.go:74)
- Ambiguous: `internal/services/services.go::Builder.Build`??, `internal/statusmap/statusmap.go::Builder.Build`??
- Libraries: context, fmt, strings

## Server.send
Warden · `internal/server/server.go:315` · go
- Called by: `Server.hold` (internal/server/server.go:255), `Server.investigate` (internal/server/server.go:222)
- Calls: `Server.InvestigationURL`, `Server.cap`, `Server.now`
- Guessed: `Journal.Append`? (internal/journal/journal.go:74), `Journal.CountSince`? (internal/journal/journal.go:121), `Ntfy.Send`? (internal/notify/notify.go:65)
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
- Called by: `main`? (cmd/warden-demo/main.go:40), `main`? (main.go:40)
- Calls: `Server.Accept`, `Server.consoleRoutes` (internal/server/console.go:44), `Server.credMetrics` (internal/server/console.go:424), `Server.historyJSON`, `Server.mapJSON`, `Server.servicesJSON`, `writeJSON`
- Guessed: `Alert.Name`? (internal/alert/alert.go:44), `Journal.ByRef`? (internal/journal/journal.go:116), `Journal.Counts`? (internal/journal/journal.go:129), `Journal.List`? (internal/journal/journal.go:101)
- Ambiguous: `internal/demo/demo.go::Source.Query`??, `internal/vm/vm.go::Client.Query`??
- Tests: `TestConsoleOffWithoutBuilder`? (internal/server/console_test.go:174), `consoleServer`? (internal/server/console_test.go:22)
- Libraries: encoding, fmt, net, sort, strconv

## Server.mapJSON
Warden · `internal/server/server.go:525` · go
- Called by: `Server.Routes` (internal/server/server.go:369)
- Guessed: `Alert.Name`? (internal/alert/alert.go:44), `Journal.List`? (internal/journal/journal.go:101), `Map.Attach`? (internal/statusmap/statusmap.go:483)
- Ambiguous: `internal/services/services.go::Builder.Build`??, `internal/statusmap/statusmap.go::Builder.Build`??
- Libraries: context, encoding, time

## Server.servicesJSON
Warden · `internal/server/server.go:560` · go
- Called by: `Server.Routes` (internal/server/server.go:369), `Server.consoleRoutes` (internal/server/console.go:44)
- Ambiguous: `internal/services/services.go::Builder.Build`??, `internal/statusmap/statusmap.go::Builder.Build`??
- Libraries: context, encoding, time

## Server.historyJSON
Warden · `internal/server/server.go:587` · go
- Called by: `Server.Routes` (internal/server/server.go:369)
- Guessed: `Builder.History`? (internal/services/history.go:63)
- Libraries: context, encoding, time

## writeJSON
Warden · `internal/server/server.go:614` · go
- Called by: `Server.Routes` (internal/server/server.go:369), `Server.consoleRoutes` (internal/server/console.go:44), `Server.handleDiagnosis` (internal/server/console.go:377), `Server.handleInvestigate` (internal/server/console.go:308)
- Libraries: encoding
