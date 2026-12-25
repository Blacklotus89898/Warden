---
generated_by: calltree
---
# Warden · internal/statusmap/statusmap.go

## rank
Warden · `internal/statusmap/statusmap.go:49` · go
- Called by: `worst` (internal/statusmap/statusmap.go:63)

## worst
Warden · `internal/statusmap/statusmap.go:63` · go
- Called by: `Builder.Build` (internal/statusmap/statusmap.go:219), `Builder.diskBusy` (internal/statusmap/statusmap.go:179)
- Calls: `rank`

## Builder.now
Warden · `internal/statusmap/statusmap.go:170` · go
- Called by: `Builder.Build` (internal/statusmap/statusmap.go:219)
- Libraries: time

## Builder.diskBusy
Warden · `internal/statusmap/statusmap.go:179` · go
- Called by: `Builder.Build` (internal/statusmap/statusmap.go:219)
- Calls: `worst`
- Ambiguous: `internal/demo/demo.go::Source.Query`??, `internal/vm/vm.go::Client.Query`??
- Libraries: fmt, strconv

## in
Warden · `internal/statusmap/statusmap.go:209` · go
- Called by: `Builder.Build` (internal/statusmap/statusmap.go:219), `appendOnce` (internal/statusmap/statusmap.go:555)
- Libraries: slices

## Builder.Build
Warden · `internal/statusmap/statusmap.go:219` · go
- Called by: `Server.hold` (internal/server/server.go:289), `Server.mapJSON` (internal/server/server.go:559)
- Calls: `Builder.diskBusy`, `Builder.now`, `Map.causes`, `Name` (internal/door/door.go:97), `NewResolver` (internal/door/door.go:33), `appendOnce`, `firstLine`, `in`, `worst`
- Ambiguous: `internal/alert/alert.go::Alert.Namespace`??, `internal/demo/demo.go::Source.GetJSON`??, `internal/demo/demo.go::Source.Query`??, `internal/door/door.go::Resolver.Namespace`??, `internal/kube/kube.go::Client.GetJSON`??, `internal/vm/vm.go::Client.Query`??
- Tests: `TestMapWithoutArgo` (internal/statusmap/argo_absent_test.go:27), `TestNodeDiskBusy` (internal/statusmap/statusmap_test.go:237), `build` (internal/statusmap/statusmap_test.go:67)
- Libraries: errors, fmt, slices, sort, strings, sync

## Map.causes
Warden · `internal/statusmap/statusmap.go:484` · go
- Called by: `Builder.Build` (internal/statusmap/statusmap.go:219)
- Libraries: fmt, strings

## Map.Attach
Warden · `internal/statusmap/statusmap.go:526` · go
- Called by: `Server.mapJSON`? (internal/server/server.go:559)
- Tests: `TestAttach`? (internal/statusmap/statusmap_test.go:215)

## firstLine
Warden · `internal/statusmap/statusmap.go:541` · go
- Called by: `Builder.Build` (internal/statusmap/statusmap.go:219)
- Libraries: strings

## appendOnce
Warden · `internal/statusmap/statusmap.go:555` · go
- Called by: `Builder.Build` (internal/statusmap/statusmap.go:219)
- Calls: `in`
