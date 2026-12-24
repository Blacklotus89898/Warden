package main

// The boundary of Homelab ADR 0011 §1–2, pinned. If one of these fails, the
// change needs a new ADR, not an edited test.

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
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
