package setup

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/Blacklotus89898/Warden/internal/kube"
	"github.com/Blacklotus89898/Warden/internal/vm"
)

type fakeKube map[string]error // path → error (absent = ok, empty list)

func (f fakeKube) GetJSON(_ context.Context, path string, _ url.Values, out any) error {
	if err, ok := f[path]; ok {
		return err
	}
	return json.Unmarshal([]byte(`{"items":[{}]}`), out)
}

type fakeVM struct {
	n   int
	err error
}

func (f fakeVM) Query(context.Context, string, int) ([]vm.Sample, error) {
	return make([]vm.Sample, f.n), f.err
}

var now = time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)

func good() Inputs {
	return Inputs{
		Kube: fakeKube{}, Metrics: fakeVM{n: 3}, MetricsURL: "http://prometheus.monitoring.svc:9090",
		Enabled: true, TokenSet: true, Received: 12, LastReceived: now.Add(-time.Hour),
		Notifiers: []string{"ntfy"}, SignIn: "oidc", KBRoots: 1, FixPRs: true, Now: now,
	}
}

func byName(t *testing.T, cs []Check, name string) Check {
	t.Helper()
	for _, c := range cs {
		if c.Name == name {
			return c
		}
	}
	t.Fatalf("no check %q in %+v", name, cs)
	return Check{}
}

func TestAllGood(t *testing.T) {
	cs := Run(context.Background(), good())
	if len(cs) != len(Names) {
		t.Fatalf("want %d checks, got %d", len(Names), len(cs))
	}
	for i, c := range cs {
		if c.Name != Names[i] {
			t.Errorf("check %d is %q, want %q (order is pinned)", i, c.Name, Names[i])
		}
		if c.Status != OK {
			t.Errorf("%s: %s %q", c.Name, c.Status, c.Detail)
		}
		if c.Detail == "" {
			t.Errorf("%s: no detail", c.Name)
		}
		if strings.Contains(c.Detail, "[redacted]") {
			t.Errorf("%s: redaction mangled Warden's own text: %q", c.Name, c.Detail)
		}
	}
}

// TestRemedies: each problem names its own fix, not a generic error.
func TestRemedies(t *testing.T) {
	cases := []struct {
		name   string
		change func(*Inputs)
		check  string
		status Status
		remedy string
	}{
		{"RBAC missing", func(in *Inputs) {
			in.Kube = fakeKube{"/api/v1/nodes": errors.New("kube: GET /api/v1/nodes: HTTP 403: forbidden")}
		}, "kubernetes", Fail, "ClusterRole"},
		{"API server unreachable", func(in *Inputs) {
			in.Kube = fakeKube{"/api/v1/nodes": errors.New("dial tcp: connection refused")}
		}, "kubernetes", Fail, "API server"},
		{"metrics unreachable", func(in *Inputs) { in.Metrics = fakeVM{err: errors.New("dial tcp: no such host")} }, "metrics", Fail, "WARDEN_VM_URL"},
		{"metrics empty", func(in *Inputs) { in.Metrics = fakeVM{} }, "metrics", Warn, "WARDEN_VM_URL"},
		{"no metrics client", func(in *Inputs) { in.Metrics = nil }, "metrics", Warn, "WARDEN_VM_URL"},
		{"no alert yet", func(in *Inputs) { in.Received = 0 }, "alerts", Warn, "/alerts"},
		{"alerts refused", func(in *Inputs) { in.Refused = 4 }, "alerts", Fail, "Bearer"},
		{"no token", func(in *Inputs) { in.TokenSet = false }, "api-token", Warn, "WARDEN_API_TOKEN_FILE"},
		{"journal only", func(in *Inputs) { in.Enabled = false }, "investigations", Warn, "WARDEN_ENABLED"},
		{"argo absent", func(in *Inputs) {
			in.Kube = fakeKube{argoPath: fmt.Errorf("x: %w", kube.ErrNotFound)}
		}, "argocd", Off, ""},
		{"argo forbidden", func(in *Inputs) {
			in.Kube = fakeKube{argoPath: errors.New("kube: GET x: HTTP 403: forbidden")}
		}, "argocd", Fail, "ClusterRole"},
		{"no notifier", func(in *Inputs) { in.Notifiers = nil }, "notifications", Warn, "WARDEN_NTFY_URL"},
		{"local sign-in", func(in *Inputs) { in.SignIn = "local" }, "sign-in", Warn, "auth.mode"},
		{"no sign-in", func(in *Inputs) { in.SignIn = "" }, "sign-in", Fail, "auth.mode"},
		{"no kb", func(in *Inputs) { in.KBRoots = 0 }, "knowledge", Off, ""},
		{"no fix prs", func(in *Inputs) { in.FixPRs = false }, "fix-prs", Off, ""},
	}
	for _, tc := range cases {
		in := good()
		tc.change(&in)
		c := byName(t, Run(context.Background(), in), tc.check)
		if c.Status != tc.status {
			t.Errorf("%s: status %s, want %s (%q)", tc.name, c.Status, tc.status, c.Detail)
		}
		if tc.remedy != "" && !strings.Contains(c.Remedy, tc.remedy) {
			t.Errorf("%s: remedy %q does not mention %q", tc.name, c.Remedy, tc.remedy)
		}
		if strings.Contains(c.Detail+c.Remedy, "[redacted]") && !strings.Contains(tc.name, "RBAC") {
			t.Errorf("%s: redaction mangled Warden's own text: %q / %q", tc.name, c.Detail, c.Remedy)
		}
		if (tc.status == Fail || tc.status == Warn) && c.Remedy == "" {
			t.Errorf("%s: a problem needs a remedy", tc.name)
		}
	}
}

// TestExportHasNoValues: the support export carries variable names, the
// checks and the version; never a value, even one that looks harmless.
func TestExportHasNoValues(t *testing.T) {
	env := []string{"WARDEN_API_TOKEN_FILE=/var/run/secret/token", "WARDEN_NTFY_URL=https://user:pass@ntfy.example.com", "HOME=/root", "WARDEN_ENABLED=true", "WARDEN_BROKEN"}
	in := good()
	in.Kube = fakeKube{"/api/v1/nodes": errors.New("kube: GET /api/v1/nodes: HTTP 401: token ghp_0123456789abcdefghijklmnopqrstuvwxyz rejected")}
	b, err := json.Marshal(Export(Run(context.Background(), in), "v0.5.0", now, env))
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, leak := range []string{"/var/run/secret", "user:pass", "ntfy.example.com", "HOME", "true\"", "ghp_0123456789"} {
		if strings.Contains(s, leak) {
			t.Errorf("export leaks %q: %s", leak, s)
		}
	}
	for _, want := range []string{"WARDEN_API_TOKEN_FILE", "WARDEN_NTFY_URL", "WARDEN_ENABLED", "v0.5.0", `"kubernetes"`} {
		if !strings.Contains(s, want) {
			t.Errorf("export misses %q: %s", want, s)
		}
	}
}
