// Package fixer turns fix proposals into pull requests under Warden's safety
// rules (Homelab ADR 0011 amendment 2026-12-23 (2)). The journal is its state:
// every event carries the fixer's own time, so the rules are testable.
package fixer

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/Blacklotus89898/Warden/internal/fix"
	"github.com/Blacklotus89898/Warden/internal/gh"
	"github.com/Blacklotus89898/Warden/internal/journal"
	"github.com/Blacklotus89898/Warden/internal/redact"
)

// Journal kinds.
const (
	KindProposed  = "fix.proposed"
	KindOpened    = "fix.opened"
	KindCommented = "fix.commented"
	KindOutcome   = "fix.outcome"
	KindSkipped   = "fix.skipped"
	// KindFailed is an attempt that reached GitHub and failed before a PR
	// existed; it counts toward the daily cap like an opened PR.
	KindFailed = "fix.failed"
)

// Labels on Warden's PRs; the Homelab workflow acts on LabelPreApproved.
const (
	Label            = "warden"
	LabelPreApproved = "warden:pre-approved"
	// MergeBot merges a PR whose auto-merge the workflow turned on.
	MergeBot = "github-actions[bot]"
)

// Timing rules.
const (
	BlockAfterClose = 7 * 24 * time.Hour
	PreApprovedGap  = 24 * time.Hour
	CommentGap      = time.Hour
)

// GitHub is the gh.Client method set the fixer uses.
type GitHub interface {
	Tree(ctx context.Context, ref string) ([]string, error)
	File(ctx context.Context, path, ref string) ([]byte, string, error)
	Ref(ctx context.Context, branch string) (string, error)
	CreateBranch(ctx context.Context, name, sha string) error
	PutFile(ctx context.Context, branch, path string, content []byte, sha, msg string) error
	OpenPR(ctx context.Context, head, base, title, body string) (int, string, error)
	AddLabels(ctx context.Context, n int, labels ...string) error
	Comment(ctx context.Context, n int, body string) error
	PR(ctx context.Context, n int) (gh.PRState, error)
}

// Journal is the fixer's only state store (*journal.Journal).
type Journal interface {
	Append(ctx context.Context, kind, ref string, payload any) (*journal.Event, error)
	List(ctx context.Context, kind string, limit int) ([]journal.Event, error)
}

// Fixer opens fix PRs.
type Fixer struct {
	GH        GitHub
	J         Journal
	Send      bool // WARDEN_ENABLED: false = journal only
	On        bool // WARDEN_FIX_ENABLED
	DailyCap  int  // PRs per UTC day (default 5)
	Base      string
	Folders   []string // e.g. services/; only <folder><namespace>/ is searched
	RulesPath string
	Now       func() time.Time
	Link      func(id string) string // the investigation's page

	halted atomic.Bool // a PR the journal could not record: no more PRs
}

type opened struct {
	At          time.Time `json:"at"`
	Key         string    `json:"key"`
	Workload    string    `json:"workload"` // namespace/name
	PR          int       `json:"pr"`
	URL         string    `json:"url"`
	Branch      string    `json:"branch"`
	PreApproved bool      `json:"pre_approved"`
	Kind        fix.Kind  `json:"kind"`
	Container   string    `json:"container"`
	Old         string    `json:"old"`
	New         string    `json:"new"`
}

type outcome struct {
	At       time.Time `json:"at"`
	PR       int       `json:"pr"`
	State    string    `json:"state"`
	MergedBy string    `json:"merged_by,omitempty"`
}

type commented struct {
	At time.Time `json:"at"`
	PR int       `json:"pr"`
}

type state struct {
	opened    []opened // newest first
	outcomes  map[int]outcome
	comments  map[int]time.Time
	openToday int
}

func (f *Fixer) now() time.Time {
	if f.Now != nil {
		return f.Now().UTC()
	}
	return time.Now().UTC()
}

func list[T any](ctx context.Context, j Journal, kind string, errp *error) []T {
	ev, err := j.List(ctx, kind, 500)
	if err != nil {
		*errp = err
		return nil
	}
	out := make([]T, 0, len(ev))
	for _, e := range ev {
		var v T
		if json.Unmarshal(e.Payload, &v) == nil {
			out = append(out, v)
		}
	}
	return out
}

