---
generated_by: calltree
---
# Warden · internal/investigate/investigate.go

## Investigator.now
Warden · `internal/investigate/investigate.go:119` · go
- Called by: `Investigator.Run` (internal/investigate/investigate.go:137), `Investigator.changes` (internal/investigate/changes.go:251), `Investigator.checks` (internal/investigate/checks.go:148), `Investigator.events` (internal/investigate/investigate.go:352)
- Libraries: time

## Investigator.Run
Warden · `internal/investigate/investigate.go:137` · go
- Called by: `Server.handleInvestigate`? (internal/server/console.go:308), `Server.investigate`? (internal/server/server.go:222)
- Calls: `Alert.Namespace` (internal/alert/alert.go:47), `Investigator.applications`, `Investigator.argocd`, `Investigator.changes` (internal/investigate/changes.go:251), `Investigator.checks` (internal/investigate/checks.go:148), `Investigator.events`, `Investigator.kb`, `Investigator.logs`, `Investigator.metric`, `Investigator.nodes`, `Investigator.now`, `Investigator.pods`, `IsDoor` (internal/door/door.go:48), `Name` (internal/door/door.go:97), `NewResolver` (internal/door/door.go:33), `String` (internal/redact/redact.go:22), `Truncate` (internal/redact/redact.go:34)
- Tests: `TestBundleFromACrashLoop`?? (internal/investigate/investigate_test.go:124), `TestChecksOneListFailsOthersStillRun`?? (internal/investigate/checks_test.go:90), `TestClusterWideAlertSkipsNamespaceCollectors`?? (internal/investigate/investigate_test.go:202), `TestCollectorFailureIsRecordedNotFatal`?? (internal/investigate/investigate_test.go:190), `TestDemoInvestigationHasChangesAndFindings` (internal/demo/demo_test.go:83), `TestDeploymentsListedOncePerInvestigation`?? (internal/investigate/checks_test.go:120), `TestFrontDoorAlertResolvesToItsNamespace`?? (internal/investigate/investigate_test.go:219), `TestUnknownDoorSaysSo`?? (internal/investigate/investigate_test.go:247)
- Libraries: context, fmt

## Investigator.pods
Warden · `internal/investigate/investigate.go:212` · go
- Called by: `Investigator.Run` (internal/investigate/investigate.go:137)
- Calls: `podState`
- Ambiguous: `internal/demo/demo.go::Source.GetJSON`??, `internal/kube/kube.go::Client.GetJSON`??
- Libraries: sort

## podState
Warden · `internal/investigate/investigate.go:255` · go
- Called by: `Investigator.pods` (internal/investigate/investigate.go:212)
- Calls: `oomNote`
- Tests: `TestNonOOMExitHasNoMemoryNote` (internal/investigate/oom_test.go:61), `TestOOMProblemNamesTheMemoryLimit` (internal/investigate/oom_test.go:13)
- Libraries: fmt

## oomNote
Warden · `internal/investigate/investigate.go:285` · go
- Called by: `podState` (internal/investigate/investigate.go:255)

## Investigator.logs
Warden · `internal/investigate/investigate.go:310` · go
- Called by: `Investigator.Run` (internal/investigate/investigate.go:137)
- Calls: `Lines` (internal/redact/redact.go:48)
- Ambiguous: `internal/demo/demo.go::Source.Get`??, `internal/kube/kube.go::Client.Get`??
- Libraries: fmt, net, strconv, strings

## Investigator.events
Warden · `internal/investigate/investigate.go:352` · go
- Called by: `Investigator.Run` (internal/investigate/investigate.go:137)
- Calls: `Investigator.now`, `String` (internal/redact/redact.go:22), `Truncate` (internal/redact/redact.go:34)
- Ambiguous: `internal/demo/demo.go::Source.GetJSON`??, `internal/kube/kube.go::Client.GetJSON`??
- Libraries: sort

## Investigator.applications
Warden · `internal/investigate/investigate.go:389` · go
- Called by: `Investigator.Run` (internal/investigate/investigate.go:137), `Investigator.argocd` (internal/investigate/investigate.go:398)
- Ambiguous: `internal/demo/demo.go::Source.GetJSON`??, `internal/kube/kube.go::Client.GetJSON`??

## Investigator.argocd
Warden · `internal/investigate/investigate.go:398` · go
- Called by: `Investigator.Run` (internal/investigate/investigate.go:137)
- Calls: `Investigator.applications`, `String` (internal/redact/redact.go:22), `Truncate` (internal/redact/redact.go:34)

## Investigator.nodes
Warden · `internal/investigate/investigate.go:429` · go
- Called by: `Investigator.Run` (internal/investigate/investigate.go:137)
- Calls: `Alert.Node` (internal/alert/alert.go:55)
- Ambiguous: `internal/demo/demo.go::Source.GetJSON`??, `internal/kube/kube.go::Client.GetJSON`??
- Libraries: strings

## Investigator.metric
Warden · `internal/investigate/investigate.go:454` · go
- Called by: `Investigator.Run` (internal/investigate/investigate.go:137)
- Calls: `Alert.Expr` (internal/alert/alert.go:72)
- Ambiguous: `internal/demo/demo.go::Source.Query`??, `internal/vm/vm.go::Client.Query`??

## Investigator.kb
Warden · `internal/investigate/investigate.go:481` · go
- Called by: `Investigator.Run` (internal/investigate/investigate.go:137)
- Calls: `Alert.Name` (internal/alert/alert.go:44)
- Guessed: `Index.Search`? (internal/kb/kb.go:111)
