package investigate

import (
	"context"
	"errors"
	"fmt"
	"path"
	"sort"
	"time"

	"github.com/Blacklotus89898/Warden/internal/kube"
	"github.com/Blacklotus89898/Warden/internal/redact"
)

// Finding is one fixed rule that matched an object. It states a fact and the
// rule that produced it; the operator writes the diagnosis.
type Finding struct {
	Rule    string `json:"rule"`
	Object  string `json:"object"`
	Message string `json:"message"`
}

// Rules, in the order findings are shown.
var Rules = []string{"service-no-endpoints", "pvc-pending", "deployment-unavailable", "statefulset-not-ready", "job-failed"}

const (
	maxFindings = 10
	pvcGrace    = 5 * time.Minute
)

func finding(rule, kind, name, msg string) Finding {
	return Finding{Rule: rule, Object: kind + "/" + redact.Truncate(name, 120),
		Message: redact.Truncate(redact.String(msg), 300)}
}

func replicas(p *int32) int32 {
	if p == nil {
		return 1
	}
	return *p
}

// checkServices: a Service with a selector whose Endpoints (same name) is
// missing or has no ready address. Selectorless and ExternalName are skipped.
func checkServices(svcs []kube.Service, eps []kube.Endpoints) []Finding {
	ready := map[string]bool{}
	for _, e := range eps {
		for _, s := range e.Subsets {
			if len(s.Addresses) > 0 {
				ready[e.Metadata.Name] = true
			}
		}
	}
	var out []Finding
	for _, s := range svcs {
		if len(s.Spec.Selector) == 0 || s.Spec.Type == "ExternalName" || ready[s.Metadata.Name] {
			continue
		}
		n := s.Metadata.Name
		out = append(out, finding("service-no-endpoints", "Service", n, "Service "+n+" selects pods but has no ready endpoints"))
	}
	return out
}

// checkPVCs: a claim Pending for more than 5 minutes.
func checkPVCs(pvcs []kube.PVC, now time.Time) []Finding {
	var out []Finding
	for _, p := range pvcs {
		age := now.Sub(p.Metadata.CreationTimestamp)
		if p.Status.Phase != "Pending" || age <= pvcGrace {
			continue
		}
		n := p.Metadata.Name
		out = append(out, finding("pvc-pending", "PersistentVolumeClaim", n,
			fmt.Sprintf("PersistentVolumeClaim %s Pending for %dm", n, int(age.Minutes()))))
	}
	return out
}

// checkDeployments: a stalled rollout, or nothing available while scaled up.
func checkDeployments(ds []kube.Deployment) []Finding {
	var out []Finding
	for _, d := range ds {
		n, r := d.Metadata.Name, replicas(d.Spec.Replicas)
		if r == 0 {
			continue
		}
		stalled := false
		for _, c := range d.Status.Conditions {
			if c.Type == "Progressing" && c.Status == "False" && c.Reason == "ProgressDeadlineExceeded" {
				stalled = true
			}
		}
		switch {
		case stalled:
			out = append(out, finding("deployment-unavailable", "Deployment", n, "Deployment "+n+": rollout stalled (ProgressDeadlineExceeded)"))
		case d.Status.AvailableReplicas == 0:
			out = append(out, finding("deployment-unavailable", "Deployment", n, fmt.Sprintf("Deployment %s: 0/%d available", n, r)))
		}
	}
	return out
}

// checkStatefulSets: fewer ready replicas than asked for.
func checkStatefulSets(ss []kube.StatefulSet) []Finding {
	var out []Finding
	for _, s := range ss {
		n, r := s.Metadata.Name, replicas(s.Spec.Replicas)
		if r > 0 && s.Status.ReadyReplicas < r {
			out = append(out, finding("statefulset-not-ready", "StatefulSet", n, fmt.Sprintf("StatefulSet %s: %d/%d ready", n, s.Status.ReadyReplicas, r)))
		}
	}
	return out
}

// checkJobs: a Job that failed since since.
func checkJobs(jobs []kube.Job, since time.Time) []Finding {
	var out []Finding
	for _, j := range jobs {
		if c, ok := failed(j); ok && c.LastTransitionTime.After(since) {
			n := j.Metadata.Name
			out = append(out, finding("job-failed", "Job", n, "Job "+n+" failed: "+c.Reason))
		}
	}
	return out
}

// ordered sorts by rule order, then object, and keeps max.
func ordered(fs []Finding, max int) ([]Finding, int) {
	rank := map[string]int{}
	for i, r := range Rules {
		rank[r] = i
	}
	sort.SliceStable(fs, func(i, j int) bool {
		if fs[i].Rule != fs[j].Rule {
			return rank[fs[i].Rule] < rank[fs[j].Rule]
		}
		return fs[i].Object < fs[j].Object
	})
	if len(fs) <= max {
		return fs, 0
	}
	return fs[:max], len(fs) - max
}

// checks runs the rules on the namespace. A list that fails skips only its
// own rules. got holds the lists the changes step fetched (nil if failed).
func (iv *Investigator) checks(ctx context.Context, b *Bundle, got nsLists) error {
	jobs := got.jobs
	var errs []error
	// Errors name the list, not the path: the redactor hides long paths.
	get := func(p string, out any) bool {
		if err := iv.Kube.GetJSON(ctx, p, nil, out); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", path.Base(p), err))
			return false
		}
		return true
	}
	core, apps := "/api/v1/namespaces/"+b.Namespace, "/apis/apps/v1/namespaces/"+b.Namespace
	var fs []Finding
	var svcs kube.List[kube.Service]
	var eps kube.List[kube.Endpoints]
	if get(core+"/services", &svcs) && get(core+"/endpoints", &eps) {
		fs = append(fs, checkServices(svcs.Items, eps.Items)...)
	}
	var pvcs kube.List[kube.PVC]
	if get(core+"/persistentvolumeclaims", &pvcs) {
		fs = append(fs, checkPVCs(pvcs.Items, iv.now())...)
	}
	if got.deps == nil {
		var ds kube.List[kube.Deployment]
		if get(apps+"/deployments", &ds) {
			got.deps = &ds
		}
	}
	if got.deps != nil {
		fs = append(fs, checkDeployments(got.deps.Items)...)
	}
	var ss kube.List[kube.StatefulSet]
	if get(apps+"/statefulsets", &ss) {
		fs = append(fs, checkStatefulSets(ss.Items)...)
	}
	if jobs == nil {
		var jl kube.List[kube.Job]
		if get("/apis/batch/v1/namespaces/"+b.Namespace+"/jobs", &jl) {
			jobs = &jl
		}
	}
	if jobs != nil {
		fs = append(fs, checkJobs(jobs.Items, iv.now().Add(-changesWindow))...)
	}
	b.Findings, b.FindingsMore = ordered(fs, maxFindings)
	return errors.Join(errs...)
}
