package fix

import (
	"fmt"
	"strconv"
	"time"

	"github.com/Blacklotus89898/Warden/internal/kube"
)

// Window is how far back revert-image looks for the rollout.
const Window = 24 * time.Hour

// Input is what Investigator.Run already fetched; Propose reads nothing new.
type Input struct {
	Pods        []kube.Pod
	ReplicaSets []kube.ReplicaSet
	Deployments []kube.Deployment
	AlertStart  time.Time
	Now         time.Time
	// Ceiling is the raise-memory ceiling in MiB for a namespace.
	Ceiling func(ns string) int64
}

var failing = map[string]bool{"CrashLoopBackOff": true, "ImagePullBackOff": true, "ErrImagePull": true}

// Propose applies the fix rules to the facts. One proposal per kind,
// workload and container, in pod order.
func Propose(in Input) []Proposal {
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
	reverted := map[string]bool{} // Deployment → already judged
	for _, pod := range in.Pods {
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
		if p, ok := revertImage(in, wn); ok {
			p.Namespace, p.WorkloadKind, p.Workload = ns, wk, wn
			p.Facts = append([]string{fmt.Sprintf("pod %s is failing (%s)", pod.Metadata.Name, failReason(pod))}, p.Facts...)
			add(p)
		}
	}
	return out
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
// window, created before the alert started, changing exactly one container.
func revertImage(in Input, dep string) (Proposal, bool) {
	var revs []revision
	for _, rs := range in.ReplicaSets {
		owned := false
		for _, o := range rs.Metadata.OwnerReferences {
			owned = owned || (o.Kind == "Deployment" && o.Name == dep)
		}
		n, err := strconv.Atoi(rs.Metadata.Annotations.Revision())
		if owned && err == nil {
			revs = append(revs, revision{n, rs})
		}
	}
	prev := func(n int) *revision {
		var best *revision
		for i := range revs {
			if revs[i].n < n && (best == nil || revs[i].n > best.n) {
				best = &revs[i]
			}
		}
		return best
	}
	since := in.Now.Add(-Window)
	var changes []revision
	for _, r := range revs {
		if !r.rs.Metadata.CreationTimestamp.After(since) {
			continue
		}
		if p := prev(r.n); p != nil && len(changed(p.rs, r.rs)) > 0 {
			changes = append(changes, r)
		}
	}
	if len(changes) != 1 {
		return Proposal{}, false
	}
	top := changes[0]
	for _, r := range revs {
		if r.n > top.n {
			return Proposal{}, false // the bad rollout is no longer current
		}
	}
	at := top.rs.Metadata.CreationTimestamp
	if !in.AlertStart.After(at) {
		return Proposal{}, false
	}
	p := prev(top.n)
	diff := changed(p.rs, top.rs)
	if len(diff) != 1 {
		return Proposal{}, false
	}
	c := diff[0]
	return Proposal{Kind: RevertImage, Container: c.name, Old: c.cur, New: c.old,
		Facts: []string{
			fmt.Sprintf("Deployment %s rolled out revision %d at %s, changing container %s image", dep, top.n, at.UTC().Format("2006-01-02 15:04 MST"), c.name),
			fmt.Sprintf("the alert started after it, at %s", in.AlertStart.UTC().Format("2006-01-02 15:04 MST")),
			fmt.Sprintf("revision %d ran image %s", p.n, c.old),
		}}, true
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
