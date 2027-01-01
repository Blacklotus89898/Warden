---
generated_by: calltree
---
# Warden · cmd/warden-demo/main.go

## main
Warden · `cmd/warden-demo/main.go:42` · go
- Calls: `Credentials` (internal/demo/demo.go:572), `New` (internal/demo/demo.go:69), `Open` (internal/journal/journal.go:72), `Server.Routes` (internal/server/server.go:419), `Server.Start` (internal/server/server.go:175), `WriteKB` (internal/demo/kb.go:18), `fail`, `seed`
- Libraries: context, flag, fmt, log, net, os, path, time

## seed
Warden · `cmd/warden-demo/main.go:102` · go
- Called by: `main` (cmd/warden-demo/main.go:42)
- Libraries: encoding, fmt, net, strings, time

## fail
Warden · `cmd/warden-demo/main.go:157` · go
- Called by: `main` (cmd/warden-demo/main.go:42)
- Libraries: fmt, os
