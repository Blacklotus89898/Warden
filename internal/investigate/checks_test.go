package investigate

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/Blacklotus89898/Warden/internal/kube"
)

func objects(fs []Finding) []string {
	var out []string
	for _, f := range fs {
		out = append(out, f.Rule+" "+f.Object)
	}
	return out
}

func TestServiceNoEndpoints(t *testing.T) {
	svcs := decode[kube.Service](t, `
	 {"metadata":{"name":"empty"},"spec":{"selector":{"app":"a"}}},
	 {"metadata":{"name":"missing"},"spec":{"selector":{"app":"b"}}},
	 {"metadata":{"name":"headless"},"spec":{"clusterIP":"None","selector":{"app":"c"}}},
	 {"metadata":{"name":"manual"},"spec":{}},
	 {"metadata":{"name":"ext"},"spec":{"type":"ExternalName","selector":{"app":"d"}}},
	 {"metadata":{"name":"ok"},"spec":{"selector":{"app":"e"}}}`)
	eps := decode[kube.Endpoints](t, `
	 {"metadata":{"name":"empty"},"subsets":[]},
	 {"metadata":{"name":"headless"},"subsets":[{"notReadyAddresses":[{"ip":"10.0.0.9"}]}]},
	 {"metadata":{"name":"ok"},"subsets":[{"addresses":[{"ip":"10.0.0.1"}]}]}`)
	got := checkServices(svcs, eps)
	want := "service-no-endpoints Service/empty|service-no-endpoints Service/headless|service-no-endpoints Service/missing"
	if g := strings.Join(objects(orderOnly(got)), "|"); g != want {
		t.Fatalf("got %s", g)
	}
	if got[0].Message != "Service "+strings.TrimPrefix(got[0].Object, "Service/")+" selects pods but has no ready endpoints" {
		t.Errorf("message %q", got[0].Message)
	}
}

func orderOnly(fs []Finding) []Finding { out, _ := ordered(fs, 100); return out }

func TestPVCPending(t *testing.T) {
	p := decode[kube.PVC](t, `
	 {"metadata":{"name":"new","creationTimestamp":"`+ts(3*time.Minute)+`"},"status":{"phase":"Pending"}},
	 {"metadata":{"name":"data","creationTimestamp":"`+ts(12*time.Minute)+`"},"status":{"phase":"Pending"}},
	 {"metadata":{"name":"bound","creationTimestamp":"`+ts(day)+`"},"status":{"phase":"Bound"}}`)
	got := checkPVCs(p, now)
	if len(got) != 1 || got[0].Message != "PersistentVolumeClaim data Pending for 12m" || got[0].Object != "PersistentVolumeClaim/data" {
		t.Fatalf("got %+v", got)
	}
}

func TestDeploymentUnavailable(t *testing.T) {
	d := decode[kube.Deployment](t, `
	 {"metadata":{"name":"zero"},"spec":{"replicas":0},"status":{}},
	 {"metadata":{"name":"petal"},"spec":{"replicas":2},"status":{"availableReplicas":0}},
	 {"metadata":{"name":"stuck"},"spec":{"replicas":2},"status":{"availableReplicas":0,
	   "conditions":[{"type":"Progressing","status":"False","reason":"ProgressDeadlineExceeded"}]}},
	 {"metadata":{"name":"half"},"spec":{"replicas":2},"status":{"availableReplicas":1}}`)
	got := orderOnly(checkDeployments(d))
	if len(got) != 2 || got[0].Message != "Deployment petal: 0/2 available" ||
		got[1].Message != "Deployment stuck: rollout stalled (ProgressDeadlineExceeded)" {
		t.Fatalf("got %+v", got)
	}
}

func TestStatefulSetNotReady(t *testing.T) {
	s := decode[kube.StatefulSet](t, `
	 {"metadata":{"name":"db"},"spec":{"replicas":3},"status":{"readyReplicas":1}},
	 {"metadata":{"name":"off"},"spec":{"replicas":0},"status":{}}`)
	got := checkStatefulSets(s)
	if len(got) != 1 || got[0].Message != "StatefulSet db: 1/3 ready" {
		t.Fatalf("got %+v", got)
	}
}

func TestJobFailed(t *testing.T) {
	j := decode[kube.Job](t, `
	 {"metadata":{"name":"recent"},"status":{"conditions":[{"type":"Failed","status":"True","reason":"BackoffLimitExceeded","lastTransitionTime":"`+ts(2*time.Hour)+`"}]}},
	 {"metadata":{"name":"old"},"status":{"conditions":[{"type":"Failed","status":"True","reason":"DeadlineExceeded","lastTransitionTime":"`+ts(2*day)+`"}]}}`)
	got := checkJobs(j, now.Add(-day))
	if len(got) != 1 || got[0].Message != "Job recent failed: BackoffLimitExceeded" || got[0].Rule != "job-failed" {
		t.Fatalf("got %+v", got)
	}
}

func TestChecksOneListFailsOthersStillRun(t *testing.T) {
	iv, k, _ := harness()
	delete(k.resp, "/apis/apps/v1/namespaces/petal/statefulsets")
	k.resp["/apis/apps/v1/namespaces/petal/deployments"] = `{"items":[{"metadata":{"name":"petal"},"spec":{"replicas":2},"status":{"availableReplicas":0}}]}`
	b := iv.Run(context.Background(), "inv_c", crashAlert())
	if len(b.Findings) != 1 || b.Findings[0].Message != "Deployment petal: 0/2 available" {
		t.Fatalf("findings = %+v", b.Findings)
	}
	if !strings.Contains(b.Errors["checks"], "statefulsets") {
		t.Errorf("errors = %v", b.Errors)
	}
}

func TestFindingsOrderAndCap(t *testing.T) {
	var fs []Finding
	for i := 0; i < 4; i++ {
		fs = append(fs, Finding{Rule: "job-failed", Object: fmt.Sprintf("Job/j%d", i)},
			Finding{Rule: "pvc-pending", Object: fmt.Sprintf("PersistentVolumeClaim/p%d", 3-i)},
			Finding{Rule: "service-no-endpoints", Object: fmt.Sprintf("Service/s%d", i)})
	}
	got, more := ordered(fs, 10)
	if len(got) != 10 || more != 2 {
		t.Fatalf("len %d more %d", len(got), more)
	}
	o := objects(got)
	if o[0] != "service-no-endpoints Service/s0" || o[4] != "pvc-pending PersistentVolumeClaim/p0" || o[8] != "job-failed Job/j0" {
		t.Fatalf("order %v", o)
	}
}

func TestDeploymentsListedOncePerInvestigation(t *testing.T) {
	iv, k, _ := harness()
	iv.Run(context.Background(), "inv_once", crashAlert())
	n := 0
	for _, p := range k.got {
		if strings.HasPrefix(p, "/apis/apps/v1/namespaces/petal/deployments?") {
			n++
		}
	}
	if n != 1 {
		t.Errorf("deployments listed %d times, want once (changes shares it with checks)", n)
	}
}
