package server

import (
	"crypto/sha256"
	"crypto/subtle"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// tokenOK reports whether the request carries the API token. With APIToken nil
// (WARDEN_API_TOKEN_FILE unset) every request passes; with it set, a token
// that can't be read or is empty refuses every request.
func (s *Server) tokenOK(r *http.Request) bool {
	if s.APIToken == nil {
		return true
	}
	want, err := s.APIToken()
	if err != nil || want == "" {
		if s.Log != nil {
			s.Log.Error("API token not readable: refusing /alerts and /investigations", "err", err)
		}
		return false
	}
	scheme, got, ok := strings.Cut(r.Header.Get("Authorization"), " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return false
	}
	// Hashed first, so the comparison leaks neither the token nor its length.
	a, b := sha256.Sum256([]byte(got)), sha256.Sum256([]byte(want))
	return subtle.ConstantTimeCompare(a[:], b[:]) == 1
}

// needToken guards a route with the API token. rejected, when set, runs on a refusal.
func (s *Server) needToken(rejected func(), h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.tokenOK(r) {
			if rejected != nil {
				rejected()
			}
			w.Header().Set("WWW-Authenticate", `Bearer realm="warden"`)
			http.Error(w, "missing or wrong API token", http.StatusUnauthorized)
			return
		}
		h(w, r)
	}
}

// alertRejected counts a refused alert post. It is not journaled: anyone who
// reaches the port could then fill the journal. The log gets the first one only.
func (s *Server) alertRejected() {
	if s.unauthorized.Add(1) == 1 && s.Log != nil {
		s.Log.Warn("alert post refused: missing or wrong API token (check Alertmanager's receiver); later ones only count in warden_alerts_unauthorized_total")
	}
}

func (s *Server) tokenMetrics(w io.Writer) {
	_, _ = fmt.Fprintf(w, "# HELP warden_alerts_unauthorized_total Alert posts refused for a missing or wrong API token since the start.\n# TYPE warden_alerts_unauthorized_total counter\nwarden_alerts_unauthorized_total %d\n", s.unauthorized.Load())
}
