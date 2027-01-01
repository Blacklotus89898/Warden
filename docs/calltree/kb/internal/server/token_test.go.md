---
generated_by: calltree
---
# Warden · internal/server/token_test.go

## tokenServer
Warden · `internal/server/token_test.go:13` · go
- Calls: `setup` (internal/server/server_test.go:75)
- Guessed: `Server.Routes`? (internal/server/server.go:412)
- Tests: `TestNoTokenKeepsOpenIntake` (internal/server/token_test.go:111), `TestRejectedAlertsAreCountedNotJournaled` (internal/server/token_test.go:66), `TestTokenFailsClosed` (internal/server/token_test.go:81), `TestTokenGuardsIntakeAndInvestigations` (internal/server/token_test.go:41), `TestTokenRotates` (internal/server/token_test.go:98)
- Libraries: net, testing

## call
Warden · `internal/server/token_test.go:22` · go
- Tests: `TestNoTokenKeepsOpenIntake` (internal/server/token_test.go:111), `TestRejectedAlertsAreCountedNotJournaled` (internal/server/token_test.go:66), `TestTokenFailsClosed` (internal/server/token_test.go:81), `TestTokenGuardsIntakeAndInvestigations` (internal/server/token_test.go:41), `TestTokenRotates` (internal/server/token_test.go:98)
- Libraries: net, strings

## TestTokenGuardsIntakeAndInvestigations
Warden · `internal/server/token_test.go:41` · go
- Calls: `call`, `tokenServer`
- Libraries: testing

## TestRejectedAlertsAreCountedNotJournaled
Warden · `internal/server/token_test.go:66` · go
- Calls: `call`, `kindCount` (internal/server/server_test.go:110), `tokenServer`
- Libraries: net, strings, testing

## TestTokenFailsClosed
Warden · `internal/server/token_test.go:81` · go
- Calls: `call`, `tokenServer`
- Libraries: errors, testing

## TestTokenRotates
Warden · `internal/server/token_test.go:98` · go
- Calls: `call`, `tokenServer`
- Libraries: testing

## TestNoTokenKeepsOpenIntake
Warden · `internal/server/token_test.go:111` · go
- Calls: `call`, `tokenServer`
- Libraries: testing
