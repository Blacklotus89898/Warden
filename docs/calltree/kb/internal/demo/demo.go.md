---
generated_by: calltree
---
# Warden · internal/demo/demo.go

## New
Warden · `internal/demo/demo.go:66` · go
- Called by: `main` (cmd/warden-demo/main.go:40)
- Tests: `TestDemoServesEveryPage` (internal/demo/demo_test.go:18)
- Libraries: time

## Source.ago
Warden · `internal/demo/demo.go:68` · go
- Called by: `Source.events` (internal/demo/demo.go:204), `Source.object` (internal/demo/demo.go:112), `Source.pod` (internal/demo/demo.go:173)
- Libraries: time

## nodeFor
Warden · `internal/demo/demo.go:70` · go
- Called by: `Source.pod` (internal/demo/demo.go:173)

## Source.GetJSON
Warden · `internal/demo/demo.go:83` · go
- Called by: `Builder.Build`?? (internal/services/services.go:160), `Builder.Build`?? (internal/statusmap/statusmap.go:177), `Console.Blast`?? (internal/console/console.go:423), `Console.Timeline`?? (internal/console/console.go:117), `Investigator.applications`?? (internal/investigate/investigate.go:339), `Investigator.events`?? (internal/investigate/investigate.go:302), `Investigator.nodes`?? (internal/investigate/investigate.go:379), `Investigator.pods`?? (internal/investigate/investigate.go:189)
- Calls: `Source.object`
- Libraries: encoding

## Source.Get
Warden · `internal/demo/demo.go:96` · go
- Called by: `Alert.Expr`?? (internal/alert/alert.go:72), `Investigator.logs`?? (internal/investigate/investigate.go:260)
- Tests: `TestQueryRangeDropsBadPoints`?? (internal/vm/vm_test.go:56)
- Libraries: strings

## Source.object
Warden · `internal/demo/demo.go:112` · go
- Called by: `Source.GetJSON` (internal/demo/demo.go:83)
- Calls: `Source.ago`, `Source.events`, `Source.pod`
- Libraries: errors

## Source.pod
Warden · `internal/demo/demo.go:173` · go
- Called by: `Source.object` (internal/demo/demo.go:112)
- Calls: `Source.ago`, `nodeFor`, `ready`
- Libraries: fmt

## ready
Warden · `internal/demo/demo.go:197` · go
- Called by: `Source.pod` (internal/demo/demo.go:173)

## Source.events
Warden · `internal/demo/demo.go:204` · go
- Called by: `Source.object` (internal/demo/demo.go:112)
- Calls: `Source.ago`

## appsIn
Warden · `internal/demo/demo.go:225` · go
- Called by: `Source.value` (internal/demo/demo.go:267)

## namespaces
Warden · `internal/demo/demo.go:235` · go
- Called by: `Source.QueryRange` (internal/demo/demo.go:414), `Source.Query` (internal/demo/demo.go:335)

## signal
Warden · `internal/demo/demo.go:248` · go
- Called by: `Source.QueryRange` (internal/demo/demo.go:414), `Source.Query` (internal/demo/demo.go:335)
- Libraries: strings

## Source.value
Warden · `internal/demo/demo.go:267` · go
- Called by: `Source.QueryRange` (internal/demo/demo.go:414), `Source.Query` (internal/demo/demo.go:335)
- Calls: `appsIn`
- Libraries: math, time

## Source.Query
Warden · `internal/demo/demo.go:335` · go
- Called by: `Alert.Expr`?? (internal/alert/alert.go:72), `Builder.Build`?? (internal/services/services.go:160), `Builder.Build`?? (internal/statusmap/statusmap.go:177), `Console.Blast`?? (internal/console/console.go:423), `Investigator.metric`?? (internal/investigate/investigate.go:404), `Server.diskLine`?? (internal/server/summary.go:199)
- Calls: `Source.blast`, `Source.value`, `namespaces`, `signal`
- Libraries: fmt, strings

## Source.blast
Warden · `internal/demo/demo.go:389` · go
- Called by: `Source.Query` (internal/demo/demo.go:335)
- Libraries: fmt, math, strings

## Source.QueryRange
Warden · `internal/demo/demo.go:414` · go
- Called by: `Builder.History`?? (internal/services/history.go:63), `Console.Traffic`?? (internal/console/console.go:351)
- Calls: `Source.value`, `namespaces`, `signal`
- Libraries: strings, time

## Source.Fetch
Warden · `internal/demo/demo.go:470` · go
- Called by: `Builder.Build`?? (internal/services/services.go:160)
- Calls: `f`

## f
Warden · `internal/demo/demo.go:516` · go
- Called by: `Source.Fetch` (internal/demo/demo.go:470)

## Credentials
Warden · `internal/demo/demo.go:519` · go
- Called by: `main` (cmd/warden-demo/main.go:40)
- Libraries: time