// load reads the fixer's state from the journal. An error means the state is
// unknown: callers make no GitHub writes on it.
func (f *Fixer) load(ctx context.Context) (state, error) {
	var err error
	s := state{outcomes: map[int]outcome{}, comments: map[int]time.Time{}}
	s.opened = list[opened](ctx, f.J, KindOpened, &err)
	for _, o := range list[outcome](ctx, f.J, KindOutcome, &err) {
		if _, ok := s.outcomes[o.PR]; !ok {
			s.outcomes[o.PR] = o
		}
	}
	for _, c := range list[commented](ctx, f.J, KindCommented, &err) {
		if c.At.After(s.comments[c.PR]) {
			s.comments[c.PR] = c.At
		}
	}
	y, m, d := f.now().Date()
	today := func(t time.Time) bool { ty, tm, td := t.Date(); return ty == y && tm == m && td == d }
	for _, o := range s.opened {
		if today(o.At) {
			s.openToday++
		}
	}
	for _, a := range list[commented](ctx, f.J, KindFailed, &err) { // {at}: the same shape
		if today(a.At) {
			s.openToday++
		}
	}
	return s, err
}

var (
	dnsLabel = regexp.MustCompile(`^[a-z0-9]([-a-z0-9]{0,61}[a-z0-9])?$`)
	dnsName  = regexp.MustCompile(`^[a-z0-9]([-a-z0-9.]{0,251}[a-z0-9])?$`)
)

// Handle applies the safety rules to each proposal and opens what passes.
// It never fails the investigation: a problem becomes the proposal's state.
func (f *Fixer) Handle(ctx context.Context, id string, ps []fix.Proposal) []fix.Proposal {
	out := make([]fix.Proposal, len(ps))
	for i, p := range ps {
		p = f.one(ctx, id, p)
		p.Note = redact.Truncate(redact.String(p.Note), 300)
		out[i] = p
		_, _ = f.J.Append(ctx, KindProposed, id, map[string]any{"at": f.now(), "proposal": p})
	}
	return out
}

