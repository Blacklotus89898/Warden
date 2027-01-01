---
generated_by: calltree
---
# Warden · internal/server/token.go

## Server.tokenOK
Warden · `internal/server/token.go:15` · go
- Called by: `Server.needToken` (internal/server/token.go:36)
- Libraries: crypto, log, net, strings

## Server.needToken
Warden · `internal/server/token.go:36` · go
- Called by: `Server.Routes` (internal/server/server.go:419)
- Calls: `Server.tokenOK`
- Libraries: net

## Server.alertRejected
Warden · `internal/server/token.go:52` · go
- Called by: `Server.Routes` (registers) (internal/server/server.go:419)
- Libraries: log, sync

## Server.tokenMetrics
Warden · `internal/server/token.go:58` · go
- Called by: `Server.Routes` (internal/server/server.go:419)
- Libraries: fmt, sync
