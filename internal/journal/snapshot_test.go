package journal

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestSnapshotFileCopiesALiveJournal(t *testing.T) {
	path := filepath.Join(t.TempDir(), "warden.db")
	j, err := Open(bg, path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = j.Close() })
	// The journal stays open, its last writes maybe still in the WAL: the job runs beside Warden.
	for _, k := range []string{"alert.received", "investigation.finished", "notify.sent"} {
		if _, err := j.Append(bg, k, "inv-1", map[string]string{"k": k}); err != nil {
			t.Fatal(err)
		}
	}

	dst := filepath.Join(t.TempDir(), "copy.db")
	n, err := SnapshotFile(bg, path, dst)
	if err != nil {
		t.Fatal(err)
	}
	if n != 3 {
		t.Errorf("events = %d, want 3", n)
	}
	c, err := Open(bg, dst)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	got, err := c.ByRef(bg, "inv-1")
	if err != nil || len(got) != 3 || got[2].Kind != "notify.sent" {
		t.Errorf("copy ByRef = %+v (%v), want the 3 events in order", got, err)
	}
	// The copy keeps the append-only triggers.
	if _, err := c.db.ExecContext(bg, `DELETE FROM events`); err == nil {
		t.Error("the copy lost the no-delete trigger")
	}
}

func TestSnapshotFileRefuses(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "missing.db")
	if _, err := SnapshotFile(bg, missing, filepath.Join(dir, "a.db")); err == nil {
		t.Error("a missing journal must be an error")
	}
	if _, err := os.Stat(missing); !errors.Is(err, os.ErrNotExist) {
		t.Error("a snapshot must not create the source")
	}

	src := filepath.Join(dir, "warden.db")
	j, err := Open(bg, src)
	if err != nil {
		t.Fatal(err)
	}
	_ = j.Close()
	taken := filepath.Join(dir, "taken.db")
	if err := os.WriteFile(taken, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := SnapshotFile(bg, src, taken); err == nil {
		t.Error("an existing destination must be an error")
	}
	if b, _ := os.ReadFile(taken); string(b) != "keep" {
		t.Error("an existing destination must be left alone")
	}

	notJournal := filepath.Join(dir, "other.db")
	if err := os.WriteFile(notJournal, []byte("not sqlite at all, just text"), 0o600); err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(dir, "b.db")
	if _, err := SnapshotFile(bg, notJournal, dst); err == nil {
		t.Error("a file that is not a journal must be an error")
	}
	if _, err := os.Stat(dst); !errors.Is(err, os.ErrNotExist) {
		t.Error("a failed snapshot must leave no copy behind")
	}
}
