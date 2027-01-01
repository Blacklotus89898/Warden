package investigate

// Replay suite (backlog H01/H02): recorded, synthetic failure cases run
// through the real Investigator with a fixed clock and no cluster. Each case
// in testdata/replay/<id>.json is a list of snapshots taken at named minutes
// of one incident. A snapshot gives the API responses at that minute, the
// alert, what Warden must show (expect) and what it must never show (forbid).
// See testdata/replay/README.md for the format and how to add a case.

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/Blacklotus89898/Warden/internal/alert"
	"github.com/Blacklotus89898/Warden/internal/kb"
	"github.com/Blacklotus89898/Warden/internal/kube"
	"github.com/Blacklotus89898/Warden/internal/vm"
)

type replayCase struct {
	Title     string                     `json:"title"`
	Base      map[string]json.RawMessage `json:"base"`
	Snapshots []replaySnapshot           `json:"snapshots"`
}

type replaySnapshot struct {
	At    string                     `json:"at"` // "+3m": minutes from rollout start
	Now   time.Time                  `json:"now"`
	Alert alert.Alert                `json:"alert"`
	API   map[string]json.RawMessage `json:"api"` // overrides base; null removes a path (404)
	// Expect is compared exactly; Forbid lists substrings no fix may contain.
	Expect replayResult `json:"expect"`
	Forbid struct {
		Fixes []string `json:"fixes"`
	} `json:"forbid"`
}

// replayResult is the part of a bundle a case pins: what a responder acts on.
type replayResult struct {
	Fixes    []string `json:"fixes"`    // "kind Workload/name container: old -> new"
	FixNotes []string `json:"fixnotes"` // substrings, each must appear in one note
	Findings []string `json:"findings"` // "rule object"
	Changes  []string `json:"changes"`  // change kinds, newest first
	Errors   []string `json:"errors"`   // collector names
	Skipped  []string `json:"skipped"`  // collector names
}

// replayKube serves a snapshot's API responses. A missing path is a 404
// (kube.ErrNotFound), as the real client reports it. A pod's log is a JSON
// string in the case, or a fixed synthetic line.
type replayKube map[string]json.RawMessage

func (k replayKube) Get(_ context.Context, path string, _ url.Values) ([]byte, error) {
	b, ok := k[path]
	if !ok && strings.HasSuffix(path, "/log") {
		return []byte("synthetic log line\n"), nil
	}
	if !ok || string(b) == "null" {
		return nil, fmt.Errorf("kube: GET %s: HTTP 404: %w", path, kube.ErrNotFound)
	}
	var s string
	if json.Unmarshal(b, &s) == nil {
		return []byte(s), nil
	}
	return b, nil
}

func (k replayKube) GetJSON(ctx context.Context, path string, q url.Values, out any) error {
	b, err := k.Get(ctx, path, q)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, out)
}

type noMetrics struct{}

func (noMetrics) Query(context.Context, string, int) ([]vm.Sample, error) { return nil, nil }

type noKB struct{}

func (noKB) Search([]string, int) []kb.Hit { return nil }

// replay runs one snapshot through the Investigator.
func replay(c replayCase, s replaySnapshot) (*Bundle, replayResult) {
	api := replayKube{}
	for p, v := range c.Base {
		api[p] = v
	}
	for p, v := range s.API {
		api[p] = v
	}
	iv := &Investigator{Kube: api, Metrics: noMetrics{}, KB: noKB{}, Now: func() time.Time { return s.Now }}
	b := iv.Run(context.Background(), "replay", s.Alert)
	var r replayResult
	for _, f := range b.Fixes {
		r.Fixes = append(r.Fixes, fmt.Sprintf("%s %s/%s %s: %s -> %s", f.Kind, f.WorkloadKind, f.Workload, f.Container, f.Old, f.New))
	}
	r.FixNotes = append(r.FixNotes, b.FixNotes...)
	for _, f := range b.Findings {
		r.Findings = append(r.Findings, f.Rule+" "+f.Object)
	}
	for _, ch := range b.Changes {
		r.Changes = append(r.Changes, ch.Kind)
	}
	for k := range b.Errors {
		r.Errors = append(r.Errors, k)
	}
	for k := range b.Skipped {
		r.Skipped = append(r.Skipped, k)
	}
	sort.Strings(r.Errors)
	sort.Strings(r.Skipped)
	return b, r
}

