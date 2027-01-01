---
generated_by: calltree
---
# Warden · internal/demo/demo.go

## New
Warden · `internal/demo/demo.go:69` · go
- Called by: `main` (cmd/warden-demo/main.go:42)
- Tests: `TestDemoGitHubOpensPRs` (internal/demo/demo_test.go:114), `TestDemoInvestigationHasChangesAndFindings` (internal/demo/demo_test.go:93), `TestDemoServesEveryPage` (internal/demo/demo_test.go:25)
- Libraries: time

## Source.ago
Warden · `internal/demo/demo.go:71` · go
- Called by: `Source.events` (internal/demo/demo.go:247), `Source.object` (internal/demo/demo.go:149), `Source.pod` (internal/demo/demo.go:213), `Source.workloads` (internal/demo/demo.go:117)
- Libraries: time

## nodeFor
Warden · `internal/demo/demo.go:73` · go
- Called by: `Source.pod` (internal/demo/demo.go:213)

## Source.GetJSON
Warden · `internal/demo/demo.go:86` · go
- Called by: `Builder.Build`?? (internal/services/services.go:174), `Builder.Build`?? (internal/statusmap/statusmap.go:219), `Console.Blast`?? (internal/console/console.go:431), `Console.Timeline`?? (internal/console/console.go:121), `Investigator.applications`?? (internal/investigate/investigate.go:418), `Investigator.changes`?? (internal/investigate/changes.go:252), `Investigator.checks`?? (internal/investigate/checks.go:148), `Investigator.events`?? (internal/investigate/investigate.go:381), `Investigator.nodes`?? (internal/investigate/investigate.go:466), `Investigator.pods`?? (internal/investigate/investigate.go:241), `argocd`?? (internal/setup/setup.go:199), `kubernetes`?? (internal/setup/setup.go:115)
- Calls: `Source.object`
- Libraries: encoding

## Source.Get
Warden · `internal/demo/demo.go:99` · go
- Called by: `Alert.Expr`?? (internal/alert/alert.go:72), `Client.do`?? (internal/gh/gh.go:68), `Investigator.logs`?? (internal/investigate/investigate.go:339)
- Libraries: strings

## Source.workloads
Warden · `internal/demo/demo.go:117` · go
- Called by: `Source.object` (internal/demo/demo.go:149)
- Calls: `Source.ago`, `appsIn`

## Source.object
Warden · `internal/demo/demo.go:149` · go
- Called by: `Source.GetJSON` (internal/demo/demo.go:86)
- Calls: `Source.ago`, `Source.events`, `Source.pod`, `Source.workloads`
- Libraries: errors

## Source.pod
Warden · `internal/demo/demo.go:213` · go
- Called by: `Source.object` (internal/demo/demo.go:149)
- Calls: `Source.ago`, `nodeFor`, `ready`
- Libraries: fmt

## ready
Warden · `internal/demo/demo.go:240` · go
- Called by: `Source.pod` (internal/demo/demo.go:213)

## Source.events
Warden · `internal/demo/demo.go:247` · go
- Called by: `Source.object` (internal/demo/demo.go:149)
- Calls: `Source.ago`

## appsIn
Warden · `internal/demo/demo.go:268` · go
- Called by: `Source.value` (internal/demo/demo.go:312), `Source.workloads` (internal/demo/demo.go:117)

## namespaces
Warden · `internal/demo/demo.go:278` · go
- Called by: `Source.QueryRange` (internal/demo/demo.go:467), `Source.Query` (internal/demo/demo.go:382)

## signal
Warden · `internal/demo/demo.go:291` · go
- Called by: `Source.QueryRange` (internal/demo/demo.go:467), `Source.Query` (internal/demo/demo.go:382)
- Libraries: strings

## Source.value
Warden · `internal/demo/demo.go:312` · go
- Called by: `Source.QueryRange` (internal/demo/demo.go:467), `Source.Query` (internal/demo/demo.go:382)
- Calls: `appsIn`
- Libraries: math, time

## Source.Query
Warden · `internal/demo/demo.go:382` · go
- Called by: `Alert.Expr`?? (internal/alert/alert.go:72), `Builder.Build`?? (internal/services/services.go:174), `Builder.Build`?? (internal/statusmap/statusmap.go:219), `Builder.diskBusy`?? (internal/statusmap/statusmap.go:179), `Console.Blast`?? (internal/console/console.go:431), `Investigator.metric`?? (internal/investigate/investigate.go:491), `Server.diskLine`?? (internal/server/summary.go:199), `metrics`?? (internal/setup/setup.go:134)
- Calls: `Source.blast`, `Source.value`, `namespaces`, `signal`
- Libraries: fmt, strings

## Source.blast
Warden · `internal/demo/demo.go:442` · go
- Called by: `Source.Query` (internal/demo/demo.go:382)
- Libraries: fmt, math, strings

## Source.QueryRange
Warden · `internal/demo/demo.go:467` · go
- Called by: `Builder.History`?? (internal/services/history.go:63), `Console.Traffic`?? (internal/console/console.go:359)
- Calls: `Source.value`, `namespaces`, `signal`
- Libraries: strings, time

## Source.Fetch
Warden · `internal/demo/demo.go:523` · go
- Called by: `Builder.Build`?? (internal/services/services.go:174)
- Calls: `f`

## f
Warden · `internal/demo/demo.go:569` · go
- Called by: `Source.Fetch` (internal/demo/demo.go:523)

## Credentials
Warden · `internal/demo/demo.go:572` · go
- Called by: `main` (cmd/warden-demo/main.go:42)
- Libraries: time
