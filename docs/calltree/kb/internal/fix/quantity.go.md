---
generated_by: calltree
---
# Warden · internal/fix/quantity.go

## ParseMi
Warden · `internal/fix/quantity.go:22` · go
- Called by: `Check` (internal/fix/check.go:23), `Fixer.one` (internal/fixer/fixer.go:190), `ParseRules` (internal/fix/rules.go:31), `Rule.CeilingMi` (internal/fix/rules.go:65), `main` (main.go:44), `raiseMemory` (internal/fix/propose.go:106), `sameValue` (internal/fix/manifest.go:133)
- Tests: `TestParseMi` (internal/fix/quantity_test.go:21)
- Libraries: fmt, math, strings

## FormatMi
Warden · `internal/fix/quantity.go:50` · go
- Called by: `Check` (internal/fix/check.go:23), `Fixer.one` (internal/fixer/fixer.go:190), `raiseMemory` (internal/fix/propose.go:106)
- Tests: `TestFormatMi` (internal/fix/quantity_test.go:34)
- Libraries: fmt

## Raised
Warden · `internal/fix/quantity.go:59` · go
- Called by: `raiseMemory` (internal/fix/propose.go:106)
- Tests: `TestRaised` (internal/fix/quantity_test.go:5)
