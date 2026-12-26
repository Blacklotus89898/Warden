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

## s
Warden · `internal/services/services_test.go:61` · go
- Called by: `Builder.Build` (registers) (internal/services/services.go:174)
- Tests: `TestBuildCarriesProfilesURL` (registers) (internal/services/services_test.go:180), `TestBuild` (internal/services/services_test.go:88)

## TestMonitorNamespace
Warden · `internal/services/services_test.go:65` · go
- Calls: `NewResolver` (internal/door/door.go:33), `monitorNamespace` (internal/services/services.go:155)
- Libraries: testing

## TestBuild
Warden · `internal/services/services_test.go:88` · go
- Calls: `Builder.Build` (internal/services/services.go:174), `keys`, `s`
- Libraries: context, strings, testing, time

## TestBuildWithoutKuma
Warden · `internal/services/services_test.go:152` · go
- Calls: `Builder.Build` (internal/services/services.go:174)
- Libraries: context, errors, strings, testing

## TestQueriesCoverTheFourSignals
Warden · `internal/services/services_test.go:163` · go
- Libraries: strings, testing

## keys
Warden · `internal/services/services_test.go:172` · go
- Tests: `TestBuild` (internal/services/services_test.go:88)

## TestBuildCarriesProfilesURL
Warden · `internal/services/services_test.go:180` · go
- Calls: `Builder.Build` (internal/services/services.go:174)
- Registers: `s`
- Libraries: context, strings, testing
