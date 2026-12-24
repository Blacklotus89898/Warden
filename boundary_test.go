package main

// The boundary of Homelab ADR 0011 §1–2, pinned. If one of these fails, the
// change needs a new ADR, not an edited test.

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/Blacklotus89898/Warden/internal/gh"
	"github.com/Blacklotus89898/Warden/internal/investigate"
	"github.com/Blacklotus89898/Warden/internal/kube"
	"github.com/Blacklotus89898/Warden/internal/kuma"
)

func TestKubeCatalogueIsReadOnlyAndClosed(t *testing.T) {
	allowed := []string{
		"/api/v1/namespaces/petal/pods",
		"/api/v1/namespaces/petal/pods/petal-7d9f-abc12/log",
		"/api/v1/namespaces/tulip/events",
		"/api/v1/nodes",
		"/apis/argoproj.io/v1alpha1/namespaces/argocd/applications",
		// ADR 0011 amendment 2026-12-23: change timeline and rule checks.
		"/api/v1/namespaces/petal/services",
		"/api/v1/namespaces/petal/endpoints",
		"/api/v1/namespaces/petal/persistentvolumeclaims",
		"/apis/apps/v1/namespaces/petal/deployments",
		"/apis/apps/v1/namespaces/petal/replicasets",
		"/apis/apps/v1/namespaces/petal/statefulsets",
		"/apis/batch/v1/namespaces/petal/jobs",
	}
	for _, p := range allowed {
		if !kube.Allowed(p) {
			t.Errorf("catalogue must allow %s", p)
		}
	}
	refused := []string{
		"/api/v1/namespaces/tulip/secrets",
		"/api/v1/namespaces/tulip/secrets/tulip-approval",
		"/api/v1/secrets",
		"/api/v1/namespaces/monitoring/configmaps",
		"/api/v1/namespaces/petal/pods/p/exec",
		"/api/v1/namespaces/petal/pods/p/attach",
		"/api/v1/namespaces/petal/pods/p/portforward",
		"/api/v1/namespaces/petal/pods/p/proxy",
		"/api/v1/namespaces/tulip/services/tulip-svc/proxy/approve/x",
		"/api/v1/nodes/k3s-worker-01/proxy",
		"/apis/argoproj.io/v1alpha1/namespaces/argocd/applications/tulip",
		"/apis/bitnami.com/v1alpha1/sealedsecrets",
		"/api/v1/namespaces/../secrets",
		"/api/v1/namespaces/petal/pods/../secrets/x/log",
		"/apis/apps/v1/namespaces/petal/deployments/x",
		"/apis/apps/v1/namespaces/petal/deployments/x/scale",
		"/api/v1/namespaces/petal/services/x/proxy",
		"/apis/apps/v1/namespaces/petal/replicasets/x/status",
		"/apis/apps/v1/deployments",
		"/api/v1/persistentvolumes",
		"/apis/batch/v1/namespaces/petal/cronjobs",
		"/api/v1/namespaces/petal/endpoints/x",
	}
	for _, p := range refused {
		if kube.Allowed(p) {
			t.Errorf("catalogue must refuse %s", p)
		}
	}
}

func TestKubeClientRefusesBeforeTheNetwork(t *testing.T) {
	hit := false
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hit = true
		if r.Method != http.MethodGet {
			t.Errorf("non-GET request: %s", r.Method)
		}
		_, _ = w.Write([]byte(`{"items":[]}`))
	}))
	defer ts.Close()
	c := &kube.Client{Base: ts.URL}
	if _, err := c.Get(context.Background(), "/api/v1/namespaces/tulip/secrets", nil); !errors.Is(err, kube.ErrNotInCatalogue) {
		t.Fatalf("got %v", err)
	}
	if hit {
		t.Fatal("a refused path must never reach the API server")
	}
	if _, err := c.Get(context.Background(), "/api/v1/nodes", nil); err != nil || !hit {
		t.Fatalf("an allowed path must work (err %v)", err)
	}
}

func TestCollectorCatalogueIsPinned(t *testing.T) {
	want := []string{"pods", "logs", "events", "argocd", "changes", "checks", "nodes", "metric", "kb"}
	if !reflect.DeepEqual(investigate.Collectors, want) {
		t.Fatalf("collectors = %v; adding one changes the ADR 0011 boundary", investigate.Collectors)
	}
}

