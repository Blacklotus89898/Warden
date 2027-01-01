// Package setup runs Warden's setup checks (backlog W02): can it read the
// cluster and the metrics, has an alert arrived, who can sign in, where do
// pushes go. Each problem names its own remedy, so a new operator gets from
// install to a first investigation without reading the source.
//
// The checks read only what Warden already reads (two GETs from the kube
// catalogue, one instant query) and the server's own state. The support
// export carries the checks, the version and the names of the WARDEN_*
// variables that are set, never a value.
package setup

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/Blacklotus89898/Warden/internal/kube"
	"github.com/Blacklotus89898/Warden/internal/redact"
	"github.com/Blacklotus89898/Warden/internal/vm"
)

// Page is the setup view, served at /console/setup.
//
//go:embed setup.html
var Page []byte

// Status of one check.
type Status string

const (
	OK   Status = "ok"
	Warn Status = "warn" // works, but a team install should change it
	Fail Status = "fail" // a part of Warden does not work
	Off  Status = "off"  // optional and not in use
)

// Check is one line of the setup page.
type Check struct {
	Name   string `json:"name"`
	Title  string `json:"title"`
	Status Status `json:"status"`
	Detail string `json:"detail"`
	Remedy string `json:"remedy,omitempty"`
}

// Names is the fixed list of checks, in page order (pinned by a test).
var Names = []string{"kubernetes", "metrics", "alerts", "api-token", "investigations", "argocd", "notifications", "sign-in", "knowledge", "fix-prs"}

// Kube is the read the checks need (kube.Client implements it).
type Kube interface {
	GetJSON(ctx context.Context, path string, q url.Values, out any) error
}

// Metrics runs instant queries (vm.Client implements it).
type Metrics interface {
	Query(ctx context.Context, expr string, max int) ([]vm.Sample, error)
}

// Inputs are the sources and the server state the checks read.
type Inputs struct {
	Kube       Kube
	Metrics    Metrics // nil = no metrics source
	MetricsURL string
	Enabled    bool
	TokenSet   bool
	// Received and LastReceived count alert posts Warden accepted; Refused
	// counts posts refused for a missing or wrong API token since start.
	Received     int64
	LastReceived time.Time
	Refused      int64
	Notifiers    []string // "ntfy", "webhook"
	SignIn       string   // "oidc", "header", "local" or "" (none)
	KBRoots      int
	FixPRs       bool
	Now          time.Time
}

const argoPath = "/apis/argoproj.io/v1alpha1/namespaces/argocd/applications"

const checkTime = 5 * time.Second

// Run runs every check, in Names order. It never fails: a broken source is
// a failed check.
func Run(ctx context.Context, in Inputs) []Check {
	out := []Check{
		kubernetes(ctx, in),
		metrics(ctx, in),
		alerts(in),
		apiToken(in),
		investigations(in),
		argocd(ctx, in),
		notifications(in),
		signIn(in),
		knowledge(in),
		fixPRs(in),
	}
	for i := range out {
		out[i].Name = Names[i]
		out[i].Detail = redact.Truncate(out[i].Detail, 300)
	}
	return out
}

// clean redacts text from outside Warden (errors, URLs). Warden's own
// wording is left alone: "Bearer token" must not read "Bearer [redacted]".
func clean(s string) string { return redact.String(s) }

func forbidden(err error) bool { return err != nil && strings.Contains(err.Error(), "HTTP 403") }

func kubernetes(ctx context.Context, in Inputs) Check {
	c := Check{Title: "Kubernetes read access"}
	cctx, cancel := context.WithTimeout(ctx, checkTime)
	defer cancel()
	var nodes kube.List[struct{}]
	err := in.Kube.GetJSON(cctx, "/api/v1/nodes", nil, &nodes)
	switch {
	case err == nil:
		c.Status, c.Detail = OK, fmt.Sprintf("listed %d node(s)", len(nodes.Items))
	case forbidden(err):
		c.Status, c.Detail = Fail, clean(err.Error())
		c.Remedy = "Warden's service account may not list nodes. Install with the chart (it creates the read-only ClusterRole and binding), or compare your binding with charts/warden/tests/clusterrole.golden.yaml."
	default:
		c.Status, c.Detail = Fail, clean(err.Error())
		c.Remedy = "Warden cannot reach the Kubernetes API server. It must run in the cluster with its service account token mounted; check the pod's NetworkPolicy allows egress to the API server."
	}
	return c
}

