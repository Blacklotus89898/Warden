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

// rollouts: one line per Deployment-owned ReplicaSet created since since,
// with the image change from the owner's previous revision.
func rollouts(rs []kube.ReplicaSet, since time.Time) []ChangeLine {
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
	var out []ChangeLine
	for owner, revs := range byOwner {
		for _, r := range revs {
			at := r.rs.Metadata.CreationTimestamp
			if !at.After(since) {
				continue
			}
			var prev *kube.ReplicaSet
			best := -1
			for _, p := range revs {
				if p.n < r.n && p.n > best {
					best, prev = p.n, p.rs
				}
			}
			head := fmt.Sprintf("Deployment %s rolled out revision %d", owner, r.n)
			cur := r.rs.Spec.Template.Spec.Containers
			if prev == nil {
				var parts []string
				for _, c := range cur {
					parts = append(parts, c.Name+" "+shortImage(c.Image))
				}
				out = append(out, line(at, "rollout", head+" (first revision listed): "+strings.Join(parts, "; ")))
				continue
			}
			old := map[string]string{}
			for _, c := range prev.Spec.Template.Spec.Containers {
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
			if len(parts) == 0 {
				out = append(out, line(at, "rollout", head+" (no image change)"))
			} else {
				out = append(out, line(at, "rollout", head+": "+strings.Join(parts, "; ")))
			}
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
				rev := h.Revision
				if len(rev) > 7 {
					rev = rev[:7]
				}
				out = append(out, line(h.DeployedAt, "sync", "Argo CD synced "+a.Metadata.Name+" to "+rev))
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
func (iv *Investigator) changes(ctx context.Context, b *Bundle, apps *kube.List[kube.Application]) (*kube.List[kube.Job], error) {
	since := iv.now().Add(-changesWindow)
	var all []ChangeLine
	var errs []error
	var rs kube.List[kube.ReplicaSet]
	p := "/apis/apps/v1/namespaces/" + b.Namespace + "/replicasets"
	if err := iv.Kube.GetJSON(ctx, p, nil, &rs); err != nil {
		errs = append(errs, fmt.Errorf("replicasets: %w", err))
	} else {
		all = append(all, rollouts(rs.Items, since)...)
	}
	if apps != nil {
		all = append(all, syncs(apps.Items, b.Namespace, since)...)
	}
	var jobs *kube.List[kube.Job]
	p = "/apis/batch/v1/namespaces/" + b.Namespace + "/jobs"
	var jl kube.List[kube.Job]
	if err := iv.Kube.GetJSON(ctx, p, nil, &jl); err != nil {
		errs = append(errs, fmt.Errorf("jobs: %w", err))
	} else {
		jobs = &jl
		all = append(all, jobChanges(jl.Items, since)...)
	}
	b.Changes, b.ChangesMore = newestFirst(all, maxChanges)
	return jobs, errors.Join(errs...)
}
