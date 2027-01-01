// Package server is Warden's HTTP surface and its single investigation
// worker (Homelab ADR 0011 §4–5): alertmanager posts alerts, each firing is
// investigated once, one at a time, within a daily cap. Every decision —
// including every skip — is journaled.
package server

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Blacklotus89898/Warden/internal/alert"
	"github.com/Blacklotus89898/Warden/internal/authjwt"
	"github.com/Blacklotus89898/Warden/internal/console"
	"github.com/Blacklotus89898/Warden/internal/creds"
	"github.com/Blacklotus89898/Warden/internal/fix"
	"github.com/Blacklotus89898/Warden/internal/investigate"
	"github.com/Blacklotus89898/Warden/internal/journal"
	"github.com/Blacklotus89898/Warden/internal/notify"
	"github.com/Blacklotus89898/Warden/internal/redact"
	"github.com/Blacklotus89898/Warden/internal/services"
	onboard "github.com/Blacklotus89898/Warden/internal/setup"
	"github.com/Blacklotus89898/Warden/internal/statusmap"
)

// Journal kinds.
const (
	KindReceived     = "alert.received"
	KindSkipped      = "alert.skipped"
	KindInvestigated = "investigation.finished"
	KindNotified     = "notify.sent"
	KindNotifyError  = "notify.error"
	KindGrouped      = "alert.grouped" // investigated, digest folded into an earlier one
	KindStorm        = "storm.started"
)

// Grouping (the 2026-11-05 recovery sent 23 digests in 8 minutes for one
// outage). Every alert is still investigated and journaled — reads are cheap
// and the bundles are the eval set — but only the first digest per
// namespace (or per alertname when there is none) within GroupWindow goes to
// the phone, and once StormAfter digests went out within StormWindow, the
// rest are held behind a single storm notice carrying the cluster-wide view.
const (
	GroupWindow = 15 * time.Minute
	StormWindow = 10 * time.Minute
	StormAfter  = 4
)

// Notifier sends a push (notify.Ntfy implements it).
type Notifier interface {
	Send(ctx context.Context, p notify.Push) error
}

// Runner investigates one alert (investigate.Investigator implements it).
type Runner interface {
	Run(ctx context.Context, id string, a alert.Alert) *investigate.Bundle
}

// FixHandler turns proposals into pull requests (fixer.Fixer implements it).
type FixHandler interface {
	Handle(ctx context.Context, id string, ps []fix.Proposal) []fix.Proposal
	Poll(ctx context.Context)
}

// FixPollEvery is how often the outcomes of open fix PRs are checked.
const FixPollEvery = 10 * time.Minute

// Server wires intake, the worker and the read API.
type Server struct {
	J        *journal.Journal
	Runner   Runner
	Notify   Notifier
	Enabled  bool
	DailyCap int // digests (phone pushes) per UTC day (default 40); intake is bounded at 4x
	Now      func() time.Time
	Log      *slog.Logger
	Version  string
	Map      *statusmap.Builder // nil = no /map
	Services *services.Builder  // nil = no /services
	Console  *console.Console   // nil = no /console
	// Creds loads the credentials inventory (names and dates, never values);
	// nil = no /console/credentials and no warden_credential_* metrics.
	Creds func() ([]creds.Item, error)
	// PublicURL is where the console is reached (https://warden.lab.home);
	// pushes link to their investigation there. Empty = no link.
	PublicURL string
	// GrafanaURL is the dashboard a push's "Grafana" button opens. Empty = no button.
	GrafanaURL string
	// Summary is the daily summary push; zero value = off (summary.go).
	Summary Summary
	// Auth verifies authentik's signed X-Authentik-Jwt; the console's user
	// comes from the verified token. When nil, UserHeader is trusted as-is
	// (local development only: any client can set a header).
	Auth *authjwt.Verifier
	// TokenHeader is the header the gateway puts the signed JWT in (default
	// JWTHeader; "Authorization" takes a Bearer token). Used only with Auth.
	TokenHeader string
	// UserHeader names the header the auth proxy sets to the signed-in user
	// (authentik: X-Authentik-Username); used only when Auth is nil.
	UserHeader string
	// LocalUser (WARDEN_LOCAL_USER): single-user mode. With Auth nil, every
	// request is this user and UserHeader is ignored. Only safe when Warden is
	// reached through kubectl port-forward (the chart refuses an Ingress).
	LocalUser string
	// APIToken returns the bearer token POST /alerts and GET /investigations
	// need (WARDEN_API_TOKEN_FILE), read per request so a rotated Secret needs
	// no restart. nil = no token: anything that reaches the port may call them.
	APIToken func() (string, error)
	// Fixer opens fix PRs for an investigation's proposals; nil = proposals
	// stay in the bundle only.
	Fixer FixHandler
	// Setup holds the sources the setup checks read (nil = no
	// /console/setup). The server fills in its own state per request.
	Setup *onboard.Inputs
	// SetupEnv lists the environment for the support export (nil =
	// os.Environ); only WARDEN_* names leave, never values.
	SetupEnv func() []string

	queue        chan job
	unauthorized atomic.Int64 // alert posts refused by the API token

	// Worker-only state (one goroutine): no lock. Lost on restart, which at
	// worst sends one extra digest.
	groups  map[string]sent // group key → the digest it folds into
	digests []time.Time     // digests sent within StormWindow
	storm   sent            // the open storm notice, if any

	mapMu   sync.Mutex
	mapAt   time.Time
	mapLast []byte

	svcMu   sync.Mutex
	svcAt   time.Time
	svcLast []byte
	histMu  sync.Mutex
	hist    map[string]histEntry

	opMu   sync.Mutex // one operator investigation at a time
	opLast time.Time
}

