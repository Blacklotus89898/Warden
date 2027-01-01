package fix

import (
	"fmt"
	"sort"
	"strconv"
	"time"

	"github.com/Blacklotus89898/Warden/internal/kube"
)

// Window is how far back revert-image looks for the rollout.
const Window = 24 * time.Hour

// Concurrent is how close before a rollout another Deployment's image change
// makes the cause ambiguous (any time up to the alert start counts too).
const Concurrent = 15 * time.Minute

// Input is what Investigator.Run already fetched; Propose reads nothing new.
type Input struct {
	Pods        []kube.Pod
	ReplicaSets []kube.ReplicaSet
	Deployments []kube.Deployment
	// ReplicaSetsUnread: the list could not be read, so revert-image
	// cannot be judged (one note says so when a pod is failing).
	ReplicaSetsUnread bool
	AlertStart        time.Time
	Now               time.Time
	// Ceiling is the raise-memory ceiling in MiB for a namespace.
	Ceiling func(ns string) int64
}

var failing = map[string]bool{"CrashLoopBackOff": true, "ImagePullBackOff": true, "ErrImagePull": true}

// Propose applies the fix rules to the facts. One proposal per kind,
// workload and container, in pod order.
func Propose(in Input) []Proposal {
	p, _ := Explain(in)
	return p
}

// Explain is Propose plus one note per failing Deployment for which
// revert-image did not propose: the rule's condition that did not hold.
func Explain(in Input) ([]Proposal, []string) {
	rsOwner := map[string]string{} // ReplicaSet → Deployment
	for _, rs := range in.ReplicaSets {
		for _, o := range rs.Metadata.OwnerReferences {
			if o.Kind == "Deployment" {
				rsOwner[rs.Metadata.Name] = o.Name
			}
		}
	}
	workload := func(p kube.Pod) (string, string) {
		for _, o := range p.Metadata.OwnerReferences {
			switch o.Kind {
			case "StatefulSet":
				return "StatefulSet", o.Name
			case "ReplicaSet":
				if d := rsOwner[o.Name]; d != "" {
					return "Deployment", d
				}
			}
		}
		return "", ""
	}
	seen := map[string]bool{}
	var out []Proposal
	add := func(p Proposal) {
		k := p.Key() + "/" + p.Container
		if !seen[k] {
			seen[k] = true
			out = append(out, p)
		}
	}
	var notes []string
	reverted := map[string]bool{} // Deployment → already judged
	for _, pod := range in.Pods {
		if in.ReplicaSetsUnread && !reverted[""] && podFailing(pod) {
			reverted[""] = true // one note is enough
			notes = append(notes, fmt.Sprintf("revert-image: not checked for pod %s: ReplicaSets could not be read, so the rollout history is unknown", pod.Metadata.Name))
		}
		wk, wn := workload(pod)
		if wn == "" {
			continue
		}
		ns := pod.Metadata.Namespace
		for _, cs := range pod.Status.ContainerStatuses {
			for _, st := range []kube.ContainerState{cs.State, cs.LastState} {
				if st.Terminated == nil || st.Terminated.Reason != "OOMKilled" {
					continue
				}
				if p, ok := raiseMemory(pod, cs.Name, in.Ceiling(ns)); ok {
					p.Namespace, p.WorkloadKind, p.Workload = ns, wk, wn
					p.Facts = append([]string{fmt.Sprintf("pod %s container %s terminated: OOMKilled (exit %d)", pod.Metadata.Name, cs.Name, st.Terminated.ExitCode)}, p.Facts...)
					add(p)
				}
				break
			}
		}
		if wk != "Deployment" || reverted[ns+"/"+wn] || !podFailing(pod) {
			continue
		}
		reverted[ns+"/"+wn] = true
		p, why := revertImage(in, wn)
		if why != "" {
			notes = append(notes, "revert-image: "+why)
			continue
		}
		p.Namespace, p.WorkloadKind, p.Workload = ns, wk, wn
		p.Facts = append([]string{fmt.Sprintf("pod %s is failing (%s)", pod.Metadata.Name, failReason(pod))}, p.Facts...)
		add(p)
	}
	return out, notes
}

func podFailing(p kube.Pod) bool { return failReason(p) != "" }

func failReason(p kube.Pod) string {
	for _, cs := range p.Status.ContainerStatuses {
		if w := cs.State.Waiting; w != nil && failing[w.Reason] {
			return cs.Name + ": " + w.Reason
		}
	}
	return ""
}

// raiseMemory: only a container-level limit. A pod-level limit or no limit
// at all means raising this container's limit is not the fix.
func raiseMemory(p kube.Pod, container string, ceiling int64) (Proposal, bool) {
	for _, c := range p.Spec.Containers {
		if c.Name != container {
			continue
		}
		lim := c.Resources.Limits["memory"]
		if lim == "" {
			return Proposal{}, false
		}
		cur, err := ParseMi(lim)
		if err != nil {
			return Proposal{}, false
		}
		n, ok := Raised(cur, ceiling)
		if !ok {
			return Proposal{}, false
		}
		return Proposal{Kind: RaiseMemory, Container: container, Old: lim, New: FormatMi(n),
			Facts: []string{fmt.Sprintf("container memory limit %s; the rule raises it 1.5x to %s (ceiling %s)", lim, FormatMi(n), FormatMi(ceiling))}}, true
	}
	return Proposal{}, false
}

