package journal

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// put inserts an event with a chosen timestamp (Append always stamps now).
func put(t *testing.T, j *Journal, ts time.Time, kind, ref string) {
	t.Helper()
	if _, err := j.db.ExecContext(bg, `INSERT INTO events (ts, kind, ref, payload) VALUES (?, ?, ?, '{}')`,
		ts.UTC().Format(time.RFC3339Nano), kind, ref); err != nil {
		t.Fatal(err)
	}
}

func kinds(t *testing.T, j *Journal) map[string]int {
	t.Helper()
	l, err := j.query(bg, `SELECT id, ts, kind, ref, payload FROM events`)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]int{}
	for _, e := range l {
		out[e.Kind+"/"+e.Ref]++
	}
	return out
}

var old = time.Now().Add(-100 * 24 * time.Hour)

func TestPruneDeletesOldRoutineEventsOnly(t *testing.T) {
	j := open(t)
	put(t, j, old, "alert.received", "inv-1")
	put(t, j, old, "investigation.finished", "inv-1")
	put(t, j, old, "alert.skipped", "")
	put(t, j, time.Now(), "alert.received", "inv-2")

	got, err := j.Prune(bg, time.Now().Add(-90*24*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if got.Events != 3 {
		t.Errorf("Prune deleted %d events, want 3", got.Events)
	}
	k := kinds(t, j)
	if k["alert.received/inv-2"] != 1 || k["alert.received/inv-1"] != 0 || k["alert.skipped/"] != 0 {
		t.Errorf("left = %v, want only the recent alert and the prune record", k)
	}
	if k[KindPruned+"/"] != 1 {
		t.Errorf("no %s record: %v", KindPruned, k)
	}
}

func TestPruneKeepsDiagnosesFixesAndTheirInvestigations(t *testing.T) {
	j := open(t)
	put(t, j, old, "alert.received", "inv-d")
	put(t, j, old, "investigation.finished", "inv-d")
	put(t, j, old, "operator.diagnosis", "inv-d")
	put(t, j, old, "investigation.finished", "inv-f")
	put(t, j, old, "fix.opened", "inv-f")
	put(t, j, old, "fix.outcome", "")
	put(t, j, old, KindPruned, "")
	put(t, j, old, "investigation.finished", "inv-x")

	got, err := j.Prune(bg, time.Now().Add(-90*24*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if got.Events != 1 {
		t.Errorf("Prune deleted %d, want 1 (only inv-x)", got.Events)
	}
	k := kinds(t, j)
	for _, want := range []string{"alert.received/inv-d", "investigation.finished/inv-d", "operator.diagnosis/inv-d",
		"investigation.finished/inv-f", "fix.opened/inv-f", "fix.outcome/"} {
		if k[want] != 1 {
			t.Errorf("%s was pruned: %v", want, k)
		}
	}
	if k["investigation.finished/inv-x"] != 0 {
		t.Errorf("inv-x kept: %v", k)
	}
}

func TestDeleteOutsidePruneStillRefused(t *testing.T) {
	j := open(t)
	put(t, j, old, "alert.received", "inv-1")
	put(t, j, old, "operator.diagnosis", "inv-2")
	for _, q := range []string{`DELETE FROM events`, `DELETE FROM events WHERE kind = 'alert.received'`} {
		if _, err := j.db.ExecContext(bg, q); err == nil || !strings.Contains(err.Error(), "append-only") {
			t.Errorf("%s: err = %v, want the append-only abort", q, err)
		}
	}
	// Even with the prune gate open, the database refuses a protected row.
	if _, err := j.db.ExecContext(bg, `INSERT INTO prune_gate (cutoff) VALUES (?)`,
		time.Now().UTC().Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	if _, err := j.db.ExecContext(bg, `DELETE FROM events WHERE kind = 'operator.diagnosis'`); err == nil {
		t.Error("deleted a diagnosis with the gate open")
	}
}

func TestPruneKeepsCountersMonotonic(t *testing.T) {
	j := open(t)
	put(t, j, old, "notify.error", "")
	put(t, j, old, "notify.error", "")
	put(t, j, time.Now(), "notify.error", "")
	before, _ := j.Counts(bg)
	if _, err := j.Prune(bg, time.Now().Add(-90*24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	after, err := j.Counts(bg)
	if err != nil {
		t.Fatal(err)
	}
	if after["notify.error"] != before["notify.error"] || after["notify.error"] != 3 {
		t.Errorf("notify.error count %d → %d, want 3 both times (counters must not drop)", before["notify.error"], after["notify.error"])
	}
}

func TestPruneSeenKeys(t *testing.T) {
	j := open(t)
	if _, err := j.db.ExecContext(bg, `INSERT INTO seen (key, ts) VALUES ('old', ?)`, old.UTC().Format(time.RFC3339)); err != nil {
		t.Fatal(err)
	}
	if err := j.Claim(bg, "new"); err != nil {
		t.Fatal(err)
	}
	got, err := j.Prune(bg, time.Now().Add(-90*24*time.Hour))
	if err != nil || got.Seen != 1 {
		t.Fatalf("Prune = %+v (%v), want 1 seen key", got, err)
	}
	if err := j.Claim(bg, "new"); !errors.Is(err, ErrSeen) {
		t.Errorf("recent key was pruned: %v", err)
	}
	if err := j.Claim(bg, "old"); err != nil {
		t.Errorf("old key still claimed: %v", err)
	}
}

func TestOpenReplacesTheOldNoDeleteTrigger(t *testing.T) {
	path := filepath.Join(t.TempDir(), "warden.db")
	j, err := Open(bg, path)
	if err != nil {
		t.Fatal(err)
	}
	// A journal created by an earlier version: the blanket no-delete trigger.
	if _, err := j.db.ExecContext(bg, `CREATE TRIGGER events_no_delete BEFORE DELETE ON events
BEGIN SELECT RAISE(ABORT, 'journal is append-only'); END;`); err != nil {
		t.Fatal(err)
	}
	put(t, j, old, "alert.received", "inv-1")
	_ = j.Close()

	j, err = Open(bg, path)
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	if got, err := j.Prune(bg, time.Now().Add(-90*24*time.Hour)); err != nil || got.Events != 1 {
		t.Errorf("Prune after upgrade = %+v (%v), want 1", got, err)
	}
}

func TestRetentionDays(t *testing.T) {
	for in, want := range map[string]int{"": 0, "0": 0, "90": 90, " 30 ": 30} {
		if got, err := RetentionDays(in); err != nil || got != want {
			t.Errorf("RetentionDays(%q) = %d, %v; want %d", in, got, err, want)
		}
	}
	for _, in := range []string{"-1", "x", "1.5"} {
		if _, err := RetentionDays(in); err == nil {
			t.Errorf("RetentionDays(%q) accepted", in)
		}
	}
}

func TestRunRetentionPrunesAtStart(t *testing.T) {
	j := open(t)
	put(t, j, old, "alert.skipped", "")
	ctx, cancel := context.WithCancel(bg)
	done := make(chan struct{})
	go func() { RunRetention(ctx, j, 90, slog.New(slog.NewTextHandler(io.Discard, nil))); close(done) }()
	deadline := time.Now().Add(5 * time.Second)
	for kinds(t, j)["alert.skipped/"] != 0 && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	cancel()
	<-done
	if kinds(t, j)["alert.skipped/"] != 0 {
		t.Error("RunRetention did not prune at start")
	}
}
