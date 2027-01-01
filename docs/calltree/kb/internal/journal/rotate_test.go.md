---
generated_by: calltree
---
# Warden · internal/journal/rotate_test.go

## liveJournal
Warden · `internal/journal/rotate_test.go:11` · go
- Calls: `Open` (internal/journal/journal.go:72)
- Ambiguous: `internal/fixer/fixer_test.go::flakyJournal.Append`??, `internal/journal/journal.go::Journal.Append`??
- Tests: `TestSnapshotRotateKeepsTheNewest` (internal/journal/rotate_test.go:51), `TestSnapshotRotateNamesByUTCTime` (internal/journal/rotate_test.go:38), `TestSnapshotRotateRefuses` (internal/journal/rotate_test.go:72)
- Libraries: path, testing

## names
Warden · `internal/journal/rotate_test.go:25` · go
- Guessed: `Alert.Name`? (internal/alert/alert.go:44)
- Tests: `TestSnapshotRotateKeepsTheNewest` (internal/journal/rotate_test.go:51), `TestSnapshotRotateRefuses` (internal/journal/rotate_test.go:72)
- Libraries: os, testing

## TestSnapshotRotateNamesByUTCTime
Warden · `internal/journal/rotate_test.go:38` · go
- Calls: `SnapshotRotate` (internal/journal/rotate.go:28), `liveJournal`
- Libraries: path, testing, time

## TestSnapshotRotateKeepsTheNewest
Warden · `internal/journal/rotate_test.go:51` · go
- Calls: `SnapshotRotate` (internal/journal/rotate.go:28), `liveJournal`, `names`
- Libraries: os, path, slices, testing, time

## TestSnapshotRotateRefuses
Warden · `internal/journal/rotate_test.go:72` · go
- Calls: `SnapshotRotate` (internal/journal/rotate.go:28), `liveJournal`, `names`
- Libraries: path, testing, time
