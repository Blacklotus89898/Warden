---
generated_by: calltree
---
# Warden · internal/server/console.go

## Server.consoleRoutes
Warden · `internal/server/console.go:46` · go
- Called by: `Server.Routes` (internal/server/server.go:399)
- Calls: `Console.Blast` (internal/console/console.go:423), `Console.Timeline` (internal/console/console.go:117), `Console.Traffic` (internal/console/console.go:351), `Journal.ByRef` (internal/journal/journal.go:116), `Schedule` (internal/creds/creds.go:90), `Server.investigationRows`, `Server.now` (internal/server/server.go:200), `Server.servicesJSON` (internal/server/server.go:590), `Server.signInRequired`, `Server.user`, `Server.withFixOutcomes`, `writeJSON` (internal/server/server.go:644)
- Registers: `Server.handleDiagnosis`, `Server.handleInvestigate`
- Libraries: context, encoding, net, strconv, time

## Server.user
Warden · `internal/server/console.go:208` · go
- Called by: `Server.consoleRoutes` (internal/server/console.go:46), `Server.writeGuard` (internal/server/console.go:242)
- Calls: `Verifier.Verify` (internal/authjwt/authjwt.go:88), `trimUser`
- Libraries: log, net, strings

## Server.signInRequired
Warden · `internal/server/console.go:230` · go
- Called by: `Server.consoleRoutes` (internal/server/console.go:46), `Server.writeGuard` (internal/server/console.go:242)

## trimUser
Warden · `internal/server/console.go:232` · go
- Called by: `Server.user` (internal/server/console.go:208)
- Libraries: strings

## Server.writeGuard
Warden · `internal/server/console.go:242` · go
- Called by: `Server.handleDiagnosis` (internal/server/console.go:379), `Server.handleInvestigate` (internal/server/console.go:310)
- Calls: `Server.signInRequired`, `Server.user`
- Libraries: net, strings

## Server.investigationRows
Warden · `internal/server/console.go:272` · go
- Called by: `Server.BuildSummary` (internal/server/summary.go:98), `Server.consoleRoutes` (internal/server/console.go:46)
- Calls: `Alert.Name` (internal/alert/alert.go:44), `Journal.List` (internal/journal/journal.go:101)
- Libraries: encoding

## Server.handleInvestigate
Warden · `internal/server/console.go:310` · go
- Called by: `Server.consoleRoutes` (registers) (internal/server/console.go:46)
- Calls: `Journal.Append` (internal/journal/journal.go:74), `Journal.CountSince` (internal/journal/journal.go:121), `Server.cap` (internal/server/server.go:193), `Server.now` (internal/server/server.go:200), `Server.writeGuard`, `newID` (internal/server/server.go:187), `validName`, `writeJSON` (internal/server/server.go:644)
- Guessed: `Investigator.Run`? (internal/investigate/investigate.go:143)
- Libraries: context, encoding, fmt, net, sync, time

## Server.handleDiagnosis
Warden · `internal/server/console.go:379` · go
- Called by: `Server.consoleRoutes` (registers) (internal/server/console.go:46)
- Calls: `Journal.Append` (internal/journal/journal.go:74), `Journal.ByRef` (internal/journal/journal.go:116), `Server.writeGuard`, `String` (internal/redact/redact.go:22), `writeJSON` (internal/server/server.go:644)
- Libraries: encoding, fmt, net, strings, unicode

## validName
Warden · `internal/server/console.go:411` · go
- Called by: `Server.handleInvestigate` (internal/server/console.go:310)

## Server.credMetrics
Warden · `internal/server/console.go:426` · go
- Called by: `Server.Routes` (internal/server/server.go:399)
- Calls: `Schedule` (internal/creds/creds.go:90), `Server.now` (internal/server/server.go:200)
- Libraries: fmt, strings

## Server.withFixOutcomes
Warden · `internal/server/console.go:447` · go
- Called by: `Server.consoleRoutes` (internal/server/console.go:46)
- Calls: `Journal.List` (internal/journal/journal.go:101)
- Libraries: encoding
