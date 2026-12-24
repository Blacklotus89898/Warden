---
generated_by: calltree
---
# Warden · internal/statusmap/statusmap.go

## rank
Warden · `internal/statusmap/statusmap.go:47` · go
- Called by: `worst` (internal/statusmap/statusmap.go:61)

## worst
Warden · `internal/statusmap/statusmap.go:61` · go
- Called by: `Builder.Build` (internal/statusmap/statusmap.go:177)
- Calls: `rank`

## Builder.now
Warden · `internal/statusmap/statusmap.go:160` · go
- Called by: `Builder.Build` (internal/statusmap/statusmap.go:177)
- Libraries: time

## in
Warden · `internal/statusmap/statusmap.go:167` · go
- Called by: `Builder.Build` (internal/statusmap/statusmap.go:177), `appendOnce` (internal/statusmap/statusmap.go:512)
- Libraries: slices

## Builder.Build
Warden · `internal/statusmap/statusmap.go:177` · go
- Called by: `Server.BuildSummary`?? (internal/server/summary.go:98), `Server.hold`?? (internal/server/server.go:255), `Server.mapJSON`?? (internal/server/server.go:525), `Server.servicesJSON`?? (internal/server/server.go:560)
- Calls: `Builder.now`, `Name` (internal/door/door.go:97), `NewResolver` (internal/door/door.go:33), `appendOnce`, `firstLine`, `in`, `worst`
- Guessed: `Map.causes`?
- Ambiguous: `internal/alert/alert.go::Alert.Namespace`??, `internal/demo/demo.go::Source.GetJSON`??, `internal/demo/demo.go::Source.Query`??, `internal/door/door.go::Resolver.Namespace`??, `internal/kube/kube.go::Client.GetJSON`??, `internal/vm/vm.go::Client.Query`??
- Tests: `TestBuildWithoutKuma`?? (internal/services/services_test.go:148), `TestBuild`?? (internal/services/services_test.go:88), `TestDemoServesEveryPage`?? (internal/demo/demo_test.go:18), `build`?? (internal/statusmap/statusmap_test.go:67)
- Libraries: fmt, slices, sort, strings

## Map.causes
Warden · `internal/statusmap/statusmap.go:441` · go
- Called by: `Builder.Build`? (internal/statusmap/statusmap.go:177)
- Libraries: fmt, strings

## Map.Attach
Warden · `internal/statusmap/statusmap.go:483` · go
- Called by: `Server.mapJSON`? (internal/server/server.go:525)
- Tests: `TestAttach`? (internal/statusmap/statusmap_test.go:215)

## firstLine
Warden · `internal/statusmap/statusmap.go:498` · go
- Called by: `Builder.Build` (internal/statusmap/statusmap.go:177)
- Libraries: strings

## appendOnce
Warden · `internal/statusmap/statusmap.go:512` · go
- Called by: `Builder.Build` (internal/statusmap/statusmap.go:177)
- Calls: `in`
