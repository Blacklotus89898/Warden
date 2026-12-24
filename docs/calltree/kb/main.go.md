---
generated_by: calltree
---
# Warden · main.go

## main
Warden · `main.go:40` · go
- Calls: `InCluster` (internal/kube/kube.go:58), `Load` (internal/creds/creds.go:49), `Open` (internal/journal/journal.go:55), `ParseSummaryAt` (internal/server/summary.go:35), `envOr`
- Guessed: `Journal.Append`? (internal/journal/journal.go:74), `Server.Routes`? (internal/server/server.go:369), `Server.Start`? (internal/server/server.go:142)
- Libraries: context, errors, flag, log, net, os, path, strconv, strings

## envOr
Warden · `main.go:163` · go
- Called by: `main` (main.go:40)
- Libraries: os
