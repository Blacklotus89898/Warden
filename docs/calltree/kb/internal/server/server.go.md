---
generated_by: calltree
---
# Warden · internal/server/server.go

## Server.Start
Warden · `internal/server/server.go:168` · go
- Called by: `main` (cmd/warden-demo/main.go:41), `main` (main.go:44)
- Calls: `Server.investigate`, `Server.summaryLoop` (internal/server/summary.go:66), `Summary.enabled` (internal/server/summary.go:32)
- Guessed: `Fixer.Poll`? (internal/fixer/fixer.go:440)
- Tests: `TestFixerErrorStillJournalsAndNotifies` (internal/server/server_test.go:235), `setupWith` (internal/server/server_test.go:79)
- Libraries: context, time

## newID
Warden · `internal/server/server.go:200` · go
- Called by: `Server.Accept` (internal/server/server.go:227), `Server.handleInvestigate` (internal/server/console.go:334)
- Libraries: crypto, encoding

## Server.cap
Warden · `internal/server/server.go:206` · go
- Called by: `Server.Accept` (internal/server/server.go:227), `Server.handleInvestigate` (internal/server/console.go:334), `Server.send` (internal/server/server.go:358)

## Server.now
Warden · `internal/server/server.go:213` · go
- Called by: `Server.Accept` (internal/server/server.go:227), `Server.BuildSummary` (internal/server/summary.go:98), `Server.consoleRoutes` (internal/server/console.go:46), `Server.credMetrics` (internal/server/console.go:450), `Server.handleInvestigate` (internal/server/console.go:334), `Server.hold` (internal/server/server.go:298), `Server.investigate` (internal/server/server.go:262), `Server.send` (internal/server/server.go:358), `Server.summaryLoop` (internal/server/summary.go:66)
- Libraries: time

## Server.skip
Warden · `internal/server/server.go:220` · go
- Called by: `Server.Accept` (internal/server/server.go:227)
- Calls: `Alert.Key` (internal/alert/alert.go:35), `Alert.Name` (internal/alert/alert.go:44), `Alert.Namespace` (internal/alert/alert.go:47), `Journal.Append` (internal/journal/journal.go:91)

## Server.Accept
Warden · `internal/server/server.go:227` · go
- Called by: `Server.Routes` (internal/server/server.go:412)
- Calls: `Journal.Append` (internal/journal/journal.go:91), `Journal.Claim` (internal/journal/journal.go:109), `Journal.CountSince` (internal/journal/journal.go:138), `Server.cap`, `Server.now`, `Server.skip`, `newID`
- Ambiguous: `internal/alert/alert.go::Alert.Key`??, `internal/fix/fix.go::Proposal.Key`??
- Tests: `TestBuildSummary`? (internal/server/summary_test.go:52), `TestDailyCap`? (internal/server/server_test.go:158), `TestDigestHasButtons`? (internal/server/summary_test.go:90), `TestDisabledJournalsAndDoesNothing`? (internal/server/server_test.go:145), `TestEachFiringIsInvestigatedOnce`? (internal/server/server_test.go:118), `TestFixerErrorStillJournalsAndNotifies` (internal/server/server_test.go:235), `TestSameNamespaceIsGrouped`? (internal/server/server_test.go:178), `TestStormIsOneNotice`? (internal/server/server_test.go:193)
- Libraries: errors, fmt

## Server.investigate
Warden · `internal/server/server.go:262` · go
- Called by: `Server.Start` (internal/server/server.go:168)
- Calls: `Alert.Name` (internal/alert/alert.go:44), `Alert.Namespace` (internal/alert/alert.go:47), `Journal.Append` (internal/journal/journal.go:91), `Server.digestActions`, `Server.hold`, `Server.now`, `Server.send`, `groupKey`
- Guessed: `Bundle.Digest`? (internal/investigate/digest.go:17), `Fixer.Handle`? (internal/fixer/fixer.go:179), `Investigator.Run`? (internal/investigate/investigate.go:145)
- Libraries: log

## groupKey
Warden · `internal/server/server.go:289` · go
- Called by: `Server.hold` (internal/server/server.go:298), `Server.investigate` (internal/server/server.go:262)
- Calls: `Alert.Name` (internal/alert/alert.go:44)

