---
generated_by: calltree
---
# Warden · internal/server/console_test.go

## consoleServer
Warden · `internal/server/console_test.go:22` · go
- Calls: `setupClock` (internal/server/server_test.go:67)
- Guessed: `Server.Routes`? (internal/server/server.go:369)
- Tests: `TestConsoleUserComesFromVerifiedJWT` (internal/server/console_test.go:189), `TestConsoleWritesNeedCSRFHeaderAndUser` (internal/server/console_test.go:44), `TestDiagnosis` (internal/server/console_test.go:112), `TestOperatorInvestigationRespectsOffSwitch` (internal/server/console_test.go:104), `TestOperatorInvestigation` (internal/server/console_test.go:66), `credServer` (internal/server/creds_test.go:13)
- Libraries: net, testing

## post
Warden · `internal/server/console_test.go:32` · go
- Tests: `TestConsoleUserComesFromVerifiedJWT` (internal/server/console_test.go:189), `TestConsoleWritesNeedCSRFHeaderAndUser` (internal/server/console_test.go:44), `TestDiagnosis` (internal/server/console_test.go:112), `TestOperatorInvestigationRespectsOffSwitch` (internal/server/console_test.go:104), `TestOperatorInvestigation` (internal/server/console_test.go:66)
- Libraries: net, strings

## TestConsoleWritesNeedCSRFHeaderAndUser
Warden · `internal/server/console_test.go:44` · go
- Calls: `consoleServer`, `post`
- Libraries: testing

## TestOperatorInvestigation
Warden · `internal/server/console_test.go:66` · go
- Calls: `consoleServer`, `kindCount` (internal/server/server_test.go:109), `post`
- Guessed: `Journal.ByRef`? (internal/journal/journal.go:116), `clock.add`? (internal/server/server_test.go:55)
- Libraries: context, encoding, strings, testing

## TestOperatorInvestigationRespectsOffSwitch
Warden · `internal/server/console_test.go:104` · go
- Calls: `consoleServer`, `post`
- Libraries: testing

## TestDiagnosis
Warden · `internal/server/console_test.go:112` · go
- Calls: `consoleServer`, `post`
- Libraries: encoding, net, strings, testing

## TestPushLinksToTheConsole
Warden · `internal/server/console_test.go:163` · go
- Calls: `setup` (internal/server/server_test.go:74)
- Guessed: `Server.InvestigationURL`? (internal/server/server.go:334)
- Libraries: testing

## TestConsoleOffWithoutBuilder
Warden · `internal/server/console_test.go:174` · go
- Calls: `setup` (internal/server/server_test.go:74)
- Guessed: `Server.Routes`? (internal/server/server.go:369)
- Libraries: net, testing

## TestConsoleUserComesFromVerifiedJWT
Warden · `internal/server/console_test.go:189` · go
- Calls: `consoleServer`, `post`
- Ambiguous: `internal/console/console_test.go::fakeJournal.List`??, `internal/journal/journal.go::Journal.List`??
- Libraries: context, crypto, encoding, math, net, strings, testing, time
