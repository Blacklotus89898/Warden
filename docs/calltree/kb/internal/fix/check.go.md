---
generated_by: calltree
---
# Warden · internal/fix/check.go

## Check
Warden · `internal/fix/check.go:23` · go
- Called by: `run` (cmd/warden-fixcheck/main.go:23)
- Calls: `FormatMi` (internal/fix/quantity.go:50), `ParseMi` (internal/fix/quantity.go:22), `Rules.Match` (internal/fix/rules.go:52), `diff`, `docNamespace` (internal/fix/manifest.go:68), `documents` (internal/fix/manifest.go:16), `imageRepo`, `kindOf`, `scalar` (internal/fix/manifest.go:48), `splice` (internal/fix/manifest.go:190)
- Registers: `ceil` (internal/fix/propose_test.go:14)
- Guessed: `Rule.CeilingMi`? (internal/fix/rules.go:65)
- Tests: `TestCheckRefusesOutsideServices` (internal/fix/check_test.go:65), `TestCheckShortKeyNoPanic` (internal/fix/check_test.go:51), `TestCheck` (internal/fix/check_test.go:18)
- Libraries: bytes, errors, fmt, strings

## diff
Warden · `internal/fix/check.go:91` · go
- Called by: `Check` (internal/fix/check.go:23), `diff` (internal/fix/check.go:91), `revertImage` (registers) (internal/fix/propose.go:136)
- Calls: `containerAt`, `diff`
- Libraries: errors, fmt, strconv

## kindOf
Warden · `internal/fix/check.go:127` · go
- Called by: `Check` (internal/fix/check.go:23)

## containerAt
Warden · `internal/fix/check.go:147` · go
- Called by: `diff` (internal/fix/check.go:91)
- Calls: `get` (internal/fix/manifest.go:36)
- Libraries: strconv

## imageRepo
Warden · `internal/fix/check.go:163` · go
- Called by: `Check` (internal/fix/check.go:23)
- Libraries: strings
