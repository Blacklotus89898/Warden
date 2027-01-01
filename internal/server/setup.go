package server

import (
	"context"
	"net/http"
	"os"
	"time"

	onboard "github.com/Blacklotus89898/Warden/internal/setup"
)

// setupInputs: the sources from main plus the server's own state.
func (s *Server) setupInputs(ctx context.Context) onboard.Inputs {
	in := *s.Setup
	in.Now = s.now()
	in.Enabled = s.Enabled
	in.TokenSet = s.APIToken != nil
	in.Refused = s.unauthorized.Load()
	in.FixPRs = s.Fixer != nil
	switch {
	case s.Auth != nil:
		in.SignIn = "oidc"
	case s.LocalUser != "":
		in.SignIn = "local"
	case s.UserHeader != "":
		in.SignIn = "header"
	}
	if counts, err := s.J.Counts(ctx); err == nil {
		in.Received = counts[KindReceived]
	}
	if last, err := s.J.List(ctx, KindReceived, 1); err == nil && len(last) == 1 {
		if t, err := time.Parse(time.RFC3339Nano, last[0].TS); err == nil {
			in.LastReceived = t
		}
	}
	return in
}

// setupRoutes: the setup page and its checks, behind the console's sign-in.
func (s *Server) setupRoutes(mux *http.ServeMux, api func(string, func(http.ResponseWriter, *http.Request))) {
	mux.HandleFunc("GET /console/setup", func(w http.ResponseWriter, r *http.Request) {
		if s.Console == nil || s.Setup == nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'")
		w.Header().Set("X-Frame-Options", "DENY")
		_, _ = w.Write(onboard.Page)
	})
	api("GET /console/api/setup", func(w http.ResponseWriter, r *http.Request) {
		if s.Setup == nil {
			http.NotFound(w, r)
			return
		}
		writeJSON(w, onboard.Run(r.Context(), s.setupInputs(r.Context())))
	})
	api("GET /console/api/setup/export", func(w http.ResponseWriter, r *http.Request) {
		if s.Setup == nil {
			http.NotFound(w, r)
			return
		}
		env := os.Environ
		if s.SetupEnv != nil {
			env = s.SetupEnv
		}
		checks := onboard.Run(r.Context(), s.setupInputs(r.Context()))
		w.Header().Set("Content-Disposition", `attachment; filename="warden-support.json"`)
		writeJSON(w, onboard.Export(checks, s.Version, s.now(), env()))
	})
}
