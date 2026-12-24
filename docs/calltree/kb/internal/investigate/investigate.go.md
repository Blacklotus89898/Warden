---
generated_by: calltree
---
# Warden · internal/investigate/investigate.go

## Investigator.now
Warden · `internal/investigate/investigate.go:127` · go
- Called by: `Investigator.Run` (internal/investigate/investigate.go:145), `Investigator.changes` (internal/investigate/changes.go:252), `Investigator.checks` (internal/investigate/checks.go:148), `Investigator.events` (internal/investigate/investigate.go:377), `Investigator.fixes` (internal/investigate/investigate.go:530)
- Libraries: time

## Investigator.Run
Warden · `internal/investigate/investigate.go:145` · go
- Called by: `Server.handleInvestigate`? (internal/server/console.go:315), `Server.investigate`? (internal/server/server.go:253)
- Calls: `Alert.Namespace` (internal/alert/alert.go:47), `Investigator.applications`, `Investigator.argocd`, `Investigator.changes` (internal/investigate/changes.go:252), `Investigator.checks` (internal/investigate/checks.go:148), `Investigator.events`, `Investigator.fixes`, `Investigator.kb`, `Investigator.logs`, `Investigator.metric`, `Investigator.nodes`, `Investigator.now`, `Investigator.pods`, `IsDoor` (internal/door/door.go:48), `Name` (internal/door/door.go:97), `NewResolver` (internal/door/door.go:33), `String` (internal/redact/redact.go:22), `Truncate` (internal/redact/redact.go:34)
- Tests: `TestArgoForbiddenStillErrors`?? (internal/investigate/argo_absent_test.go:44), `TestArgoNotInstalledIsSkipped`?? (internal/investigate/argo_absent_test.go:29), `TestBundleFromACrashLoop`?? (internal/investigate/investigate_test.go:124), `TestChecksOneListFailsOthersStillRun`?? (internal/investigate/checks_test.go:90), `TestClusterWideAlertSkipsNamespaceCollectors`?? (internal/investigate/investigate_test.go:202), `TestCollectorFailureIsRecordedNotFatal`?? (internal/investigate/investigate_test.go:190), `TestDemoGitHubOpensPRs` (internal/demo/demo_test.go:107), `TestDemoInvestigationHasChangesAndFindings` (internal/demo/demo_test.go:86), `TestDeploymentsListedOncePerInvestigation`?? (internal/investigate/checks_test.go:120), `TestFrontDoorAlertResolvesToItsNamespace`?? (internal/investigate/investigate_test.go:219), `TestUnknownDoorSaysSo`?? (internal/investigate/investigate_test.go:247)
- Libraries: context, errors, fmt

## Investigator.pods
Warden · `internal/investigate/investigate.go:237` · go
- Called by: `Investigator.Run` (internal/investigate/investigate.go:145)
- Calls: `podState`
- Ambiguous: `internal/demo/demo.go::Source.GetJSON`??, `internal/kube/kube.go::Client.GetJSON`??
- Libraries: sort

## podState
Warden · `internal/investigate/investigate.go:280` · go
- Called by: `Investigator.pods` (internal/investigate/investigate.go:237)
- Calls: `oomNote`
- Tests: `TestNonOOMExitHasNoMemoryNote` (internal/investigate/oom_test.go:61), `TestOOMProblemNamesTheMemoryLimit` (internal/investigate/oom_test.go:13)
- Libraries: fmt

## oomNote
Warden · `internal/investigate/investigate.go:310` · go
- Called by: `podState` (internal/investigate/investigate.go:280)

## Investigator.logs
Warden · `internal/investigate/investigate.go:335` · go
- Called by: `Investigator.Run` (internal/investigate/investigate.go:145)
- Calls: `Lines` (internal/redact/redact.go:48)
- Ambiguous: `internal/demo/demo.go::Source.Get`??, `internal/kube/kube.go::Client.Get`??
- Libraries: fmt, net, strconv, strings

## Investigator.events
Warden · `internal/investigate/investigate.go:377` · go
- Called by: `Investigator.Run` (internal/investigate/investigate.go:145)
- Calls: `Investigator.now`, `String` (internal/redact/redact.go:22), `Truncate` (internal/redact/redact.go:34)
- Ambiguous: `internal/demo/demo.go::Source.GetJSON`??, `internal/kube/kube.go::Client.GetJSON`??
- Libraries: sort

## Investigator.applications
Warden · `internal/investigate/investigate.go:414` · go
- Called by: `Investigator.Run` (internal/investigate/investigate.go:145), `Investigator.argocd` (internal/investigate/investigate.go:431)
- Ambiguous: `internal/demo/demo.go::Source.GetJSON`??, `internal/kube/kube.go::Client.GetJSON`??
- Libraries: errors

## notInstalled.Error
Warden · `internal/investigate/investigate.go:428` · go

## Investigator.argocd
Warden · `internal/investigate/investigate.go:431` · go
- Called by: `Investigator.Run` (internal/investigate/investigate.go:145)
- Calls: `Investigator.applications`, `String` (internal/redact/redact.go:22), `Truncate` (internal/redact/redact.go:34)

## Investigator.nodes
Warden · `internal/investigate/investigate.go:462` · go
- Called by: `Investigator.Run` (internal/investigate/investigate.go:145)
- Calls: `Alert.Node` (internal/alert/alert.go:55)
- Ambiguous: `internal/demo/demo.go::Source.GetJSON`??, `internal/kube/kube.go::Client.GetJSON`??
- Libraries: strings

## Investigator.metric
Warden · `internal/investigate/investigate.go:487` · go
- Called by: `Investigator.Run` (internal/investigate/investigate.go:145)
- Calls: `Alert.Expr` (internal/alert/alert.go:72)
- Ambiguous: `internal/demo/demo.go::Source.Query`??, `internal/vm/vm.go::Client.Query`??

## Investigator.kb
Warden · `internal/investigate/investigate.go:514` · go
- Called by: `Investigator.Run` (internal/investigate/investigate.go:145)
- Calls: `Alert.Name` (internal/alert/alert.go:44)
- Guessed: `Index.Search`? (internal/kb/kb.go:111)

## Investigator.fixes
Warden · `internal/investigate/investigate.go:530` · go
- Called by: `Investigator.Run` (internal/investigate/investigate.go:145)
- Calls: `Investigator.now`, `Propose` (internal/fix/propose.go:29)
