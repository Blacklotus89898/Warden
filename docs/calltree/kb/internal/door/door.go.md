---
generated_by: calltree
---
# Warden · internal/door/door.go

## NewResolver
Warden · `internal/door/door.go:33` · go
- Called by: `Builder.Build` (internal/services/services.go:160), `Builder.Build` (internal/statusmap/statusmap.go:177), `Investigator.Run` (internal/investigate/investigate.go:131)
- Tests: `TestLiveDoorsResolve` (internal/door/door_test.go:19), `TestMonitorNamespace` (internal/services/services_test.go:65), `TestPrefixTieIsStable` (internal/door/door_test.go:45)

## IsDoor
Warden · `internal/door/door.go:48` · go
- Called by: `Investigator.Run` (internal/investigate/investigate.go:131), `Resolver.Namespace` (internal/door/door.go:57)
- Libraries: net

## Resolver.Namespace
Warden · `internal/door/door.go:57` · go
- Called by: `Builder.Build`?? (internal/statusmap/statusmap.go:177), `Investigator.Run`?? (internal/investigate/investigate.go:131), `Server.investigate`?? (internal/server/server.go:222), `Server.skip`?? (internal/server/server.go:180), `monitorNamespace`?? (internal/services/services.go:142)
- Calls: `IsDoor`
- Tests: `TestKeyAndLabels`?? (internal/alert/alert_test.go:23), `TestLiveDoorsResolve`?? (internal/door/door_test.go:19), `TestPrefixTieIsStable`?? (internal/door/door_test.go:45), `fakeRunner.Run`?? (internal/server/server_test.go:22)
- Libraries: net, sort, strings

## Name
Warden · `internal/door/door.go:97` · go
- Called by: `Builder.Build` (internal/statusmap/statusmap.go:177), `Investigator.Run` (internal/investigate/investigate.go:131)
- Libraries: net, strings
