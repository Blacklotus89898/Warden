package investigate

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/Blacklotus89898/Warden/internal/kube"
	"github.com/Blacklotus89898/Warden/internal/redact"
)

// ChangeLine is one entry of the "What changed" timeline.
type ChangeLine struct {
	At   time.Time `json:"at"`
	Kind string    `json:"kind"` // rollout | sync | job
	Text string    `json:"text"`
}

const (
	changesWindow = 24 * time.Hour
	maxChanges    = 10
)

func line(at time.Time, kind, text string) ChangeLine {
	return ChangeLine{At: at.UTC(), Kind: kind, Text: redact.Truncate(redact.String(text), 300)}
}

// shortImage keeps repo:tag and cuts a sha256 digest to 12 characters.
func shortImage(s string) string {
	if i := strings.Index(s, "@sha256:"); i >= 0 {
		d := s[i+len("@sha256:"):]
		if len(d) > 12 {
			d = d[:12]
		}
		return s[:i] + "@sha256:" + d
	}
	return s
}

func deploymentOwner(m kube.Meta) string {
	for _, o := range m.OwnerReferences {
		if o.Kind == "Deployment" {
			return o.Name
		}
	}
	return ""
}

// imageDiff names each container whose image differs from prev.
func imageDiff(prev, cur []kube.Container) []string {
	old := map[string]string{}
	for _, c := range prev {
		old[c.Name] = c.Image
	}
	var parts []string
	for _, c := range cur {
		if o, ok := old[c.Name]; !ok {
			parts = append(parts, c.Name+" (new) "+shortImage(c.Image))
		} else if o != c.Image {
			parts = append(parts, c.Name+" "+shortImage(o)+" → "+shortImage(c.Image))
		}
	}
	return parts
}

// progressedOnto: when the Deployment's rollout last progressed onto the
// named ReplicaSet (its Progressing condition names it), or false.
func progressedOnto(deps []kube.Deployment, owner, rs string) (time.Time, bool) {
	for _, d := range deps {
		if d.Metadata.Name != owner {
			continue
		}
		for _, c := range d.Status.Conditions {
			if c.Type == "Progressing" && strings.Contains(c.Message, `"`+rs+`"`) {
				return c.LastUpdateTime, true
			}
		}
	}
	return time.Time{}, false
}

// rollouts: one line per Deployment-owned ReplicaSet created since since,
// with the image change from the owner's previous revision. A rollback
// reuses an old ReplicaSet (new revision, old creation time): it is found
// when a lower revision is younger than the top one, timed by the
// Deployment's Progressing condition, which names the ReplicaSet. Known
// gap: a rollback older than the window followed by a scale or recovery
// inside it gets a mistimed line.
func rollouts(rs []kube.ReplicaSet, deps []kube.Deployment, since time.Time) []ChangeLine {
	type rev struct {
		n  int
		rs *kube.ReplicaSet
	}
	byOwner := map[string][]rev{}
	for i := range rs {
		owner := deploymentOwner(rs[i].Metadata)
		n, err := strconv.Atoi(rs[i].Metadata.Annotations.Revision())
		if owner == "" || err != nil {
			continue
		}
		byOwner[owner] = append(byOwner[owner], rev{n, &rs[i]})
	}
	previous := func(revs []rev, n int) *kube.ReplicaSet {
		var prev *kube.ReplicaSet
		best := -1
		for _, p := range revs {
			if p.n < n && p.n > best {
				best, prev = p.n, p.rs
			}
		}
		return prev
	}
	var out []ChangeLine
	for owner, revs := range byOwner {
		top := revs[0]
		for _, r := range revs {
			if r.n > top.n {
				top = r
			}
		}
		for _, r := range revs {
			at := r.rs.Metadata.CreationTimestamp
			if !at.After(since) {
				continue
			}
			head := fmt.Sprintf("Deployment %s rolled out revision %d", owner, r.n)
			cur := r.rs.Spec.Template.Spec.Containers
			prev := previous(revs, r.n)
			if prev == nil {
				var parts []string
				for _, c := range cur {
					parts = append(parts, c.Name+" "+shortImage(c.Image))
				}
				out = append(out, line(at, "rollout", head+" (first revision listed): "+strings.Join(parts, "; ")))
				continue
			}
			if parts := imageDiff(prev.Spec.Template.Spec.Containers, cur); len(parts) == 0 {
				out = append(out, line(at, "rollout", head+" (no image change)"))
			} else {
				out = append(out, line(at, "rollout", head+": "+strings.Join(parts, "; ")))
			}
		}
		if top.rs.Metadata.CreationTimestamp.After(since) {
			continue // already a line above
		}
		// Reuse is proven only when a lower revision was created after the
		// top one: without reuse, revisions rise with creation time. The
		// Progressing condition also moves on a scale-up or pods recovering.
		reused := false
		for _, r := range revs {
			if r.n < top.n && r.rs.Metadata.CreationTimestamp.After(top.rs.Metadata.CreationTimestamp) {
				reused = true
			}
		}
		at, ok := progressedOnto(deps, owner, top.rs.Metadata.Name)
		prev := previous(revs, top.n)
		if !reused || !ok || !at.After(since) || prev == nil {
			continue
		}
		head := fmt.Sprintf("Deployment %s rolled out revision %d (reused ReplicaSet %s", owner, top.n, top.rs.Metadata.Name)
		if parts := imageDiff(prev.Spec.Template.Spec.Containers, top.rs.Spec.Template.Spec.Containers); len(parts) == 0 {
			out = append(out, line(at, "rollout", head+", no image change)"))
		} else {
			out = append(out, line(at, "rollout", head+"): "+strings.Join(parts, "; ")))
		}
	}
	return out
}

