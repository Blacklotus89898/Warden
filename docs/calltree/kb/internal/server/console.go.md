---
generated_by: calltree
---
# Warden · internal/server/console.go

## Server.consoleRoutes
Warden · `internal/server/console.go:46` · go
- Called by: `Server.Routes` (internal/server/server.go:412)
- Calls: `Console.Blast` (internal/console/console.go:431), `Console.Timeline` (internal/console/console.go:121), `Console.Traffic` (internal/console/console.go:359), `Journal.ByRef` (internal/journal/journal.go:133), `Schedule` (internal/creds/creds.go:90), `Server.investigationRows`, `Server.now` (internal/server/server.go:213), `Server.servicesJSON` (internal/server/server.go:604), `Server.signInRequired`, `Server.user`, `Server.withFixOutcomes`, `writeJSON` (internal/server/server.go:658)
- Registers: `Server.handleDiagnosis`, `Server.handleInvestigate`
- Libraries: context, encoding, net, strconv, time

## Server.token
Warden · `internal/server/console.go:208` · go
- Called by: `Server.user` (internal/server/console.go:227)
- Libraries: net, strings

## Server.user
Warden · `internal/server/console.go:227` · go
- Called by: `Server.consoleRoutes` (internal/server/console.go:46), `Server.writeGuard` (internal/server/console.go:266)
- Calls: `Server.token`, `Verifier.Verify` (internal/authjwt/authjwt.go:92), `trimUser`
- Tests: `TestLocalUserIgnoredWithVerifier` (internal/server/localuser_test.go:30), `TestLocalUserIgnoresHeader` (internal/server/localuser_test.go:21), `TestLocalUserSignsEveryoneIn` (internal/server/localuser_test.go:11)
- Libraries: log, net

## Server.signInRequired
Warden · `internal/server/console.go:252` · go
- Called by: `Server.consoleRoutes` (internal/server/console.go:46), `Server.writeGuard` (internal/server/console.go:266)
- Tests: `TestLocalUserSignsEveryoneIn` (internal/server/localuser_test.go:11)

## trimUser
Warden · `internal/server/console.go:256` · go
- Called by: `Server.user` (internal/server/console.go:227)
- Libraries: strings

## Server.writeGuard
Warden · `internal/server/console.go:266` · go
- Called by: `Server.handleDiagnosis` (internal/server/console.go:403), `Server.handleInvestigate` (internal/server/console.go:334)
- Calls: `Server.signInRequired`, `Server.user`
- Libraries: net, strings

## Server.investigationRows
Warden · `internal/server/console.go:296` · go
- Called by: `Server.BuildSummary` (internal/server/summary.go:98), `Server.consoleRoutes` (internal/server/console.go:46)
- Calls: `Alert.Name` (internal/alert/alert.go:44), `Journal.List` (internal/journal/journal.go:118)
- Libraries: encoding

## Server.handleInvestigate
Warden · `internal/server/console.go:334` · go
- Called by: `Server.consoleRoutes` (registers) (internal/server/console.go:46)
- Calls: `Journal.Append` (internal/journal/journal.go:91), `Journal.CountSince` (internal/journal/journal.go:138), `Server.cap` (internal/server/server.go:206), `Server.now` (internal/server/server.go:213), `Server.writeGuard`, `newID` (internal/server/server.go:200), `validName`, `writeJSON` (internal/server/server.go:658)
- Guessed: `Investigator.Run`? (internal/investigate/investigate.go:149)
- Libraries: context, encoding, fmt, net, sync, time

## Server.handleDiagnosis
Warden · `internal/server/console.go:403` · go
- Called by: `Server.consoleRoutes` (registers) (internal/server/console.go:46)
- Calls: `Journal.Append` (internal/journal/journal.go:91), `Journal.ByRef` (internal/journal/journal.go:133), `Server.writeGuard`, `String` (internal/redact/redact.go:22), `writeJSON` (internal/server/server.go:658)
- Libraries: encoding, fmt, net, strings, unicode

## validName
Warden · `internal/server/console.go:435` · go
- Called by: `Server.handleInvestigate` (internal/server/console.go:334)

## Server.credMetrics
Warden · `internal/server/console.go:450` · go
- Called by: `Server.Routes` (internal/server/server.go:412)
- Calls: `Schedule` (internal/creds/creds.go:90), `Server.now` (internal/server/server.go:213)
- Libraries: fmt, strings

## Server.withFixOutcomes
Warden · `internal/server/console.go:471` · go
- Called by: `Server.consoleRoutes` (internal/server/console.go:46)
- Calls: `Journal.List` (internal/journal/journal.go:118)
- Libraries: encoding
