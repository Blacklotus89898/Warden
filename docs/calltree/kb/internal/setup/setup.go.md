---
generated_by: calltree
---
# Warden · internal/setup/setup.go

## Run
Warden · `internal/setup/setup.go:89` · go
- Called by: `Server.setupRoutes` (internal/server/setup.go:40)
- Calls: `Truncate` (internal/redact/redact.go:34), `alerts`, `apiToken`, `argocd`, `fixPRs`, `investigations`, `knowledge`, `kubernetes`, `metrics`, `notifications`, `signIn`
- Tests: `TestAllGood` (internal/setup/setup_test.go:56), `TestDemoServesEveryPage` (internal/demo/demo_test.go:25), `TestExportHasNoValues` (internal/setup/setup_test.go:132), `TestRemedies` (internal/setup/setup_test.go:78)

## clean
Warden · `internal/setup/setup.go:111` · go
- Called by: `argocd` (internal/setup/setup.go:199), `kubernetes` (internal/setup/setup.go:115), `metrics` (internal/setup/setup.go:134)
- Calls: `String` (internal/redact/redact.go:22)

## forbidden
Warden · `internal/setup/setup.go:113` · go
- Called by: `argocd` (internal/setup/setup.go:199), `kubernetes` (internal/setup/setup.go:115)
- Libraries: strings

## kubernetes
Warden · `internal/setup/setup.go:115` · go
- Called by: `Run` (internal/setup/setup.go:89)
- Calls: `clean`, `forbidden`
- Ambiguous: `internal/demo/demo.go::Source.GetJSON`??, `internal/kube/kube.go::Client.GetJSON`??
- Libraries: context, fmt

## metrics
Warden · `internal/setup/setup.go:134` · go
- Called by: `Run` (internal/setup/setup.go:89)
- Calls: `clean`
- Ambiguous: `internal/demo/demo.go::Source.Query`??, `internal/vm/vm.go::Client.Query`??
- Libraries: context, fmt

## alerts
Warden · `internal/setup/setup.go:158` · go
- Called by: `Run` (internal/setup/setup.go:89)
- Calls: `ago`
- Libraries: fmt, time

## apiToken
Warden · `internal/setup/setup.go:177` · go
- Called by: `Run` (internal/setup/setup.go:89)

## investigations
Warden · `internal/setup/setup.go:188` · go
- Called by: `Run` (internal/setup/setup.go:89)

## argocd
Warden · `internal/setup/setup.go:199` · go
- Called by: `Run` (internal/setup/setup.go:89)
- Calls: `clean`, `forbidden`
- Ambiguous: `internal/demo/demo.go::Source.GetJSON`??, `internal/kube/kube.go::Client.GetJSON`??
- Libraries: context, errors, fmt

## notifications
Warden · `internal/setup/setup.go:220` · go
- Called by: `Run` (internal/setup/setup.go:89)
- Libraries: strings

## signIn
Warden · `internal/setup/setup.go:231` · go
- Called by: `Run` (internal/setup/setup.go:89)

## knowledge
Warden · `internal/setup/setup.go:250` · go
- Called by: `Run` (internal/setup/setup.go:89)
- Libraries: fmt

## fixPRs
Warden · `internal/setup/setup.go:260` · go
- Called by: `Run` (internal/setup/setup.go:89)

## ago
Warden · `internal/setup/setup.go:270` · go
- Called by: `alerts` (internal/setup/setup.go:158)
- Libraries: fmt, time

## Export
Warden · `internal/setup/setup.go:293` · go
- Called by: `Server.setupRoutes` (internal/server/setup.go:40)
- Tests: `TestExportHasNoValues` (internal/setup/setup_test.go:132)
- Libraries: sort, strings, time