// syncs: Argo CD history entries and a non-succeeded operation, for apps
// deploying into ns, since since.
func syncs(apps []kube.Application, ns string, since time.Time) []ChangeLine {
	var out []ChangeLine
	for _, a := range apps {
		if a.Spec.Destination.Namespace != ns {
			continue
		}
		for _, h := range a.Status.History {
			if h.DeployedAt.After(since) {
				revs := h.Revisions
				if h.Revision != "" {
					revs = []string{h.Revision}
				}
				short := make([]string, 0, len(revs))
				for _, r := range revs {
					if len(r) > 7 {
						r = r[:7]
					}
					short = append(short, r)
				}
				out = append(out, line(h.DeployedAt, "sync", "Argo CD synced "+a.Metadata.Name+" to "+strings.Join(short, ", ")))
			}
		}
		if op := a.Status.OperationState; op != nil && op.Phase != "" && op.Phase != "Succeeded" && op.StartedAt.After(since) {
			out = append(out, line(op.StartedAt, "sync", "Argo CD sync of "+a.Metadata.Name+" "+op.Phase+": "+
				redact.Truncate(redact.String(op.Message), 120)))
		}
	}
	return out
}

// jobChanges: Jobs started or failed since since.
func jobChanges(jobs []kube.Job, since time.Time) []ChangeLine {
	var out []ChangeLine
	for _, j := range jobs {
		if st := j.Status.StartTime; st != nil && st.After(since) {
			out = append(out, line(*st, "job", "Job "+j.Metadata.Name+" started"))
		}
		if c, ok := failed(j); ok && c.LastTransitionTime.After(since) {
			out = append(out, line(c.LastTransitionTime, "job", "Job "+j.Metadata.Name+" failed: "+c.Reason))
		}
	}
	return out
}

func failed(j kube.Job) (kube.Condition, bool) {
	for _, c := range j.Status.Conditions {
		if c.Type == "Failed" && c.Status == "True" {
			return c, true
		}
	}
	return kube.Condition{}, false
}

// newestFirst sorts by time (ties by text) and keeps max.
func newestFirst(lines []ChangeLine, max int) ([]ChangeLine, int) {
	sort.SliceStable(lines, func(i, j int) bool {
		if !lines[i].At.Equal(lines[j].At) {
			return lines[i].At.After(lines[j].At)
		}
		return lines[i].Text < lines[j].Text
	})
	if len(lines) <= max {
		return lines, 0
	}
	return lines[:max], len(lines) - max
}

// changes fills the timeline. apps is the list the argocd step fetched (may
// be nil). It returns the Jobs list for the checks, or nil if it failed.
// nsLists are the lists changes fetched that checks reuses (nil if failed).
type nsLists struct {
	jobs *kube.List[kube.Job]
	deps *kube.List[kube.Deployment]
	rs   *kube.List[kube.ReplicaSet]
}

func (iv *Investigator) changes(ctx context.Context, b *Bundle, apps *kube.List[kube.Application]) (nsLists, error) {
	since := iv.now().Add(-changesWindow)
	var all []ChangeLine
	var errs []error
	var got nsLists
	var dl kube.List[kube.Deployment]
	if err := iv.Kube.GetJSON(ctx, "/apis/apps/v1/namespaces/"+b.Namespace+"/deployments", nil, &dl); err != nil {
		errs = append(errs, fmt.Errorf("deployments: %w", err))
	} else {
		got.deps = &dl
	}
	var rs kube.List[kube.ReplicaSet]
	if err := iv.Kube.GetJSON(ctx, "/apis/apps/v1/namespaces/"+b.Namespace+"/replicasets", nil, &rs); err != nil {
		errs = append(errs, fmt.Errorf("replicasets: %w", err))
	} else {
		got.rs = &rs
		var deps []kube.Deployment
		if got.deps != nil {
			deps = got.deps.Items
		}
		all = append(all, rollouts(rs.Items, deps, since)...)
	}
	if apps != nil {
		all = append(all, syncs(apps.Items, b.Namespace, since)...)
	}
	var jl kube.List[kube.Job]
	if err := iv.Kube.GetJSON(ctx, "/apis/batch/v1/namespaces/"+b.Namespace+"/jobs", nil, &jl); err != nil {
		errs = append(errs, fmt.Errorf("jobs: %w", err))
	} else {
		got.jobs = &jl
		all = append(all, jobChanges(jl.Items, since)...)
	}
	b.Changes, b.ChangesMore = newestFirst(all, maxChanges)
	return got, errors.Join(errs...)
}
