---
generated_by: calltree
---
# Warden · internal/server/server.go

## Server.Start
Warden · `internal/server/server.go:175` · go
- Called by: `main` (cmd/warden-demo/main.go:42), `main` (main.go:45)
- Calls: `Server.investigate`, `Server.summaryLoop` (internal/server/summary.go:66), `Summary.enabled` (internal/server/summary.go:32)
- Guessed: `Fixer.Poll`? (internal/fixer/fixer.go:440)
- Tests: `TestFixerErrorStillJournalsAndNotifies` (internal/server/server_test.go:235), `setupWith` (internal/server/server_test.go:79)
- Libraries: context, time

## newID
Warden · `internal/server/server.go:207` · go
- Called by: `Server.Accept` (internal/server/server.go:234), `Server.handleInvestigate` (internal/server/console.go:335)
- Libraries: crypto, encoding

## Server.cap
Warden · `internal/server/server.go:213` · go
- Called by: `Server.Accept` (internal/server/server.go:234), `Server.handleInvestigate` (internal/server/console.go:335), `Server.send` (internal/server/server.go:365)

## Server.now
Warden · `internal/server/server.go:220` · go
- Called by: `Server.Accept` (internal/server/server.go:234), `Server.BuildSummary` (internal/server/summary.go:98), `Server.consoleRoutes` (internal/server/console.go:46), `Server.credMetrics` (internal/server/console.go:451), `Server.handleInvestigate` (internal/server/console.go:335), `Server.hold` (internal/server/server.go:305), `Server.investigate` (internal/server/server.go:269), `Server.send` (internal/server/server.go:365), `Server.setupInputs` (internal/server/setup.go:13), `Server.setupRoutes` (internal/server/setup.go:40), `Server.summaryLoop` (internal/server/summary.go:66)
- Libraries: time

## Server.skip
Warden · `internal/server/server.go:227` · go
- Called by: `Server.Accept` (internal/server/server.go:234)
- Calls: `Alert.Key` (internal/alert/alert.go:35), `Alert.Name` (internal/alert/alert.go:44), `Alert.Namespace` (internal/alert/alert.go:47), `Journal.Append` (internal/journal/journal.go:91)

## Server.Accept
Warden · `internal/server/server.go:234` · go
- Called by: `Server.Routes` (internal/server/server.go:419)
- Calls: `Journal.Append` (internal/journal/journal.go:91), `Journal.Claim` (internal/journal/journal.go:109), `Journal.CountSince` (internal/journal/journal.go:138), `Server.cap`, `Server.now`, `Server.skip`, `newID`
- Ambiguous: `internal/alert/alert.go::Alert.Key`??, `internal/fix/fix.go::Proposal.Key`??
- Tests: `TestBuildSummary`? (internal/server/summary_test.go:52), `TestDailyCap`? (internal/server/server_test.go:158), `TestDigestHasButtons`? (internal/server/summary_test.go:90), `TestDisabledJournalsAndDoesNothing`? (internal/server/server_test.go:145), `TestEachFiringIsInvestigatedOnce`? (internal/server/server_test.go:118), `TestFixerErrorStillJournalsAndNotifies` (internal/server/server_test.go:235), `TestSameNamespaceIsGrouped`? (internal/server/server_test.go:178), `TestStormIsOneNotice`? (internal/server/server_test.go:193)
- Libraries: errors, fmt

## Server.investigate
Warden · `internal/server/server.go:269` · go
- Called by: `Server.Start` (internal/server/server.go:175)
- Calls: `Alert.Name` (internal/alert/alert.go:44), `Alert.Namespace` (internal/alert/alert.go:47), `Journal.Append` (internal/journal/journal.go:91), `Server.digestActions`, `Server.hold`, `Server.now`, `Server.send`, `groupKey`
- Guessed: `Bundle.Digest`? (internal/investigate/digest.go:17), `Fixer.Handle`? (internal/fixer/fixer.go:179), `Investigator.Run`? (internal/investigate/investigate.go:149)
- Libraries: log

## groupKey
Warden · `internal/server/server.go:296` · go
- Called by: `Server.hold` (internal/server/server.go:305), `Server.investigate` (internal/server/server.go:269)
- Calls: `Alert.Name` (internal/alert/alert.go:44)

## Server.hold
Warden · `internal/server/server.go:305` · go
- Called by: `Server.investigate` (internal/server/server.go:269)
- Calls: `Alert.Name` (internal/alert/alert.go:44), `Builder.Build` (internal/statusmap/statusmap.go:219), `Journal.Append` (internal/journal/journal.go:91), `Server.now`, `Server.pageActions`, `Server.send`, `String` (internal/redact/redact.go:22), `Truncate` (internal/redact/redact.go:34), `groupKey`
- Libraries: context, fmt, strings

