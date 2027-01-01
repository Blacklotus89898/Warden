package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"

	onboard "github.com/Blacklotus89898/Warden/internal/setup"
)

type setupKube struct{}

func (setupKube) GetJSON(_ context.Context, _ string, _ url.Values, out any) error {
	return json.Unmarshal([]byte(`{"items":[{}]}`), out)
}

func TestConsoleSetup(t *testing.T) {
	s, _, _, _ := consoleServer(t)
	s.Setup = &onboard.Inputs{Kube: setupKube{}, MetricsURL: "http://prometheus.monitoring.svc:9090", Notifiers: []string{"ntfy"}}
	s.SetupEnv = func() []string { return []string{"WARDEN_NTFY_URL=https://user:pass@ntfy.example.com", "PATH=/bin"} }
	if _, err := s.J.Append(context.Background(), KindReceived, "a1", map[string]any{}); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	s.Routes(mux)
	user := map[string]string{"X-Authentik-Username": "alice"}

	if w := get(mux, "/console/api/setup", nil); w.Code != http.StatusUnauthorized {
		t.Errorf("setup without a user: %d, want 401", w.Code)
	}
	w := get(mux, "/console/api/setup", user)
	var cs []onboard.Check
	if err := json.Unmarshal(w.Body.Bytes(), &cs); err != nil || len(cs) != len(onboard.Names) {
		t.Fatalf("checks: %d %v %s", w.Code, err, w.Body)
	}
	want := map[string]onboard.Status{"kubernetes": onboard.OK, "alerts": onboard.OK, "api-token": onboard.Warn, "sign-in": onboard.Warn, "notifications": onboard.OK, "metrics": onboard.Warn}
	for _, c := range cs {
		if st, ok := want[c.Name]; ok && c.Status != st {
			t.Errorf("%s: %s (%s), want %s", c.Name, c.Status, c.Detail, st)
		}
	}

	w = get(mux, "/console/api/setup/export", user)
	if !strings.Contains(w.Header().Get("Content-Disposition"), "attachment") {
		t.Errorf("export is not a download: %q", w.Header().Get("Content-Disposition"))
	}
	body := w.Body.String()
	if !strings.Contains(body, "WARDEN_NTFY_URL") || strings.Contains(body, "user:pass") || strings.Contains(body, "PATH") {
		t.Errorf("export: %s", body)
	}

	if w := get(mux, "/console/setup", nil); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "support export") {
		t.Errorf("page: %d", w.Code)
	}
	s.Setup = nil
	mux = http.NewServeMux()
	s.Routes(mux)
	if w := get(mux, "/console/setup", nil); w.Code != http.StatusNotFound {
		t.Errorf("no setup sources: page %d, want 404", w.Code)
	}
}
