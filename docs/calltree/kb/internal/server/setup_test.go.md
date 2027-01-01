---
generated_by: calltree
---
# Warden · internal/server/setup_test.go

## setupKube.GetJSON
Warden · `internal/server/setup_test.go:16` · go
- Libraries: encoding

## TestConsoleSetup
Warden · `internal/server/setup_test.go:20` · go
- Calls: `consoleServer` (internal/server/console_test.go:25), `get` (internal/server/creds_test.go:20)
- Guessed: `Server.Routes`? (internal/server/server.go:419)
- Ambiguous: `internal/fixer/fixer_test.go::flakyJournal.Append`??, `internal/journal/journal.go::Journal.Append`??
- Libraries: context, encoding, net, strings, testing
