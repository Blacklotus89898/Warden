---
generated_by: calltree
---
# Warden · internal/server/server.go

## Server.Start
Warden · `internal/server/server.go:155` · go
- Called by: `main` (cmd/warden-demo/main.go:41), `main` (main.go:43)
- Calls: `Server.investigate`, `Server.summaryLoop` (internal/server/summary.go:66), `Summary.enabled` (internal/server/summary.go:32)
- Guessed: `Fixer.Poll`? (internal/fixer/fixer.go:440)
- Tests: `TestFixerErrorStillJournalsAndNotifies` (internal/server/server_test.go:235), `setupWith` (internal/server/server_test.go:79)
- Libraries: context, time

## newID
Warden · `internal/server/server.go:187` · go
- Called by: `Server.Accept` (internal/server/server.go:214), `Server.handleInvestigate` (internal/server/console.go:310)
- Libraries: crypto, encoding

## Server.cap
Warden · `internal/server/server.go:193` · go
- Called by: `Server.Accept` (internal/server/server.go:214), `Server.handleInvestigate` (internal/server/console.go:310), `Server.send` (internal/server/server.go:345)

## Server.now
Warden · `internal/server/server.go:200` · go
- Called by: `Server.Accept` (internal/server/server.go:214), `Server.BuildSummary` (internal/server/summary.go:98), `Server.consoleRoutes` (internal/server/console.go:46), `Server.credMetrics` (internal/server/console.go:426), `Server.handleInvestigate` (internal/server/console.go:310), `Server.hold` (internal/server/server.go:285), `Server.investigate` (internal/server/server.go:249), `Server.send` (internal/server/server.go:345), `Server.summaryLoop` (internal/server/summary.go:66)
- Libraries: time

## Server.skip
Warden · `internal/server/server.go:207` · go
- Called by: `Server.Accept` (internal/server/server.go:214)
- Calls: `Alert.Key` (internal/alert/alert.go:35), `Alert.Name` (internal/alert/alert.go:44), `Alert.Namespace` (internal/alert/alert.go:47), `Journal.Append` (internal/journal/journal.go:74)

## Server.Accept
Warden · `internal/server/server.go:214` · go
- Called by: `Server.Routes` (internal/server/server.go:399)
- Calls: `Journal.Append` (internal/journal/journal.go:74), `Journal.Claim` (internal/journal/journal.go:92), `Journal.CountSince` (internal/journal/journal.go:121), `Server.cap`, `Server.now`, `Server.skip`, `newID`
- Ambiguous: `internal/alert/alert.go::Alert.Key`??, `internal/fix/fix.go::Proposal.Key`??
- Tests: `TestBuildSummary`? (internal/server/summary_test.go:52), `TestDailyCap`? (internal/server/server_test.go:158), `TestDigestHasButtons`? (internal/server/summary_test.go:90), `TestDisabledJournalsAndDoesNothing`? (internal/server/server_test.go:145), `TestEachFiringIsInvestigatedOnce`? (internal/server/server_test.go:118), `TestFixerErrorStillJournalsAndNotifies` (internal/server/server_test.go:235), `TestSameNamespaceIsGrouped`? (internal/server/server_test.go:178), `TestStormIsOneNotice`? (internal/server/server_test.go:193)
- Libraries: errors, fmt

## Server.investigate
Warden · `internal/server/server.go:249` · go
- Called by: `Server.Start` (internal/server/server.go:155)
- Calls: `Alert.Name` (internal/alert/alert.go:44), `Alert.Namespace` (internal/alert/alert.go:47), `Journal.Append` (internal/journal/journal.go:74), `Server.digestActions`, `Server.hold`, `Server.now`, `Server.send`, `groupKey`
- Guessed: `Bundle.Digest`? (internal/investigate/digest.go:17), `Fixer.Handle`? (internal/fixer/fixer.go:179), `Investigator.Run`? (internal/investigate/investigate.go:143)
- Libraries: log

## groupKey
Warden · `internal/server/server.go:276` · go
- Called by: `Server.hold` (internal/server/server.go:285), `Server.investigate` (internal/server/server.go:249)
- Calls: `Alert.Name` (internal/alert/alert.go:44)

