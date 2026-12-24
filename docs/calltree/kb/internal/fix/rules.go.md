---
generated_by: calltree
---
# Warden · internal/fix/rules.go

## ParseRules
Warden · `internal/fix/rules.go:31` · go
- Called by: `Fixer.one` (internal/fixer/fixer.go:190), `run` (cmd/warden-fixcheck/main.go:23)
- Calls: `ParseMi` (internal/fix/quantity.go:22)
- Tests: `TestParseRulesStrict` (internal/fix/rules_test.go:5), `rules` (internal/fix/check_test.go:10)
- Libraries: bytes, errors, fmt, go.yaml.in/yaml/v3

## Rules.Match
Warden · `internal/fix/rules.go:52` · go
- Called by: `Check` (internal/fix/check.go:23), `Fixer.one` (internal/fixer/fixer.go:190)
- Tests: `TestParseRulesStrict`? (internal/fix/rules_test.go:5)
- Libraries: slices

## Rule.CeilingMi
Warden · `internal/fix/rules.go:65` · go
- Called by: `Check`? (internal/fix/check.go:23), `Fixer.one`? (internal/fixer/fixer.go:190)
- Calls: `ParseMi` (internal/fix/quantity.go:22)
