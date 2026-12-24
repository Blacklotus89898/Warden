---
generated_by: calltree
---
# Warden · internal/fix/manifest_test.go

## memProposal
Warden · `internal/fix/manifest_test.go:38` · go
- Tests: `TestEditKeepsEveryOtherByte` (internal/fix/manifest_test.go:42), `TestEditRefuses` (internal/fix/manifest_test.go:65)

## TestEditKeepsEveryOtherByte
Warden · `internal/fix/manifest_test.go:42` · go
- Calls: `Edit` (internal/fix/manifest.go:106), `memProposal`
- Libraries: bytes, strings, testing

## TestEditRefuses
Warden · `internal/fix/manifest_test.go:65` · go
- Calls: `Edit` (internal/fix/manifest.go:106), `memProposal`
- Libraries: strings, testing

## TestLocate
Warden · `internal/fix/manifest_test.go:84` · go
- Calls: `Locate` (internal/fix/manifest.go:77)
- Libraries: strings, testing