// Homelab ADR 0011 amendment (2026-11-24): Uptime Kuma is read through its
// public status page only — two fixed GET paths, no credentials sent.
func TestKumaReadsOnlyThePublicStatusPage(t *testing.T) {
	var seen []string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("non-GET request: %s", r.Method)
		}
		if r.Header.Get("Authorization") != "" || r.Header.Get("Cookie") != "" {
			t.Error("Kuma requests must carry no credentials")
		}
		seen = append(seen, r.URL.Path)
		_, _ = w.Write([]byte(`{}`))
	}))
	defer ts.Close()
	c := &kuma.Client{Base: ts.URL, Slug: "homelab"}
	want := []string{"/api/status-page/homelab", "/api/status-page/heartbeat/homelab"}
	if !reflect.DeepEqual(c.Paths(), want) {
		t.Fatalf("paths = %v; widening them changes the ADR 0011 boundary", c.Paths())
	}
	if _, err := c.Fetch(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(seen, want) {
		t.Fatalf("requested %v, want exactly %v", seen, want)
	}
	// A slug can't climb out of the status-page API.
	evil := &kuma.Client{Base: ts.URL, Slug: "../../metrics"}
	for _, p := range evil.Paths() {
		if p == "/metrics" || !strings.HasPrefix(p, "/api/status-page/") || strings.Contains(p, "/../") {
			t.Errorf("slug escaped: %s", p)
		}
	}
}

// Homelab ADR 0011 amendment 2026-12-23 (2): fix proposals. The GitHub client
// reaches one repo through REST only: read the tree, files and a branch,
// create a branch, commit one file, open a PR, label, comment, read a PR.
// Never merge, GraphQL, settings, deletes or another repo.
func TestGitHubCatalogueIsClosed(t *testing.T) {
	const r = "Blacklotus89898/Homelab"
	allowed := [][2]string{
		{"GET", "/repos/" + r + "/git/trees/main"},
		{"GET", "/repos/" + r + "/contents/services/linkding/deployment.yaml"},
		{"GET", "/repos/" + r + "/git/ref/heads/main"},
		{"POST", "/repos/" + r + "/git/refs"},
		{"PUT", "/repos/" + r + "/contents/services/linkding/deployment.yaml"},
		{"POST", "/repos/" + r + "/pulls"},
		{"POST", "/repos/" + r + "/issues/12/labels"},
		{"POST", "/repos/" + r + "/issues/12/comments"},
		{"GET", "/repos/" + r + "/pulls/12"},
	}
	for _, a := range allowed {
		if !gh.Allowed(a[0], a[1], r) {
			t.Errorf("catalogue must allow %s %s", a[0], a[1])
		}
	}
	refused := [][2]string{
		{"PUT", "/repos/" + r + "/pulls/12/merge"},
		{"POST", "/graphql"},
		{"PATCH", "/repos/" + r},
		{"DELETE", "/repos/" + r + "/git/refs/heads/main"},
		{"PATCH", "/repos/" + r + "/git/refs/heads/main"},
		{"DELETE", "/repos/" + r + "/contents/services/linkding/deployment.yaml"},
		{"PUT", "/repos/" + r + "/branches/main/protection"},
		{"PATCH", "/repos/" + r + "/pulls/12"},
		{"POST", "/repos/" + r + "/pulls/12/reviews"},
		{"PUT", "/repos/" + r + "/collaborators/someone"},
		{"POST", "/repos/" + r + "/actions/workflows/x/dispatches"},
		{"GET", "/repos/Blacklotus89898/Warden/contents/README.md"},
		{"POST", "/repos/Blacklotus89898/Warden/pulls"},
		{"GET", "/user"},
		{"GET", "/repos/" + r + "/contents/../../user"},
		{"GET", "/repos/" + r + "/contents/a%2F..%2Fb"},
		{"GET", "/repos/" + r + "/pulls/12x"},
	}
	for _, a := range refused {
		if gh.Allowed(a[0], a[1], r) {
			t.Errorf("catalogue must refuse %s %s", a[0], a[1])
		}
	}
}

