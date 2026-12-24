package fixer

import (
	"context"
	"errors"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Blacklotus89898/Warden/internal/fix"
	"github.com/Blacklotus89898/Warden/internal/gh"
	"github.com/Blacklotus89898/Warden/internal/journal"
)

const manifest = `apiVersion: apps/v1
kind: Deployment
metadata:
  name: linkding
spec:
  template:
    spec:
      containers:
        - name: app
          image: linkding:1
          resources:
            limits:
              memory: 256Mi
`

type fakeGH struct {
	mu       sync.Mutex
	calls    []string
	files    map[string]string
	labels   map[int][]string
	putErr   error
	labelErr error
	nextPR   int
	prStates map[int]gh.PRState
	branches []string
}

func newGH(rules string) *fakeGH {
	f := &fakeGH{files: map[string]string{"services/linkding/deployment.yaml": manifest, "services/petal/deployment.yaml": "kind: Deployment\nmetadata:\n  name: other\n"},
		labels: map[int][]string{}, nextPR: 10, prStates: map[int]gh.PRState{}}
	if rules != "" {
		f.files["services/warden/fix-rules.yaml"] = rules
	}
	return f
}

func (f *fakeGH) rec(s string) { f.mu.Lock(); f.calls = append(f.calls, s); f.mu.Unlock() }

func (f *fakeGH) Tree(_ context.Context, ref string) ([]string, error) {
	f.rec("tree " + ref)
	var out []string
	for p := range f.files {
		out = append(out, p)
	}
	return out, nil
}
func (f *fakeGH) File(_ context.Context, path, ref string) ([]byte, string, error) {
	f.rec("file " + path)
	c, ok := f.files[path]
	if !ok {
		return nil, "", errors.New("github: 404 Not Found")
	}
	return []byte(c), "sha-" + path, nil
}
func (f *fakeGH) Ref(_ context.Context, b string) (string, error) {
	f.rec("ref " + b)
	return "c0", nil
}
func (f *fakeGH) CreateBranch(_ context.Context, name, sha string) error {
	f.rec("branch " + name)
	f.branches = append(f.branches, name)
	return nil
}
func (f *fakeGH) PutFile(_ context.Context, branch, path string, content []byte, sha, msg string) error {
	f.rec("put " + branch + " " + path)
	if f.putErr != nil {
		return f.putErr
	}
	if !strings.Contains(string(content), "memory: ") {
		return errors.New("unexpected content")
	}
	return nil
}
func (f *fakeGH) OpenPR(_ context.Context, head, base, title, body string) (int, string, error) {
	f.rec("pr " + base)
	f.nextPR++
	return f.nextPR, "https://github.com/x/pull/" + itoa(f.nextPR), nil
}
func (f *fakeGH) AddLabels(_ context.Context, n int, labels ...string) error {
	f.rec("labels " + strings.Join(labels, ","))
	if f.labelErr != nil {
		return f.labelErr
	}
	f.labels[n] = append(f.labels[n], labels...)
	return nil
}
func (f *fakeGH) Comment(_ context.Context, n int, body string) error { f.rec("comment"); return nil }
func (f *fakeGH) PR(_ context.Context, n int) (gh.PRState, error) {
	f.rec("getpr")
	return f.prStates[n], nil
}

func itoa(n int) string { return strconv.Itoa(n) }

func (f *fakeGH) count(prefix string) int {
	n := 0
	for _, c := range f.calls {
		if strings.HasPrefix(c, prefix) {
			n++
		}
	}
	return n
}

type clock struct{ t time.Time }

func (c *clock) now() time.Time { return c.t }

