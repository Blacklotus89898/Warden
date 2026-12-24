---
generated_by: calltree
---
# Warden · cmd/warden-fixcheck/main.go

## main
Warden · `cmd/warden-fixcheck/main.go:21` · go
- Calls: `run`
- Libraries: os

## run
Warden · `cmd/warden-fixcheck/main.go:23` · go
- Called by: `main` (cmd/warden-fixcheck/main.go:21)
- Calls: `Check` (internal/fix/check.go:23), `ParseRules` (internal/fix/rules.go:31)
- Tests: `TestRun` (cmd/warden-fixcheck/main_test.go:43)
- Libraries: flag, fmt, os
