package main

import (
	"os"
	"path/filepath"
	"testing"
)

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestAuthFromEnvRefusesBoth(t *testing.T) {
	_, _, err := authFromEnv(env(map[string]string{"WARDEN_LOCAL_USER": "admin", "WARDEN_AUTH_JWKS_URL": "http://x/jwks"}))
	if err == nil || err.Error() != "WARDEN_LOCAL_USER and WARDEN_AUTH_JWKS_URL are both set: pick one" {
		t.Fatalf("err = %v", err)
	}
}

func TestAuthFromEnvLocal(t *testing.T) {
	auth, user, err := authFromEnv(env(map[string]string{"WARDEN_LOCAL_USER": "admin"}))
	if err != nil || auth != nil || user != "admin" {
		t.Fatalf("auth %v user %q err %v", auth, user, err)
	}
}

func TestAuthFromEnvOIDC(t *testing.T) {
	auth, user, err := authFromEnv(env(map[string]string{"WARDEN_AUTH_JWKS_URL": "http://x/jwks", "WARDEN_AUTH_AUDIENCE": "a"}))
	if err != nil || auth == nil || auth.Audience != "a" || user != "" {
		t.Fatalf("auth %+v user %q err %v", auth, user, err)
	}
}

func TestAuthFromEnvUserClaim(t *testing.T) {
	auth, _, err := authFromEnv(env(map[string]string{"WARDEN_AUTH_JWKS_URL": "http://x/jwks", "WARDEN_AUTH_AUDIENCE": "a", "WARDEN_AUTH_USER_CLAIM": " email "}))
	if err != nil || auth == nil || auth.UserClaim != "email" {
		t.Fatalf("auth %+v err %v", auth, err)
	}
}

func TestLinkURL(t *testing.T) {
	for in, want := range map[string]string{
		"":                                    "",
		"https://grafana.lab.home/d/profiles": "https://grafana.lab.home/d/profiles",
		"http://grafana.lab.home/d/profiles":  "http://grafana.lab.home/d/profiles",
		"javascript:alert(1)":                 "",
		"grafana.lab.home/d/profiles":         "",
		"https://":                            "",
	} {
		if got := linkURL(in); got != want {
			t.Errorf("linkURL(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestAPITokenFromEnv(t *testing.T) {
	if tok, err := apiTokenFromEnv(env(nil)); tok != nil || err != nil {
		t.Fatalf("unset: got a token source (%v) or err %v", tok != nil, err)
	}
	f := filepath.Join(t.TempDir(), "token")
	set := env(map[string]string{"WARDEN_API_TOKEN_FILE": f})
	if _, err := apiTokenFromEnv(set); err == nil {
		t.Fatal("missing file: want an error, not open intake")
	}
	write := func(s string) {
		t.Helper()
		if err := os.WriteFile(f, []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(" \n")
	if _, err := apiTokenFromEnv(set); err == nil {
		t.Fatal("blank file: want an error, not open intake")
	}
	write("one\n")
	tok, err := apiTokenFromEnv(set)
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := tok(); got != "one" {
		t.Fatalf("token = %q, want the trimmed file", got)
	}
	write("two\n")
	if got, _ := tok(); got != "two" {
		t.Fatalf("token = %q after a rotation, want two", got)
	}
}
