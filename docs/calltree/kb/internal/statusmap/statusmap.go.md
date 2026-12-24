---
generated_by: calltree
---
# Warden · internal/statusmap/statusmap.go

## rank
Warden · `internal/statusmap/statusmap.go:48` · go
- Called by: `worst` (internal/statusmap/statusmap.go:62)

## worst
Warden · `internal/statusmap/statusmap.go:62` · go
- Called by: `Builder.Build` (internal/statusmap/statusmap.go:178)
- Calls: `rank`

## Builder.now
Warden · `internal/statusmap/statusmap.go:161` · go
- Called by: `Builder.Build` (internal/statusmap/statusmap.go:178)
- Libraries: time

## in
Warden · `internal/statusmap/statusmap.go:168` · go
- Called by: `Builder.Build` (internal/statusmap/statusmap.go:178), `appendOnce` (internal/statusmap/statusmap.go:513)
- Libraries: slices

## Builder.Build
Warden · `internal/statusmap/statusmap.go:178` · go
- Called by: `Server.hold` (internal/server/server.go:289), `Server.mapJSON` (internal/server/server.go:559)
- Calls: `Builder.now`, `Map.causes`, `Name` (internal/door/door.go:97), `NewResolver` (internal/door/door.go:33), `appendOnce`, `firstLine`, `in`, `worst`
- Ambiguous: `internal/alert/alert.go::Alert.Namespace`??, `internal/demo/demo.go::Source.GetJSON`??, `internal/demo/demo.go::Source.Query`??, `internal/door/door.go::Resolver.Namespace`??, `internal/kube/kube.go::Client.GetJSON`??, `internal/vm/vm.go::Client.Query`??
- Tests: `TestMapWithoutArgo` (internal/statusmap/argo_absent_test.go:27), `build` (internal/statusmap/statusmap_test.go:67)
- Libraries: errors, fmt, slices, sort, strings, sync

## Map.causes
Warden · `internal/statusmap/statusmap.go:442` · go
- Called by: `Builder.Build` (internal/statusmap/statusmap.go:178)
- Libraries: fmt, strings

## Map.Attach
Warden · `internal/statusmap/statusmap.go:484` · go
- Called by: `Server.mapJSON`? (internal/server/server.go:559)
- Tests: `TestAttach`? (internal/statusmap/statusmap_test.go:215)

## firstLine
Warden · `internal/statusmap/statusmap.go:499` · go
- Called by: `Builder.Build` (internal/statusmap/statusmap.go:178)
- Libraries: strings

## appendOnce
Warden · `internal/statusmap/statusmap.go:513` · go
- Called by: `Builder.Build` (internal/statusmap/statusmap.go:178)
- Calls: `in`
