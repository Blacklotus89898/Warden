---
generated_by: calltree
---
# Warden · internal/investigate/investigate.go

## Investigator.now
Warden · `internal/investigate/investigate.go:113` · go
- Called by: `Investigator.Run` (internal/investigate/investigate.go:131), `Investigator.events` (internal/investigate/investigate.go:302)
- Libraries: time

## Investigator.Run
Warden · `internal/investigate/investigate.go:131` · go
- Called by: `Server.handleInvestigate`? (internal/server/console.go:308), `Server.investigate`? (internal/server/server.go:222)
- Calls: `Investigator.applications`, `Investigator.argocd`, `Investigator.events`, `Investigator.kb`, `Investigator.logs`, `Investigator.metric`, `Investigator.nodes`, `Investigator.now`, `Investigator.pods`, `IsDoor` (internal/door/door.go:48), `Name` (internal/door/door.go:97), `NewResolver` (internal/door/door.go:33), `String` (internal/redact/redact.go:22), `Truncate` (internal/redact/redact.go:34)
- Ambiguous: `internal/alert/alert.go::Alert.Namespace`??, `internal/door/door.go::Resolver.Namespace`??
- Tests: `TestBundleFromACrashLoop`?? (internal/investigate/investigate_test.go:101), `TestClusterWideAlertSkipsNamespaceCollectors`?? (internal/investigate/investigate_test.go:171), `TestCollectorFailureIsRecordedNotFatal`?? (internal/investigate/investigate_test.go:159), `TestFrontDoorAlertResolvesToItsNamespace`?? (internal/investigate/investigate_test.go:188), `TestUnknownDoorSaysSo`?? (internal/investigate/investigate_test.go:216)
- Libraries: context, fmt

## Investigator.pods
Warden · `internal/investigate/investigate.go:189` · go
- Called by: `Investigator.Run` (internal/investigate/investigate.go:131)
- Calls: `podState`
- Ambiguous: `internal/demo/demo.go::Source.GetJSON`??, `internal/kube/kube.go::Client.GetJSON`??
- Libraries: sort

## podState
Warden · `internal/investigate/investigate.go:232` · go
- Called by: `Investigator.pods` (internal/investigate/investigate.go:189)
- Libraries: fmt

## Investigator.logs
Warden · `internal/investigate/investigate.go:260` · go
- Called by: `Investigator.Run` (internal/investigate/investigate.go:131)
- Calls: `Lines` (internal/redact/redact.go:48)
- Ambiguous: `internal/demo/demo.go::Source.Get`??, `internal/kube/kube.go::Client.Get`??
- Libraries: fmt, strconv, strings

## Investigator.events
Warden · `internal/investigate/investigate.go:302` · go
- Called by: `Investigator.Run` (internal/investigate/investigate.go:131)
- Calls: `Investigator.now`, `String` (internal/redact/redact.go:22), `Truncate` (internal/redact/redact.go:34)
- Ambiguous: `internal/demo/demo.go::Source.GetJSON`??, `internal/kube/kube.go::Client.GetJSON`??
- Libraries: sort

## Investigator.applications
Warden · `internal/investigate/investigate.go:339` · go
- Called by: `Investigator.Run` (internal/investigate/investigate.go:131), `Investigator.argocd` (internal/investigate/investigate.go:348)
- Ambiguous: `internal/demo/demo.go::Source.GetJSON`??, `internal/kube/kube.go::Client.GetJSON`??

## Investigator.argocd
Warden · `internal/investigate/investigate.go:348` · go
- Called by: `Investigator.Run` (internal/investigate/investigate.go:131)
- Calls: `Investigator.applications`, `String` (internal/redact/redact.go:22), `Truncate` (internal/redact/redact.go:34)

## Investigator.nodes
Warden · `internal/investigate/investigate.go:379` · go
- Called by: `Investigator.Run` (internal/investigate/investigate.go:131)
- Guessed: `Alert.Node`? (internal/alert/alert.go:55)
- Ambiguous: `internal/demo/demo.go::Source.GetJSON`??, `internal/kube/kube.go::Client.GetJSON`??
- Libraries: strings

## Investigator.metric
Warden · `internal/investigate/investigate.go:404` · go
- Called by: `Investigator.Run` (internal/investigate/investigate.go:131)
- Guessed: `Alert.Expr`? (internal/alert/alert.go:72)
- Ambiguous: `internal/demo/demo.go::Source.Query`??, `internal/vm/vm.go::Client.Query`??

## Investigator.kb
Warden · `internal/investigate/investigate.go:431` · go
- Called by: `Investigator.Run` (internal/investigate/investigate.go:131)
- Guessed: `Alert.Name`? (internal/alert/alert.go:44), `Index.Search`? (internal/kb/kb.go:111)
