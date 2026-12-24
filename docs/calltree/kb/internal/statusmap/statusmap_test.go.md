---
generated_by: calltree
---
# Warden · internal/statusmap/statusmap_test.go

## fakeKube.GetJSON
Warden · `internal/statusmap/statusmap_test.go:26` · go
- Libraries: encoding

## fakeVM.Query
Warden · `internal/statusmap/statusmap_test.go:39` · go

## pod
Warden · `internal/statusmap/statusmap_test.go:45` · go
- Tests: `TestCrashLoopIsARootCause` (internal/statusmap/statusmap_test.go:139), `TestPendingIsStartingThenStuck` (internal/statusmap/statusmap_test.go:155), `build` (internal/statusmap/statusmap_test.go:67)
- Libraries: fmt

## items
Warden · `internal/statusmap/statusmap_test.go:59` · go
- Tests: `TestCrashLoopIsARootCause` (internal/statusmap/statusmap_test.go:139), `TestPendingIsStartingThenStuck` (internal/statusmap/statusmap_test.go:155), `build` (internal/statusmap/statusmap_test.go:67)
- Libraries: strings

## build
Warden · `internal/statusmap/statusmap_test.go:67` · go
- Calls: `items`, `pod`
- Ambiguous: `internal/services/services.go::Builder.Build`??, `internal/statusmap/statusmap.go::Builder.Build`??
- Tests: `TestAttach` (internal/statusmap/statusmap_test.go:215), `TestCrashLoopIsARootCause` (internal/statusmap/statusmap_test.go:139), `TestFrontDoorsMapToNamespaces` (internal/statusmap/statusmap_test.go:170), `TestHealthyClusterHasNoCauses` (internal/statusmap/statusmap_test.go:114), `TestNodeDownMakesItsNamespacesRedAndIsTheCause` (internal/statusmap/statusmap_test.go:96), `TestOnlyCatalogueReads` (internal/statusmap/statusmap_test.go:203), `TestPendingIsStartingThenStuck` (internal/statusmap/statusmap_test.go:155)
- Libraries: context, fmt

## comp
Warden · `internal/statusmap/statusmap_test.go:89` · go
- Tests: `TestAttach` (internal/statusmap/statusmap_test.go:215), `TestCrashLoopIsARootCause` (internal/statusmap/statusmap_test.go:139), `TestFrontDoorsMapToNamespaces` (internal/statusmap/statusmap_test.go:170), `TestHealthyClusterHasNoCauses` (internal/statusmap/statusmap_test.go:114), `TestNodeDownMakesItsNamespacesRedAndIsTheCause` (internal/statusmap/statusmap_test.go:96), `TestPendingIsStartingThenStuck` (internal/statusmap/statusmap_test.go:155)

## TestNodeDownMakesItsNamespacesRedAndIsTheCause
Warden · `internal/statusmap/statusmap_test.go:96` · go
- Calls: `build`, `comp`
- Libraries: strings

## TestHealthyClusterHasNoCauses
Warden · `internal/statusmap/statusmap_test.go:114` · go
- Calls: `build`, `comp`

## TestCrashLoopIsARootCause
Warden · `internal/statusmap/statusmap_test.go:139` · go
- Calls: `build`, `comp`, `items`, `pod`
- Libraries: strings

## TestPendingIsStartingThenStuck
Warden · `internal/statusmap/statusmap_test.go:155` · go
- Calls: `build`, `comp`, `items`, `pod`

## TestFrontDoorsMapToNamespaces
Warden · `internal/statusmap/statusmap_test.go:170` · go
- Calls: `build`, `comp`
- Libraries: strings

## TestOnlyCatalogueReads
Warden · `internal/statusmap/statusmap_test.go:203` · go
- Calls: `Allowed` (internal/kube/kube.go:39), `build`

## TestAttach
Warden · `internal/statusmap/statusmap_test.go:215` · go
- Calls: `build`, `comp`
- Guessed: `Map.Attach`? (internal/statusmap/statusmap.go:483)
