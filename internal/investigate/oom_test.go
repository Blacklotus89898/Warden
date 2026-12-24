package investigate

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Blacklotus89898/Warden/internal/kube"
)

// An OOM kill names the memory the container was allowed, so the fix
// (raise the limit, or find the leak) is on the line itself.
func TestOOMProblemNamesTheMemoryLimit(t *testing.T) {
	cases := []struct {
		name, resources, want string
	}{
		{"limit and request", `{"limits":{"memory":"256Mi"},"requests":{"memory":"128Mi"}}`,
			"app last: OOMKilled (exit 137, 12-23 14:02Z, limit 256Mi, request 128Mi)"},
		{"limit only", `{"limits":{"memory":"1Gi","cpu":"500m"}}`,
			"app last: OOMKilled (exit 137, 12-23 14:02Z, limit 1Gi)"},
		{"no limit: the node ran out", `{}`,
			"app last: OOMKilled (exit 137, 12-23 14:02Z, no memory limit: the node ran out of memory)"},
	}
	// A pod-level limit (spec.resources) caps every container together: that budget ran out.
	podLevel := []struct{ name, podResources, want string }{
		{"pod-level limit", `{"limits":{"memory":"512Mi"}}`,
			"app last: OOMKilled (exit 137, 12-23 14:02Z, pod limit 512Mi)"},
	}
	for _, c := range podLevel {
		t.Run(c.name, func(t *testing.T) {
			raw := `{"metadata":{"name":"p"},"spec":{"resources":` + c.podResources + `,"containers":[{"name":"app","resources":{}}]},
			  "status":{"phase":"Running","containerStatuses":[{"name":"app","restartCount":2,
			    "lastState":{"terminated":{"reason":"OOMKilled","exitCode":137,"finishedAt":"2026-12-23T14:02:00Z"}}}]}}`
			var p kube.Pod
			if err := json.Unmarshal([]byte(raw), &p); err != nil {
				t.Fatal(err)
			}
			if got := strings.Join(podState(p).Problems, "|"); got != c.want {
				t.Errorf("problems = %q\nwant       %q", got, c.want)
			}
		})
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			raw := `{"metadata":{"name":"p"},"spec":{"containers":[{"name":"side"},{"name":"app","resources":` + c.resources + `}]},
			  "status":{"phase":"Running","containerStatuses":[{"name":"app","restartCount":2,
			    "lastState":{"terminated":{"reason":"OOMKilled","exitCode":137,"finishedAt":"2026-12-23T14:02:00Z"}}}]}}`
			var p kube.Pod
			if err := json.Unmarshal([]byte(raw), &p); err != nil {
				t.Fatal(err)
			}
			got := strings.Join(podState(p).Problems, "|")
			if got != c.want {
				t.Errorf("problems = %q\nwant       %q", got, c.want)
			}
		})
	}
}

// Other exits keep their line as it was: limits only matter for OOM.
func TestNonOOMExitHasNoMemoryNote(t *testing.T) {
	raw := `{"metadata":{"name":"p"},"spec":{"containers":[{"name":"app","resources":{"limits":{"memory":"256Mi"}}}]},
	  "status":{"phase":"Running","containerStatuses":[{"name":"app","restartCount":1,
	    "lastState":{"terminated":{"reason":"Error","exitCode":1,"finishedAt":"2026-12-23T14:02:00Z"}}}]}}`
	var p kube.Pod
	if err := json.Unmarshal([]byte(raw), &p); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(podState(p).Problems, "|"); got != "app last: Error (exit 1, 12-23 14:02Z)" {
		t.Errorf("problems = %q", got)
	}
}
