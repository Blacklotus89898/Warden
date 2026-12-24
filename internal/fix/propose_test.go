package fix

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/Blacklotus89898/Warden/internal/kube"
)

var now = time.Date(2026, 12, 23, 15, 0, 0, 0, time.UTC)

func ceil(string) int64 { return DefaultCeilingMi }

func decode[T any](t *testing.T, js string) T {
	t.Helper()
	var v T
	if err := json.Unmarshal([]byte(js), &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func oomPod(t *testing.T, owner, limits, podLimits string) kube.Pod {
	return decode[kube.Pod](t, `{"metadata":{"name":"linkding-7d9f-abc12","namespace":"linkding","ownerReferences":[`+owner+`]},
	"spec":{"resources":{"limits":{`+podLimits+`}},"containers":[{"name":"app","resources":{"limits":{`+limits+`}}},{"name":"proxy","resources":{"limits":{"memory":"64Mi"}}}]},
	"status":{"phase":"Running","containerStatuses":[
	 {"name":"app","restartCount":3,"lastState":{"terminated":{"reason":"OOMKilled","exitCode":137}}},
	 {"name":"proxy","ready":true}]}}`)
}

const rsOwner = `{"kind":"ReplicaSet","name":"linkding-7d9f"}`

func linkdingRS(t *testing.T) kube.ReplicaSet {
	return decode[kube.ReplicaSet](t, `{"metadata":{"name":"linkding-7d9f","annotations":{"deployment.kubernetes.io/revision":"3"},
	"ownerReferences":[{"kind":"Deployment","name":"linkding"}],"creationTimestamp":"2026-12-01T00:00:00Z"},
	"spec":{"template":{"spec":{"containers":[{"name":"app","image":"linkding:1"}]}}}}`)
}

func TestProposeRaiseMemory(t *testing.T) {
	got := Propose(Input{Pods: []kube.Pod{oomPod(t, rsOwner, `"memory":"256Mi"`, ``)}, ReplicaSets: []kube.ReplicaSet{linkdingRS(t)}, Now: now, Ceiling: ceil})
	if len(got) != 1 {
		t.Fatalf("want 1 proposal, got %+v", got)
	}
	p := got[0]
	if p.Kind != RaiseMemory || p.Namespace != "linkding" || p.WorkloadKind != "Deployment" || p.Workload != "linkding" || p.Container != "app" || p.Old != "256Mi" || p.New != "384Mi" {
		t.Errorf("proposal = %+v", p)
	}
	if !strings.Contains(strings.Join(p.Facts, "\n"), "OOMKilled") {
		t.Errorf("facts must name the OOM kill: %v", p.Facts)
	}
}

func TestProposeRaiseMemoryStatefulSet(t *testing.T) {
	got := Propose(Input{Pods: []kube.Pod{oomPod(t, `{"kind":"StatefulSet","name":"db"}`, `"memory":"1Gi"`, ``)}, Now: now, Ceiling: ceil})
	if len(got) != 1 || got[0].WorkloadKind != "StatefulSet" || got[0].Workload != "db" || got[0].New != "1536Mi" {
		t.Fatalf("got %+v", got)
	}
}

func TestProposeRaiseMemorySkips(t *testing.T) {
	rs := []kube.ReplicaSet{linkdingRS(t)}
	cases := map[string]kube.Pod{
		"pod-level limit only": oomPod(t, rsOwner, ``, `"memory":"512Mi"`),
		"no limit":             oomPod(t, rsOwner, ``, ``),
		"at ceiling":           oomPod(t, rsOwner, `"memory":"2Gi"`, ``),
		"no owner":             oomPod(t, ``, `"memory":"256Mi"`, ``),
		"bad quantity":         oomPod(t, rsOwner, `"memory":"lots"`, ``),
	}
	for name, p := range cases {
		if got := Propose(Input{Pods: []kube.Pod{p}, ReplicaSets: rs, Now: now, Ceiling: ceil}); len(got) != 0 {
			t.Errorf("%s: want none, got %+v", name, got)
		}
	}
}

const digest = "sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

func petalRS(t *testing.T, name, rev, image string, created time.Time) kube.ReplicaSet {
	return decode[kube.ReplicaSet](t, `{"metadata":{"name":"`+name+`","annotations":{"deployment.kubernetes.io/revision":"`+rev+`"},
	"ownerReferences":[{"kind":"Deployment","name":"petal"}],"creationTimestamp":"`+created.Format(time.RFC3339)+`"},
	"spec":{"template":{"spec":{"containers":[{"name":"app","image":"`+image+`"},{"name":"proxy","image":"envoy:1"}]}}}}`)
}

func crashPod(t *testing.T, rs, reason string) kube.Pod {
	return decode[kube.Pod](t, `{"metadata":{"name":"`+rs+`-x1","namespace":"petal","ownerReferences":[{"kind":"ReplicaSet","name":"`+rs+`"}]},
	"spec":{"containers":[{"name":"app"},{"name":"proxy"}]},
	"status":{"phase":"Running","containerStatuses":[{"name":"app","state":{"waiting":{"reason":"`+reason+`"}}},{"name":"proxy","ready":true}]}}`)
}

func TestProposeRevertImage(t *testing.T) {
	old := "ghcr.io/x/petal:aaa@" + digest
	in := Input{
		Pods:        []kube.Pod{crashPod(t, "petal-7", "CrashLoopBackOff")},
		ReplicaSets: []kube.ReplicaSet{petalRS(t, "petal-6", "6", old, now.Add(-72*time.Hour)), petalRS(t, "petal-7", "7", "ghcr.io/x/petal:bbb", now.Add(-2*time.Hour))},
		AlertStart:  now.Add(-time.Hour), Now: now, Ceiling: ceil,
	}
	got := Propose(in)
	if len(got) != 1 {
		t.Fatalf("want 1, got %+v", got)
	}
	p := got[0]
	if p.Kind != RevertImage || p.Namespace != "petal" || p.WorkloadKind != "Deployment" || p.Workload != "petal" || p.Container != "app" || p.Old != "ghcr.io/x/petal:bbb" || p.New != old {
		t.Errorf("proposal = %+v", p)
	}
	for _, reason := range []string{"ImagePullBackOff", "ErrImagePull"} {
		in.Pods = []kube.Pod{crashPod(t, "petal-7", reason)}
		if len(Propose(in)) != 1 {
			t.Errorf("%s must propose", reason)
		}
	}
}

func TestProposeRevertImageSkips(t *testing.T) {
	r6 := petalRS(t, "petal-6", "6", "petal:aaa", now.Add(-72*time.Hour))
	r7 := petalRS(t, "petal-7", "7", "petal:bbb", now.Add(-2*time.Hour))
	pods := []kube.Pod{crashPod(t, "petal-7", "CrashLoopBackOff")}
	cases := map[string]Input{
		"two image changes in 24h": {Pods: []kube.Pod{crashPod(t, "petal-8", "CrashLoopBackOff")}, ReplicaSets: []kube.ReplicaSet{r6, petalRS(t, "petal-7", "7", "petal:bbb", now.Add(-5*time.Hour)), petalRS(t, "petal-8", "8", "petal:ccc", now.Add(-2*time.Hour))}, AlertStart: now.Add(-time.Hour)},
		"alert before rollout":     {Pods: pods, ReplicaSets: []kube.ReplicaSet{r6, r7}, AlertStart: now.Add(-3 * time.Hour)},
		"rollout 25h ago":          {Pods: pods, ReplicaSets: []kube.ReplicaSet{r6, petalRS(t, "petal-7", "7", "petal:bbb", now.Add(-25*time.Hour))}, AlertStart: now.Add(-time.Hour)},
		"no previous revision":     {Pods: pods, ReplicaSets: []kube.ReplicaSet{r7}, AlertStart: now.Add(-time.Hour)},
		"no image change":          {Pods: pods, ReplicaSets: []kube.ReplicaSet{petalRS(t, "petal-6", "6", "petal:bbb", now.Add(-72*time.Hour)), r7}, AlertStart: now.Add(-time.Hour)},
		"pods healthy":             {Pods: []kube.Pod{crashPod(t, "petal-7", "ContainerCreating")}, ReplicaSets: []kube.ReplicaSet{r6, r7}, AlertStart: now.Add(-time.Hour)},
		"statefulset pod":          {Pods: []kube.Pod{decode[kube.Pod](t, `{"metadata":{"name":"db-0","namespace":"petal","ownerReferences":[{"kind":"StatefulSet","name":"db"}]},"status":{"containerStatuses":[{"name":"app","state":{"waiting":{"reason":"CrashLoopBackOff"}}}]}}`)}, ReplicaSets: []kube.ReplicaSet{r6, r7}, AlertStart: now.Add(-time.Hour)},
	}
	for name, in := range cases {
		in.Now, in.Ceiling = now, ceil
		if got := Propose(in); len(got) != 0 {
			t.Errorf("%s: want none, got %+v", name, got)
		}
	}
}
