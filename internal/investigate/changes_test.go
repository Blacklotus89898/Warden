package investigate

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/Blacklotus89898/Warden/internal/kube"
)

func ts(d time.Duration) string { return now.Add(-d).Format(time.RFC3339) }

func decode[T any](t *testing.T, raw string) []T {
	t.Helper()
	var l kube.List[T]
	if err := json.Unmarshal([]byte(`{"items":[`+raw+`]}`), &l); err != nil {
		t.Fatal(err)
	}
	return l.Items
}

func rsJSON(name, owner, rev, image string, age time.Duration) string {
	own := ""
	if owner != "" {
		own = `,"ownerReferences":[{"kind":"Deployment","name":"` + owner + `"}]`
	}
	ann := ""
	if rev != "" {
		ann = `,"annotations":{"deployment.kubernetes.io/revision":"` + rev + `"}`
	}
	return `{"metadata":{"name":"` + name + `","creationTimestamp":"` + ts(age) + `"` + own + ann + `},
	 "spec":{"template":{"spec":{"containers":[{"name":"petal","image":"` + image + `"}]}}}}`
}

const day = 24 * time.Hour

func TestRolloutShowsImageChange(t *testing.T) {
	rs := decode[kube.ReplicaSet](t, rsJSON("petal-b", "petal", "7", "ghcr.io/x/petal:1.5", time.Hour)+","+
		rsJSON("petal-a", "petal", "6", "ghcr.io/x/petal:1.4", 3*day))
	got := rollouts(rs, nil, now.Add(-day))
	want := "Deployment petal rolled out revision 7: petal ghcr.io/x/petal:1.4 → ghcr.io/x/petal:1.5"
	if len(got) != 1 || got[0].Text != want || !got[0].At.Equal(now.Add(-time.Hour)) || got[0].Kind != "rollout" {
		t.Fatalf("got %+v", got)
	}
}

func TestRolloutSkipsBareAndUnannotated(t *testing.T) {
	rs := decode[kube.ReplicaSet](t, rsJSON("bare", "", "3", "a:1", time.Hour)+","+
		rsJSON("noann", "petal", "", "a:1", time.Hour))
	if got := rollouts(rs, nil, now.Add(-day)); len(got) != 0 {
		t.Fatalf("got %+v", got)
	}
}

func TestRolloutFirstRevision(t *testing.T) {
	rs := decode[kube.ReplicaSet](t, rsJSON("petal-a", "petal", "1", "ghcr.io/x/petal:1.0", time.Hour))
	got := rollouts(rs, nil, now.Add(-day))
	if len(got) != 1 || got[0].Text != "Deployment petal rolled out revision 1 (first revision listed): petal ghcr.io/x/petal:1.0" {
		t.Fatalf("got %+v", got)
	}
}

func TestRolloutNoImageChange(t *testing.T) {
	rs := decode[kube.ReplicaSet](t, rsJSON("petal-b", "petal", "7", "a:1", time.Hour)+","+
		rsJSON("petal-a", "petal", "6", "a:1", 2*day))
	got := rollouts(rs, nil, now.Add(-day))
	if len(got) != 1 || got[0].Text != "Deployment petal rolled out revision 7 (no image change)" {
		t.Fatalf("got %+v", got)
	}
}

func TestShortImage(t *testing.T) {
	for in, want := range map[string]string{
		"registry.lab:5000/petal:1.2":                 "registry.lab:5000/petal:1.2",
		"ghcr.io/x/petal@sha256:0123456789abcdef0123": "ghcr.io/x/petal@sha256:0123456789ab",
		"petal": "petal",
		"ghcr.io/x/petal:1.5@sha256:0123456789abcdef0123": "ghcr.io/x/petal:1.5@sha256:0123456789ab",
	} {
		if got := shortImage(in); got != want {
			t.Errorf("shortImage(%q) = %q, want %q", in, got, want)
		}
	}
}

func appJSON(name, ns, history, op string) string {
	return `{"metadata":{"name":"` + name + `"},"spec":{"destination":{"namespace":"` + ns + `"}},
	 "status":{"history":[` + history + `]` + op + `}}`
}

func TestSyncsInWindow(t *testing.T) {
	a := decode[kube.Application](t,
		appJSON("petal", "petal", `{"revision":"0000000aaaa","deployedAt":"`+ts(2*day)+`"},{"revision":"abcdef123456","deployedAt":"`+ts(2*time.Hour)+`"}`, "")+","+
			appJSON("tulip", "tulip", `{"revision":"fffffff","deployedAt":"`+ts(time.Hour)+`"}`, ""))
	got := syncs(a, "petal", now.Add(-day))
	if len(got) != 1 || got[0].Text != "Argo CD synced petal to abcdef1" || got[0].Kind != "sync" {
		t.Fatalf("got %+v", got)
	}
}

func TestSyncFailedOperation(t *testing.T) {
	a := decode[kube.Application](t, appJSON("petal", "petal", "",
		`,"operationState":{"phase":"Failed","message":"one or more objects failed","startedAt":"`+ts(10*time.Minute)+`"}`))
	got := syncs(a, "petal", now.Add(-day))
	if len(got) != 1 || got[0].Text != "Argo CD sync of petal Failed: one or more objects failed" {
		t.Fatalf("got %+v", got)
	}
}