type revision struct {
	n  int
	rs kube.ReplicaSet
}

// revertImage: exactly one image-changing rollout of the Deployment in the
// window, created before the alert started, changing exactly one container,
// and no other Deployment's image change from Concurrent before it up to the
// alert start. It returns the proposal, or why there is none.
func revertImage(in Input, dep string) (Proposal, string) {
	revs := imageRollouts(in, dep)
	prev := func(n int) *revision {
		var best *revision
		for i := range revs.all {
			if revs.all[i].n < n && (best == nil || revs.all[i].n > best.n) {
				best = &revs.all[i]
			}
		}
		return best
	}
	switch len(revs.changes) {
	case 0:
		return Proposal{}, fmt.Sprintf("Deployment %s has no image change in the last %s, so there is no earlier image to go back to", dep, hours(Window))
	case 1:
	default:
		return Proposal{}, fmt.Sprintf("Deployment %s changed its image %d times in the last %s; the rule needs exactly one", dep, len(revs.changes), hours(Window))
	}
	top := revs.changes[0]
	for _, r := range revs.all {
		if r.n > top.n {
			return Proposal{}, fmt.Sprintf("Deployment %s revision %d replaced the image-changing revision %d", dep, r.n, top.n)
		}
	}
	at := top.rs.Metadata.CreationTimestamp
	if !in.AlertStart.After(at) {
		return Proposal{}, fmt.Sprintf("the alert started at %s, before Deployment %s rolled out revision %d at %s", stamp(in.AlertStart), dep, top.n, stamp(at))
	}
	p := prev(top.n)
	diff := changed(p.rs, top.rs)
	if len(diff) != 1 {
		return Proposal{}, fmt.Sprintf("Deployment %s revision %d changed %d container images at once", dep, top.n, len(diff))
	}
	for _, other := range deploymentsOf(in) {
		if other == dep {
			continue
		}
		for _, r := range imageRollouts(in, other).changes {
			t := r.rs.Metadata.CreationTimestamp
			if !t.Before(at.Add(-Concurrent)) && t.Before(in.AlertStart) {
				return Proposal{}, fmt.Sprintf("Deployment %s also changed its image at %s, close to Deployment %s's rollout (from %s before it until the alert); either could be the cause", other, stamp(t), dep, hours(Concurrent))
			}
		}
	}
	c := diff[0]
	return Proposal{Kind: RevertImage, Container: c.name, Old: c.cur, New: c.old,
		Facts: []string{
			fmt.Sprintf("Deployment %s rolled out revision %d at %s, changing container %s image", dep, top.n, stamp(at), c.name),
			fmt.Sprintf("the alert started after it, at %s", stamp(in.AlertStart)),
			fmt.Sprintf("revision %d ran image %s", p.n, c.old),
		}}, ""
}

func stamp(t time.Time) string { return t.UTC().Format("2006-01-02 15:04 MST") }

func hours(d time.Duration) string {
	if d%time.Hour == 0 {
		return fmt.Sprintf("%dh", int(d.Hours()))
	}
	return fmt.Sprintf("%dm", int(d.Minutes()))
}

type rollouts struct {
	all     []revision // every listed revision of the Deployment
	changes []revision // those in the window that changed an image
}

// imageRollouts: a Deployment's revisions, and those created in the window
// that changed an image from the revision before.
func imageRollouts(in Input, dep string) rollouts {
	var out rollouts
	for _, rs := range in.ReplicaSets {
		owned := false
		for _, o := range rs.Metadata.OwnerReferences {
			owned = owned || (o.Kind == "Deployment" && o.Name == dep)
		}
		n, err := strconv.Atoi(rs.Metadata.Annotations.Revision())
		if owned && err == nil {
			out.all = append(out.all, revision{n, rs})
		}
	}
	since := in.Now.Add(-Window)
	for _, r := range out.all {
		if !r.rs.Metadata.CreationTimestamp.After(since) {
			continue
		}
		var prev *revision
		for i := range out.all {
			if out.all[i].n < r.n && (prev == nil || out.all[i].n > prev.n) {
				prev = &out.all[i]
			}
		}
		if prev != nil && len(changed(prev.rs, r.rs)) > 0 {
			out.changes = append(out.changes, r)
		}
	}
	return out
}

// deploymentsOf: the Deployments owning a listed ReplicaSet, sorted.
func deploymentsOf(in Input) []string {
	seen := map[string]bool{}
	var out []string
	for _, rs := range in.ReplicaSets {
		for _, o := range rs.Metadata.OwnerReferences {
			if o.Kind == "Deployment" && !seen[o.Name] {
				seen[o.Name] = true
				out = append(out, o.Name)
			}
		}
	}
	sort.Strings(out)
	return out
}

type imageChange struct{ name, old, cur string }

func changed(prev, cur kube.ReplicaSet) []imageChange {
	old := map[string]string{}
	for _, c := range prev.Spec.Template.Spec.Containers {
		old[c.Name] = c.Image
	}
	var out []imageChange
	for _, c := range cur.Spec.Template.Spec.Containers {
		if o, ok := old[c.Name]; ok && o != c.Image {
			out = append(out, imageChange{c.Name, o, c.Image})
		}
	}
	return out
}