// MapTTL bounds how often the map re-reads the cluster (~30 GETs a build),
// however many browsers have it open.
const MapTTL = 15 * time.Second

// ServicesTTL is how long one /services.json build is reused: Kuma beats
// every 60s and the signals are 5-minute rates, so 30s loses nothing.
const ServicesTTL = 30 * time.Second

type sent struct {
	id string
	at time.Time
}

type job struct {
	id string
	a  alert.Alert
}

// QueueSize bounds the backlog: an outage fans out; the rest is journaled.
const QueueSize = 16

// Start runs the worker until ctx ends.
func (s *Server) Start(ctx context.Context) {
	s.queue = make(chan job, QueueSize)
	s.groups = map[string]sent{}
	if s.Summary.enabled() {
		go s.summaryLoop(ctx)
	}
	if s.Fixer != nil {
		go func() {
			t := time.NewTicker(FixPollEvery)
			defer t.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-t.C:
					s.Fixer.Poll(ctx)
				}
			}
		}()
	}
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case jb := <-s.queue:
				s.investigate(ctx, jb)
			}
		}
	}()
}

func newID() string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return "inv_" + hex.EncodeToString(b)
}

func (s *Server) cap() int {
	if s.DailyCap > 0 {
		return s.DailyCap
	}
	return 40
}

func (s *Server) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func (s *Server) skip(ctx context.Context, a alert.Alert, reason string) {
	_, _ = s.J.Append(ctx, KindSkipped, "", map[string]string{
		"alertname": a.Name(), "namespace": a.Namespace(), "key": a.Key(), "reason": reason})
}

// Accept decides, for each alert of a payload, whether to investigate it.
// Returns how many were queued.
func (s *Server) Accept(ctx context.Context, p alert.Payload) int {
	n := 0
	for _, a := range p.Alerts {
		if a.Status != "firing" {
			continue // resolved: nothing to investigate (alertmanager already told the phone)
		}
		if !s.Enabled {
			s.skip(ctx, a, "disabled")
			continue
		}
		if err := s.J.Claim(ctx, a.Key()); errors.Is(err, journal.ErrSeen) {
			continue // a re-send of a firing already handled: silent by design
		} else if err != nil {
			s.skip(ctx, a, "dedup store: "+err.Error())
			continue
		}
		// Intake bound: grouped alerts cost reads, not pushes, so intake
		// allows 4x the digest cap before refusing to investigate at all.
		day := s.now().UTC().Truncate(24 * time.Hour)
		if used, err := s.J.CountSince(ctx, KindReceived, day); err != nil || used >= 4*s.cap() {
			s.skip(ctx, a, fmt.Sprintf("daily intake %d reached", 4*s.cap()))
			continue
		}
		id := newID()
		select {
		case s.queue <- job{id: id, a: a}:
			_, _ = s.J.Append(ctx, KindReceived, id, a)
			n++
		default:
			s.skip(ctx, a, "queue full")
		}
	}
	return n
}

