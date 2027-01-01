---
generated_by: calltree
---
# Warden · internal/journal/rotate.go

## SnapshotRotate
Warden · `internal/journal/rotate.go:28` · go
- Called by: `main` (main.go:45)
- Calls: `SnapshotFile` (internal/journal/snapshot.go:19)
- Guessed: `Alert.Name`? (internal/alert/alert.go:44)
- Tests: `TestSnapshotRotateKeepsTheNewest` (internal/journal/rotate_test.go:51), `TestSnapshotRotateNamesByUTCTime` (internal/journal/rotate_test.go:38), `TestSnapshotRotateRefuses` (internal/journal/rotate_test.go:72)
- Libraries: errors, fmt, os, path, slices, time
