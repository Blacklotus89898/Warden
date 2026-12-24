---
generated_by: calltree
---
# Warden · internal/journal/snapshot_test.go

## TestSnapshotFileCopiesALiveJournal
Warden · `internal/journal/snapshot_test.go:10` · go
- Calls: `Open` (internal/journal/journal.go:55), `SnapshotFile` (internal/journal/snapshot.go:19)
- Guessed: `Journal.ByRef`? (internal/journal/journal.go:116)
- Ambiguous: `internal/fixer/fixer_test.go::flakyJournal.Append`??, `internal/journal/journal.go::Journal.Append`??
- Libraries: path, testing

## TestSnapshotFileRefuses
Warden · `internal/journal/snapshot_test.go:47` · go
- Calls: `Open` (internal/journal/journal.go:55), `SnapshotFile` (internal/journal/snapshot.go:19)
- Libraries: errors, os, path, testing
