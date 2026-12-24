---
generated_by: calltree
---
# Warden · main.go

## main
Warden · `main.go:43` · go
- Calls: `InCluster` (internal/kube/kube.go:62), `Load` (internal/creds/creds.go:49), `Open` (internal/journal/journal.go:55), `ParseMi` (internal/fix/quantity.go:22), `ParseSummaryAt` (internal/server/summary.go:35), `Server.Routes` (internal/server/server.go:399), `Server.Start` (internal/server/server.go:155), `SnapshotFile` (internal/journal/snapshot.go:19), `envOr`, `fixerFromEnv`
- Registers: `Server.InvestigationURL` (internal/server/server.go:364)
- Guessed: `Journal.Append`? (internal/journal/journal.go:74)
- Libraries: context, errors, flag, log, net, os, path, strconv, strings

## envOr
Warden · `main.go:183` · go
- Called by: `fixerFromEnv` (main.go:193), `main` (main.go:43)
- Libraries: os

## fixerFromEnv
Warden · `main.go:193` · go
- Called by: `main` (main.go:43)
- Calls: `envOr`
- Libraries: log, os, strconv, strings
