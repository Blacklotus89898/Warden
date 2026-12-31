---
generated_by: calltree
---
# Warden · internal/server/console.go

## Server.consoleRoutes
Warden · `internal/server/console.go:46` · go
- Called by: `Server.Routes` (internal/server/server.go:409)
- Calls: `Console.Blast` (internal/console/console.go:431), `Console.Timeline` (internal/console/console.go:121), `Console.Traffic` (internal/console/console.go:359), `Journal.ByRef` (internal/journal/journal.go:133), `Schedule` (internal/creds/creds.go:90), `Server.investigationRows`, `Server.now` (internal/server/server.go:210), `Server.servicesJSON` (internal/server/server.go:601), `Server.signInRequired`, `Server.user`, `Server.withFixOutcomes`, `writeJSON` (internal/server/server.go:655)
- Registers: `Server.handleDiagnosis`, `Server.handleInvestigate`
- Libraries: context, encoding, net, strconv, time

## Server.user
Warden · `internal/server/console.go:208` · go
- Called by: `Server.consoleRoutes` (internal/server/console.go:46), `Server.writeGuard` (internal/server/console.go:247)
- Calls: `Verifier.Verify` (internal/authjwt/authjwt.go:88), `trimUser`
- Tests: `TestLocalUserIgnoredWithVerifier` (internal/server/localuser_test.go:30), `TestLocalUserIgnoresHeader` (internal/server/localuser_test.go:21), `TestLocalUserSignsEveryoneIn` (internal/server/localuser_test.go:11)
- Libraries: log, net, strings

## Server.signInRequired
Warden · `internal/server/console.go:233` · go
- Called by: `Server.consoleRoutes` (internal/server/console.go:46), `Server.writeGuard` (internal/server/console.go:247)
- Tests: `TestLocalUserSignsEveryoneIn` (internal/server/localuser_test.go:11)

## trimUser
Warden · `internal/server/console.go:237` · go
- Called by: `Server.user` (internal/server/console.go:208)
- Libraries: strings

## Server.writeGuard
Warden · `internal/server/console.go:247` · go
- Called by: `Server.handleDiagnosis` (internal/server/console.go:384), `Server.handleInvestigate` (internal/server/console.go:315)
- Calls: `Server.signInRequired`, `Server.user`
- Libraries: net, strings

## Server.investigationRows
Warden · `internal/server/console.go:277` · go
- Called by: `Server.BuildSummary` (internal/server/summary.go:98), `Server.consoleRoutes` (internal/server/console.go:46)
- Calls: `Alert.Name` (internal/alert/alert.go:44), `Journal.List` (internal/journal/journal.go:118)
- Libraries: encoding

## Server.handleInvestigate
Warden · `internal/server/console.go:315` · go
- Called by: `Server.consoleRoutes` (registers) (internal/server/console.go:46)
- Calls: `Journal.Append` (internal/journal/journal.go:91), `Journal.CountSince` (internal/journal/journal.go:138), `Server.cap` (internal/server/server.go:203), `Server.now` (internal/server/server.go:210), `Server.writeGuard`, `newID` (internal/server/server.go:197), `validName`, `writeJSON` (internal/server/server.go:655)
- Guessed: `Investigator.Run`? (internal/investigate/investigate.go:145)
- Libraries: context, encoding, fmt, net, sync, time

## Server.handleDiagnosis
Warden · `internal/server/console.go:384` · go
- Called by: `Server.consoleRoutes` (registers) (internal/server/console.go:46)
- Calls: `Journal.Append` (internal/journal/journal.go:91), `Journal.ByRef` (internal/journal/journal.go:133), `Server.writeGuard`, `String` (internal/redact/redact.go:22), `writeJSON` (internal/server/server.go:655)
- Libraries: encoding, fmt, net, strings, unicode

## validName
Warden · `internal/server/console.go:416` · go
- Called by: `Server.handleInvestigate` (internal/server/console.go:315)

## Server.credMetrics
Warden · `internal/server/console.go:431` · go
- Called by: `Server.Routes` (internal/server/server.go:409)
- Calls: `Schedule` (internal/creds/creds.go:90), `Server.now` (internal/server/server.go:210)
- Libraries: fmt, strings

## Server.withFixOutcomes
Warden · `internal/server/console.go:452` · go
- Called by: `Server.consoleRoutes` (internal/server/console.go:46)
- Calls: `Journal.List` (internal/journal/journal.go:118)
- Libraries: encoding
