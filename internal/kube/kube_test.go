package kube

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestAllowed(t *testing.T) {
	for p, want := range map[string]bool{
		"/api/v1/namespaces/grove/pods":                              true,
		"/api/v1/namespaces/grove/pods/grove-abc/log":                true,
		"/api/v1/namespaces/grove/events":                            true,
		"/api/v1/nodes":                                              true,
		"/apis/argoproj.io/v1alpha1/namespaces/argocd/applications":  true,
		"/api/v1/namespaces/grove/secrets":                           false,
		"/api/v1/namespaces/grove/configmaps":                        false,
		"/api/v1/namespaces/grove/pods/grove-abc/exec":               false,
		"/api/v1/namespaces/grove/pods/grove-abc/log/../../secrets":  false,
		"/api/v1/namespaces/Grove/pods":                              false,
		"/apis/argoproj.io/v1alpha1/namespaces/default/applications": false,
		"/api/v1/nodes/k3s-worker-01/proxy":                          false,
		"/api/v1/namespaces/grove/pods?watch=1":                      false,
	} {
		if got := Allowed(p); got != want {
			t.Errorf("Allowed(%q) = %v, want %v", p, got, want)
		}
	}
}

func TestGetRefusesOutsideTheCatalogueWithoutARequest(t *testing.T) {
	hit := false
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hit = true }))
	defer srv.Close()
	c := &Client{Base: srv.URL, HTTP: srv.Client()}
	_, err := c.Get(context.Background(), "/api/v1/namespaces/grove/secrets", nil)
	if !errors.Is(err, ErrNotInCatalogue) {
		t.Errorf("err = %v, want ErrNotInCatalogue", err)
	}
	if hit {
		t.Error("a refused path must not reach the API server")
	}
}

func TestGetSendsAGetWithTheTokenAndQuery(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s", r.Method)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer tok" {
			t.Errorf("Authorization = %q", got)
		}
		if r.URL.Query().Get("tailLines") != "50" {
			t.Errorf("query = %q", r.URL.RawQuery)
		}
		_, _ = w.Write([]byte(`{"items":[{"metadata":{"name":"grove-abc"}}]}`))
	}))
	defer srv.Close()
	c := &Client{Base: srv.URL, Token: "tok", HTTP: srv.Client()}
	var pods List[Pod]
	err := c.GetJSON(context.Background(), "/api/v1/namespaces/grove/pods", url.Values{"tailLines": {"50"}}, &pods)
	if err != nil || len(pods.Items) != 1 || pods.Items[0].Metadata.Name != "grove-abc" {
		t.Errorf("GetJSON = %+v (%v)", pods, err)
	}
}

func TestGetReportsHTTPErrorsBriefly(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(strings.Repeat("x", 1000)))
	}))
	defer srv.Close()
	c := &Client{Base: srv.URL, HTTP: srv.Client()}
	_, err := c.Get(context.Background(), "/api/v1/nodes", nil)
	if err == nil || !strings.Contains(err.Error(), "HTTP 403") {
		t.Fatalf("err = %v, want HTTP 403", err)
	}
	if len(err.Error()) > 300 {
		t.Errorf("the error carries %d bytes of body, want it cut to 200", len(err.Error()))
	}
}

func TestGetJSONDecodeError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`not json`))
	}))
	defer srv.Close()
	c := &Client{Base: srv.URL, HTTP: srv.Client()}
	var out List[Node]
	if err := c.GetJSON(context.Background(), "/api/v1/nodes", nil, &out); err == nil {
		t.Error("a body that is not JSON must be an error")
	}
}
