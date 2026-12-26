---
generated_by: calltree
---
# Warden · cmd/warden-demo/main.go

## main
Warden · `cmd/warden-demo/main.go:41` · go
- Calls: `Credentials` (internal/demo/demo.go:572), `New` (internal/demo/demo.go:69), `Open` (internal/journal/journal.go:55), `Server.Routes` (internal/server/server.go:403), `Server.Start` (internal/server/server.go:159), `WriteKB` (internal/demo/kb.go:18), `fail`, `seed`
- Libraries: context, flag, fmt, log, net, os, path, time

## seed
Warden · `cmd/warden-demo/main.go:100` · go
- Called by: `main` (cmd/warden-demo/main.go:41)
- Libraries: encoding, fmt, net, strings, time

## fail
Warden · `cmd/warden-demo/main.go:155` · go
- Called by: `main` (cmd/warden-demo/main.go:41)
- Libraries: fmt, os