## Server.hold
Warden · `internal/server/server.go:285` · go
- Called by: `Server.investigate` (internal/server/server.go:249)
- Calls: `Alert.Name` (internal/alert/alert.go:44), `Builder.Build` (internal/statusmap/statusmap.go:177), `Journal.Append` (internal/journal/journal.go:74), `Server.now`, `Server.pageActions`, `Server.send`, `String` (internal/redact/redact.go:22), `Truncate` (internal/redact/redact.go:34), `groupKey`
- Libraries: context, fmt, strings

## Server.send
Warden · `internal/server/server.go:345` · go
- Called by: `Server.hold` (internal/server/server.go:285), `Server.investigate` (internal/server/server.go:249)
- Calls: `Journal.Append` (internal/journal/journal.go:74), `Journal.CountSince` (internal/journal/journal.go:121), `Server.InvestigationURL`, `Server.cap`, `Server.now`
- Guessed: `Ntfy.Send`? (internal/notify/notify.go:65)
- Libraries: context, fmt

## Server.InvestigationURL
Warden · `internal/server/server.go:364` · go
- Called by: `Server.digestActions` (internal/server/server.go:381), `Server.send` (internal/server/server.go:345), `main` (registers) (main.go:43)
- Tests: `TestPushLinksToTheConsole`? (internal/server/console_test.go:166)
- Libraries: strings

## Server.page
Warden · `internal/server/server.go:372` · go
- Called by: `Server.BuildSummary` (internal/server/summary.go:98), `Server.digestActions` (internal/server/server.go:381), `Server.pageActions` (internal/server/server.go:390)
- Libraries: strings

## Server.digestActions
Warden · `internal/server/server.go:381` · go
- Called by: `Server.investigate` (internal/server/server.go:249)
- Calls: `Server.InvestigationURL`, `Server.page`, `ValidNamespace` (internal/console/console.go:79)

## Server.pageActions
Warden · `internal/server/server.go:390` · go
- Called by: `Server.BuildSummary` (internal/server/summary.go:98), `Server.hold` (internal/server/server.go:285)
- Calls: `Server.page`

## Server.Routes
Warden · `internal/server/server.go:399` · go
- Called by: `main` (cmd/warden-demo/main.go:41), `main` (main.go:43)
- Calls: `Journal.ByRef` (internal/journal/journal.go:116), `Journal.Counts` (internal/journal/journal.go:129), `Journal.List` (internal/journal/journal.go:101), `Server.Accept`, `Server.consoleRoutes` (internal/server/console.go:46), `Server.credMetrics` (internal/server/console.go:426), `Server.historyJSON`, `Server.mapJSON`, `Server.servicesJSON`, `writeJSON`
- Guessed: `Alert.Name`? (internal/alert/alert.go:44)
- Tests: `TestConsoleOffWithoutBuilder`? (internal/server/console_test.go:177), `consoleServer`? (internal/server/console_test.go:25)
- Libraries: encoding, fmt, net, sort, strconv

## Server.mapJSON
Warden · `internal/server/server.go:555` · go
- Called by: `Server.Routes` (internal/server/server.go:399)
- Calls: `Alert.Name` (internal/alert/alert.go:44), `Builder.Build` (internal/statusmap/statusmap.go:177), `Journal.List` (internal/journal/journal.go:101)
- Guessed: `Map.Attach`? (internal/statusmap/statusmap.go:483)
- Libraries: context, encoding, sync, time

## Server.servicesJSON
Warden · `internal/server/server.go:590` · go
- Called by: `Server.Routes` (internal/server/server.go:399), `Server.consoleRoutes` (internal/server/console.go:46)
- Calls: `Builder.Build` (internal/services/services.go:160)
- Libraries: context, encoding, sync, time

## Server.historyJSON
Warden · `internal/server/server.go:617` · go
- Called by: `Server.Routes` (internal/server/server.go:399)
- Calls: `Builder.History` (internal/services/history.go:63)
- Libraries: context, encoding, sync, time

## writeJSON
Warden · `internal/server/server.go:644` · go
- Called by: `Server.Routes` (internal/server/server.go:399), `Server.consoleRoutes` (internal/server/console.go:46), `Server.handleDiagnosis` (internal/server/console.go:379), `Server.handleInvestigate` (internal/server/console.go:310)
- Libraries: encoding, net
