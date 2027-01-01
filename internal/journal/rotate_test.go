package journal

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func liveJournal(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "warden.db")
	j, err := Open(bg, path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = j.Close() })
	if _, err := j.Append(bg, "alert.received", "inv-1", map[string]string{"k": "v"}); err != nil {
		t.Fatal(err)
	}
	return path
}

func names(t *testing.T, dir string) []string {
	t.Helper()
	es, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range es {
		out = append(out, e.Name())
	}
	return out
}

func TestSnapshotRotateNamesByUTCTime(t *testing.T) {
	src, dir := liveJournal(t), t.TempDir()
	now := time.Date(2027, 1, 1, 3, 57, 9, 0, time.FixedZone("EST", -5*3600))
	r, err := SnapshotRotate(bg, src, dir, 7, now)
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(dir, "warden-20270101T085709Z.db")
	if r.Path != want || r.Events != 1 || len(r.Removed) != 0 {
		t.Errorf("got %+v, want path %s, 1 event, nothing removed", r, want)
	}
}

func TestSnapshotRotateKeepsTheNewest(t *testing.T) {
	src, dir := liveJournal(t), t.TempDir()
	// Not ours: never removed, whatever their names sort as.
	for _, f := range []string{"notes.txt", "warden.db", "warden-old.db.bak", "other-20200101T000000Z.db"} {
		if err := os.WriteFile(filepath.Join(dir, f), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	day := time.Date(2027, 1, 1, 9, 0, 0, 0, time.UTC)
	for i := range 4 {
		if _, err := SnapshotRotate(bg, src, dir, 2, day.AddDate(0, 0, i)); err != nil {
			t.Fatal(err)
		}
	}
	got := names(t, dir)
	want := []string{"notes.txt", "other-20200101T000000Z.db", "warden-20270103T090000Z.db", "warden-20270104T090000Z.db", "warden-old.db.bak", "warden.db"}
	if !slices.Equal(got, want) {
		t.Errorf("dir = %v, want %v", got, want)
	}
}

func TestSnapshotRotateRefuses(t *testing.T) {
	src := liveJournal(t)
	now := time.Date(2027, 1, 1, 9, 0, 0, 0, time.UTC)
	if _, err := SnapshotRotate(bg, src, t.TempDir(), 0, now); err == nil {
		t.Error("keep 0: want an error (it would delete the copy just written)")
	}
	if _, err := SnapshotRotate(bg, src, filepath.Join(t.TempDir(), "missing"), 3, now); err == nil {
		t.Error("missing dir: want an error")
	}
	dir := t.TempDir()
	if _, err := SnapshotRotate(bg, src, dir, 3, now); err != nil {
		t.Fatal(err)
	}
	// Same second twice: SnapshotFile refuses to overwrite, and nothing is removed.
	if _, err := SnapshotRotate(bg, src, dir, 3, now); err == nil {
		t.Error("same name twice: want an error")
	}
	if n := len(names(t, dir)); n != 1 {
		t.Errorf("%d files after the refused run, want 1", n)
	}
}
