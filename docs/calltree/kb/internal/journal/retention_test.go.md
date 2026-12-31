---
generated_by: calltree
---
# Warden · internal/journal/retention_test.go

## put
Warden · `internal/journal/retention_test.go:15` · go
- Tests: `TestDeleteOutsidePruneStillRefused` (internal/journal/retention_test.go:91), `TestOpenReplacesTheOldNoDeleteTrigger` (internal/journal/retention_test.go:148), `TestPruneDeletesOldRoutineEventsOnly` (internal/journal/retention_test.go:38), `TestPruneKeepsCountersMonotonic` (internal/journal/retention_test.go:110), `TestPruneKeepsDiagnosesFixesAndTheirInvestigations` (internal/journal/retention_test.go:61), `TestRunRetentionPrunesAtStart` (internal/journal/retention_test.go:185)
- Libraries: database, testing, time

## kinds
Warden · `internal/journal/retention_test.go:23` · go
- Calls: `Journal.query` (internal/journal/journal.go:166)
- Tests: `TestPruneDeletesOldRoutineEventsOnly` (internal/journal/retention_test.go:38), `TestPruneKeepsDiagnosesFixesAndTheirInvestigations` (internal/journal/retention_test.go:61), `TestRunRetentionPrunesAtStart` (internal/journal/retention_test.go:185)
- Libraries: testing

## TestPruneDeletesOldRoutineEventsOnly
Warden · `internal/journal/retention_test.go:38` · go
- Calls: `kinds`, `open` (internal/journal/journal_test.go:14), `put`
- Guessed: `Journal.Prune`? (internal/journal/retention.go:30)
- Libraries: testing, time

## TestPruneKeepsDiagnosesFixesAndTheirInvestigations
Warden · `internal/journal/retention_test.go:61` · go
- Calls: `kinds`, `open` (internal/journal/journal_test.go:14), `put`
- Guessed: `Journal.Prune`? (internal/journal/retention.go:30)
- Libraries: testing, time

## TestDeleteOutsidePruneStillRefused
Warden · `internal/journal/retention_test.go:91` · go
- Calls: `open` (internal/journal/journal_test.go:14), `put`
- Libraries: strings, testing, time

## TestPruneKeepsCountersMonotonic
Warden · `internal/journal/retention_test.go:110` · go
- Calls: `open` (internal/journal/journal_test.go:14), `put`
- Guessed: `Journal.Counts`? (internal/journal/journal.go:146), `Journal.Prune`? (internal/journal/retention.go:30)
- Libraries: testing, time

## TestPruneSeenKeys
Warden · `internal/journal/retention_test.go:128` · go
- Calls: `open` (internal/journal/journal_test.go:14)
- Guessed: `Journal.Claim`? (internal/journal/journal.go:109), `Journal.Prune`? (internal/journal/retention.go:30)
- Libraries: errors, testing, time

## TestOpenReplacesTheOldNoDeleteTrigger
Warden · `internal/journal/retention_test.go:148` · go
- Calls: `Open` (internal/journal/journal.go:72), `put`
- Guessed: `Journal.Prune`? (internal/journal/retention.go:30)
- Libraries: path, testing, time

## TestRetentionDays
Warden · `internal/journal/retention_test.go:172` · go
- Calls: `RetentionDays` (internal/journal/retention.go:66)
- Libraries: testing

## TestRunRetentionPrunesAtStart
Warden · `internal/journal/retention_test.go:185` · go
- Calls: `RunRetention` (internal/journal/retention.go:80), `kinds`, `open` (internal/journal/journal_test.go:14), `put`
- Libraries: context, log, testing, time
