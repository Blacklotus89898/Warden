package server

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const testToken = "test-token-0123456789"

func tokenServer(t *testing.T, tok func() (string, error)) (*Server, *http.ServeMux) {
	t.Helper()
	s, _, _ := setup(t, true, 40)
	s.APIToken = tok
	mux := http.NewServeMux()
	s.Routes(mux)
	return s, mux
}

func call(mux *http.ServeMux, method, path, auth string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(`{"alerts":[]}`))
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	return w
}

var guarded = []struct {
	method, path string
	ok           int // status with the right token
}{
	{http.MethodPost, "/alerts", http.StatusOK},
	{http.MethodGet, "/investigations", http.StatusOK},
	{http.MethodGet, "/investigations/none", http.StatusNotFound},
}

func TestTokenGuardsIntakeAndInvestigations(t *testing.T) {
	_, mux := tokenServer(t, func() (string, error) { return testToken, nil })
	for _, g := range guarded {
		for _, bad := range []string{"", "Bearer", "Bearer ", "Bearer wrong", testToken, "Basic " + testToken, "Bearer " + testToken + "x"} {
			w := call(mux, g.method, g.path, bad)
			if w.Code != http.StatusUnauthorized || w.Header().Get("WWW-Authenticate") == "" {
				t.Errorf("%s %s with %q = %d (WWW-Authenticate %q), want 401", g.method, g.path, bad, w.Code, w.Header().Get("WWW-Authenticate"))
			}
		}
		for _, good := range []string{"Bearer " + testToken, "bearer " + testToken} {
			if w := call(mux, g.method, g.path, good); w.Code != g.ok {
				t.Errorf("%s %s with the token = %d, want %d", g.method, g.path, w.Code, g.ok)
			}
		}
	}
	// Probes, scrapes and the pages keep working without it.
	for _, p := range []string{"/health", "/metrics"} {
		if w := call(mux, http.MethodGet, p, ""); w.Code != http.StatusOK {
			t.Errorf("GET %s = %d, want 200 without a token", p, w.Code)
		}
	}
}

// A rejected alert is never queued or journaled (it would let anyone fill the
// journal), but it is counted, so a missing token in Alertmanager is visible.
func TestRejectedAlertsAreCountedNotJournaled(t *testing.T) {
	s, mux := tokenServer(t, func() (string, error) { return testToken, nil })
	body := `{"alerts":[{"status":"firing","fingerprint":"f1","labels":{"alertname":"Forged","namespace":"petal"}}]}`
	req := httptest.NewRequest(http.MethodPost, "/alerts", strings.NewReader(body))
	mux.ServeHTTP(httptest.NewRecorder(), req)
	if n := kindCount(t, s, KindReceived); n != 0 {
		t.Fatalf("journaled %d alerts from an unauthenticated post", n)
	}
	call(mux, http.MethodGet, "/investigations", "") // not an alert: not counted
	if m := call(mux, http.MethodGet, "/metrics", "").Body.String(); !strings.Contains(m, "\nwarden_alerts_unauthorized_total 1\n") {
		t.Fatalf("metrics lack the rejected count:\n%s", m)
	}
}

// An unreadable or empty token file must refuse, never open the door.
func TestTokenFailsClosed(t *testing.T) {
	for name, tok := range map[string]func() (string, error){
		"unreadable": func() (string, error) { return "", errors.New("gone") },
		"empty":      func() (string, error) { return "", nil },
	} {
		_, mux := tokenServer(t, tok)
		for _, g := range guarded {
			for _, h := range []string{"", "Bearer ", "Bearer x"} {
				if w := call(mux, g.method, g.path, h); w.Code != http.StatusUnauthorized {
					t.Errorf("%s: %s %s with %q = %d, want 401", name, g.method, g.path, h, w.Code)
				}
			}
		}
	}
}

// The token is read per request: a rotated Secret needs no restart.
func TestTokenRotates(t *testing.T) {
	cur := "first-token-000000"
	_, mux := tokenServer(t, func() (string, error) { return cur, nil })
	cur = "second-token-00000"
	if w := call(mux, http.MethodPost, "/alerts", "Bearer first-token-000000"); w.Code != http.StatusUnauthorized {
		t.Fatalf("old token = %d, want 401", w.Code)
	}
	if w := call(mux, http.MethodPost, "/alerts", "Bearer second-token-00000"); w.Code != http.StatusOK {
		t.Fatalf("new token = %d, want 200", w.Code)
	}
}

// Without a token configured, Warden behaves as before (in-cluster only).
func TestNoTokenKeepsOpenIntake(t *testing.T) {
	_, mux := tokenServer(t, nil)
	for _, g := range guarded {
		if w := call(mux, g.method, g.path, ""); w.Code != g.ok {
			t.Errorf("%s %s = %d, want %d", g.method, g.path, w.Code, g.ok)
		}
	}
}