func metrics(ctx context.Context, in Inputs) Check {
	c := Check{Title: "Metrics (Prometheus-compatible)"}
	where := "metrics.url in the chart, WARDEN_VM_URL in the pod"
	if in.Metrics == nil {
		c.Status, c.Detail = Warn, "no metrics source configured"
		c.Remedy = "Set " + where + " to your Prometheus or VictoriaMetrics URL. Investigations still run; they lack the alert's metric and the services page stays empty."
		return c
	}
	cctx, cancel := context.WithTimeout(ctx, checkTime)
	defer cancel()
	s, err := in.Metrics.Query(cctx, "up", 1)
	switch {
	case err != nil:
		c.Status, c.Detail = Fail, clean(fmt.Sprintf("query up at %s: %v", in.MetricsURL, err))
		c.Remedy = "Check " + where + " (in-cluster service DNS and port) and that the NetworkPolicy allows egress to it."
	case len(s) == 0:
		c.Status, c.Detail = Warn, clean(in.MetricsURL)+" answered, but `up` has no series"
		c.Remedy = "The URL works but holds no scrape data. Point " + where + " at the Prometheus that scrapes this cluster."
	default:
		c.Status, c.Detail = OK, clean(in.MetricsURL)+" answers queries"
	}
	return c
}

func alerts(in Inputs) Check {
	c := Check{Title: "Alerts from Alertmanager"}
	switch {
	case in.Refused > 0:
		c.Status, c.Detail = Fail, fmt.Sprintf("%d alert post(s) refused since start: missing or wrong API token", in.Refused)
		c.Remedy = "Alertmanager's Warden receiver must send the same token: http_config.authorization {type: Bearer, credentials_file: <mounted token>}. The chart's token is in the Secret named by api.existingSecret, or <Warden Service>-api."
	case in.Received == 0:
		c.Status, c.Detail = Warn, "no alert received yet"
		c.Remedy = "Add a webhook receiver to Alertmanager with url http://<Warden Service>.<namespace>.svc:8080/alerts (kubectl -n <namespace> get svc shows the name) and send_resolved: true, route your alerts to it, and list Alertmanager's namespace in networkPolicy.allowedNamespaces. Or start one now: Console → Investigate now."
	default:
		c.Status = OK
		c.Detail = fmt.Sprintf("%d alert(s) received", in.Received)
		if !in.LastReceived.IsZero() {
			c.Detail += ", last " + ago(in.Now.Sub(in.LastReceived))
		}
	}
	return c
}

func apiToken(in Inputs) Check {
	c := Check{Title: "API token on /alerts and /investigations"}
	if in.TokenSet {
		c.Status, c.Detail = OK, "set: posts and API reads need the Bearer token"
		return c
	}
	c.Status, c.Detail = Warn, "not set: anyone who can reach the Service can post alerts and read investigations"
	c.Remedy = "Install with the chart (it generates one), or mount a token and set WARDEN_API_TOKEN_FILE."
	return c
}

func investigations(in Inputs) Check {
	c := Check{Title: "Investigations"}
	if in.Enabled {
		c.Status, c.Detail = OK, "on: each new alert is investigated"
		return c
	}
	c.Status, c.Detail = Warn, "journal only: alerts are recorded, not investigated"
	c.Remedy = "Set warden.enabled: true in the chart (WARDEN_ENABLED=true)."
	return c
}

