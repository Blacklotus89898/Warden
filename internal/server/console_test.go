package server

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Blacklotus89898/Warden/internal/authjwt"
	"github.com/Blacklotus89898/Warden/internal/console"
	"github.com/Blacklotus89898/Warden/internal/fix"
	"github.com/Blacklotus89898/Warden/internal/fixer"
	"github.com/Blacklotus89898/Warden/internal/investigate"
)

func consoleServer(t *testing.T) (*Server, *fakeRunner, *http.ServeMux, *clock) {
	t.Helper()
	s, r, _, clk := setupClock(t, 40)
	s.Console = &console.Console{Kube: nil, Metrics: nil, J: s.J}
	s.UserHeader = "X-Authentik-Username"
	mux := http.NewServeMux()
	s.Routes(mux)
	return s, r, mux, clk
}

func post(mux *http.ServeMux, path, body string, hdr map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	return w
}

var signedIn = map[string]string{"Content-Type": "application/json", RequestHeader: "1", "X-Authentik-Username": "steve"}

func TestConsoleWritesNeedCSRFHeaderAndUser(t *testing.T) {
	_, r, mux, _ := consoleServer(t)
	body := `{"namespace":"linkding"}`
	cases := []struct {
		name string
		hdr  map[string]string
		code int
	}{
		{"plain form post (CSRF)", map[string]string{"Content-Type": "application/x-www-form-urlencoded", "X-Authentik-Username": "steve"}, 403},
		{"json without the request header", map[string]string{"Content-Type": "application/json", "X-Authentik-Username": "steve"}, 403},
		{"not signed in", map[string]string{"Content-Type": "application/json", RequestHeader: "1"}, 401},
	}
	for _, c := range cases {
		if w := post(mux, "/console/api/investigate", body, c.hdr); w.Code != c.code {
			t.Errorf("%s: got %d %s, want %d", c.name, w.Code, w.Body, c.code)
		}
	}
	if len(r.ran) != 0 {
		t.Fatal("a refused request must not run collectors")
	}
}

func TestOperatorInvestigation(t *testing.T) {
	s, r, mux, clk := consoleServer(t)
	w := post(mux, "/console/api/investigate", `{"namespace":"linkding","pod":"linkding-1"}`, signedIn)
	if w.Code != 200 {
		t.Fatalf("got %d %s", w.Code, w.Body)
	}
	var out struct{ ID string }
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	if out.ID == "" || len(r.ran) != 1 || r.ran[0] != console.OperatorAlert {
		t.Fatalf("id %q ran %v", out.ID, r.ran)
	}
	if kindCount(t, s, KindRequested) != 1 || kindCount(t, s, KindInvestigated) != 1 {
		t.Error("request and bundle must both be journaled")
	}
	if kindCount(t, s, KindNotified) != 0 {
		t.Error("operator investigations are never pushed")
	}
	// The trail names who asked.
	evs, _ := s.J.ByRef(context.Background(), out.ID)
	if !strings.Contains(string(evs[0].Payload), `"by":"steve"`) {
		t.Errorf("request must record the operator: %s", evs[0].Payload)
	}

	if w := post(mux, "/console/api/investigate", `{"namespace":"linkding"}`, signedIn); w.Code != http.StatusTooManyRequests {
		t.Errorf("second request within %s: got %d", OperatorGap, w.Code)
	}
	clk.add(OperatorGap + time.Second)
	if w := post(mux, "/console/api/investigate", `{"namespace":"linkding"}`, signedIn); w.Code != 200 {
		t.Errorf("after the gap: got %d %s", w.Code, w.Body)
	}
	for _, bad := range []string{`{}`, `{"namespace":"Linkding"}`, `{"namespace":"a/../b"}`, `{"namespace":"x","pod":"p;rm"}`} {
		clk.add(OperatorGap + time.Second)
		if w := post(mux, "/console/api/investigate", bad, signedIn); w.Code != 400 {
			t.Errorf("%s: got %d", bad, w.Code)
		}
	}
}

func TestOperatorInvestigationRespectsOffSwitch(t *testing.T) {
	s, r, mux, _ := consoleServer(t)
	s.Enabled = false
	if w := post(mux, "/console/api/investigate", `{"namespace":"linkding"}`, signedIn); w.Code != http.StatusServiceUnavailable || len(r.ran) != 0 {
		t.Errorf("WARDEN_ENABLED=false must stay journal-only: %d", w.Code)
	}
}

