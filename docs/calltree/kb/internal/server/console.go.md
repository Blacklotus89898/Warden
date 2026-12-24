---
generated_by: calltree
---
# Warden · internal/server/console.go

## Server.consoleRoutes
Warden · `internal/server/console.go:44` · go
- Called by: `Server.Routes` (internal/server/server.go:369)
- Calls: `Schedule` (internal/creds/creds.go:90), `Server.investigationRows`, `Server.now` (internal/server/server.go:173), `Server.servicesJSON` (internal/server/server.go:560), `Server.signInRequired`, `Server.user`, `writeJSON` (internal/server/server.go:614)
- Guessed: `Console.Blast`? (internal/console/console.go:423), `Console.Timeline`? (internal/console/console.go:117), `Console.Traffic`? (internal/console/console.go:351), `Journal.ByRef`? (internal/journal/journal.go:116)
- Ambiguous: `internal/demo/demo.go::Source.Query`??, `internal/vm/vm.go::Client.Query`??
- Libraries: context, encoding, net, strconv, time

## Server.user
Warden · `internal/server/console.go:206` · go
- Called by: `Server.consoleRoutes` (internal/server/console.go:44), `Server.writeGuard` (internal/server/console.go:240)
- Calls: `trimUser`
- Guessed: `Verifier.Verify`? (internal/authjwt/authjwt.go:88)
- Ambiguous: `internal/demo/demo.go::Source.Get`??, `internal/kube/kube.go::Client.Get`??
- Libraries: strings

## Server.signInRequired
Warden · `internal/server/console.go:228` · go
- Called by: `Server.consoleRoutes` (internal/server/console.go:44), `Server.writeGuard` (internal/server/console.go:240)

## trimUser
Warden · `internal/server/console.go:230` · go
- Called by: `Server.user` (internal/server/console.go:206)
- Libraries: strings

## Server.writeGuard
Warden · `internal/server/console.go:240` · go
- Called by: `Server.handleDiagnosis` (internal/server/console.go:377), `Server.handleInvestigate` (internal/server/console.go:308)
- Calls: `Server.signInRequired`, `Server.user`
- Ambiguous: `internal/demo/demo.go::Source.Get`??, `internal/kube/kube.go::Client.Get`??
- Libraries: net, strings

## Server.investigationRows
Warden · `internal/server/console.go:270` · go
- Called by: `Server.BuildSummary` (internal/server/summary.go:98), `Server.consoleRoutes` (internal/server/console.go:44)
- Guessed: `Alert.Name`? (internal/alert/alert.go:44), `Journal.List`? (internal/journal/journal.go:101)
- Libraries: encoding

## Server.handleInvestigate
Warden · `internal/server/console.go:308` · go
- Calls: `Server.cap` (internal/server/server.go:166), `Server.now` (internal/server/server.go:173), `Server.writeGuard`, `newID` (internal/server/server.go:160), `validName`, `writeJSON` (internal/server/server.go:614)
- Guessed: `Investigator.Run`? (internal/investigate/investigate.go:131), `Journal.Append`? (internal/journal/journal.go:74), `Journal.CountSince`? (internal/journal/journal.go:121)
- Libraries: context, encoding, fmt, net

## Server.handleDiagnosis
Warden · `internal/server/console.go:377` · go
- Calls: `Server.writeGuard`, `String` (internal/redact/redact.go:22), `writeJSON` (internal/server/server.go:614)
- Guessed: `Journal.Append`? (internal/journal/journal.go:74), `Journal.ByRef`? (internal/journal/journal.go:116)
- Libraries: encoding, fmt, net, strings, unicode

## validName
Warden · `internal/server/console.go:409` · go
- Called by: `Server.handleInvestigate` (internal/server/console.go:308)

## Server.credMetrics
Warden · `internal/server/console.go:424` · go
- Called by: `Server.Routes` (internal/server/server.go:369)
- Calls: `Schedule` (internal/creds/creds.go:90), `Server.now` (internal/server/server.go:173)
- Libraries: fmt