func setup(t *testing.T, g *fakeGH) (*Fixer, *journal.Journal, *clock) {
	t.Helper()
	j, err := journal.Open(context.Background(), filepath.Join(t.TempDir(), "w.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { j.Close() })
	c := &clock{time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)}
	return &Fixer{GH: g, J: j, Send: true, On: true, DailyCap: 5, Base: "main", Folders: []string{"services/"},
		RulesPath: "services/warden/fix-rules.yaml", Now: c.now, Link: func(id string) string { return "https://warden.lab.home/console#/inv/" + id }}, j, c
}

func mem() fix.Proposal {
	return fix.Proposal{Kind: fix.RaiseMemory, Namespace: "linkding", WorkloadKind: "Deployment", Workload: "linkding", Container: "app", Old: "256Mi", New: "384Mi", Facts: []string{"pod x OOMKilled"}}
}

func handle(f *Fixer, p fix.Proposal) fix.Proposal {
	return f.Handle(context.Background(), "inv_1", []fix.Proposal{p})[0]
}

func kinds(t *testing.T, j *journal.Journal, kind string) int {
	ev, err := j.List(context.Background(), kind, 500)
	if err != nil {
		t.Fatal(err)
	}
	return len(ev)
}

func TestJournalOnlyWhenDisabled(t *testing.T) {
	for _, off := range []func(*Fixer){func(f *Fixer) { f.Send = false }, func(f *Fixer) { f.On = false }} {
		g := newGH("")
		f, j, _ := setup(t, g)
		off(f)
		if p := handle(f, mem()); p.State != fix.StateJournalOnly {
			t.Errorf("state = %s", p.State)
		}
		if len(g.calls) != 0 || kinds(t, j, KindProposed) != 1 {
			t.Errorf("calls %v, proposed %d", g.calls, kinds(t, j, KindProposed))
		}
	}
}

func TestOpensOnePR(t *testing.T) {
	g := newGH("")
	f, j, _ := setup(t, g)
	p := handle(f, mem())
	if p.State != fix.StateOpen || p.PR != 11 || p.File != "services/linkding/deployment.yaml" || p.PreApproved {
		t.Fatalf("proposal = %+v", p)
	}
	if len(g.branches) != 1 || !strings.HasPrefix(g.branches[0], "warden/raise-memory/linkding/linkding-") {
		t.Errorf("branches = %v", g.branches)
	}
	for _, c := range g.calls {
		if strings.HasPrefix(c, "put main ") {
			t.Fatal("must never commit to main")
		}
	}
	if g.count("labels warden") != 1 || g.count("labels warden,warden:pre-approved") != 0 {
		t.Errorf("labels = %v", g.labels)
	}
	if kinds(t, j, KindOpened) != 1 {
		t.Error("fix.opened not journalled")
	}
}

func TestTextOnlyWhenNoManifest(t *testing.T) {
	g := newGH("")
	f, _, _ := setup(t, g)
	p := mem()
	p.Workload = "nowhere"
	if got := handle(f, p); got.State != fix.StateTextOnly || got.Note == "" {
		t.Errorf("got %+v", got)
	}
	if g.count("pr ") != 0 {
		t.Error("no PR without a manifest")
	}
}

func TestUnsafeNameTextOnly(t *testing.T) {
	g := newGH("")
	f, _, _ := setup(t, g)
	p := mem()
	p.Workload = "../../x"
	if got := handle(f, p); got.State != fix.StateTextOnly || len(g.calls) != 0 {
		t.Errorf("got %+v calls %v", got, g.calls)
	}
}

func TestPreApprovedLabel(t *testing.T) {
	g := newGH("enabled: true\nrules:\n  - fix: raise-memory\n    namespaces: [linkding]\n")
	f, _, _ := setup(t, g)
	p := handle(f, mem())
	if p.State != fix.StatePreApproved || !p.PreApproved || g.count("labels warden,warden:pre-approved") != 1 {
		t.Errorf("got %+v labels %v", p, g.labels)
	}
}

func TestRuleCeilingLowersTheRaise(t *testing.T) {
	g := newGH("enabled: true\nrules:\n  - fix: raise-memory\n    namespaces: [linkding]\n    ceiling: 320Mi\n")
	f, _, _ := setup(t, g)
	p := handle(f, mem())
	if p.PreApproved || p.New != "384Mi" || !strings.Contains(p.Note, "ceiling") {
		t.Errorf("above the rule ceiling the PR waits for a person: %+v", p)
	}
}

func TestDedupStormCommentsHourly(t *testing.T) {
	g := newGH("")
	f, j, c := setup(t, g)
	for i := 0; i < 5; i++ {
		p := handle(f, mem())
		if p.PR != 11 {
			t.Fatalf("run %d: pr %d", i, p.PR)
		}
		c.t = c.t.Add(5 * time.Minute)
	}
	if g.count("pr ") != 1 || g.count("comment") != 1 || kinds(t, j, KindSkipped) != 3 {
		t.Errorf("prs %d comments %d skipped %d", g.count("pr "), g.count("comment"), kinds(t, j, KindSkipped))
	}
	c.t = c.t.Add(time.Hour)
	handle(f, mem())
	if g.count("comment") != 2 {
		t.Error("an hour later it may comment again")
	}
}

func setOutcome(t *testing.T, f *Fixer, g *fakeGH, c *clock, st gh.PRState) {
	g.prStates[11] = st
	f.Poll(context.Background())
}

func TestClosedBlocks7Days(t *testing.T) {
	g := newGH("")
	f, _, c := setup(t, g)
	handle(f, mem())
	setOutcome(t, f, g, c, gh.PRState{State: "closed", ClosedAt: c.t})
	c.t = c.t.Add(6 * 24 * time.Hour)
	if p := handle(f, mem()); p.State != fix.StateBlocked {
		t.Errorf("6 days later: %+v", p)
	}
	c.t = c.t.Add(2 * 24 * time.Hour)
	if p := handle(f, mem()); p.State != fix.StateOpen || p.PR != 12 {
		t.Errorf("8 days later: %+v", p)
	}
}

func TestPreApprovedOncePerDayAndAlertBack(t *testing.T) {
	g := newGH("enabled: true\nrules:\n  - fix: raise-memory\n    namespaces: [linkding]\n")
	f, _, c := setup(t, g)
	handle(f, mem())
	setOutcome(t, f, g, c, gh.PRState{State: "closed", Merged: true, MergedBy: "github-actions[bot]", Labels: []string{"warden", "warden:pre-approved"}, ClosedAt: c.t})
	c.t = c.t.Add(3 * time.Hour)
	g.files["services/linkding/deployment.yaml"] = strings.Replace(manifest, "256Mi", "384Mi", 1)
	p := mem()
	p.Old, p.New = "384Mi", "576Mi"
	got := handle(f, p)
	if got.PreApproved || !strings.HasPrefix(got.Note, "needs a person") || got.State != fix.StateOpen {
		t.Errorf("got %+v", got)
	}
}

func TestDailyCap(t *testing.T) {
	g := newGH("")
	f, j, _ := setup(t, g)
	f.DailyCap = 1
	handle(f, mem())
	g.files["services/paste/deployment.yaml"] = strings.Replace(manifest, "linkding", "paste", 1)
	p := mem()
	p.Namespace, p.Workload = "paste", "paste"
	if got := handle(f, p); got.State != fix.StateBlocked || !strings.Contains(got.Note, "cap") {
		t.Errorf("got %+v", got)
	}
	ev, _ := j.List(context.Background(), KindSkipped, 10)
	if len(ev) != 1 || !strings.Contains(string(ev[0].Payload), "cap") {
		t.Errorf("skipped = %v", ev)
	}
}

func TestBadRulesFailClosed(t *testing.T) {
	g := newGH("enabled: true\nper_day: 1\n")
	f, _, _ := setup(t, g)
	p := handle(f, mem())
	if p.PreApproved || p.State != fix.StateOpen || !strings.Contains(p.Note, "per_day") {
		t.Errorf("got %+v", p)
	}
}

func TestGitHubErrorFailsSoft(t *testing.T) {
	g := newGH("")
	g.putErr = errors.New("github: PUT /repos/x/contents/y: 500 boom")
	f, j, _ := setup(t, g)
	p := handle(f, mem())
	if p.State != fix.StateError || !strings.Contains(p.Note, "500") {
		t.Errorf("got %+v", p)
	}
	if kinds(t, j, KindOpened) != 0 {
		t.Error("nothing opened")
	}
}

func TestPollOutcomes(t *testing.T) {
	cases := []struct {
		st   gh.PRState
		want string
	}{
		{gh.PRState{State: "closed", Merged: true, MergedBy: "github-actions[bot]", Labels: []string{"warden", "warden:pre-approved"}}, fix.StateMergedByRule},
		{gh.PRState{State: "closed", Merged: true, MergedBy: "alice", Labels: []string{"warden"}}, fix.StateMergedByPerson},
		{gh.PRState{State: "closed"}, fix.StateClosed},
	}
	for _, c := range cases {
		g := newGH("")
		f, j, ck := setup(t, g)
		handle(f, mem())
		c.st.ClosedAt = ck.t
		setOutcome(t, f, g, ck, c.st)
		ev, _ := j.List(context.Background(), KindOutcome, 5)
		if len(ev) != 1 || !strings.Contains(string(ev[0].Payload), `"state":"`+c.want+`"`) {
			t.Errorf("want %s, got %v", c.want, ev)
		}
		f.Poll(context.Background()) // an outcome is recorded once
		if kinds(t, j, KindOutcome) != 1 {
			t.Error("outcome journalled twice")
		}
	}
	g := newGH("")
	f, j, _ := setup(t, g)
	handle(f, mem())
	g.prStates[11] = gh.PRState{State: "open"}
	f.Poll(context.Background())
	if kinds(t, j, KindOutcome) != 0 {
		t.Error("an open PR has no outcome")
	}
}

// Review fix 1: a PR whose labels failed is still tracked, so dedup and the
// cap hold; it is not pre-approved (the workflow keys on the label).
func TestLabelFailureStillTracksPR(t *testing.T) {
	g := newGH("enabled: true\nrules:\n  - fix: raise-memory\n    namespaces: [linkding]\n")
	g.labelErr = errors.New("github: POST labels: 403 Forbidden")
	f, j, c := setup(t, g)
	got := handle(f, mem())
	if got.State != fix.StateOpen || got.PR != 11 || got.PreApproved || !strings.Contains(got.Note, "label") {
		t.Errorf("got %+v", got)
	}
	if kinds(t, j, KindOpened) != 1 {
		t.Error("the opened PR must be journalled")
	}
	c.t = c.t.Add(2 * time.Hour)
	if again := handle(f, mem()); again.PR != 11 {
		t.Errorf("second alert opened another PR: %+v", again)
	}
}

// Review fix 1: failed attempts count toward the daily cap, so a broken
// GitHub can't leave a branch per alert all day.
func TestFailedAttemptsCountTowardCap(t *testing.T) {
	g := newGH("")
	g.putErr = errors.New("github: PUT contents: 500 boom")
	f, _, c := setup(t, g)
	f.DailyCap = 2
	for i := 0; i < 4; i++ {
		handle(f, mem())
		c.t = c.t.Add(time.Minute)
	}
	branches := 0
	for _, call := range g.calls {
		if strings.HasPrefix(call, "branch ") {
			branches++
		}
	}
	if branches != 2 {
		t.Errorf("%d branches created, want 2 (cap)", branches)
	}
}

// Review fix 3: a pre-approved PR merged by anyone counts for the 24h gap.
func TestPreApprovedMergedByAnyoneCountsForGap(t *testing.T) {
	g := newGH("enabled: true\nrules:\n  - fix: raise-memory\n    namespaces: [linkding]\n")
	f, _, c := setup(t, g)
	handle(f, mem())
	setOutcome(t, f, g, c, gh.PRState{State: "closed", Merged: true, MergedBy: "warden-merge-app[bot]", Labels: []string{"warden", "warden:pre-approved"}, ClosedAt: c.t})
	c.t = c.t.Add(3 * time.Hour)
	g.files["services/linkding/deployment.yaml"] = strings.Replace(manifest, "256Mi", "384Mi", 1)
	p := mem()
	p.Old, p.New = "384Mi", "576Mi"
	if got := handle(f, p); got.PreApproved || !strings.HasPrefix(got.Note, "needs a person") {
		t.Errorf("got %+v", got)
	}
}

// flakyJournal fails Append for one kind, or every List.
type flakyJournal struct {
	*journal.Journal
	failAppend string
	failList   bool
}

func (f *flakyJournal) Append(ctx context.Context, kind, ref string, payload any) (*journal.Event, error) {
	if kind == f.failAppend {
		return nil, errors.New("disk full")
	}
	return f.Journal.Append(ctx, kind, ref, payload)
}

func (f *flakyJournal) List(ctx context.Context, kind string, limit int) ([]journal.Event, error) {
	if f.failList {
		return nil, errors.New("disk I/O error")
	}
	return f.Journal.List(ctx, kind, limit)
}

func writes(g *fakeGH) int {
	n := 0
	for _, c := range g.calls {
		if strings.HasPrefix(c, "branch ") || strings.HasPrefix(c, "put ") || strings.HasPrefix(c, "pr ") || c == "comment" {
			n++
		}
	}
	return n
}

// Codex P1: a journal that can't be read means no GitHub writes.
func TestUnreadableJournalFailsClosed(t *testing.T) {
	g := newGH("")
	f, j, _ := setup(t, g)
	f.J = &flakyJournal{Journal: j, failList: true}
	if p := handle(f, mem()); p.State != fix.StateError || writes(g) != 0 {
		t.Errorf("got %+v, %d writes", p, writes(g))
	}
}

// Codex P1: a PR the journal could not record stops further PRs.
func TestUnrecordedPRHaltsFixer(t *testing.T) {
	g := newGH("")
	f, j, c := setup(t, g)
	f.J = &flakyJournal{Journal: j, failAppend: KindOpened}
	if p := handle(f, mem()); p.PR != 11 || !strings.Contains(p.Note, "journal") {
		t.Errorf("first: %+v", p)
	}
	c.t = c.t.Add(2 * time.Hour)
	before := writes(g)
	if p := handle(f, mem()); p.State != fix.StateError || writes(g) != before {
		t.Errorf("after the lost record: %+v, %d new writes", p, writes(g)-before)
	}
}

// Codex P2: one pre-approved PR per workload at a time, whatever the kind.
func TestOnePreApprovedPerWorkload(t *testing.T) {
	g := newGH("enabled: true\nrules:\n  - fix: raise-memory\n    namespaces: [linkding]\n  - fix: revert-image\n    namespaces: [linkding]\n")
	g.files["services/linkding/deployment.yaml"] = manifest
	f, _, _ := setup(t, g)
	rev := fix.Proposal{Kind: fix.RevertImage, Namespace: "linkding", WorkloadKind: "Deployment", Workload: "linkding", Container: "app",
		Old: imageIn(manifest), New: "ghcr.io/sissbruecker/linkding:1.0.0", Facts: []string{"f"}}
	got := f.Handle(context.Background(), "inv_1", []fix.Proposal{mem(), rev})
	if !got[0].PreApproved || got[1].PreApproved || !strings.Contains(got[1].Note, "needs a person") {
		t.Errorf("got %+v", got)
	}
}

func imageIn(m string) string {
	for _, l := range strings.Split(m, "\n") {
		if s := strings.TrimSpace(l); strings.HasPrefix(s, "image: ") {
			return strings.TrimPrefix(s, "image: ")
		}
	}
	return ""
}
