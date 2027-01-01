// Command warden investigates platform alerts (Homelab ADR 0011): alertmanager
// posts an alert, Warden collects read-only evidence — pods, logs, events,
// ArgoCD, nodes, the alert's metric, the knowledge base — journals the bundle
// and pushes a digest to ntfy. Phase 1a: no model, no writes, anywhere.
package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
	_ "time/tzdata" // IANA zones for WARDEN_SUMMARY_TZ (distroless has none)

	"github.com/Blacklotus89898/Warden/internal/authjwt"
	"github.com/Blacklotus89898/Warden/internal/console"
	"github.com/Blacklotus89898/Warden/internal/creds"
	"github.com/Blacklotus89898/Warden/internal/fix"
	"github.com/Blacklotus89898/Warden/internal/fixer"
	"github.com/Blacklotus89898/Warden/internal/gh"
	"github.com/Blacklotus89898/Warden/internal/investigate"
	"github.com/Blacklotus89898/Warden/internal/journal"
	"github.com/Blacklotus89898/Warden/internal/kb"
	"github.com/Blacklotus89898/Warden/internal/kube"
	"github.com/Blacklotus89898/Warden/internal/kuma"
	"github.com/Blacklotus89898/Warden/internal/notify"
	"github.com/Blacklotus89898/Warden/internal/server"
	"github.com/Blacklotus89898/Warden/internal/services"
	"github.com/Blacklotus89898/Warden/internal/setup"
	"github.com/Blacklotus89898/Warden/internal/statusmap"
	"github.com/Blacklotus89898/Warden/internal/vm"
)

// version is stamped at build time (-ldflags "-X main.version=<sha>").
var version = "dev"

