package journal

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"time"
)

// snapshotName matches only the files SnapshotRotate writes, so rotation never
// touches anything else in the directory.
var snapshotName = regexp.MustCompile(`^warden-\d{8}T\d{6}Z\.db$`)

// Rotated is what one SnapshotRotate run did.
type Rotated struct {
	Path    string   // the new copy
	Events  int64    // events in it
	Removed []string // older copies deleted, oldest first
}

// SnapshotRotate writes a checked copy of src into dir as
// warden-<UTC time>.db, then deletes the oldest of its own copies so that
// keep remain. dir must exist. A failed copy deletes nothing.
func SnapshotRotate(ctx context.Context, src, dir string, keep int, now time.Time) (Rotated, error) {
	if keep < 1 {
		return Rotated{}, fmt.Errorf("keep %d: must be at least 1", keep)
	}
	if fi, err := os.Stat(dir); err != nil {
		return Rotated{}, err
	} else if !fi.IsDir() {
		return Rotated{}, fmt.Errorf("%s is not a directory", dir)
	}
	path := filepath.Join(dir, "warden-"+now.UTC().Format("20060102T150405Z")+".db")
	n, err := SnapshotFile(ctx, src, path)
	if err != nil {
		return Rotated{}, err
	}
	r := Rotated{Path: path, Events: n}
	es, err := os.ReadDir(dir)
	if err != nil {
		return r, err
	}
	var ours []string
	for _, e := range es {
		if e.Type().IsRegular() && snapshotName.MatchString(e.Name()) {
			ours = append(ours, e.Name())
		}
	}
	slices.Sort(ours) // the UTC timestamp sorts oldest first
	var errs []error
	for len(ours) > keep {
		p := filepath.Join(dir, ours[0])
		if err := os.Remove(p); err != nil {
			errs = append(errs, err)
		} else {
			r.Removed = append(r.Removed, p)
		}
		ours = ours[1:]
	}
	return r, errors.Join(errs...)
}
