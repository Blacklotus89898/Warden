package server

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Blacklotus89898/Warden/internal/authjwt"
)

func TestLocalUserSignsEveryoneIn(t *testing.T) {
	s := &Server{LocalUser: "admin", UserHeader: "X-Authentik-Username"}
	if got := s.user(httptest.NewRequest(http.MethodGet, "/console/api/whoami", nil)); got != "admin" {
		t.Errorf("user = %q, want admin", got)
	}
	if !s.signInRequired() {
		t.Error("console calls still need a user (the local one)")
	}
}

func TestLocalUserIgnoresHeader(t *testing.T) {
	s := &Server{LocalUser: "admin", UserHeader: "X-Authentik-Username"}
	r := httptest.NewRequest(http.MethodGet, "/console/api/whoami", nil)
	r.Header.Set("X-Authentik-Username", "mallory")
	if got := s.user(r); got != "admin" {
		t.Errorf("a forged header changed the user to %q", got)
	}
}

func TestLocalUserIgnoredWithVerifier(t *testing.T) {
	s := &Server{LocalUser: "admin", Auth: &authjwt.Verifier{JWKSURL: "http://127.0.0.1:1/jwks", Audience: "warden"}}
	if got := s.user(httptest.NewRequest(http.MethodGet, "/", nil)); got != "" {
		t.Errorf("with a verifier and no token, user = %q, want none", got)
	}
}
