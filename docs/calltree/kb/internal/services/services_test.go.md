---
generated_by: calltree
---
# Warden · internal/services/services_test.go

## fakeKube.GetJSON
Warden · `internal/services/services_test.go:20` · go
- Libraries: encoding, errors

## fakeVM.Query
Warden · `internal/services/services_test.go:33` · go
- Libraries: errors

## fakeKuma.Fetch
Warden · `internal/services/services_test.go:50` · go
- Tests: `TestFetch`?? (internal/kuma/kuma_test.go:23), `TestKumaReadsOnlyThePublicStatusPage`?? (boundary_test.go:87)

## s
Warden · `internal/services/services_test.go:61` · go
- Tests: `TestBuild` (internal/services/services_test.go:88)

## TestMonitorNamespace
Warden · `internal/services/services_test.go:65` · go
- Calls: `NewResolver` (internal/door/door.go:33), `monitorNamespace` (internal/services/services.go:142)

## TestBuild
Warden · `internal/services/services_test.go:88` · go
- Calls: `keys`, `s`
- Ambiguous: `internal/services/services.go::Builder.Build`??, `internal/statusmap/statusmap.go::Builder.Build`??
- Libraries: context, strings, time

## TestBuildWithoutKuma
Warden · `internal/services/services_test.go:148` · go
- Ambiguous: `internal/services/services.go::Builder.Build`??, `internal/statusmap/statusmap.go::Builder.Build`??
- Libraries: context, errors, strings

## TestQueriesCoverTheFourSignals
Warden · `internal/services/services_test.go:159` · go
- Libraries: strings

## keys
Warden · `internal/services/services_test.go:168` · go
- Tests: `TestBuild` (internal/services/services_test.go:88)
