---
generated_by: calltree
---
# Warden · internal/redact/redact.go

## String
Warden · `internal/redact/redact.go:22` · go
- Called by: `Bundle.Digest` (internal/investigate/digest.go:17), `Client.Fetch` (internal/kuma/kuma.go:69), `Client.do` (internal/gh/gh.go:68), `Fixer.Handle` (internal/fixer/fixer.go:179), `Fixer.body` (internal/fixer/fixer.go:415), `Investigator.Run` (internal/investigate/investigate.go:149), `Investigator.argocd` (internal/investigate/investigate.go:435), `Investigator.events` (internal/investigate/investigate.go:381), `Lines` (internal/redact/redact.go:48), `Server.BuildSummary` (internal/server/summary.go:98), `Server.handleDiagnosis` (internal/server/console.go:404), `Server.hold` (internal/server/server.go:305), `clean` (internal/console/console.go:116), `clean` (internal/setup/setup.go:111), `finding` (internal/investigate/checks.go:31), `labelString` (internal/investigate/digest.go:161), `line` (internal/investigate/changes.go:28), `syncs` (internal/investigate/changes.go:176)
- Tests: `TestSecretsAreRedacted` (internal/redact/redact_test.go:8)

## Truncate
Warden · `internal/redact/redact.go:34` · go
- Called by: `Bundle.Digest` (internal/investigate/digest.go:17), `Client.Fetch` (internal/kuma/kuma.go:69), `Client.do` (internal/gh/gh.go:68), `Fixer.Handle` (internal/fixer/fixer.go:179), `Fixer.body` (internal/fixer/fixer.go:415), `Fixer.open` (internal/fixer/fixer.go:389), `Investigator.Run` (internal/investigate/investigate.go:149), `Investigator.argocd` (internal/investigate/investigate.go:435), `Investigator.events` (internal/investigate/investigate.go:381), `Lines` (internal/redact/redact.go:48), `Run` (internal/setup/setup.go:89), `Server.BuildSummary` (internal/server/summary.go:98), `Server.hold` (internal/server/server.go:305), `clean` (internal/console/console.go:116), `finding` (internal/investigate/checks.go:31), `fixStatus` (internal/investigate/digest.go:178), `labelString` (internal/investigate/digest.go:161), `line` (internal/investigate/changes.go:28), `syncs` (internal/investigate/changes.go:176)
- Calls: `utf8Start`
- Tests: `TestTruncateAndLines` (internal/redact/redact_test.go:29)
- Libraries: strings

## utf8Start
Warden · `internal/redact/redact.go:45` · go
- Called by: `Truncate` (internal/redact/redact.go:34)

## Lines
Warden · `internal/redact/redact.go:48` · go
- Called by: `Investigator.logs` (internal/investigate/investigate.go:339)
- Calls: `String`, `Truncate`
- Tests: `TestTruncateAndLines` (internal/redact/redact_test.go:29)
- Libraries: strings
