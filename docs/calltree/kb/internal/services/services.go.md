---
generated_by: calltree
---
# Warden · internal/services/services.go

## QueriesFor
Warden · `internal/services/services.go:81` · go
- Called by: `(module)` (internal/services/services.go:1), `Builder.History` (internal/services/history.go:63)
- Tests: `TestErrorShareIsZeroWithoutAny5xx` (internal/services/history_test.go:79)

## monitorNamespace
Warden · `internal/services/services.go:142` · go
- Called by: `Builder.Build` (internal/services/services.go:160)
- Ambiguous: `internal/alert/alert.go::Alert.Namespace`??, `internal/door/door.go::Resolver.Namespace`??
- Tests: `TestMonitorNamespace` (internal/services/services_test.go:65)
- Libraries: strings

## Builder.Build
Warden · `internal/services/services.go:160` · go
- Called by: `Server.BuildSummary`?? (internal/server/summary.go:98), `Server.hold`?? (internal/server/server.go:255), `Server.mapJSON`?? (internal/server/server.go:525), `Server.servicesJSON`?? (internal/server/server.go:560)
- Calls: `NewResolver` (internal/door/door.go:33), `grade`, `isNaN`, `monRank`, `monitorNamespace`, `rank`
- Ambiguous: `internal/demo/demo.go::Source.Fetch`??, `internal/demo/demo.go::Source.GetJSON`??, `internal/demo/demo.go::Source.Query`??, `internal/kube/kube.go::Client.GetJSON`??, `internal/kuma/kuma.go::Client.Fetch`??, `internal/vm/vm.go::Client.Query`??
- Tests: `TestBuildWithoutKuma`?? (internal/services/services_test.go:148), `TestBuild`?? (internal/services/services_test.go:88), `TestDemoServesEveryPage`?? (internal/demo/demo_test.go:18), `build`?? (internal/statusmap/statusmap_test.go:67)
- Libraries: fmt, sort, strconv

## grade
Warden · `internal/services/services.go:284` · go
- Called by: `Builder.Build` (internal/services/services.go:160)
- Calls: `rank`
- Libraries: fmt

## rank
Warden · `internal/services/services.go:314` · go
- Called by: `Builder.Build` (internal/services/services.go:160), `grade` (internal/services/services.go:284)

## monRank
Warden · `internal/services/services.go:328` · go
- Called by: `Builder.Build` (internal/services/services.go:160)

## isNaN
Warden · `internal/services/services.go:340` · go
- Called by: `Builder.Build` (internal/services/services.go:160)