func argocd(ctx context.Context, in Inputs) Check {
	c := Check{Title: "Argo CD (optional)"}
	cctx, cancel := context.WithTimeout(ctx, checkTime)
	defer cancel()
	var apps kube.List[struct{}]
	err := in.Kube.GetJSON(cctx, argoPath, nil, &apps)
	switch {
	case err == nil:
		c.Status, c.Detail = OK, fmt.Sprintf("%d Application(s) in namespace argocd", len(apps.Items))
	case errors.Is(err, kube.ErrNotFound):
		c.Status, c.Detail = Off, "not installed (or not in namespace argocd): the change timeline shows rollouts and jobs only"
	case forbidden(err):
		c.Status, c.Detail = Fail, clean(err.Error())
		c.Remedy = "Argo CD is installed but Warden may not read Applications. Upgrade with the chart: its ClusterRole includes applications.argoproj.io (get, list)."
	default:
		c.Status, c.Detail = Fail, clean(err.Error())
		c.Remedy = "Reading Argo CD Applications failed; the change timeline misses syncs until it works."
	}
	return c
}

func notifications(in Inputs) Check {
	c := Check{Title: "Notifications"}
	if len(in.Notifiers) > 0 {
		c.Status, c.Detail = OK, "pushes go to "+strings.Join(in.Notifiers, " and ")
		return c
	}
	c.Status, c.Detail = Warn, "no channel: investigations are only in the console"
	c.Remedy = "Set notify.ntfy.url (WARDEN_NTFY_URL), or notify.webhook.existingSecret for a Slack incoming webhook or a JSON endpoint (WARDEN_WEBHOOK_URL_FILE)."
	return c
}

func signIn(in Inputs) Check {
	c := Check{Title: "Console sign-in"}
	team := "For a team, set auth.mode: oidc behind a gateway that signs a JWT (oauth2-proxy, Pomerium, Cloudflare Access, authentik), with auth.jwksUrl, issuer and audience."
	switch in.SignIn {
	case "oidc":
		c.Status, c.Detail = OK, "signed JWT from the gateway, checked against its keys"
	case "header":
		c.Status, c.Detail = Warn, "trusts a user header set by the proxy, with no signature"
		c.Remedy = "Safe only while nothing but the proxy can reach Warden. " + team
	case "local":
		c.Status, c.Detail = Warn, "local mode: one user, reach Warden through port-forward only"
		c.Remedy = team
	default:
		c.Status, c.Detail = Fail, "no sign-in configured: console writes are refused"
		c.Remedy = "Set auth.mode in the chart: local for one person, oidc for a team. " + team
	}
	return c
}

func knowledge(in Inputs) Check {
	c := Check{Title: "Runbooks (optional)"}
	if in.KBRoots > 0 {
		c.Status, c.Detail = OK, fmt.Sprintf("%d runbook folder(s) searched for each alert", in.KBRoots)
		return c
	}
	c.Status, c.Detail = Off, "no runbook folders: set kb.roots to link matching runbooks in each investigation"
	return c
}

func fixPRs(in Inputs) Check {
	c := Check{Title: "Fix pull requests (optional)"}
	if in.FixPRs {
		c.Status, c.Detail = OK, "on: matching fixes open a pull request you review"
		return c
	}
	c.Status, c.Detail = Off, "off: suggested fixes show on the evidence page only (fix.enabled to turn on)"
	return c
}

func ago(d time.Duration) string {
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	case d < 48*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	}
	return fmt.Sprintf("%dd ago", int(d.Hours()/24))
}

// Report is the support export.
type Report struct {
	Version string    `json:"version"`
	At      time.Time `json:"at"`
	Checks  []Check   `json:"checks"`
	// Set names the WARDEN_* variables present in the pod, never values.
	Set []string `json:"set"`
}

// Export builds the support export from the checks and the environment
// (os.Environ form). Only WARDEN_* names are kept; every value is dropped.
func Export(checks []Check, version string, at time.Time, environ []string) Report {
	r := Report{Version: version, At: at.UTC(), Checks: checks, Set: []string{}}
	for _, kv := range environ {
		name, _, _ := strings.Cut(kv, "=")
		if strings.HasPrefix(name, "WARDEN_") {
			r.Set = append(r.Set, name)
		}
	}
	sort.Strings(r.Set)
	return r
}
