---
generated_by: calltree
---
# Warden · internal/server/console_test.go

## consoleServer
Warden · `internal/server/console_test.go:25` · go
- Calls: `setupClock` (internal/server/server_test.go:68)
- Guessed: `Server.Routes`? (internal/server/server.go:419)
- Tests: `TestConsoleJWTFromConfiguredHeader` (internal/server/console_test.go:244), `TestConsoleSetup` (internal/server/setup_test.go:20), `TestConsoleUserComesFromVerifiedJWT` (internal/server/console_test.go:192), `TestConsoleWritesNeedCSRFHeaderAndUser` (internal/server/console_test.go:47), `TestDiagnosis` (internal/server/console_test.go:115), `TestInvestigationShowsFixOutcome` (internal/server/console_test.go:293), `TestOperatorInvestigationRespectsOffSwitch` (internal/server/console_test.go:107), `TestOperatorInvestigation` (internal/server/console_test.go:69), `credServer` (internal/server/creds_test.go:13)
- Libraries: net, testing

## post
Warden · `internal/server/console_test.go:35` · go
- Tests: `TestConsoleUserComesFromVerifiedJWT` (internal/server/console_test.go:192), `TestConsoleWritesNeedCSRFHeaderAndUser` (internal/server/console_test.go:47), `TestDiagnosis` (internal/server/console_test.go:115), `TestOperatorInvestigationRespectsOffSwitch` (internal/server/console_test.go:107), `TestOperatorInvestigation` (internal/server/console_test.go:69)
- Libraries: net, strings

## TestConsoleWritesNeedCSRFHeaderAndUser
Warden · `internal/server/console_test.go:47` · go
- Calls: `consoleServer`, `post`
- Libraries: testing

## TestOperatorInvestigation
Warden · `internal/server/console_test.go:69` · go
- Calls: `consoleServer`, `kindCount` (internal/server/server_test.go:110), `post`
- Guessed: `Journal.ByRef`? (internal/journal/journal.go:133), `clock.add`? (internal/server/server_test.go:56)
- Libraries: context, encoding, strings, testing

## TestOperatorInvestigationRespectsOffSwitch
Warden · `internal/server/console_test.go:107` · go
- Calls: `consoleServer`, `post`
- Libraries: testing

## TestDiagnosis
Warden · `internal/server/console_test.go:115` · go
- Calls: `consoleServer`, `post`
- Libraries: encoding, net, strings, testing

## TestPushLinksToTheConsole
Warden · `internal/server/console_test.go:166` · go
- Calls: `setup` (internal/server/server_test.go:75)
- Guessed: `Server.InvestigationURL`? (internal/server/server.go:384)
- Libraries: testing

## TestConsoleOffWithoutBuilder
Warden · `internal/server/console_test.go:177` · go
- Calls: `setup` (internal/server/server_test.go:75)
- Guessed: `Server.Routes`? (internal/server/server.go:419)
- Libraries: net, testing

## TestConsoleUserComesFromVerifiedJWT
Warden · `internal/server/console_test.go:192` · go
- Calls: `consoleServer`, `post`
- Ambiguous: `internal/console/console_test.go::fakeJournal.List`??, `internal/fixer/fixer_test.go::flakyJournal.List`??, `internal/journal/journal.go::Journal.List`??
- Libraries: context, crypto, encoding, math, net, strings, testing, time

## TestConsoleJWTFromConfiguredHeader
Warden · `internal/server/console_test.go:244` · go
- Calls: `consoleServer`
- Libraries: crypto, encoding, math, net, strings, testing, time

## TestInvestigationShowsFixOutcome
Warden · `internal/server/console_test.go:293` · go
- Calls: `consoleServer`, `get` (internal/server/creds_test.go:20)
- Ambiguous: `internal/fixer/fixer_test.go::flakyJournal.Append`??, `internal/journal/journal.go::Journal.Append`??
- Libraries: context, encoding, testing
