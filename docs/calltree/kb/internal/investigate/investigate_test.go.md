---
generated_by: calltree
---
# Warden · internal/investigate/investigate_test.go

## fakeKube.Get
Warden · `internal/investigate/investigate_test.go:24` · go
- Tests: `TestGetRefusesOutsideTheCatalogueWithoutARequest`?? (internal/kube/kube_test.go:35), `TestGetReportsHTTPErrorsBriefly`?? (internal/kube/kube_test.go:71), `TestGetSendsAGetWithTheTokenAndQuery`?? (internal/kube/kube_test.go:49), `TestKubeClientRefusesBeforeTheNetwork`?? (boundary_test.go:56), `TestKumaReadsOnlyThePublicStatusPage`?? (boundary_test.go:87), `TestQueryRangeDropsBadPoints`?? (internal/vm/vm_test.go:56), `TestSendPublishesJSONWithButtons`?? (internal/notify/notify_test.go:11), `fakeKube.GetJSON` (internal/investigate/investigate_test.go:33)
- Libraries: fmt

## fakeKube.GetJSON
Warden · `internal/investigate/investigate_test.go:33` · go
- Calls: `fakeKube.Get`
- Libraries: encoding

## fakeVM.Query
Warden · `internal/investigate/investigate_test.go:43` · go

## fakeKB.Search
Warden · `internal/investigate/investigate_test.go:49` · go
- Tests: `TestSearchRanksTheMatchingRunbook`?? (internal/kb/kb_test.go:9)

## harness
Warden · `internal/investigate/investigate_test.go:81` · go
- Tests: `TestBundleFromACrashLoop` (internal/investigate/investigate_test.go:101), `TestClusterWideAlertSkipsNamespaceCollectors` (internal/investigate/investigate_test.go:171), `TestCollectorFailureIsRecordedNotFatal` (internal/investigate/investigate_test.go:159), `TestFrontDoorAlertResolvesToItsNamespace` (internal/investigate/investigate_test.go:188), `TestUnknownDoorSaysSo` (internal/investigate/investigate_test.go:216)

## crashAlert
Warden · `internal/investigate/investigate_test.go:93` · go
- Tests: `TestBundleFromACrashLoop` (internal/investigate/investigate_test.go:101), `TestCollectorFailureIsRecordedNotFatal` (internal/investigate/investigate_test.go:159)
- Libraries: net

## TestBundleFromACrashLoop
Warden · `internal/investigate/investigate_test.go:101` · go
- Calls: `crashAlert`, `harness`
- Guessed: `Bundle.Digest`? (internal/investigate/digest.go:16)
- Ambiguous: `internal/investigate/investigate.go::Investigator.Run`??, `internal/server/server_test.go::fakeRunner.Run`??
- Libraries: context, strings

## TestCollectorFailureIsRecordedNotFatal
Warden · `internal/investigate/investigate_test.go:159` · go
- Calls: `crashAlert`, `harness`
- Guessed: `Bundle.Digest`? (internal/investigate/digest.go:16)
- Ambiguous: `internal/investigate/investigate.go::Investigator.Run`??, `internal/server/server_test.go::fakeRunner.Run`??
- Libraries: context, strings

## TestClusterWideAlertSkipsNamespaceCollectors
Warden · `internal/investigate/investigate_test.go:171` · go
- Calls: `harness`
- Ambiguous: `internal/investigate/investigate.go::Investigator.Run`??, `internal/server/server_test.go::fakeRunner.Run`??
- Libraries: context, strings

## TestFrontDoorAlertResolvesToItsNamespace
Warden · `internal/investigate/investigate_test.go:188` · go
- Calls: `harness`
- Guessed: `Bundle.Digest`? (internal/investigate/digest.go:16)
- Ambiguous: `internal/investigate/investigate.go::Investigator.Run`??, `internal/server/server_test.go::fakeRunner.Run`??
- Libraries: context, strings

## TestUnknownDoorSaysSo
Warden · `internal/investigate/investigate_test.go:216` · go
- Calls: `harness`
- Ambiguous: `internal/investigate/investigate.go::Investigator.Run`??, `internal/server/server_test.go::fakeRunner.Run`??
- Libraries: context, strings
