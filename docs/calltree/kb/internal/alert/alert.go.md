---
generated_by: calltree
---
# Warden · internal/alert/alert.go

## Alert.Key
Warden · `internal/alert/alert.go:35` · go
- Called by: `Propose`?? (internal/fix/propose.go:29), `Server.Accept`?? (internal/server/server.go:227), `Server.skip` (internal/server/server.go:220)
- Calls: `Alert.Name`, `Alert.Namespace`
- Tests: `TestKeyAndLabels` (internal/alert/alert_test.go:23)
- Libraries: time

## Alert.Name
Warden · `internal/alert/alert.go:44` · go
- Called by: `Alert.Key` (internal/alert/alert.go:35), `Bundle.Digest`? (internal/investigate/digest.go:17), `Investigator.kb` (internal/investigate/investigate.go:514), `Server.Routes`? (internal/server/server.go:412), `Server.hold` (internal/server/server.go:298), `Server.investigate` (internal/server/server.go:262), `Server.investigationRows` (internal/server/console.go:296), `Server.mapJSON` (internal/server/server.go:569), `Server.skip` (internal/server/server.go:220), `SnapshotRotate`? (internal/journal/rotate.go:28), `groupKey` (internal/server/server.go:289)
- Tests: `fakeRunner.Run` (internal/server/server_test.go:23), `names`? (internal/journal/rotate_test.go:25)

## Alert.Namespace
Warden · `internal/alert/alert.go:47` · go
- Called by: `Alert.Key` (internal/alert/alert.go:35), `Builder.Build`?? (internal/statusmap/statusmap.go:219), `Investigator.Run` (internal/investigate/investigate.go:145), `Server.investigate` (internal/server/server.go:262), `Server.skip` (internal/server/server.go:220)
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
