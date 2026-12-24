---
generated_by: calltree
---
# Warden · internal/investigate/investigate_test.go

## fakeKube.Get
Warden · `internal/investigate/investigate_test.go:24` · go
- Tests: `TestQueryRangeDropsBadPoints`?? (internal/vm/vm_test.go:56), `fakeKube.GetJSON` (internal/investigate/investigate_test.go:33)
- Libraries: fmt, net

## fakeKube.GetJSON
Warden · `internal/investigate/investigate_test.go:33` · go
- Calls: `fakeKube.Get`
- Tests: `argoKube.GetJSON` (internal/investigate/argo_absent_test.go:22)
- Libraries: encoding

## fakeVM.Query
Warden · `internal/investigate/investigate_test.go:43` · go

## fakeKB.Search
Warden · `internal/investigate/investigate_test.go:49` · go

## harness
Warden · `internal/investigate/investigate_test.go:97` · go
- Tests: `TestArgoForbiddenStillErrors` (internal/investigate/argo_absent_test.go:44), `TestArgoNotInstalledIsSkipped` (internal/investigate/argo_absent_test.go:29), `TestBundleFromACrashLoop` (internal/investigate/investigate_test.go:124), `TestChecksOneListFailsOthersStillRun` (internal/investigate/checks_test.go:90), `TestClusterWideAlertSkipsNamespaceCollectors` (internal/investigate/investigate_test.go:202), `TestCollectorFailureIsRecordedNotFatal` (internal/investigate/investigate_test.go:190), `TestDeploymentsListedOncePerInvestigation` (internal/investigate/checks_test.go:120), `TestFrontDoorAlertResolvesToItsNamespace` (internal/investigate/investigate_test.go:219), `TestUnknownDoorSaysSo` (internal/investigate/investigate_test.go:247)

## crashAlert
Warden · `internal/investigate/investigate_test.go:116` · go
- Tests: `TestArgoForbiddenStillErrors` (internal/investigate/argo_absent_test.go:44), `TestArgoNotInstalledIsSkipped` (internal/investigate/argo_absent_test.go:29), `TestBundleFromACrashLoop` (internal/investigate/investigate_test.go:124), `TestChecksOneListFailsOthersStillRun` (internal/investigate/checks_test.go:90), `TestCollectorFailureIsRecordedNotFatal` (internal/investigate/investigate_test.go:190), `TestDeploymentsListedOncePerInvestigation` (internal/investigate/checks_test.go:120)
- Libraries: net

## TestBundleFromACrashLoop
Warden · `internal/investigate/investigate_test.go:124` · go
- Calls: `crashAlert`, `harness`
- Guessed: `Bundle.Digest`? (internal/investigate/digest.go:17)
- Ambiguous: `internal/investigate/investigate.go::Investigator.Run`??, `internal/server/server_test.go::fakeRunner.Run`??, `internal/server/server_test.go::fixRunner.Run`??
- Libraries: context, encoding, strings, testing

## TestCollectorFailureIsRecordedNotFatal
Warden · `internal/investigate/investigate_test.go:190` · go
- Calls: `crashAlert`, `harness`
- Guessed: `Bundle.Digest`? (internal/investigate/digest.go:17)
- Ambiguous: `internal/investigate/investigate.go::Investigator.Run`??, `internal/server/server_test.go::fakeRunner.Run`??, `internal/server/server_test.go::fixRunner.Run`??
- Libraries: context, strings, testing

## TestClusterWideAlertSkipsNamespaceCollectors
Warden · `internal/investigate/investigate_test.go:202` · go
- Calls: `harness`
- Ambiguous: `internal/investigate/investigate.go::Investigator.Run`??, `internal/server/server_test.go::fakeRunner.Run`??, `internal/server/server_test.go::fixRunner.Run`??
- Libraries: context, strings, testing

## TestFrontDoorAlertResolvesToItsNamespace
Warden · `internal/investigate/investigate_test.go:219` · go
- Calls: `harness`
- Guessed: `Bundle.Digest`? (internal/investigate/digest.go:17)
- Ambiguous: `internal/investigate/investigate.go::Investigator.Run`??, `internal/server/server_test.go::fakeRunner.Run`??, `internal/server/server_test.go::fixRunner.Run`??
- Libraries: context, strings, testing

## TestUnknownDoorSaysSo
Warden · `internal/investigate/investigate_test.go:247` · go
- Calls: `harness`
- Ambiguous: `internal/investigate/investigate.go::Investigator.Run`??, `internal/server/server_test.go::fakeRunner.Run`??, `internal/server/server_test.go::fixRunner.Run`??
- Libraries: context, strings, testing
