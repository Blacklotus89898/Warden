---
generated_by: calltree
---
# Warden · internal/demo/demo.go

## New
Warden · `internal/demo/demo.go:66` · go
- Called by: `main` (cmd/warden-demo/main.go:40)
- Tests: `TestDemoInvestigationHasChangesAndFindings` (internal/demo/demo_test.go:83), `TestDemoServesEveryPage` (internal/demo/demo_test.go:21)
- Libraries: time

## Source.ago
Warden · `internal/demo/demo.go:68` · go
- Called by: `Source.events` (internal/demo/demo.go:242), `Source.object` (internal/demo/demo.go:146), `Source.pod` (internal/demo/demo.go:210), `Source.workloads` (internal/demo/demo.go:114)
- Libraries: time

## nodeFor
Warden · `internal/demo/demo.go:70` · go
- Called by: `Source.pod` (internal/demo/demo.go:210)

## Source.GetJSON
Warden · `internal/demo/demo.go:83` · go
- Called by: `Builder.Build`?? (internal/services/services.go:160), `Builder.Build`?? (internal/statusmap/statusmap.go:177), `Console.Blast`?? (internal/console/console.go:423), `Console.Timeline`?? (internal/console/console.go:117), `Investigator.applications`?? (internal/investigate/investigate.go:389), `Investigator.changes`?? (internal/investigate/changes.go:251), `Investigator.checks`?? (internal/investigate/checks.go:148), `Investigator.events`?? (internal/investigate/investigate.go:352), `Investigator.nodes`?? (internal/investigate/investigate.go:429), `Investigator.pods`?? (internal/investigate/investigate.go:212)
- Calls: `Source.object`
- Libraries: encoding

## Source.Get
Warden · `internal/demo/demo.go:96` · go
- Called by: `Alert.Expr`?? (internal/alert/alert.go:72), `Investigator.logs`?? (internal/investigate/investigate.go:310)
- Tests: `TestQueryRangeDropsBadPoints`?? (internal/vm/vm_test.go:56)
- Libraries: strings

## Source.workloads
Warden · `internal/demo/demo.go:114` · go
- Called by: `Source.object` (internal/demo/demo.go:146)
- Calls: `Source.ago`, `appsIn`

## Source.object
Warden · `internal/demo/demo.go:146` · go
- Called by: `Source.GetJSON` (internal/demo/demo.go:83)
- Calls: `Source.ago`, `Source.events`, `Source.pod`, `Source.workloads`
- Libraries: errors

## Source.pod
Warden · `internal/demo/demo.go:210` · go
- Called by: `Source.object` (internal/demo/demo.go:146)
- Calls: `Source.ago`, `nodeFor`, `ready`
- Libraries: fmt

## ready
Warden · `internal/demo/demo.go:235` · go
- Called by: `Source.pod` (internal/demo/demo.go:210)

## Source.events
Warden · `internal/demo/demo.go:242` · go
- Called by: `Source.object` (internal/demo/demo.go:146)
- Calls: `Source.ago`

## appsIn
Warden · `internal/demo/demo.go:263` · go
- Called by: `Source.value` (internal/demo/demo.go:305), `Source.workloads` (internal/demo/demo.go:114)

## namespaces
Warden · `internal/demo/demo.go:273` · go
- Called by: `Source.QueryRange` (internal/demo/demo.go:452), `Source.Query` (internal/demo/demo.go:373)

## signal
Warden · `internal/demo/demo.go:286` · go
- Called by: `Source.QueryRange` (internal/demo/demo.go:452), `Source.Query` (internal/demo/demo.go:373)
- Libraries: strings

## Source.value
Warden · `internal/demo/demo.go:305` · go
- Called by: `Source.QueryRange` (internal/demo/demo.go:452), `Source.Query` (internal/demo/demo.go:373)
- Calls: `appsIn`
- Libraries: math, time

## Source.Query
Warden · `internal/demo/demo.go:373` · go
- Called by: `Alert.Expr`?? (internal/alert/alert.go:72), `Builder.Build`?? (internal/services/services.go:160), `Builder.Build`?? (internal/statusmap/statusmap.go:177), `Console.Blast`?? (internal/console/console.go:423), `Investigator.metric`?? (internal/investigate/investigate.go:454), `Server.diskLine`?? (internal/server/summary.go:199)
- Calls: `Source.blast`, `Source.value`, `namespaces`, `signal`
- Libraries: fmt, strings

## Source.blast
Warden · `internal/demo/demo.go:427` · go
- Called by: `Source.Query` (internal/demo/demo.go:373)
- Libraries: fmt, math, strings

## Source.QueryRange
Warden · `internal/demo/demo.go:452` · go
- Called by: `Builder.History`?? (internal/services/history.go:63), `Console.Traffic`?? (internal/console/console.go:351)
- Calls: `Source.value`, `namespaces`, `signal`
- Libraries: strings, time

## Source.Fetch
Warden · `internal/demo/demo.go:508` · go
- Called by: `Builder.Build`?? (internal/services/services.go:160)
- Calls: `f`

## f
Warden · `internal/demo/demo.go:554` · go
- Called by: `Source.Fetch` (internal/demo/demo.go:508)

## Credentials
Warden · `internal/demo/demo.go:557` · go
- Called by: `main` (cmd/warden-demo/main.go:40)
- Libraries: time