func main() {
	addr := flag.String("addr", ":8080", "listen address")
	dbPath := flag.String("db", "data/warden.db", "journal database path")
	snapshot := flag.String("snapshot", "", "write a checked copy of -db to this new file and exit (nightly backup; opens -db read-only)")
	snapshotDir := flag.String("snapshot-dir", "", "like -snapshot, into this directory as warden-<UTC time>.db, then delete its older copies beyond -keep")
	keep := flag.Int("keep", 7, "copies -snapshot-dir keeps")
	flag.Parse()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	if *snapshot != "" {
		n, err := journal.SnapshotFile(context.Background(), *dbPath, *snapshot)
		if err != nil {
			logger.Error("snapshot", "err", err)
			os.Exit(1)
		}
		logger.Info("snapshot written", "from", *dbPath, "to", *snapshot, "events", n)
		return
	}
	if *snapshotDir != "" {
		r, err := journal.SnapshotRotate(context.Background(), *dbPath, *snapshotDir, *keep, time.Now())
		if r.Path != "" {
			logger.Info("snapshot written", "from", *dbPath, "to", r.Path, "events", r.Events, "removed", len(r.Removed))
		}
		if err != nil {
			logger.Error("snapshot", "err", err)
			os.Exit(1)
		}
		return
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := os.MkdirAll(filepath.Dir(*dbPath), 0o750); err != nil {
		logger.Error("create data dir", "err", err)
		os.Exit(1)
	}
	j, err := journal.Open(ctx, *dbPath)
	if err != nil {
		logger.Error("open journal", "err", err)
		os.Exit(1)
	}
	defer j.Close()
	// Journal retention (Homelab ADR 0011 amendment 2026-12-30). A value that
	// doesn't parse keeps everything: misconfiguration never deletes.
	if days, err := journal.RetentionDays(os.Getenv("WARDEN_RETENTION_DAYS")); err != nil {
		logger.Error("journal retention off", "err", err)
	} else {
		go journal.RunRetention(ctx, j, days, logger)
	}

	kc, err := kube.InCluster()
	if err != nil {
		logger.Error("kubernetes client (Warden runs in-cluster)", "err", err)
		os.Exit(1)
	}
	// "label=dir,label=dir": git-synced knowledge roots (ADR 0011 §6).
	var roots []kb.Root
	for _, kv := range strings.Split(envOr("WARDEN_KB_ROOTS", ""), ",") {
		if l, d, ok := strings.Cut(strings.TrimSpace(kv), "="); ok {
			roots = append(roots, kb.Root{Label: l, Dir: d})
		}
	}
	enabled := envOr("WARDEN_ENABLED", "true") != "false"
	daily, _ := strconv.Atoi(envOr("WARDEN_DAILY_CAP", "40"))
	metrics := &vm.Client{Base: envOr("WARDEN_VM_URL", "http://vmsingle-vmstack.monitoring.svc:8428")}
	// "label=namespace,…": front-door hosts whose first label is neither a
	// namespace nor an app name (grafana.lab.home → monitoring).
	hosts := map[string]string{}
	for _, kv := range strings.Split(envOr("WARDEN_MAP_HOSTS", ""), ",") {
		if l, ns, ok := strings.Cut(strings.TrimSpace(kv), "="); ok {
			hosts[l] = ns
		}
	}
	// Uptime Kuma's public status page (unauthenticated, read-only).
	// WARDEN_KUMA_URL=off drops the monitors; the signals still show.
	var kumaClient services.Kuma
	if u := envOr("WARDEN_KUMA_URL", "http://uptime-kuma.monitoring.svc:3001"); u != "off" {
		kumaClient = &kuma.Client{Base: u, Slug: envOr("WARDEN_KUMA_SLUG", "homelab")}
	}
	// "Monitor name=namespace;…" for monitors whose name resolves to no
	// namespace on its own (VictoriaMetrics → monitoring). ';'-separated
	// because monitor names may contain commas.
	monNS := map[string]string{}
	for _, kv := range strings.Split(os.Getenv("WARDEN_KUMA_MAP"), ";") {
		if name, ns, ok := strings.Cut(kv, "="); ok {
			monNS[strings.TrimSpace(name)] = strings.TrimSpace(ns)
		}
	}
	// The console's user comes from authentik's signed JWT, verified against
	// the provider's public JWKS. Without it the username header is trusted,
	// which any client can forge: development only.
	auth, localUser, err := authFromEnv(os.Getenv)
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}
	switch {
	case auth != nil && auth.Audience == "":
		logger.Error("WARDEN_AUTH_AUDIENCE is not set: the console refuses every sign-in until it is (the rest of Warden runs)")
	case localUser != "":
		logger.Warn("local single-user mode: reach Warden only through port-forward", "user", localUser)
	case auth == nil:
		logger.Warn("WARDEN_AUTH_JWKS_URL is not set: the console trusts the user header as-is (development only)")
	}
	// The token Alertmanager sends; also needed to read /investigations.
	apiToken, err := apiTokenFromEnv(os.Getenv)
	if err != nil {
		logger.Error("API token", "err", err)
		os.Exit(1)
	}
	if apiToken == nil {
		logger.Warn("WARDEN_API_TOKEN_FILE is not set: anything that reaches this port can post alerts and read /investigations")
	}
	// Daily summary push: WARDEN_SUMMARY_AT=HH:MM in WARDEN_SUMMARY_TZ (IANA,
	// default UTC). Empty = off.
	summary, err := server.ParseSummaryAt(os.Getenv("WARDEN_SUMMARY_AT"), os.Getenv("WARDEN_SUMMARY_TZ"))
	if err != nil {
		logger.Error("daily summary off", "err", err)
	}
	summary.Disk = metrics
	ceiling, err := fix.ParseMi(envOr("WARDEN_FIX_CEILING", "2Gi"))
	if err != nil {
		logger.Error("WARDEN_FIX_CEILING not understood: using 2Gi", "err", err)
		ceiling = fix.DefaultCeilingMi
	}
	// Grafana flame graph dashboard for the /services and console links.
	profiles := linkURL(os.Getenv("WARDEN_PROFILES_URL"))
	if profiles == "" && os.Getenv("WARDEN_PROFILES_URL") != "" {
		logger.Error("WARDEN_PROFILES_URL must be an absolute http(s) URL: no flame graph links")
	}
	// Optional second channel (Homelab ADR 0011 amendment 2026-12-30 (2)):
	// the same redacted push, to a webhook URL read from a mounted file.
	var notifier server.Notifier = notify.Ntfy{URL: os.Getenv("WARDEN_NTFY_URL"), Topic: envOr("WARDEN_NTFY_TOPIC", "warden")}
	if f := os.Getenv("WARDEN_WEBHOOK_URL_FILE"); f != "" {
		if format, err := notify.ParseFormat(os.Getenv("WARDEN_WEBHOOK_FORMAT")); err != nil {
			logger.Error("webhook off", "err", err)
		} else {
			notifier = notify.Multi{notifier, notify.Webhook{URLFile: f, Format: format}}
		}
	}
	srv := &server.Server{
		J: j, Enabled: enabled, DailyCap: daily, Log: logger, Version: version,
		Runner: &investigate.Investigator{
			Kube:    kc,
			Metrics: metrics,
			KB:      &kb.Index{Roots: roots},
			Hosts:   hosts,
			Ceiling: ceiling,
		},
		Map:      &statusmap.Builder{Kube: kc, Metrics: metrics, Hosts: hosts},
		Services: &services.Builder{Kube: kc, Metrics: metrics, Kuma: kumaClient, Hosts: hosts, MonitorNS: monNS, ProfilesURL: profiles},
		Console:  &console.Console{Kube: kc, Metrics: metrics, J: j, ProfilesURL: profiles},
		// Pushes link to their investigation here; the gateway puts /console
		// behind authentik, which sets the user header on every request.
		PublicURL:  os.Getenv("WARDEN_PUBLIC_URL"),
		GrafanaURL: os.Getenv("WARDEN_GRAFANA_URL"),
		Summary:    summary,
		Auth:       auth,
		// Where the gateway puts the signed JWT (default X-Authentik-Jwt).
		TokenHeader: strings.TrimSpace(os.Getenv("WARDEN_AUTH_JWT_HEADER")),
		UserHeader:  envOr("WARDEN_USER_HEADER", "X-Authentik-Username"),
		LocalUser:   localUser,
		APIToken:    apiToken,
		Notify:      notifier,
	}
	if p := os.Getenv("WARDEN_CREDENTIALS_FILE"); p != "" {
		srv.Creds = func() ([]creds.Item, error) { return creds.Load(p) } // re-read: ConfigMap edits show without a restart
	}
	srv.Fixer = fixerFromEnv(logger, j, enabled, ceiling, srv.InvestigationURL)
	// Setup checks (/console/setup): the same clients, read-only.
	var channels []string
	if os.Getenv("WARDEN_NTFY_URL") != "" {
		channels = append(channels, "ntfy")
	}
	if _, ok := notifier.(notify.Multi); ok {
		channels = append(channels, "webhook")
	}
	srv.Setup = &setup.Inputs{Kube: kc, Metrics: metrics, MetricsURL: metrics.Base, KBRoots: len(roots), Notifiers: channels}
	srv.Start(ctx)
	_, _ = j.Append(ctx, "service.started", "", map[string]any{
		"version": version, "enabled": enabled, "daily_cap": daily, "kb_roots": roots,
		"notify": os.Getenv("WARDEN_NTFY_URL") != "", "fix_prs": srv.Fixer != nil,
		"local_user": localUser != "",
	})

	mux := http.NewServeMux()
	srv.Routes(mux)
	hs := &http.Server{Addr: *addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	errCh := make(chan error, 1)
	go func() { errCh <- hs.ListenAndServe() }()
	logger.Info("warden listening", "addr", *addr, "version", version, "enabled", enabled, "kb_roots", len(roots))
	select {
	case <-ctx.Done():
	case err := <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server", "err", err)
		}
	}
	sctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = hs.Shutdown(sctx)
}