func TestJobChanges(t *testing.T) {
	j := decode[kube.Job](t, `{"metadata":{"name":"backup"},"status":{"startTime":"`+ts(3*time.Hour)+`",
	 "conditions":[{"type":"Failed","status":"True","reason":"BackoffLimitExceeded","lastTransitionTime":"`+ts(2*time.Hour)+`"}]}}`)
	got, more := newestFirst(jobChanges(j, now.Add(-day)), 10)
	if more != 0 || len(got) != 2 || got[0].Text != "Job backup failed: BackoffLimitExceeded" || got[1].Text != "Job backup started" {
		t.Fatalf("got %+v", got)
	}
}

func TestNewestFirstCaps(t *testing.T) {
	var parts []string
	for i := 0; i < 50; i++ {
		age := time.Duration(i+1) * time.Hour * 2 // 12 within 24h: 2h..24h
		if i >= 12 {
			age = 3 * day
		}
		parts = append(parts, rsJSON(fmt.Sprintf("d%02d-x", i), fmt.Sprintf("d%02d", i), "1", "a:1", age-time.Minute))
	}
	got, more := newestFirst(rollouts(decode[kube.ReplicaSet](t, strings.Join(parts, ",")), nil, now.Add(-day)), 10)
	if len(got) != 10 || more != 2 || !strings.HasPrefix(got[0].Text, "Deployment d00 ") {
		t.Fatalf("len %d more %d first %+v", len(got), more, got[0])
	}
	for i := 1; i < len(got); i++ {
		if got[i].At.After(got[i-1].At) {
			t.Fatal("not newest first")
		}
	}
}

func progressed(rs string, age time.Duration) string {
	return `{"metadata":{"name":"petal"},"spec":{"replicas":1},"status":{"availableReplicas":1,"conditions":[
	 {"type":"Progressing","status":"True","reason":"NewReplicaSetAvailable",
	  "message":"ReplicaSet \"` + rs + `\" has successfully progressed.","lastUpdateTime":"` + ts(age) + `"}]}}`
}

// A rollback (kubectl rollout undo, or git back to an earlier image) reuses
// the old ReplicaSet: its revision goes up but its creation time is old.
func TestRolloutRollbackReusesReplicaSet(t *testing.T) {
	rs := decode[kube.ReplicaSet](t, rsJSON("petal-a", "petal", "5", "ghcr.io/x/petal:1.4", 3*day)+","+
		rsJSON("petal-b", "petal", "4", "ghcr.io/x/petal:1.5", 2*day))
	got := rollouts(rs, decode[kube.Deployment](t, progressed("petal-a", time.Hour)), now.Add(-day))
	want := "Deployment petal rolled out revision 5 (reused ReplicaSet petal-a): petal ghcr.io/x/petal:1.5 → ghcr.io/x/petal:1.4"
	if len(got) != 1 || got[0].Text != want || !got[0].At.Equal(now.Add(-time.Hour)) {
		t.Fatalf("got %+v", got)
	}
}

func TestRolloutRollbackNeedsRecentProgressOnThatReplicaSet(t *testing.T) {
	rs := decode[kube.ReplicaSet](t, rsJSON("petal-a", "petal", "5", "a:1.4", 3*day)+","+rsJSON("petal-b", "petal", "4", "a:1.5", 2*day))
	for name, dep := range map[string]string{
		"old progress":   progressed("petal-a", 2*day),
		"other replicas": progressed("petal-b", time.Hour),
	} {
		if got := rollouts(rs, decode[kube.Deployment](t, dep), now.Add(-day)); len(got) != 0 {
			t.Errorf("%s: got %+v", name, got)
		}
	}
	// A new ReplicaSet in the window is the ordinary rollout line, once.
	fresh := decode[kube.ReplicaSet](t, rsJSON("petal-c", "petal", "6", "a:1.6", time.Hour)+","+rsJSON("petal-a", "petal", "5", "a:1.4", 3*day))
	if got := rollouts(fresh, decode[kube.Deployment](t, progressed("petal-c", 30*time.Minute)), now.Add(-day)); len(got) != 1 {
		t.Errorf("fresh rollout: got %+v", got)
	}
}

func TestSyncsMultiSource(t *testing.T) {
	a := decode[kube.Application](t, appJSON("petal", "petal",
		`{"revisions":["abcdef123456","0123456789ab"],"deployedAt":"`+ts(time.Hour)+`"}`, ""))
	got := syncs(a, "petal", now.Add(-day))
	if len(got) != 1 || got[0].Text != "Argo CD synced petal to abcdef1, 0123456" {
		t.Fatalf("got %+v", got)
	}
}

// Pods recovering or a scale-up also move the Progressing condition. With no
// reuse, the top revision is also the newest ReplicaSet: no line.
func TestRolloutNoRollbackWhenTopIsNewest(t *testing.T) {
	rs := decode[kube.ReplicaSet](t, rsJSON("petal-b", "petal", "7", "a:1.5", 2*day)+","+rsJSON("petal-a", "petal", "6", "a:1.4", 5*day))
	if got := rollouts(rs, decode[kube.Deployment](t, progressed("petal-b", time.Hour)), now.Add(-day)); len(got) != 0 {
		t.Fatalf("recovery or scale read as a rollback: %+v", got)
	}
}
