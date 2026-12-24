---
generated_by: calltree
---
# Warden · internal/fix/manifest.go

## documents
Warden · `internal/fix/manifest.go:16` · go
- Called by: `Check` (internal/fix/check.go:23), `Edit` (internal/fix/manifest.go:106), `Locate` (internal/fix/manifest.go:77)
- Libraries: bytes, errors, go.yaml.in/yaml/v3

## get
Warden · `internal/fix/manifest.go:36` · go
- Called by: `containerAt` (internal/fix/check.go:147), `scalar` (internal/fix/manifest.go:48), `target` (internal/fix/manifest.go:144)

## scalar
Warden · `internal/fix/manifest.go:48` · go
- Called by: `Check` (internal/fix/check.go:23), `Edit` (internal/fix/manifest.go:106), `Locate` (internal/fix/manifest.go:77), `docNamespace` (internal/fix/manifest.go:68), `target` (internal/fix/manifest.go:144)
- Calls: `get`

## folderNamespace
Warden · `internal/fix/manifest.go:60` · go
- Called by: `docNamespace` (internal/fix/manifest.go:68)
- Libraries: strings

## docNamespace
Warden · `internal/fix/manifest.go:68` · go
- Called by: `Check` (internal/fix/check.go:23), `Locate` (internal/fix/manifest.go:77)
- Calls: `folderNamespace`, `scalar`

## Locate
Warden · `internal/fix/manifest.go:77` · go
- Called by: `Fixer.manifest` (internal/fixer/fixer.go:358)
- Calls: `docNamespace`, `documents`, `scalar`
- Tests: `TestLocate` (internal/fix/manifest_test.go:84)
- Libraries: fmt, sort, strings

## Edit
Warden · `internal/fix/manifest.go:106` · go
- Called by: `Fixer.one` (internal/fixer/fixer.go:190)
- Calls: `documents`, `sameValue`, `scalar`, `splice`, `target`
- Tests: `TestEditKeepsEveryOtherByte` (internal/fix/manifest_test.go:42), `TestEditRefuses` (internal/fix/manifest_test.go:65)
- Libraries: fmt

## sameValue
Warden · `internal/fix/manifest.go:133` · go
- Called by: `Edit` (internal/fix/manifest.go:106)
- Calls: `ParseMi` (internal/fix/quantity.go:22)

## target
Warden · `internal/fix/manifest.go:144` · go
- Called by: `Edit` (internal/fix/manifest.go:106)
- Calls: `field`, `get`, `scalar`
- Libraries: errors, fmt

## field
Warden · `internal/fix/manifest.go:179` · go
- Called by: `target` (internal/fix/manifest.go:144)

## splice
Warden · `internal/fix/manifest.go:190` · go
- Called by: `Check` (internal/fix/check.go:23), `Edit` (internal/fix/manifest.go:106)
- Libraries: bytes, errors, fmt