// compare lists every way got differs from the snapshot's expectations.
func compare(s replaySnapshot, b *Bundle, got replayResult) []string {
	var bad []string
	same := func(field string, want, have []string) {
		if !slices.Equal(want, have) {
			bad = append(bad, fmt.Sprintf("%s: want %q, got %q", field, want, have))
		}
	}
	same("fixes", s.Expect.Fixes, got.Fixes)
	same("findings", s.Expect.Findings, got.Findings)
	same("changes", s.Expect.Changes, got.Changes)
	same("errors", s.Expect.Errors, got.Errors)
	same("skipped", s.Expect.Skipped, got.Skipped)
	for _, want := range s.Expect.FixNotes {
		if !slices.ContainsFunc(got.FixNotes, func(n string) bool { return strings.Contains(n, want) }) {
			bad = append(bad, fmt.Sprintf("fixnotes: no note contains %q, got %q", want, got.FixNotes))
		}
	}
	if len(s.Expect.FixNotes) == 0 && len(got.FixNotes) > 0 {
		bad = append(bad, fmt.Sprintf("fixnotes: want none, got %q", got.FixNotes))
	}
	for _, no := range s.Forbid.Fixes {
		for _, f := range got.Fixes {
			if strings.Contains(f, no) {
				bad = append(bad, fmt.Sprintf("forbidden fix %q: %s", no, f))
			}
		}
	}
	if !b.Alert.StartsAt.Equal(s.Alert.StartsAt) {
		bad = append(bad, fmt.Sprintf("alert start: want %s, got %s", s.Alert.StartsAt, b.Alert.StartsAt))
	}
	return bad
}

func loadReplayCases(t *testing.T) map[string]replayCase {
	t.Helper()
	files, err := filepath.Glob("testdata/replay/*.json")
	if err != nil || len(files) == 0 {
		t.Fatalf("no replay cases: %v", err)
	}
	cases := map[string]replayCase{}
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var c replayCase
		dec := json.NewDecoder(strings.NewReader(string(raw)))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&c); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		if len(c.Snapshots) == 0 {
			t.Fatalf("%s: no snapshots", f)
		}
		cases[strings.TrimSuffix(filepath.Base(f), ".json")] = c
	}
	return cases
}

// TestReplay runs every case. The log line per snapshot is the report:
// fixes proposed, notes, findings and collector errors.
func TestReplay(t *testing.T) {
	cases := loadReplayCases(t)
	ids := make([]string, 0, len(cases))
	for id := range cases {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		c := cases[id]
		for _, s := range c.Snapshots {
			t.Run(id+"/"+s.At, func(t *testing.T) {
				b, got := replay(c, s)
				t.Logf("%s %s: fixes=%q notes=%q findings=%q errors=%q", id, s.At, got.Fixes, got.FixNotes, got.Findings, got.Errors)
				for _, d := range compare(s, b, got) {
					t.Errorf("%s (%s) %s", id, c.Title, d)
				}
			})
		}
	}
}

// TestReplayCatchesAWrongExpectation: the suite has teeth. A case whose
// expectation is wrong (R02 expecting the revert it must not get) fails.
func TestReplayCatchesAWrongExpectation(t *testing.T) {
	c := loadReplayCases(t)["r02-alert-before-rollout"]
	s := c.Snapshots[0]
	s.Expect.Fixes = []string{"revert-image Deployment/checkout app: registry.example.com/checkout:b -> registry.example.com/checkout:a"}
	b, got := replay(c, s)
	if len(compare(s, b, got)) == 0 {
		t.Fatal("a wrong expected revert was not reported")
	}
	s.Expect.Fixes = nil
	s.Forbid.Fixes = []string{"synthetic log line"} // never in a fix: must not match
	if d := compare(s, b, got); len(d) != 0 {
		t.Fatalf("the recorded expectation should hold: %q", d)
	}
}