func (s *Server) investigate(ctx context.Context, jb job) {
	b := s.Runner.Run(ctx, jb.id, jb.a)
	if s.Fixer != nil && len(b.Fixes) > 0 {
		b.Fixes = s.Fixer.Handle(ctx, jb.id, b.Fixes)
	}
	if _, err := s.J.Append(ctx, KindInvestigated, jb.id, b); err != nil && s.Log != nil {
		s.Log.Error("journal bundle", "id", jb.id, "err", err)
	}
	if s.hold(ctx, jb, b) {
		return
	}
	title, body := b.Digest()
	prio := "default"
	if jb.a.Labels["severity"] == "critical" {
		prio = "high"
	}
	if !s.send(ctx, jb.id, notify.Push{Title: title, Body: body, Priority: prio, Actions: s.digestActions(jb.id, b.Namespace)}) {
		return
	}
	s.groups[groupKey(b)] = sent{id: jb.id, at: s.now()}
	if s.Log != nil {
		s.Log.Info("investigated", "id", jb.id, "alert", jb.a.Name(), "ns", jb.a.Namespace(), "took", b.Duration)
	}
}

// groupKey: alerts about the same namespace are one incident; with no
// namespace (resolved or labelled), the alertname is the best we have.
func groupKey(b *investigate.Bundle) string {
	if b.Namespace != "" {
		return "ns:" + b.Namespace
	}
	return "alert:" + b.Alert.Name()
}

// hold decides whether b's digest is folded into an earlier push instead of
// sent. It journals why, and opens a storm notice when one is due.
func (s *Server) hold(ctx context.Context, jb job, b *investigate.Bundle) bool {
	now := s.now()
	key := groupKey(b)
	fold := func(into sent, reason string) bool {
		_, _ = s.J.Append(ctx, KindGrouped, jb.id, map[string]string{
			"into": into.id, "key": key, "alertname": jb.a.Name(), "reason": reason})
		return true
	}
	if g, ok := s.groups[key]; ok && now.Sub(g.at) < GroupWindow {
		return fold(g, "same "+key+" within "+GroupWindow.String())
	}
	if s.storm.id != "" && now.Sub(s.storm.at) < StormWindow {
		s.groups[key] = s.storm
		return fold(s.storm, "alert storm")
	}
	recent := s.digests[:0]
	for _, t := range s.digests {
		if now.Sub(t) < StormWindow {
			recent = append(recent, t)
		}
	}
	s.digests = recent
	if len(s.digests) < StormAfter {
		return false
	}
	// Storm: one notice with the cluster-wide picture, then hold the rest.
	title := fmt.Sprintf("Warden: alert storm — %d+ alerts in %s", len(s.digests)+1, StormWindow)
	var w strings.Builder
	fmt.Fprintf(&w, "Further digests are held for %s and every alert is still investigated (GET /investigations).\n", StormWindow)
	fmt.Fprintf(&w, "Latest: %s (%s)\n", jb.a.Name(), strings.TrimPrefix(strings.TrimPrefix(key, "ns:"), "alert:"))
	if s.Map != nil {
		mctx, cancel := context.WithTimeout(ctx, 20*time.Second)
		m, err := s.Map.Build(mctx)
		cancel()
		switch {
		case err != nil:
			fmt.Fprintf(&w, "\nStatus map unavailable: %v\n", err)
		case len(m.Causes) == 0:
			fmt.Fprintf(&w, "\nStatus map: no red component right now (transient?)\n")
		default:
			fmt.Fprintf(&w, "\nLikely causes (status map):\n")
			for i, c := range m.Causes {
				if i == 8 {
					fmt.Fprintf(&w, "… %d more on /map\n", len(m.Causes)-8)
					break
				}
				fmt.Fprintf(&w, "• %s\n", c)
			}
		}
	}
	s.storm = sent{id: jb.id, at: now}
	_, _ = s.J.Append(ctx, KindStorm, jb.id, map[string]any{"digests_in_window": len(s.digests), "window": StormWindow.String()})
	s.send(ctx, jb.id, notify.Push{Title: title, Body: redact.Truncate(redact.String(w.String()), investigate.DigestLimit), Priority: "high",
		Actions: s.pageActions()})
	s.groups[key] = s.storm
	return true
}

// send pushes one notification within the daily digest cap and journals it.
// The push opens investigation id when tapped.
func (s *Server) send(ctx context.Context, id string, p notify.Push) bool {
	day := s.now().UTC().Truncate(24 * time.Hour)
	if used, err := s.J.CountSince(ctx, KindNotified, day); err != nil || used >= s.cap() {
		_, _ = s.J.Append(ctx, KindSkipped, id, map[string]string{"reason": fmt.Sprintf("daily digest cap %d reached", s.cap())})
		return false
	}
	nctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	p.Click = s.InvestigationURL(id)
	if err := s.Notify.Send(nctx, p); err != nil {
		_, _ = s.J.Append(ctx, KindNotifyError, id, map[string]string{"error": err.Error()})
		return false
	}
	_, _ = s.J.Append(ctx, KindNotified, id, map[string]string{"title": p.Title})
	s.digests = append(s.digests, s.now())
	return true
}