## Server.send
Warden · `internal/server/server.go:365` · go
- Called by: `Server.hold` (internal/server/server.go:305), `Server.investigate` (internal/server/server.go:269)
- Calls: `Journal.Append` (internal/journal/journal.go:91), `Journal.CountSince` (internal/journal/journal.go:138), `Server.InvestigationURL`, `Server.cap`, `Server.now`
- Ambiguous: `internal/notify/notify.go::Ntfy.Send`??, `internal/notify/webhook.go::Multi.Send`??, `internal/notify/webhook.go::Webhook.Send`??
- Libraries: context, fmt

## Server.InvestigationURL
Warden · `internal/server/server.go:384` · go
- Called by: `Server.digestActions` (internal/server/server.go:401), `Server.send` (internal/server/server.go:365), `main` (registers) (main.go:45)
- Tests: `TestPushLinksToTheConsole`? (internal/server/console_test.go:166)
- Libraries: strings

## Server.page
Warden · `internal/server/server.go:392` · go
- Called by: `Server.BuildSummary` (internal/server/summary.go:98), `Server.digestActions` (internal/server/server.go:401), `Server.pageActions` (internal/server/server.go:410)
- Libraries: strings

## Server.digestActions
Warden · `internal/server/server.go:401` · go
- Called by: `Server.investigate` (internal/server/server.go:269)
- Calls: `Server.InvestigationURL`, `Server.page`, `ValidNamespace` (internal/console/console.go:83)

## Server.pageActions
Warden · `internal/server/server.go:410` · go
- Called by: `Server.BuildSummary` (internal/server/summary.go:98), `Server.hold` (internal/server/server.go:305)
- Calls: `Server.page`

## Server.Routes
Warden · `internal/server/server.go:419` · go
- Called by: `main` (cmd/warden-demo/main.go:42), `main` (main.go:45)
- Calls: `Journal.ByRef` (internal/journal/journal.go:133), `Journal.Counts` (internal/journal/journal.go:146), `Journal.List` (internal/journal/journal.go:118), `Server.Accept`, `Server.consoleRoutes` (internal/server/console.go:46), `Server.credMetrics` (internal/server/console.go:451), `Server.historyJSON`, `Server.mapJSON`, `Server.needToken` (internal/server/token.go:36), `Server.servicesJSON`, `Server.tokenMetrics` (internal/server/token.go:58), `writeJSON`
- Registers: `Server.alertRejected` (internal/server/token.go:52)
- Guessed: `Alert.Name`? (internal/alert/alert.go:44)
- Tests: `TestConsoleOffWithoutBuilder`? (internal/server/console_test.go:177), `TestConsoleSetup`? (internal/server/setup_test.go:20), `consoleServer`? (internal/server/console_test.go:25), `tokenServer`? (internal/server/token_test.go:13)
- Libraries: encoding, fmt, net, sort, strconv

## Server.mapJSON
Warden · `internal/server/server.go:576` · go
- Called by: `Server.Routes` (internal/server/server.go:419)
- Calls: `Alert.Name` (internal/alert/alert.go:44), `Builder.Build` (internal/statusmap/statusmap.go:219), `Journal.List` (internal/journal/journal.go:118)
- Guessed: `Map.Attach`? (internal/statusmap/statusmap.go:526)
- Libraries: context, encoding, sync, time

## Server.servicesJSON
Warden · `internal/server/server.go:611` · go
- Called by: `Server.Routes` (internal/server/server.go:419), `Server.consoleRoutes` (internal/server/console.go:46)
- Calls: `Builder.Build` (internal/services/services.go:174)
- Libraries: context, encoding, sync, time

## Server.historyJSON
Warden · `internal/server/server.go:638` · go
- Called by: `Server.Routes` (internal/server/server.go:419)
- Calls: `Builder.History` (internal/services/history.go:63)
- Libraries: context, encoding, sync, time

## writeJSON
Warden · `internal/server/server.go:665` · go
- Called by: `Server.Routes` (internal/server/server.go:419), `Server.consoleRoutes` (internal/server/console.go:46), `Server.handleDiagnosis` (internal/server/console.go:404), `Server.handleInvestigate` (internal/server/console.go:335), `Server.setupRoutes` (internal/server/setup.go:40)
- Libraries: encoding, net
