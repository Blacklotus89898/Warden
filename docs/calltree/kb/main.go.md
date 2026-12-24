---
generated_by: calltree
---
# Warden · main.go

## main
Warden · `main.go:43` · go
- Calls: `InCluster` (internal/kube/kube.go:65), `Load` (internal/creds/creds.go:49), `Open` (internal/journal/journal.go:55), `ParseMi` (internal/fix/quantity.go:22), `ParseSummaryAt` (internal/server/summary.go:35), `Server.Routes` (internal/server/server.go:403), `Server.Start` (internal/server/server.go:159), `SnapshotFile` (internal/journal/snapshot.go:19), `authFromEnv`, `envOr`, `fixerFromEnv`
- Registers: `Server.InvestigationURL` (internal/server/server.go:368)
- Guessed: `Journal.Append`? (internal/journal/journal.go:74)
- Libraries: context, errors, flag, log, net, os, path, strconv, strings

## envOr
Warden · `main.go:189` · go
- Called by: `fixerFromEnv` (main.go:199), `main` (main.go:43)
- Libraries: os

## fixerFromEnv
Warden · `main.go:199` · go
- Called by: `main` (main.go:43)
- Calls: `envOr`
- Libraries: log, os, strconv, strings

## authFromEnv
Warden · `main.go:226` · go
- Called by: `main` (main.go:43)
- Tests: `TestAuthFromEnvLocal` (main_test.go:14), `TestAuthFromEnvOIDC` (main_test.go:21), `TestAuthFromEnvRefusesBoth` (main_test.go:7)
- Libraries: errors, strings