// grants is what each kube.Catalogue path needs from RBAC: (apiGroup,
// resource). A new catalogue path fails TestChartRBACCoversCatalogue until it
// is mapped here and granted in the chart's golden ClusterRole.
var grants = map[string][][2]string{
	"pods":        {{"", "pods"}},
	"pods/log":    {{"", "pods/log"}},
	"events":      {{"", "events"}},
	"nodes":       {{"", "nodes"}},
	"argocd":      {{"argoproj.io", "applications"}},
	"core-lists":  {{"", "services"}, {"", "endpoints"}, {"", "persistentvolumeclaims"}},
	"apps-lists":  {{"apps", "deployments"}, {"apps", "replicasets"}, {"apps", "statefulsets"}},
	"batch-lists": {{"batch", "jobs"}},
}

// catalogueGrant names the grants row for one catalogue pattern.
func catalogueGrant(pattern string) string {
	switch {
	case strings.HasSuffix(pattern, `/log$`):
		return "pods/log"
	case strings.HasSuffix(pattern, `/pods$`):
		return "pods"
	case strings.HasSuffix(pattern, `/events$`):
		return "events"
	case strings.HasSuffix(pattern, `/nodes$`):
		return "nodes"
	case strings.Contains(pattern, `argoproj`):
		return "argocd"
	case strings.Contains(pattern, `(services|endpoints|persistentvolumeclaims)`):
		return "core-lists"
	case strings.Contains(pattern, `/apis/apps/`):
		return "apps-lists"
	case strings.Contains(pattern, `/apis/batch/`):
		return "batch-lists"
	}
	return ""
}

// goldenRules reads charts/warden/tests/clusterrole.golden.yaml: flow-style
// apiGroups/resources/verbs lines, one rule per "- apiGroups:" item.
func goldenRules(t *testing.T) []map[string][]string {
	t.Helper()
	b, err := os.ReadFile("charts/warden/tests/clusterrole.golden.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var rules []map[string][]string
	for _, line := range strings.Split(strings.ReplaceAll(string(b), "\r", ""), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "- ") {
			rules = append(rules, map[string][]string{})
			line = strings.TrimPrefix(line, "- ")
		}
		k, v, ok := strings.Cut(line, ":")
		if !ok || len(rules) == 0 || !strings.HasPrefix(strings.TrimSpace(v), "[") {
			continue
		}
		var items []string
		for _, it := range strings.Split(strings.Trim(strings.TrimSpace(v), "[]"), ",") {
			items = append(items, strings.Trim(strings.TrimSpace(it), `"`))
		}
		rules[len(rules)-1][k] = items
	}
	return rules
}

func TestChartRBACCoversCatalogue(t *testing.T) {
	rules := goldenRules(t)
	if len(rules) == 0 {
		t.Fatal("no rules read from the golden ClusterRole")
	}
	granted := map[[2]string]bool{}
	forbidden := map[string]bool{"secrets": true, "configmaps": true, "pods/exec": true, "pods/attach": true, "pods/portforward": true}
	for _, r := range rules {
		for _, v := range r["verbs"] {
			if v != "get" && v != "list" {
				t.Errorf("the golden ClusterRole grants %q: read-only means get and list only", v)
			}
		}
		for _, res := range r["resources"] {
			if forbidden[res] || strings.HasSuffix(res, "/proxy") || res == "*" {
				t.Errorf("the golden ClusterRole grants %q", res)
			}
			for _, g := range r["apiGroups"] {
				granted[[2]string{g, res}] = true
			}
		}
	}
	seen := map[string]bool{}
	for _, re := range kube.Catalogue {
		row := catalogueGrant(re.String())
		need, ok := grants[row]
		if !ok {
			t.Errorf("catalogue path %s has no grants row: map it and grant it in the chart", re)
			continue
		}
		seen[row] = true
		for _, g := range need {
			if !granted[g] {
				t.Errorf("catalogue path %s needs get/list on %v, which the golden ClusterRole lacks", re, g)
			}
		}
	}
	if len(seen) != len(grants) {
		t.Errorf("grants has %d rows but the catalogue uses %d: drop the stale ones", len(grants), len(seen))
	}
}
