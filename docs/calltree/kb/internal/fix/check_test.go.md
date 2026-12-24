---
generated_by: calltree
---
# Warden · internal/fix/check_test.go

## rules
Warden · `internal/fix/check_test.go:10` · go
- Calls: `ParseRules` (internal/fix/rules.go:31)
- Tests: `TestCheckShortKeyNoPanic` (internal/fix/check_test.go:51), `TestCheck` (internal/fix/check_test.go:18)
- Libraries: testing

## TestCheck
Warden · `internal/fix/check_test.go:18` · go
- Calls: `Check` (internal/fix/check.go:23), `rules`
- Libraries: strings, testing

## TestCheckShortKeyNoPanic
Warden · `internal/fix/check_test.go:51` · go
- Calls: `Check` (internal/fix/check.go:23), `rules`
- Libraries: strings, testing

## TestCheckRefusesOutsideServices
Warden · `internal/fix/check_test.go:65` · go
- Calls: `Check` (internal/fix/check.go:23)
- Libraries: strings, testing
