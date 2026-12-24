---
generated_by: calltree
---
# Warden · internal/services/services.go

## QueriesFor
Warden · `internal/services/services.go:82` · go
- Called by: `(module)` (internal/services/services.go:1), `Builder.History` (internal/services/history.go:63)
- Tests: `TestErrorShareIsZeroWithoutAny5xx` (internal/services/history_test.go:79)

## monitorNamespace
Warden · `internal/services/services.go:145` · go
- Called by: `Builder.Build` (internal/services/services.go:164)
- Calls: `Resolver.Namespace` (internal/door/door.go:57)
- Tests: `TestMonitorNamespace` (internal/services/services_test.go:65)
- Libraries: strings

## Builder.Build
Warden · `internal/services/services.go:164` · go
- Called by: `Server.BuildSummary` (internal/server/summary.go:98), `Server.servicesJSON` (internal/server/server.go:594)
- Calls: `NewResolver` (internal/door/door.go:33), `grade`, `isNaN`, `monRank`, `monitorNamespace`, `rank`
- Registers: `s` (internal/services/services_test.go:61)
- Ambiguous: `internal/demo/demo.go::Source.Fetch`??, `internal/demo/demo.go::Source.GetJSON`??, `internal/demo/demo.go::Source.Query`??, `internal/kube/kube.go::Client.GetJSON`??, `internal/kuma/kuma.go::Client.Fetch`??, `internal/vm/vm.go::Client.Query`??
- Tests: `TestBuildWithoutKuma` (internal/services/services_test.go:148), `TestBuild` (internal/services/services_test.go:88), `TestDemoServesEveryPage` (internal/demo/demo_test.go:24), `TestServicesWithoutArgoListMetricNamespaces` (internal/services/argo_absent_test.go:35), `TestServicesWithoutArgo` (internal/services/argo_absent_test.go:19)
- Libraries: errors, fmt, sort, strconv, sync

## grade
Warden · `internal/services/services.go:303` · go
- Called by: `Builder.Build` (internal/services/services.go:164)
- Calls: `rank`
- Libraries: fmt

## rank
Warden · `internal/services/services.go:333` · go
- Called by: `Builder.Build` (internal/services/services.go:164), `grade` (internal/services/services.go:303)

## monRank
Warden · `internal/services/services.go:347` · go
- Called by: `Builder.Build` (internal/services/services.go:164)

## isNaN
Warden · `internal/services/services.go:359` · go
- Called by: `Builder.Build` (internal/services/services.go:164)