// InvestigationURL is the console page for id, "" without a PublicURL.
func (s *Server) InvestigationURL(id string) string {
	if s.PublicURL == "" || id == "" {
		return ""
	}
	return strings.TrimRight(s.PublicURL, "/") + "/console#/inv/" + id
}

// page is a Warden page under PublicURL, "" without one.
func (s *Server) page(path string) string {
	if s.PublicURL == "" {
		return ""
	}
	return strings.TrimRight(s.PublicURL, "/") + path
}

// digestActions are the buttons on an alert digest: the investigation, what
// changed in its namespace, and Grafana. Empty URLs are dropped by notify.
func (s *Server) digestActions(id, ns string) []notify.Action {
	a := []notify.Action{{Label: "Investigation", URL: s.InvestigationURL(id)}}
	if ns != "" && console.ValidNamespace(ns) {
		a = append(a, notify.Action{Label: "What changed", URL: s.page("/console#/ns/" + ns)})
	}
	return append(a, notify.Action{Label: "Grafana", URL: s.GrafanaURL})
}

// pageActions are the buttons on cluster-wide pushes (storm, summary).
func (s *Server) pageActions() []notify.Action {
	return []notify.Action{
		{Label: "Status map", URL: s.page("/map")},
		{Label: "Services", URL: s.page("/services")},
		{Label: "Console", URL: s.page("/console")},
	}
}

