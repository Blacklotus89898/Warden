---
generated_by: calltree
---
# Warden · internal/statusmap/statusmap_test.go

## fakeKube.GetJSON
Warden · `internal/statusmap/statusmap_test.go:26` · go
- Tests: `argoErrKube.GetJSON` (internal/statusmap/argo_absent_test.go:20)
- Libraries: encoding, sync

## fakeVM.Query
Warden · `internal/statusmap/statusmap_test.go:39` · go

## pod
Warden · `internal/statusmap/statusmap_test.go:45` · go
- Tests: `TestCrashLoopIsARootCause` (internal/statusmap/statusmap_test.go:139), `TestPendingIsStartingThenStuck` (internal/statusmap/statusmap_test.go:155), `build` (internal/statusmap/statusmap_test.go:67)
- Libraries: fmt, time

## items
Warden · `internal/statusmap/statusmap_test.go:59` · go
- Tests: `TestCrashLoopIsARootCause` (internal/statusmap/statusmap_test.go:139), `TestPendingIsStartingThenStuck` (internal/statusmap/statusmap_test.go:155), `build` (internal/statusmap/statusmap_test.go:67)
- Libraries: strings

## build
Warden · `internal/statusmap/statusmap_test.go:67` · go
- Calls: `Builder.Build` (internal/statusmap/statusmap.go:219), `items`, `pod`
- Tests: `TestAttach` (internal/statusmap/statusmap_test.go:215), `TestCrashLoopIsARootCause` (internal/statusmap/statusmap_test.go:139), `TestFrontDoorsMapToNamespaces` (internal/statusmap/statusmap_test.go:170), `TestHealthyClusterHasNoCauses` (internal/statusmap/statusmap_test.go:114), `TestNodeDownMakesItsNamespacesRedAndIsTheCause` (internal/statusmap/statusmap_test.go:96), `TestOnlyCatalogueReads` (internal/statusmap/statusmap_test.go:203), `TestPendingIsStartingThenStuck` (internal/statusmap/statusmap_test.go:155)
- Libraries: context, fmt, testing

## comp
Warden · `internal/statusmap/statusmap_test.go:89` · go
- Tests: `TestAttach` (internal/statusmap/statusmap_test.go:215), `TestCrashLoopIsARootCause` (internal/statusmap/statusmap_test.go:139), `TestFrontDoorsMapToNamespaces` (internal/statusmap/statusmap_test.go:170), `TestHealthyClusterHasNoCauses` (internal/statusmap/statusmap_test.go:114), `TestNodeDownMakesItsNamespacesRedAndIsTheCause` (internal/statusmap/statusmap_test.go:96), `TestPendingIsStartingThenStuck` (internal/statusmap/statusmap_test.go:155)

## TestNodeDownMakesItsNamespacesRedAndIsTheCause
Warden · `internal/statusmap/statusmap_test.go:96` · go
- Calls: `build`, `comp`
- Libraries: strings, testing

## TestHealthyClusterHasNoCauses
Warden · `internal/statusmap/statusmap_test.go:114` · go
- Calls: `build`, `comp`
- Libraries: testing

## TestCrashLoopIsARootCause
Warden · `internal/statusmap/statusmap_test.go:139` · go
- Calls: `build`, `comp`, `items`, `pod`
- Libraries: strings, testing

## TestPendingIsStartingThenStuck
Warden · `internal/statusmap/statusmap_test.go:155` · go
- Calls: `build`, `comp`, `items`, `pod`
- Libraries: testing

## TestFrontDoorsMapToNamespaces
Warden · `internal/statusmap/statusmap_test.go:170` · go
- Calls: `build`, `comp`
- Libraries: strings, testing

## TestOnlyCatalogueReads
Warden · `internal/statusmap/statusmap_test.go:203` · go
- Calls: `Allowed` (internal/kube/kube.go:46), `build`
- Libraries: testing

## TestAttach
Warden · `internal/statusmap/statusmap_test.go:215` · go
- Calls: `build`, `comp`
- Guessed: `Map.Attach`? (internal/statusmap/statusmap.go:526)
- Libraries: testing

## exprVM.Query
Warden · `internal/statusmap/statusmap_test.go:233` · go

## TestNodeDiskBusy
Warden · `internal/statusmap/statusmap_test.go:237` · go
- Calls: `Builder.Build` (internal/statusmap/statusmap.go:219)
- Libraries: context, fmt, strings, testing
