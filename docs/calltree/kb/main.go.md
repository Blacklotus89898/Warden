---
generated_by: calltree
---
# Warden · main.go

## main
Warden · `main.go:44` · go
- Calls: `InCluster` (internal/kube/kube.go:65), `Load` (internal/creds/creds.go:49), `Open` (internal/journal/journal.go:72), `ParseFormat` (internal/notify/webhook.go:23), `ParseMi` (internal/fix/quantity.go:22), `ParseSummaryAt` (internal/server/summary.go:35), `RetentionDays` (internal/journal/retention.go:66), `RunRetention` (internal/journal/retention.go:80), `Server.Routes` (internal/server/server.go:412), `Server.Start` (internal/server/server.go:168), `SnapshotFile` (internal/journal/snapshot.go:19), `SnapshotRotate` (internal/journal/rotate.go:28), `apiTokenFromEnv`, `authFromEnv`, `envOr`, `fixerFromEnv`, `linkURL`
- Registers: `Server.InvestigationURL` (internal/server/server.go:377)
- Guessed: `Journal.Append`? (internal/journal/journal.go:91)
- Libraries: context, errors, flag, log, net, os, path, strconv, strings, time

## linkURL
Warden · `main.go:239` · go
- Called by: `main` (main.go:44)
- Tests: `TestLinkURL` (main_test.go:39)
- Libraries: net

## envOr
Warden · `main.go:247` · go
- Called by: `fixerFromEnv` (main.go:257), `main` (main.go:44)
- Libraries: os

## fixerFromEnv
Warden · `main.go:257` · go
- Called by: `main` (main.go:44)
- Calls: `envOr`
- Libraries: log, os, strconv, strings

## apiTokenFromEnv
Warden · `main.go:284` · go
- Called by: `main` (main.go:44)
- Tests: `TestAPITokenFromEnv` (main_test.go:54)
- Libraries: errors, os, strings

## authFromEnv
Warden · `main.go:306` · go
- Called by: `main` (main.go:44)
- Tests: `TestAuthFromEnvLocal` (main_test.go:18), `TestAuthFromEnvOIDC` (main_test.go:25), `TestAuthFromEnvRefusesBoth` (main_test.go:11), `TestAuthFromEnvUserClaim` (main_test.go:32)
- Libraries: errors, strings