func (f *Fixer) one(ctx context.Context, id string, p fix.Proposal) fix.Proposal {
	if !dnsLabel.MatchString(p.Namespace) || !dnsName.MatchString(p.Workload) || !dnsLabel.MatchString(p.Container) {
		p.State, p.Note = fix.StateTextOnly, "name not safe for a branch or path"
		return p
	}
	if !f.Send || !f.On {
		p.State = fix.StateJournalOnly
		return p
	}
	now := f.now()
	if f.halted.Load() {
		p.State, p.Note = fix.StateError, "fix PRs stopped: the journal could not record a PR; fix the journal and restart Warden"
		return p
	}
	st, err := f.load(ctx)
	if err != nil {
		p.State, p.Note = fix.StateError, "journal not readable, no PR opened: "+err.Error()
		return p
	}
	workload := p.Namespace + "/" + p.Workload
	// An open PR for the same fix: point it at this alert instead of a second PR.
	for _, o := range st.opened {
		if o.Key != p.Key() {
			continue
		}
		oc, done := st.outcomes[o.PR]
		if !done {
			p.PR, p.PRURL, p.PreApproved, p.File = o.PR, o.URL, o.PreApproved, ""
			p.State = fix.StateOpen
			if o.PreApproved {
				p.State = fix.StatePreApproved
			}
			if now.Sub(st.comments[o.PR]) < CommentGap {
				f.skip(ctx, id, p, "comment on PR #"+strconv.Itoa(o.PR)+" within the hour")
				return p
			}
			if err := f.GH.Comment(ctx, o.PR, "The alert fired again: "+f.link(id)); err != nil {
				p.Note = err.Error()
				return p
			}
			_, _ = f.J.Append(ctx, KindCommented, id, commented{At: now, PR: o.PR})
			return p
		}
		if oc.State == fix.StateClosed && now.Sub(oc.At) < BlockAfterClose {
			p.State = fix.StateBlocked
			p.Note = fmt.Sprintf("PR #%d for this fix was closed without merging on %s; not proposed again for 7 days", o.PR, oc.At.Format("2006-01-02"))
			return p
		}
		break // the newest PR for this fix decides
	}
	cap := f.DailyCap
	if cap <= 0 {
		cap = 5
	}
	if st.openToday >= cap {
		p.State, p.Note = fix.StateBlocked, fmt.Sprintf("daily cap of %d fix PRs reached", cap)
		f.skip(ctx, id, p, p.Note)
		return p
	}
	file, src, sha, err := f.manifest(ctx, p)
	if err != nil {
		p.State, p.Note = fix.StateTextOnly, err.Error()+": apply by hand"
		return p
	}
	p.File = file
	// Pre-approval.
	var notes []string
	rb, _, rerr := f.GH.File(ctx, f.RulesPath, f.Base)
	var rules fix.Rules
	if rerr == nil {
		rules, rerr = fix.ParseRules(rb)
	}
	if rerr != nil && !strings.Contains(rerr.Error(), "404") {
		notes = append(notes, "rules file not used: "+rerr.Error())
	}
	if rule, ok := rules.Match(p.Kind, p.Namespace); ok && rerr == nil {
		p.PreApproved = true
		if back := recentRuleMerge(st, workload, now); !back.IsZero() {
			p.PreApproved = false
			notes = append(notes, "needs a person: a pre-approved fix for this workload merged at "+back.Format("2006-01-02 15:04 MST")+" and the alert is back")
		} else if pr := openPreApproved(st, workload); pr > 0 {
			p.PreApproved = false
			notes = append(notes, fmt.Sprintf("needs a person: pre-approved PR #%d for this workload is still open", pr))
		} else if p.Kind == fix.RaiseMemory {
			if n, err := fix.ParseMi(p.New); err != nil || n > rule.CeilingMi(fix.DefaultCeilingMi) {
				p.PreApproved = false
				notes = append(notes, "needs a person: "+p.New+" is above the rule's ceiling "+fix.FormatMi(rule.CeilingMi(fix.DefaultCeilingMi)))
			}
		}
	}
	p.Note = strings.Join(notes, "; ")
	edited, err := fix.Edit(src, p)
	if err != nil {
		p.State, p.PreApproved, p.Note = fix.StateTextOnly, false, err.Error()+": apply by hand"
		return p
	}
	branch := fmt.Sprintf("warden/%s/%s/%s-%d", p.Kind, p.Namespace, p.Workload, now.Unix())
	if branch == f.Base {
		p.State, p.Note = fix.StateError, "refusing to commit to the base branch"
		return p
	}
	n, url, err := f.open(ctx, id, p, branch, file, edited, sha)
	if err != nil && n == 0 {
		if _, jerr := f.J.Append(ctx, KindFailed, id, map[string]any{"at": now, "key": p.Key(), "branch": branch}); jerr != nil {
			f.halted.Store(true) // the cap can no longer count this attempt
		}
		p.State, p.PreApproved = fix.StateError, false
		p.Note = strings.TrimPrefix(strings.Join(append(notes, err.Error()), "; "), "; ")
		return p
	}
	if err != nil { // the PR exists but its labels failed: track it, a person decides
		p.PreApproved = false
		p.Note = strings.TrimPrefix(strings.Join(append(notes, "labels not set, so not pre-approved: "+err.Error()), "; "), "; ")
	}
	p.PR, p.PRURL, p.State = n, url, fix.StateOpen
	if p.PreApproved {
		p.State = fix.StatePreApproved
	}
	if _, jerr := f.J.Append(ctx, KindOpened, id, opened{At: now, Key: p.Key(), Workload: workload, PR: n, URL: url, Branch: branch,
		PreApproved: p.PreApproved, Kind: p.Kind, Container: p.Container, Old: p.Old, New: p.New}); jerr != nil {
		// Dedup and the cap live in the journal: without this record they
		// would not see the PR, so open no more until a restart.
		f.halted.Store(true)
		p.Note = strings.TrimPrefix(p.Note+"; the journal could not record this PR, fix PRs stopped: "+jerr.Error(), "; ")
	}
	return p
}

// openPreApproved is an open pre-approved PR for the workload: one at a time,
// so two kinds can't both merge by rule within the 24h gap.
func openPreApproved(st state, workload string) int {
	for _, o := range st.opened {
		if _, done := st.outcomes[o.PR]; !done && o.PreApproved && o.Workload == workload {
			return o.PR
		}
	}
	return 0
}

func recentRuleMerge(st state, workload string, now time.Time) time.Time {
	for _, o := range st.opened {
		if o.Workload != workload {
			continue
		}
		// A pre-approved PR counts however it was merged: the gap must not
		// depend on which identity turned on auto-merge.
		oc, ok := st.outcomes[o.PR]
		merged := oc.State == fix.StateMergedByRule || (o.PreApproved && oc.State == fix.StateMergedByPerson)
		if ok && merged && now.Sub(oc.At) < PreApprovedGap {
			return oc.At
		}
	}
	return time.Time{}
}

func (f *Fixer) skip(ctx context.Context, id string, p fix.Proposal, reason string) {
	_, _ = f.J.Append(ctx, KindSkipped, id, map[string]any{"at": f.now(), "key": p.Key(), "reason": reason})
}

func (f *Fixer) link(id string) string {
	if f.Link == nil {
		return id
	}
	return f.Link(id)
}

