---
generated_by: calltree
---
# Warden · internal/server/setup.go

## Server.setupInputs
Warden · `internal/server/setup.go:13` · go
- Called by: `Server.setupRoutes` (internal/server/setup.go:40)
- Calls: `Journal.Counts` (internal/journal/journal.go:146), `Journal.List` (internal/journal/journal.go:118), `Server.now` (internal/server/server.go:220)
- Libraries: sync, time

## Server.setupRoutes
Warden · `internal/server/setup.go:40` · go
- Called by: `Server.consoleRoutes` (internal/server/console.go:46)
- Calls: `Export` (internal/setup/setup.go:293), `Run` (internal/setup/setup.go:89), `Server.now` (internal/server/server.go:220), `Server.setupInputs`, `writeJSON` (internal/server/server.go:665)
- Libraries: net
