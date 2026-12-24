---
generated_by: calltree
---
# Warden · internal/alert/alert.go

## Alert.Key
Warden · `internal/alert/alert.go:35` · go
- Called by: `Server.Accept`? (internal/server/server.go:187), `Server.skip`? (internal/server/server.go:180)
- Calls: `Alert.Name`, `Alert.Namespace`
- Tests: `TestKeyAndLabels`? (internal/alert/alert_test.go:23)

## Alert.Name
Warden · `internal/alert/alert.go:44` · go
- Called by: `Alert.Key` (internal/alert/alert.go:35), `Bundle.Digest`? (internal/investigate/digest.go:16), `Index.load`? (internal/kb/kb.go:64), `Investigator.kb`? (internal/investigate/investigate.go:431), `Server.Routes`? (internal/server/server.go:369), `Server.hold`? (internal/server/server.go:255), `Server.investigate`? (internal/server/server.go:222), `Server.investigationRows`? (internal/server/console.go:270), `Server.mapJSON`? (internal/server/server.go:525), `Server.skip`? (internal/server/server.go:180), `groupKey`? (internal/server/server.go:246)
- Tests: `fakeRunner.Run`? (internal/server/server_test.go:22)

## Alert.Namespace
Warden · `internal/alert/alert.go:47` · go
- Called by: `Alert.Key` (internal/alert/alert.go:35), `Builder.Build`?? (internal/statusmap/statusmap.go:177), `Investigator.Run`?? (internal/investigate/investigate.go:131), `Server.investigate`?? (internal/server/server.go:222), `Server.skip`?? (internal/server/server.go:180), `monitorNamespace`?? (internal/services/services.go:142)
- Tests: `TestKeyAndLabels`?? (internal/alert/alert_test.go:23), `TestLiveDoorsResolve`?? (internal/door/door_test.go:19), `TestPrefixTieIsStable`?? (internal/door/door_test.go:45), `fakeRunner.Run`?? (internal/server/server_test.go:22)

## Alert.Node
Warden · `internal/alert/alert.go:55` · go
- Called by: `Investigator.nodes`? (internal/investigate/investigate.go:379)
- Tests: `TestDoorInstanceIsNotANode`? (internal/alert/alert_test.go:33), `TestKeyAndLabels`? (internal/alert/alert_test.go:23)
- Libraries: strings

## Alert.Expr
Warden · `internal/alert/alert.go:72` · go
- Called by: `Investigator.metric`? (internal/investigate/investigate.go:404)
- Ambiguous: `internal/demo/demo.go::Source.Get`??, `internal/demo/demo.go::Source.Query`??, `internal/kube/kube.go::Client.Get`??, `internal/vm/vm.go::Client.Query`??
- Libraries: encoding, net