// manifest finds the one file defining the workload, searching only
// <folder><namespace>/ (a manifest elsewhere is not found: text-only).
func (f *Fixer) manifest(ctx context.Context, p fix.Proposal) (string, []byte, string, error) {
	paths, err := f.GH.Tree(ctx, f.Base)
	if err != nil {
		return "", nil, "", err
	}
	files := map[string][]byte{}
	shas := map[string]string{}
	for _, path := range paths {
		if !strings.HasSuffix(path, ".yaml") && !strings.HasSuffix(path, ".yml") {
			continue
		}
		in := false
		for _, dir := range f.Folders {
			in = in || strings.HasPrefix(path, strings.TrimSuffix(dir, "/")+"/"+p.Namespace+"/")
		}
		if !in {
			continue
		}
		b, sha, err := f.GH.File(ctx, path, f.Base)
		if err != nil {
			return "", nil, "", err
		}
		files[path], shas[path] = b, sha
	}
	file, err := fix.Locate(files, p.WorkloadKind, p.Namespace, p.Workload)
	if err != nil {
		return "", nil, "", err
	}
	return file, files[file], shas[file], nil
}

func (f *Fixer) open(ctx context.Context, id string, p fix.Proposal, branch, file string, content []byte, sha string) (int, string, error) {
	head, err := f.GH.Ref(ctx, f.Base)
	if err != nil {
		return 0, "", err
	}
	if err := f.GH.CreateBranch(ctx, branch, head); err != nil {
		return 0, "", err
	}
	title := fmt.Sprintf("fix(%s): %s %s %s → %s (Warden)", p.Namespace, p.Kind, p.Workload, p.Old, p.New)
	if err := f.GH.PutFile(ctx, branch, file, content, sha, title); err != nil {
		return 0, "", err
	}
	n, url, err := f.GH.OpenPR(ctx, branch, f.Base, redact.Truncate(title, 200), f.body(id, p, file))
	if err != nil {
		return 0, "", err
	}
	labels := []string{Label}
	if p.PreApproved {
		labels = append(labels, LabelPreApproved)
	}
	if err := f.GH.AddLabels(ctx, n, labels...); err != nil {
		return n, url, err
	}
	return n, url, nil
}

func (f *Fixer) body(id string, p fix.Proposal, file string) string {
	var w strings.Builder
	fmt.Fprintf(&w, "Warden matched the **%s** rule. It names facts, not a cause: check them before merging.\n\n", p.Kind)
	fmt.Fprintf(&w, "**Change** in `%s`: %s %s, container `%s`: `%s` → `%s`\n\n", file, p.WorkloadKind, p.Workload, p.Container, p.Old, p.New)
	w.WriteString("**Facts**\n")
	for _, fact := range p.Facts {
		fmt.Fprintf(&w, "- %s\n", redact.Truncate(redact.String(fact), 300))
	}
	fmt.Fprintf(&w, "\n**Evidence:** %s\n\n", f.link(id))
	if p.PreApproved {
		w.WriteString("**Pre-approved** by a rule in `" + f.RulesPath + "`: the `warden-preapproved` workflow re-checks this PR and turns on auto-merge, which waits for the required checks.\n\n")
	} else {
		w.WriteString("**Waiting for you:** merge to apply (Argo CD syncs it), or close to say no (the same fix is then not proposed for 7 days).\n\n")
	}
	if strings.HasPrefix(file, "services/") {
		w.WriteString("If an overlay under `environments/` builds on this folder, the change reaches it too.\n\n")
	}
	if p.Kind == fix.RevertImage {
		fmt.Fprintf(&w, "Image `%s` was bad here: close any later bump that brings it back.\n\n", p.Old)
	}
	w.WriteString("**Undo:** revert this PR.\n")
	return w.String()
}

// Poll records the outcome of every Warden PR that has none yet.
func (f *Fixer) Poll(ctx context.Context) {
	if f.GH == nil || !f.Send || !f.On {
		return
	}
	st, err := f.load(ctx)
	if err != nil {
		return
	}
	for _, o := range st.opened {
		if _, done := st.outcomes[o.PR]; done {
			continue
		}
		pr, err := f.GH.PR(ctx, o.PR)
		if err != nil || pr.State != "closed" {
			continue
		}
		oc := outcome{At: pr.ClosedAt.UTC(), PR: o.PR, State: fix.StateClosed, MergedBy: pr.MergedBy}
		if oc.At.IsZero() {
			oc.At = f.now()
		}
		if pr.Merged {
			oc.State = fix.StateMergedByPerson
			if pr.MergedBy == MergeBot && slices.Contains(pr.Labels, LabelPreApproved) {
				oc.State = fix.StateMergedByRule
			}
		}
		_, _ = f.J.Append(ctx, KindOutcome, "", oc)
		st.outcomes[o.PR] = oc
	}
}