func TestDiagnosis(t *testing.T) {
	s, _, mux, _ := consoleServer(t)
	w := post(mux, "/console/api/investigate", `{"namespace":"linkding"}`, signedIn)
	var out struct{ ID string }
	_ = json.Unmarshal(w.Body.Bytes(), &out)

	if w := post(mux, "/console/api/investigations/nope/diagnosis", `{"text":"x"}`, signedIn); w.Code != 404 {
		t.Errorf("unknown investigation: got %d", w.Code)
	}
	if w := post(mux, "/console/api/investigations/"+out.ID+"/diagnosis", `{"text":"  "}`, signedIn); w.Code != 400 {
		t.Errorf("empty diagnosis: got %d", w.Code)
	}
	w = post(mux, "/console/api/investigations/"+out.ID+"/diagnosis",
		`{"text":"OOM after deploy; log showed token=abc123secretvalue"}`, signedIn)
	if w.Code != 200 {
		t.Fatalf("got %d %s", w.Code, w.Body)
	}
	if strings.Contains(w.Body.String(), "abc123secretvalue") {
		t.Error("diagnoses must be redacted before they are journaled")
	}

	req := httptest.NewRequest(http.MethodGet, "/console/api/investigations/"+out.ID, nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("reads without a signed-in user must fail closed, got %d", rec.Code)
	}
	req.Header.Set("X-Authentik-Username", "steve")
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	var page struct {
		Bundle    json.RawMessage
		Diagnoses []map[string]string
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &page)
	if len(page.Bundle) == 0 || len(page.Diagnoses) != 1 || page.Diagnoses[0]["by"] != "steve" {
		t.Errorf("investigation page = %s", rec.Body)
	}

	req = httptest.NewRequest(http.MethodGet, "/console/api/investigations", nil)
	req.Header.Set("X-Authentik-Username", "steve")
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	var rows []invRow
	_ = json.Unmarshal(rec.Body.Bytes(), &rows)
	if len(rows) != 1 || !rows[0].Diagnosed || rows[0].Source != "operator" {
		t.Errorf("rows = %+v", rows)
	}
	_ = s
}

func TestPushLinksToTheConsole(t *testing.T) {
	s, _, _ := setup(t, true, 40)
	if s.InvestigationURL("inv_1") != "" {
		t.Error("no PublicURL, no link")
	}
	s.PublicURL = "https://warden.lab.home/"
	if got := s.InvestigationURL("inv_1"); got != "https://warden.lab.home/console#/inv/inv_1" {
		t.Errorf("got %q", got)
	}
}

func TestConsoleOffWithoutBuilder(t *testing.T) {
	s, _, _ := setup(t, true, 40)
	mux := http.NewServeMux()
	s.Routes(mux)
	for _, p := range []string{"/console", "/console/api/investigations"} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, p, nil))
		if rec.Code != 404 {
			t.Errorf("%s: %d", p, rec.Code)
		}
	}
}

// The automated review's case: with a verifier configured, a username header
// alone (from a LAN client or a pod calling the Service) must not sign anyone in.
func TestConsoleUserComesFromVerifiedJWT(t *testing.T) {
	key, _ := rsa.GenerateKey(rand.Reader, 2048)
	b64 := func(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }
	ks := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"keys": []map[string]string{
			{"kty": "RSA", "kid": "k1", "n": b64(key.N.Bytes()), "e": b64(big.NewInt(int64(key.E)).Bytes())}}})
	}))
	defer ks.Close()
	tok := func(k *rsa.PrivateKey, user string) string {
		h, _ := json.Marshal(map[string]string{"alg": "RS256", "kid": "k1"})
		c, _ := json.Marshal(map[string]any{"preferred_username": user, "aud": "warden", "exp": time.Now().Add(time.Hour).Unix()})
		in := b64(h) + "." + b64(c)
		sum := sha256.Sum256([]byte(in))
		sig, _ := rsa.SignPKCS1v15(rand.Reader, k, crypto.SHA256, sum[:])
		return in + "." + b64(sig)
	}
	s, r, mux, _ := consoleServer(t)
	s.Auth = &authjwt.Verifier{JWKSURL: ks.URL, Audience: "warden"}

	forged := map[string]string{"Content-Type": "application/json", RequestHeader: "1", "X-Authentik-Username": "steve"}
	if w := post(mux, "/console/api/investigate", `{"namespace":"linkding"}`, forged); w.Code != http.StatusUnauthorized {
		t.Errorf("username header without a token: got %d", w.Code)
	}
	other, _ := rsa.GenerateKey(rand.Reader, 2048)
	forged[JWTHeader] = tok(other, "steve")
	if w := post(mux, "/console/api/investigate", `{"namespace":"linkding"}`, forged); w.Code != http.StatusUnauthorized {
		t.Errorf("token signed by another key: got %d", w.Code)
	}
	req := httptest.NewRequest(http.MethodGet, "/console/api/investigations", nil)
	req.Header.Set("X-Authentik-Username", "steve")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("reads with a header only: got %d", rec.Code)
	}
	if len(r.ran) != 0 {
		t.Fatal("collectors ran for an unauthenticated request")
	}

	good := map[string]string{"Content-Type": "application/json", RequestHeader: "1", JWTHeader: tok(key, "steve"), "X-Authentik-Username": "mallory"}
	w := post(mux, "/console/api/investigate", `{"namespace":"linkding"}`, good)
	if w.Code != 200 {
		t.Fatalf("valid token: got %d %s", w.Code, w.Body)
	}
	evs, _ := s.J.List(context.Background(), KindRequested, 5)
	if len(evs) != 1 || !strings.Contains(string(evs[0].Payload), `"by":"steve"`) {
		t.Errorf("the user must come from the token, not the header: %s", evs[0].Payload)
	}
}

