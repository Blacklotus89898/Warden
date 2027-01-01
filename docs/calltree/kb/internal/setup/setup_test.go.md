---
generated_by: calltree
---
# Warden · internal/setup/setup_test.go

## fakeKube.GetJSON
Warden · `internal/setup/setup_test.go:19` · go
- Libraries: encoding

## fakeVM.Query
Warden · `internal/setup/setup_test.go:31` · go

## good
Warden · `internal/setup/setup_test.go:37` · go
- Tests: `TestAllGood` (internal/setup/setup_test.go:56), `TestExportHasNoValues` (internal/setup/setup_test.go:132), `TestRemedies` (internal/setup/setup_test.go:78)

## byName
Warden · `internal/setup/setup_test.go:45` · go
- Tests: `TestRemedies` (internal/setup/setup_test.go:78)
- Libraries: testing

## TestAllGood
Warden · `internal/setup/setup_test.go:56` · go
- Calls: `Run` (internal/setup/setup.go:89), `good`
- Libraries: context, strings, testing

## TestRemedies
Warden · `internal/setup/setup_test.go:78` · go
- Calls: `Run` (internal/setup/setup.go:89), `byName`, `good`
- Libraries: context, errors, fmt, strings, testing

## TestExportHasNoValues
Warden · `internal/setup/setup_test.go:132` · go
- Calls: `Export` (internal/setup/setup.go:293), `Run` (internal/setup/setup.go:89), `good`
- Libraries: context, encoding, errors, strings, testing