## Server.hold
Warden · `internal/server/server.go:298` · go
- Called by: `Server.investigate` (internal/server/server.go:262)
- Calls: `Alert.Name` (internal/alert/alert.go:44), `Builder.Build` (internal/statusmap/statusmap.go:219), `Journal.Append` (internal/journal/journal.go:91), `Server.now`, `Server.pageActions`, `Server.send`, `String` (internal/redact/redact.go:22), `Truncate` (internal/redact/redact.go:34), `groupKey`
- Libraries: context, fmt, strings

## Server.send
Warden · `internal/server/server.go:358` · go
- Called by: `Server.hold` (internal/server/server.go:298), `Server.investigate` (internal/server/server.go:262)
- Calls: `Journal.Append` (internal/journal/journal.go:91), `Journal.CountSince` (internal/journal/journal.go:138), `Server.InvestigationURL`, `Server.cap`, `Server.now`
- Ambiguous: `internal/notify/notify.go::Ntfy.Send`??, `internal/notify/webhook.go::Multi.Send`??, `internal/notify/webhook.go::Webhook.Send`??
- Libraries: context, fmt

## Server.InvestigationURL
Warden · `internal/server/server.go:377` · go
- Called by: `Server.digestActions` (internal/server/server.go:394), `Server.send` (internal/server/server.go:358), `main` (registers) (main.go:44)
- Tests: `TestPushLinksToTheConsole`? (internal/server/console_test.go:166)
- Libraries: strings

## Server.page
Warden · `internal/server/server.go:385` · go
- Called by: `Server.BuildSummary` (internal/server/summary.go:98), `Server.digestActions` (internal/server/server.go:394), `Server.pageActions` (internal/server/server.go:403)
- Libraries: strings

## Server.digestActions
Warden · `internal/server/server.go:394` · go
- Called by: `Server.investigate` (internal/server/server.go:262)
- Calls: `Server.InvestigationURL`, `Server.page`, `ValidNamespace` (internal/console/console.go:83)

## Server.pageActions
Warden · `internal/server/server.go:403` · go
- Called by: `Server.BuildSummary` (internal/server/summary.go:98), `Server.hold` (internal/server/server.go:298)
- Calls: `Server.page`

## Server.Routes
Warden · `internal/server/server.go:412` · go
- Called by: `main` (cmd/warden-demo/main.go:41), `main` (main.go:44)
- Calls: `Journal.ByRef` (internal/journal/journal.go:133), `Journal.Counts` (internal/journal/journal.go:146), `Journal.List` (internal/journal/journal.go:118), `Server.Accept`, `Server.consoleRoutes` (internal/server/console.go:46), `Server.credMetrics` (internal/server/console.go:450), `Server.historyJSON`, `Server.mapJSON`, `Server.needToken` (internal/server/token.go:36), `Server.servicesJSON`, `Server.tokenMetrics` (internal/server/token.go:58), `writeJSON`
- Registers: `Server.alertRejected` (internal/server/token.go:52)
- Guessed: `Alert.Name`? (internal/alert/alert.go:44)
- Tests: `TestConsoleOffWithoutBuilder`? (internal/server/console_test.go:177), `consoleServer`? (internal/server/console_test.go:25), `tokenServer`? (internal/server/token_test.go:13)
- Libraries: encoding, fmt, net, sort, strconv

## Server.mapJSON
Warden · `internal/server/server.go:569` · go
- Called by: `Server.Routes` (internal/server/server.go:412)
- Calls: `Alert.Name` (internal/alert/alert.go:44), `Builder.Build` (internal/statusmap/statusmap.go:219), `Journal.List` (internal/journal/journal.go:118)
- Guessed: `Map.Attach`? (internal/statusmap/statusmap.go:526)
- Libraries: context, encoding, sync, time

## Server.servicesJSON
Warden · `internal/server/server.go:604` · go
- Called by: `Server.Routes` (internal/server/server.go:412), `Server.consoleRoutes` (internal/server/console.go:46)
- Calls: `Builder.Build` (internal/services/services.go:174)
- Libraries: context, encoding, sync, time

## Server.historyJSON
Warden · `internal/server/server.go:631` · go
- Called by: `Server.Routes` (internal/server/server.go:412)
- Calls: `Builder.History` (internal/services/history.go:63)
- Libraries: context, encoding, sync, time

## writeJSON
Warden · `internal/server/server.go:658` · go
- Called by: `Server.Routes` (internal/server/server.go:412), `Server.consoleRoutes` (internal/server/console.go:46), `Server.handleDiagnosis` (internal/server/console.go:403), `Server.handleInvestigate` (internal/server/console.go:334)
- Libraries: encoding, net
