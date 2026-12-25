---
generated_by: calltree
---
# Warden · internal/alert/alert.go

## Alert.Key
Warden · `internal/alert/alert.go:35` · go
- Called by: `Propose`?? (internal/fix/propose.go:29), `Server.Accept`?? (internal/server/server.go:218), `Server.skip` (internal/server/server.go:211)
- Calls: `Alert.Name`, `Alert.Namespace`
- Tests: `TestKeyAndLabels` (internal/alert/alert_test.go:23)
- Libraries: time

## Alert.Name
Warden · `internal/alert/alert.go:44` · go
- Called by: `Alert.Key` (internal/alert/alert.go:35), `Bundle.Digest`? (internal/investigate/digest.go:17), `Investigator.kb` (internal/investigate/investigate.go:514), `Server.Routes`? (internal/server/server.go:403), `Server.hold` (internal/server/server.go:289), `Server.investigate` (internal/server/server.go:253), `Server.investigationRows` (internal/server/console.go:277), `Server.mapJSON` (internal/server/server.go:559), `Server.skip` (internal/server/server.go:211), `groupKey` (internal/server/server.go:280)
- Tests: `fakeRunner.Run` (internal/server/server_test.go:23)

## Alert.Namespace
Warden · `internal/alert/alert.go:47` · go
- Called by: `Alert.Key` (internal/alert/alert.go:35), `Builder.Build`?? (internal/statusmap/statusmap.go:219), `Investigator.Run` (internal/investigate/investigate.go:145), `Server.investigate` (internal/server/server.go:253), `Server.skip` (internal/server/server.go:211)
- Tests: `TestKeyAndLabels` (internal/alert/alert_test.go:23), `TestLiveDoorsResolve`?? (internal/door/door_test.go:19), `TestPrefixTieIsStable`?? (internal/door/door_test.go:45), `fakeRunner.Run` (internal/server/server_test.go:23), `fixRunner.Run` (internal/server/server_test.go:221)

## Alert.Node
Warden · `internal/alert/alert.go:55` · go
- Called by: `Investigator.nodes` (internal/investigate/investigate.go:462)
- Tests: `TestDoorInstanceIsNotANode` (internal/alert/alert_test.go:33), `TestKeyAndLabels` (internal/alert/alert_test.go:23)
- Libraries: strings

## Alert.Expr
Warden · `internal/alert/alert.go:72` · go
- Called by: `Investigator.metric` (internal/investigate/investigate.go:487)
- Ambiguous: `internal/demo/demo.go::Source.Get`??, `internal/demo/demo.go::Source.Query`??, `internal/kube/kube.go::Client.Get`??, `internal/vm/vm.go::Client.Query`??
- Libraries: encoding, net
