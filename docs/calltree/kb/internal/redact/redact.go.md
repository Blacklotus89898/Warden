---
generated_by: calltree
---
# Warden · internal/redact/redact.go

## String
Warden · `internal/redact/redact.go:22` · go
- Called by: `Bundle.Digest` (internal/investigate/digest.go:16), `Client.Fetch` (internal/kuma/kuma.go:69), `Investigator.Run` (internal/investigate/investigate.go:131), `Investigator.argocd` (internal/investigate/investigate.go:348), `Investigator.events` (internal/investigate/investigate.go:302), `Lines` (internal/redact/redact.go:48), `Server.BuildSummary` (internal/server/summary.go:98), `Server.handleDiagnosis` (internal/server/console.go:377), `Server.hold` (internal/server/server.go:255), `clean` (internal/console/console.go:112), `labelString` (internal/investigate/digest.go:131)
- Tests: `TestSecretsAreRedacted` (internal/redact/redact_test.go:8)

## Truncate
Warden · `internal/redact/redact.go:34` · go
- Called by: `Bundle.Digest` (internal/investigate/digest.go:16), `Client.Fetch` (internal/kuma/kuma.go:69), `Investigator.Run` (internal/investigate/investigate.go:131), `Investigator.argocd` (internal/investigate/investigate.go:348), `Investigator.events` (internal/investigate/investigate.go:302), `Lines` (internal/redact/redact.go:48), `Server.BuildSummary` (internal/server/summary.go:98), `Server.hold` (internal/server/server.go:255), `clean` (internal/console/console.go:112), `labelString` (internal/investigate/digest.go:131)
- Calls: `utf8Start`
- Tests: `TestTruncateAndLines` (internal/redact/redact_test.go:29)
- Libraries: strings

## utf8Start
Warden · `internal/redact/redact.go:45` · go
- Called by: `Truncate` (internal/redact/redact.go:34)

## Lines
Warden · `internal/redact/redact.go:48` · go
- Called by: `Investigator.logs` (internal/investigate/investigate.go:260)
- Calls: `String`, `Truncate`
- Tests: `TestTruncateAndLines` (internal/redact/redact_test.go:29)
- Libraries: strings
