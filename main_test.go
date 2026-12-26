package main

import "testing"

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
