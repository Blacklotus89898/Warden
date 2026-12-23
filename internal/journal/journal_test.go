package journal

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var bg = context.Background()

func open(t *testing.T) *Journal {
	t.Helper()
	j, err := Open(bg, filepath.Join(t.TempDir(), "warden.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = j.Close() })
	return j
}

func TestAppendListByRefAndCounts(t *testing.T) {
	j := open(t)
	for _, e := range []struct{ kind, ref string }{
		{"alert", "inv-1"}, {"bundle", "inv-1"}, {"alert", "inv-2"}, {"skip", ""},
	} {
		if _, err := j.Append(bg, e.kind, e.ref, map[string]string{"k": e.kind}); err != nil {
			t.Fatal(err)
		}
	}

	all, err := j.List(bg, "", 0)
	if err != nil || len(all) != 4 || all[0].Kind != "skip" {
		t.Fatalf("List all = %d events (%v), want 4, newest first", len(all), err)
	}
	alerts, _ := j.List(bg, "alert", 10)
	if len(alerts) != 2 || alerts[0].Ref != "inv-2" {
		t.Errorf("List alert = %+v", alerts)
	}
	inv, _ := j.ByRef(bg, "inv-1")
	if len(inv) != 2 || inv[0].Kind != "alert" || inv[1].Kind != "bundle" {
		t.Errorf("ByRef = %+v, want alert then bundle", inv)
	}
	if string(inv[0].Payload) != `{"k":"alert"}` {
		t.Errorf("payload = %s", inv[0].Payload)
	}
	counts, err := j.Counts(bg)
	if err != nil || counts["alert"] != 2 || counts["bundle"] != 1 || counts["skip"] != 1 {
		t.Errorf("Counts = %v (%v)", counts, err)
	}
	n, err := j.CountSince(bg, "alert", time.Now().Add(-time.Minute))
	if err != nil || n != 2 {
		t.Errorf("CountSince = %d (%v), want 2", n, err)
	}
	if n, _ := j.CountSince(bg, "alert", time.Now().Add(time.Minute)); n != 0 {
		t.Errorf("CountSince(future) = %d, want 0", n)
	}
}

func TestListLimitIsBounded(t *testing.T) {
	j := open(t)
	for i := 0; i < 60; i++ {
		if _, err := j.Append(bg, "x", "", i); err != nil {
			t.Fatal(err)
		}
	}
	for _, limit := range []int{-1, 0, 501} {
		if l, _ := j.List(bg, "", limit); len(l) != 50 {
			t.Errorf("List(limit %d) = %d events, want the default 50", limit, len(l))
		}
	}
	if l, _ := j.List(bg, "", 5); len(l) != 5 {
		t.Errorf("List(5) = %d", len(l))
	}
}

func TestJournalIsAppendOnly(t *testing.T) {
	j := open(t)
	if _, err := j.Append(bg, "alert", "inv-1", nil); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{`UPDATE events SET kind = 'x'`, `DELETE FROM events`} {
		_, err := j.db.ExecContext(bg, q)
		if err == nil || !strings.Contains(err.Error(), "append-only") {
			t.Errorf("%s: err = %v, want the append-only abort", q, err)
		}
	}
	if l, _ := j.List(bg, "", 0); len(l) != 1 || l[0].Kind != "alert" {
		t.Errorf("the event changed: %+v", l)
	}
}

func TestClaimOnce(t *testing.T) {
	j := open(t)
	if err := j.Claim(bg, "fp|2026-12-23T00:00:00Z"); err != nil {
		t.Fatal(err)
	}
	if err := j.Claim(bg, "fp|2026-12-23T00:00:00Z"); !errors.Is(err, ErrSeen) {
		t.Errorf("second claim = %v, want ErrSeen", err)
	}
	if err := j.Claim(bg, "fp|2026-12-24T00:00:00Z"); err != nil {
		t.Errorf("a new firing must be claimable: %v", err)
	}
}

func TestReopenKeepsEvents(t *testing.T) {
	p := filepath.Join(t.TempDir(), "warden.db")
	j, err := Open(bg, p)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := j.Append(bg, "alert", "inv-1", nil); err != nil {
		t.Fatal(err)
	}
	if err := j.Claim(bg, "k"); err != nil {
		t.Fatal(err)
	}
	if err := j.Close(); err != nil {
		t.Fatal(err)
	}
	j = open2(t, p)
	if l, _ := j.List(bg, "", 0); len(l) != 1 {
		t.Errorf("after reopen: %d events, want 1", len(l))
	}
	if err := j.Claim(bg, "k"); !errors.Is(err, ErrSeen) {
		t.Errorf("dedup lost after reopen: %v", err)
	}
}

func open2(t *testing.T, p string) *Journal {
	t.Helper()
	j, err := Open(bg, p)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = j.Close() })
	return j
}

func TestAppendRejectsWhatJSONCannotEncode(t *testing.T) {
	j := open(t)
	if _, err := j.Append(bg, "x", "", make(chan int)); err == nil {
		t.Error("a payload JSON cannot encode must be an error")
	}
	if l, _ := j.List(bg, "", 0); len(l) != 0 {
		t.Errorf("nothing must be written: %+v", l)
	}
}

func TestOpenFailsOnABadPath(t *testing.T) {
	if _, err := Open(bg, filepath.Join(t.TempDir(), "missing", "dir", "warden.db")); err == nil {
		t.Error("a folder that does not exist must be an error")
	}
}