// linkURL keeps an absolute http(s) URL for a page link and drops anything
// else, so a bad setting means no link rather than a javascript: href.
func linkURL(s string) string {
	u, err := url.Parse(s)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return ""
	}
	return s
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

// fixerFromEnv builds the fix-PR opener (Homelab ADR 0011 amendment
// 2026-12-23 (2)). nil (fixes stay in the bundle) unless WARDEN_FIX_ENABLED
// is true and the repo and token file are set.
func fixerFromEnv(logger *slog.Logger, j *journal.Journal, enabled bool, ceiling int64, link func(string) string) server.FixHandler {
	if os.Getenv("WARDEN_FIX_ENABLED") != "true" {
		return nil
	}
	repo, tokenFile := os.Getenv("WARDEN_FIX_REPO"), os.Getenv("WARDEN_FIX_TOKEN_FILE")
	tok, err := os.ReadFile(tokenFile) // #nosec G304 G703 -- operator-set path to the mounted Secret
	if repo == "" || tokenFile == "" || err != nil || len(strings.TrimSpace(string(tok))) == 0 {
		logger.Error("fix PRs off: WARDEN_FIX_REPO and a readable WARDEN_FIX_TOKEN_FILE are required")
		return nil
	}
	capN, _ := strconv.Atoi(envOr("WARDEN_FIX_DAILY_CAP", "5"))
	var folders []string
	for _, f := range strings.Split(envOr("WARDEN_FIX_FOLDERS", "services/"), ",") {
		if f = strings.TrimSpace(f); f != "" {
			folders = append(folders, f)
		}
	}
	return &fixer.Fixer{
		GH: &gh.Client{Repo: repo, Token: strings.TrimSpace(string(tok))},
		J:  j, Send: enabled, On: true, DailyCap: capN, Base: "main", Folders: folders,
		RulesPath: envOr("WARDEN_FIX_RULES", "services/warden/fix-rules.yaml"), Link: link,
	}
}

