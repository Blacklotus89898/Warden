---
generated_by: calltree
---
# Warden · internal/server/creds_test.go

## credServer
Warden · `internal/server/creds_test.go:13` · go
- Calls: `consoleServer` (internal/server/console_test.go:25)
- Tests: `TestCredentialsCalendar` (internal/server/creds_test.go:30), `TestCredentialsOffWithoutInventory` (internal/server/creds_test.go:57)
- Libraries: testing

## get
Warden · `internal/server/creds_test.go:20` · go
- Tests: `TestConsoleSetup` (internal/server/setup_test.go:20), `TestCredentialsCalendar` (internal/server/creds_test.go:30), `TestCredentialsOffWithoutInventory` (internal/server/creds_test.go:57), `TestInvestigationShowsFixOutcome` (internal/server/console_test.go:293)
- Libraries: net

## TestCredentialsCalendar
Warden · `internal/server/creds_test.go:30` · go
- Calls: `credServer`, `get`
- Libraries: errors, strings, testing

## TestCredentialsOffWithoutInventory
Warden · `internal/server/creds_test.go:57` · go
- Calls: `credServer`, `get`
- Libraries: strings, testing
