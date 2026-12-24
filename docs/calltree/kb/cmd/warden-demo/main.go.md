---
generated_by: calltree
---
# Warden · cmd/warden-demo/main.go

## main
Warden · `cmd/warden-demo/main.go:40` · go
- Calls: `Credentials` (internal/demo/demo.go:519), `New` (internal/demo/demo.go:66), `Open` (internal/journal/journal.go:55), `WriteKB` (internal/demo/kb.go:18), `fail`, `seed`
- Guessed: `Server.Routes`? (internal/server/server.go:369), `Server.Start`? (internal/server/server.go:142)
- Libraries: context, flag, fmt, log, net, os, path, time

## seed
Warden · `cmd/warden-demo/main.go:96` · go
- Called by: `main` (cmd/warden-demo/main.go:40)
- Libraries: encoding, fmt, net, strings, time

## fail
Warden · `cmd/warden-demo/main.go:151` · go
- Called by: `main` (cmd/warden-demo/main.go:40)
- Libraries: fmt, os
