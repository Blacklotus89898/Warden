---
generated_by: calltree
---
# Warden · internal/journal/retention.go

## Journal.Prune
Warden · `internal/journal/retention.go:30` · go
- Called by: `RunRetention` (internal/journal/retention.go:80)
- Calls: `Journal.Append` (internal/journal/journal.go:91)
- Tests: `TestOpenReplacesTheOldNoDeleteTrigger`? (internal/journal/retention_test.go:148), `TestPruneDeletesOldRoutineEventsOnly`? (internal/journal/retention_test.go:38), `TestPruneKeepsCountersMonotonic`? (internal/journal/retention_test.go:110), `TestPruneKeepsDiagnosesFixesAndTheirInvestigations`? (internal/journal/retention_test.go:61), `TestPruneSeenKeys`? (internal/journal/retention_test.go:128)
- Libraries: database, time

## RetentionDays
Warden · `internal/journal/retention.go:66` · go
- Called by: `main` (main.go:45)
- Tests: `TestRetentionDays` (internal/journal/retention_test.go:172)
- Libraries: fmt, strconv, strings

## RunRetention
Warden · `internal/journal/retention.go:80` · go
- Called by: `main` (main.go:45)
- Calls: `Journal.Prune`
- Tests: `TestRunRetentionPrunesAtStart` (internal/journal/retention_test.go:185)
- Libraries: context, log, time