// W03: another gateway's header. Only the configured header counts; with
// Authorization the token must be a Bearer one.
func TestConsoleJWTFromConfiguredHeader(t *testing.T) {
	key, _ := rsa.GenerateKey(rand.Reader, 2048)
	b64 := func(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }
	ks := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"keys": []map[string]string{
			{"kty": "RSA", "kid": "k1", "n": b64(key.N.Bytes()), "e": b64(big.NewInt(int64(key.E)).Bytes())}}})
	}))
	defer ks.Close()
	h, _ := json.Marshal(map[string]string{"alg": "RS256", "kid": "k1"})
	c, _ := json.Marshal(map[string]any{"email": "ops@example.com", "sub": "u1", "aud": "warden", "exp": time.Now().Add(time.Hour).Unix()})
	in := b64(h) + "." + b64(c)
	sum := sha256.Sum256([]byte(in))
	sig, _ := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
	tok := in + "." + b64(sig)

	cases := []struct {
		name, header string
		send         map[string]string
		want         int
	}{
		{"bearer in Authorization", "Authorization", map[string]string{"Authorization": "Bearer " + tok}, 200},
		{"bearer, any case", "Authorization", map[string]string{"Authorization": "bearer " + tok}, 200},
		{"Authorization without Bearer", "Authorization", map[string]string{"Authorization": tok}, 401},
		{"Basic credentials", "Authorization", map[string]string{"Authorization": "Basic b3BzOnB3"}, 401},
		{"token in the default header is ignored", "Authorization", map[string]string{JWTHeader: tok}, 401},
		{"raw token in a gateway header", "Cf-Access-Jwt-Assertion", map[string]string{"Cf-Access-Jwt-Assertion": tok}, 200},
		{"default header still works", "", map[string]string{JWTHeader: tok}, 200},
	}
	for _, tc := range cases {
		s, _, mux, _ := consoleServer(t)
		s.Auth = &authjwt.Verifier{JWKSURL: ks.URL, Audience: "warden", UserClaim: "email"}
		s.TokenHeader = tc.header
		req := httptest.NewRequest(http.MethodGet, "/console/api/whoami", nil)
		for k, v := range tc.send {
			req.Header.Set(k, v)
		}
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != tc.want {
			t.Errorf("%s: got %d, want %d (%s)", tc.name, rec.Code, tc.want, rec.Body)
		}
		if tc.want == 200 && !strings.Contains(rec.Body.String(), "ops@example.com") {
			t.Errorf("%s: user must be the email claim: %s", tc.name, rec.Body)
		}
	}
}

// Review fix 4: the evidence page shows where a fix PR ended up, not the state
// frozen in the bundle.
func TestInvestigationShowsFixOutcome(t *testing.T) {
	s, _, mux, _ := consoleServer(t)
	ctx := context.Background()
	b := &investigate.Bundle{ID: "inv_fx", Namespace: "linkding", Fixes: []fix.Proposal{
		{Kind: fix.RaiseMemory, Namespace: "linkding", Workload: "linkding", Container: "app", State: fix.StateOpen, PR: 11},
		{Kind: fix.RevertImage, Namespace: "linkding", Workload: "linkding", Container: "app", State: fix.StateOpen, PR: 12},
	}}
	if _, err := s.J.Append(ctx, KindInvestigated, "inv_fx", b); err != nil {
		t.Fatal(err)
	}
	for _, o := range []string{`{"pr":11,"state":"merged-by-person"}`, `{"pr":11,"state":"closed"}`} {
		if _, err := s.J.Append(ctx, fixer.KindOutcome, "", json.RawMessage(o)); err != nil {
			t.Fatal(err)
		}
	}
	w := get(mux, "/console/api/investigations/inv_fx", signedIn)
	var out struct {
		Bundle investigate.Bundle `json:"bundle"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil || len(out.Bundle.Fixes) != 2 {
		t.Fatalf("%v %s", err, w.Body.String())
	}
	if out.Bundle.Fixes[0].State != fix.StateClosed || out.Bundle.Fixes[1].State != fix.StateOpen {
		t.Errorf("states %q %q: want the latest outcome for PR 11, PR 12 unchanged", out.Bundle.Fixes[0].State, out.Bundle.Fixes[1].State)
	}
}
