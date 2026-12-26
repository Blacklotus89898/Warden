---
generated_by: calltree
---
# Warden · main.go

## main
Warden · `main.go:44` · go
- Calls: `InCluster` (internal/kube/kube.go:65), `Load` (internal/creds/creds.go:49), `Open` (internal/journal/journal.go:55), `ParseMi` (internal/fix/quantity.go:22), `ParseSummaryAt` (internal/server/summary.go:35), `Server.Routes` (internal/server/server.go:403), `Server.Start` (internal/server/server.go:159), `SnapshotFile` (internal/journal/snapshot.go:19), `authFromEnv`, `envOr`, `fixerFromEnv`, `linkURL`
- Registers: `Server.InvestigationURL` (internal/server/server.go:368)
- Guessed: `Journal.Append`? (internal/journal/journal.go:74)
- Libraries: context, errors, flag, log, net, os, path, strconv, strings

## linkURL
Warden · `main.go:197` · go
- Called by: `main` (main.go:44)
- Tests: `TestLinkURL` (main_test.go:28)
- Libraries: net

## envOr
Warden · `main.go:205` · go
- Called by: `fixerFromEnv` (main.go:215), `main` (main.go:44)
- Libraries: os

## fixerFromEnv
Warden · `main.go:215` · go
- Called by: `main` (main.go:44)
- Calls: `envOr`
- Libraries: log, os, strconv, strings

## authFromEnv
Warden · `main.go:242` · go
- Called by: `main` (main.go:44)
- Tests: `TestAuthFromEnvLocal` (main_test.go:14), `TestAuthFromEnvOIDC` (main_test.go:21), `TestAuthFromEnvRefusesBoth` (main_test.go:7)
- Libraries: errors, strings
