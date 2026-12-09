package server

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Blacklotus89898/Warden/internal/creds"
)

func credServer(t *testing.T, load func() ([]creds.Item, error)) (*Server, *http.ServeMux) {
	t.Helper()
	s, _, mux, _ := consoleServer(t)
	s.Creds = load
	return s, mux
}

func get(mux *http.ServeMux, path string, hdr map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	return w
}

func TestCredentialsCalendar(t *testing.T) {
	s, mux := credServer(t, func() ([]creds.Item, error) {
		return []creds.Item{{Name: "heartbeat-github-pat", Services: []string{"heartbeat"}, Expires: "2099-01-01"}, {Name: "kubeconfig"}}, nil
	})
	if w := get(mux, "/console/credentials", nil); w.Code != 200 || !strings.Contains(w.Body.String(), "/console/api/credentials") {
		t.Fatalf("page %d", w.Code)
	}
	if w := get(mux, "/console/api/credentials", nil); w.Code != 401 {
		t.Errorf("API without a user: %d, want 401", w.Code)
	}
	w := get(mux, "/console/api/credentials", signedIn)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"due_kind": "expires"`) || !strings.Contains(w.Body.String(), `"heartbeat"`) {
		t.Fatalf("API %d %s", w.Code, w.Body)
	}
	m := get(mux, "/metrics", nil).Body.String()
	if !strings.Contains(m, "warden_credential_inventory_ok 1") || !strings.Contains(m, `warden_credential_days_left{name="heartbeat-github-pat",due_kind="expires",due="2099-01-01"}`) {
		t.Errorf("metrics:\n%s", m)
	}
	if strings.Contains(m, `name="kubeconfig"`) {
		t.Error("an item with no date has no days-left series")
	}
	s.Creds = func() ([]creds.Item, error) { return nil, errors.New("bad file") }
	if m := get(mux, "/metrics", nil).Body.String(); !strings.Contains(m, "warden_credential_inventory_ok 0") {
		t.Errorf("broken inventory not flagged:\n%s", m)
	}
}

func TestCredentialsOffWithoutInventory(t *testing.T) {
	_, mux := credServer(t, nil)
	if w := get(mux, "/console/credentials", nil); w.Code != 404 {
		t.Errorf("page %d, want 404", w.Code)
	}
	if strings.Contains(get(mux, "/metrics", nil).Body.String(), "warden_credential") {
		t.Error("credential metrics without an inventory")
	}
}
