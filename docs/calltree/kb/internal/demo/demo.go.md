---
generated_by: calltree
---
# Warden · internal/demo/demo.go

## New
Warden · `internal/demo/demo.go:66` · go
- Called by: `main` (cmd/warden-demo/main.go:41)
- Tests: `TestDemoGitHubOpensPRs` (internal/demo/demo_test.go:107), `TestDemoInvestigationHasChangesAndFindings` (internal/demo/demo_test.go:86), `TestDemoServesEveryPage` (internal/demo/demo_test.go:24)
- Libraries: time

## Source.ago
Warden · `internal/demo/demo.go:68` · go
- Called by: `Source.events` (internal/demo/demo.go:244), `Source.object` (internal/demo/demo.go:146), `Source.pod` (internal/demo/demo.go:210), `Source.workloads` (internal/demo/demo.go:114)
- Libraries: time

## nodeFor
Warden · `internal/demo/demo.go:70` · go
- Called by: `Source.pod` (internal/demo/demo.go:210)

## Source.GetJSON
Warden · `internal/demo/demo.go:83` · go
- Called by: `Builder.Build`?? (internal/services/services.go:169), `Builder.Build`?? (internal/statusmap/statusmap.go:219), `Console.Blast`?? (internal/console/console.go:426), `Console.Timeline`?? (internal/console/console.go:118), `Investigator.applications`?? (internal/investigate/investigate.go:414), `Investigator.changes`?? (internal/investigate/changes.go:252), `Investigator.checks`?? (internal/investigate/checks.go:148), `Investigator.events`?? (internal/investigate/investigate.go:377), `Investigator.nodes`?? (internal/investigate/investigate.go:462), `Investigator.pods`?? (internal/investigate/investigate.go:237)
- Calls: `Source.object`
- Libraries: encoding

## Source.Get
Warden · `internal/demo/demo.go:96` · go
- Called by: `Alert.Expr`?? (internal/alert/alert.go:72), `Client.do`?? (internal/gh/gh.go:68), `Investigator.logs`?? (internal/investigate/investigate.go:335)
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
Warden · `internal/demo/demo.go:237` · go
- Called by: `Source.pod` (internal/demo/demo.go:210)

## Source.events
Warden · `internal/demo/demo.go:244` · go
- Called by: `Source.object` (internal/demo/demo.go:146)
- Calls: `Source.ago`

## appsIn
Warden · `internal/demo/demo.go:265` · go
- Called by: `Source.value` (internal/demo/demo.go:309), `Source.workloads` (internal/demo/demo.go:114)

## namespaces
Warden · `internal/demo/demo.go:275` · go
- Called by: `Source.QueryRange` (internal/demo/demo.go:464), `Source.Query` (internal/demo/demo.go:379)

## signal
Warden · `internal/demo/demo.go:288` · go
- Called by: `Source.QueryRange` (internal/demo/demo.go:464), `Source.Query` (internal/demo/demo.go:379)
- Libraries: strings

## Source.value
Warden · `internal/demo/demo.go:309` · go
- Called by: `Source.QueryRange` (internal/demo/demo.go:464), `Source.Query` (internal/demo/demo.go:379)
- Calls: `appsIn`
- Libraries: math, time

## Source.Query
Warden · `internal/demo/demo.go:379` · go
- Called by: `Alert.Expr`?? (internal/alert/alert.go:72), `Builder.Build`?? (internal/services/services.go:169), `Builder.Build`?? (internal/statusmap/statusmap.go:219), `Builder.diskBusy`?? (internal/statusmap/statusmap.go:179), `Console.Blast`?? (internal/console/console.go:426), `Investigator.metric`?? (internal/investigate/investigate.go:487), `Server.diskLine`?? (internal/server/summary.go:199)
- Calls: `Source.blast`, `Source.value`, `namespaces`, `signal`
- Libraries: fmt, strings

## Source.blast
Warden · `internal/demo/demo.go:439` · go
- Called by: `Source.Query` (internal/demo/demo.go:379)
- Libraries: fmt, math, strings

## Source.QueryRange
Warden · `internal/demo/demo.go:464` · go
- Called by: `Builder.History`?? (internal/services/history.go:63), `Console.Traffic`?? (internal/console/console.go:354)
- Calls: `Source.value`, `namespaces`, `signal`
- Libraries: strings, time

## Source.Fetch
Warden · `internal/demo/demo.go:520` · go
- Called by: `Builder.Build`?? (internal/services/services.go:169)
- Calls: `f`

## f
Warden · `internal/demo/demo.go:566` · go
- Called by: `Source.Fetch` (internal/demo/demo.go:520)

## Credentials
Warden · `internal/demo/demo.go:569` · go
- Called by: `main` (cmd/warden-demo/main.go:41)
- Libraries: time
