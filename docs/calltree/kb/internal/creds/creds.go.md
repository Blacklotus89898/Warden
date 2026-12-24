---
generated_by: calltree
---
# Warden · internal/creds/creds.go

## Load
Warden · `internal/creds/creds.go:49` · go
- Called by: `main` (main.go:43)
- Calls: `Parse`
- Libraries: os

## Parse
Warden · `internal/creds/creds.go:58` · go
- Called by: `Load` (internal/creds/creds.go:49)
- Tests: `TestParseRefusesValuesAndBadDates` (internal/creds/creds_test.go:35), `TestScheduleOrdersByDueDate` (internal/creds/creds_test.go:9)
- Libraries: bytes, encoding, fmt, time

## Schedule
Warden · `internal/creds/creds.go:90` · go
- Called by: `Server.consoleRoutes` (internal/server/console.go:46), `Server.credMetrics` (internal/server/console.go:426)
- Tests: `TestScheduleOrdersByDueDate` (internal/creds/creds_test.go:9)
- Libraries: sort, time