// apiTokenFromEnv returns the reader for the bearer token in
// WARDEN_API_TOKEN_FILE: nil when it is unset, and an error when it is set but
// holds no token, so a broken mount never means an open webhook.
func apiTokenFromEnv(getenv func(string) string) (func() (string, error), error) {
	p := getenv("WARDEN_API_TOKEN_FILE")
	if p == "" {
		return nil, nil
	}
	read := func() (string, error) {
		b, err := os.ReadFile(p) // #nosec G304 G703 -- operator-set path to the mounted Secret
		return strings.TrimSpace(string(b)), err
	}
	tok, err := read()
	if err != nil {
		return nil, err
	}
	if tok == "" {
		return nil, errors.New("WARDEN_API_TOKEN_FILE is empty")
	}
	return read, nil
}

// authFromEnv picks how the console knows its user: a gateway's signed JWT
// (WARDEN_AUTH_JWKS_URL), or single-user mode (WARDEN_LOCAL_USER), never both.
// Neither: the user header is trusted as-is (development only).
func authFromEnv(getenv func(string) string) (*authjwt.Verifier, string, error) {
	jwks, local := getenv("WARDEN_AUTH_JWKS_URL"), strings.TrimSpace(getenv("WARDEN_LOCAL_USER"))
	if jwks != "" && local != "" {
		return nil, "", errors.New("WARDEN_LOCAL_USER and WARDEN_AUTH_JWKS_URL are both set: pick one")
	}
	if jwks != "" {
		return &authjwt.Verifier{JWKSURL: jwks, Issuer: getenv("WARDEN_AUTH_ISSUER"), Audience: getenv("WARDEN_AUTH_AUDIENCE"),
			UserClaim: strings.TrimSpace(getenv("WARDEN_AUTH_USER_CLAIM"))}, "", nil
	}
	return nil, local, nil
}
