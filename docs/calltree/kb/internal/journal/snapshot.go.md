---
generated_by: calltree
---
# Warden · internal/journal/snapshot.go

## SnapshotFile
Warden · `internal/journal/snapshot.go:19` · go
- Called by: `SnapshotRotate` (internal/journal/rotate.go:28), `main` (main.go:44)
- Calls: `checkCopy`, `readOnlyURI`
- Tests: `TestSnapshotFileCopiesALiveJournal` (internal/journal/snapshot_test.go:10), `TestSnapshotFileRefuses` (internal/journal/snapshot_test.go:47)
- Libraries: database, errors, fmt, os, strings

## readOnlyURI
Warden · `internal/journal/snapshot.go:49` · go
- Called by: `SnapshotFile` (internal/journal/snapshot.go:19), `checkCopy` (internal/journal/snapshot.go:59)
- Libraries: path

## checkCopy
Warden · `internal/journal/snapshot.go:59` · go
- Called by: `SnapshotFile` (internal/journal/snapshot.go:19)
- Calls: `readOnlyURI`
- Libraries: database, fmt