// Routes registers the HTTP API.
func (s *Server) Routes(mux *http.ServeMux) {
	s.consoleRoutes(mux)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, map[string]any{"status": "ok", "version": s.Version, "enabled": s.Enabled})
	})
	// Alertmanager webhook (receiver "warden"). In-cluster ClusterIP only.
	mux.HandleFunc("POST /alerts", s.needToken(s.alertRejected, func(w http.ResponseWriter, r *http.Request) {
		var p alert.Payload
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&p); err != nil {
			http.Error(w, "bad payload: "+err.Error(), http.StatusBadRequest)
			return
		}
		n := s.Accept(r.Context(), p)
		writeJSON(w, map[string]int{"queued": n})
	}))
	// Read-only: recent investigations, and one bundle with its trail.
	mux.HandleFunc("GET /investigations", s.needToken(nil, func(w http.ResponseWriter, r *http.Request) {
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		evs, err := s.J.List(r.Context(), KindInvestigated, limit)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		type row struct {
			ID, TS, Alert, Namespace, Duration string
			Problems                           int
		}
		out := []row{}
		for _, e := range evs {
			var b investigate.Bundle
			if json.Unmarshal(e.Payload, &b) != nil {
				continue
			}
			p := 0
			for _, pod := range b.Pods {
				p += len(pod.Problems)
			}
			out = append(out, row{ID: b.ID, TS: e.TS, Alert: b.Alert.Name(), Namespace: b.Namespace, Duration: b.Duration, Problems: p})
		}
		writeJSON(w, out)
	}))
	mux.HandleFunc("GET /investigations/{id}", s.needToken(nil, func(w http.ResponseWriter, r *http.Request) {
		evs, err := s.J.ByRef(r.Context(), r.PathValue("id"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if len(evs) == 0 {
			http.NotFound(w, r)
			return
		}
		writeJSON(w, evs)
	}))
	// Status map (read-only): the page, and the JSON it polls. Exposed on
	// the gateway by path prefix /map only — /investigations stays in-cluster.
	mux.HandleFunc("GET /map", func(w http.ResponseWriter, r *http.Request) {
		if s.Map == nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'")
		_, _ = w.Write(statusmap.Page)
	})
	mux.HandleFunc("GET /map.json", func(w http.ResponseWriter, r *http.Request) {
		if s.Map == nil {
			http.NotFound(w, r)
			return
		}
		b, err := s.mapJSON(r.Context())
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(b)
	})
	// Services view (read-only): golden signals + Uptime Kuma per namespace.
	// Routed on the gateway like /map.
	mux.HandleFunc("GET /services", func(w http.ResponseWriter, r *http.Request) {
		if s.Services == nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'")
		_, _ = w.Write(services.Page)
	})
	mux.HandleFunc("GET /services.json", func(w http.ResponseWriter, r *http.Request) {
		if s.Services == nil {
			http.NotFound(w, r)
			return
		}
		b, err := s.servicesJSON(r.Context())
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(b)
	})
	// History behind the /services graphs: fixed ranges only, cached per range.
	mux.HandleFunc("GET /services/history.json", func(w http.ResponseWriter, r *http.Request) {
		if s.Services == nil {
			http.NotFound(w, r)
			return
		}
		rng := r.URL.Query().Get("range")
		if rng == "" {
			rng = "24h"
		}
		if _, ok := services.Spans[rng]; !ok {
			http.Error(w, "range must be one of 6h, 24h, 7d, 30d", http.StatusBadRequest)
			return
		}
		b, err := s.historyJSON(r.Context(), rng)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(b) //nolint:gosec // G705: rng is one of services.Spans; b is JSON Warden built
	})
	mux.HandleFunc("GET /metrics", func(w http.ResponseWriter, r *http.Request) {
		counts, err := s.J.Counts(r.Context())
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		kinds := make([]string, 0, len(counts))
		for k := range counts {
			kinds = append(kinds, k)
		}
		sort.Strings(kinds)
		var b strings.Builder
		b.WriteString("# HELP warden_journal_events_total Journal events by kind.\n# TYPE warden_journal_events_total counter\n")
		for _, k := range kinds {
			fmt.Fprintf(&b, "warden_journal_events_total{kind=%q} %d\n", k, counts[k])
		}
		enabled := 0
		if s.Enabled {
			enabled = 1
		}
		fmt.Fprintf(&b, "# HELP warden_enabled 1 when Warden investigates alerts.\n# TYPE warden_enabled gauge\nwarden_enabled %d\n", enabled)
		s.tokenMetrics(&b)
		s.credMetrics(&b)
		fmt.Fprintf(&b, "# HELP warden_build_info Running build.\n# TYPE warden_build_info gauge\nwarden_build_info{version=%q} 1\n", s.Version)
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		_, _ = w.Write([]byte(b.String()))
	})
}

// mapJSON builds (or reuses, within MapTTL) the encoded status map with each
// namespace's latest investigation attached.
func (s *Server) mapJSON(ctx context.Context) ([]byte, error) {
	s.mapMu.Lock()
	defer s.mapMu.Unlock()
	if s.mapLast != nil && time.Since(s.mapAt) < MapTTL {
		return s.mapLast, nil
	}
	bctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	m, err := s.Map.Build(bctx)
	if err != nil {
		return nil, err
	}
	if evs, err := s.J.List(ctx, KindInvestigated, 100); err == nil {
		seen := make([]statusmap.Seen, 0, len(evs))
		for _, e := range evs {
			var b investigate.Bundle
			if json.Unmarshal(e.Payload, &b) != nil {
				continue
			}
			seen = append(seen, statusmap.Seen{
				Investigation: statusmap.Investigation{ID: b.ID, Alert: b.Alert.Name(), TS: e.TS},
				Namespace:     b.Namespace,
			})
		}
		m.Attach(seen)
	}
	out, err := json.Marshal(m)
	if err != nil {
		return nil, err
	}
	s.mapLast, s.mapAt = out, time.Now()
	return out, nil
}

// servicesJSON builds (or reuses, within ServicesTTL) the encoded services view.
func (s *Server) servicesJSON(ctx context.Context) ([]byte, error) {
	s.svcMu.Lock()
	defer s.svcMu.Unlock()
	if s.svcLast != nil && time.Since(s.svcAt) < ServicesTTL {
		return s.svcLast, nil
	}
	bctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	v, err := s.Services.Build(bctx)
	if err != nil {
		return nil, err
	}
	out, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	s.svcLast, s.svcAt = out, time.Now()
	return out, nil
}

type histEntry struct {
	at  time.Time
	out []byte
}

// historyJSON builds (or reuses) one range's history. A range is reused for
// one step, so the page can poll without re-running the queries.
func (s *Server) historyJSON(ctx context.Context, rng string) ([]byte, error) {
	s.histMu.Lock()
	defer s.histMu.Unlock()
	ttl := services.Spans[rng].Step
	if ttl > 5*time.Minute {
		ttl = 5 * time.Minute
	}
	if e, ok := s.hist[rng]; ok && time.Since(e.at) < ttl {
		return e.out, nil
	}
	bctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	h, err := s.Services.History(bctx, rng)
	if err != nil {
		return nil, err
	}
	out, err := json.Marshal(h)
	if err != nil {
		return nil, err
	}
	if s.hist == nil {
		s.hist = map[string]histEntry{}
	}
	s.hist[rng] = histEntry{time.Now(), out}
	return out, nil
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}
