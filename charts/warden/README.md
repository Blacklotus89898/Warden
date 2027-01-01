# Warden Helm chart

Warden is a read-only incident investigator: Alertmanager sends it alerts,
it collects the evidence (pods, logs, events, Argo CD, nodes, the alert's
metric, your knowledge base), journals it, and suggests fixes for a human to
apply. Try it first on kind: [docs/quickstart.md](../../docs/quickstart.md).

## Install and upgrade

```bash
helm install warden oci://ghcr.io/blacklotus89898/charts/warden -n warden --create-namespace
helm upgrade warden oci://ghcr.io/blacklotus89898/charts/warden -n warden --reset-then-reuse-values
```

`--reset-then-reuse-values` (Helm 3.14+) keeps your values and takes the new
chart's defaults for the rest. Plain `--reuse-values` keeps the old defaults
too, so a safer default (such as the NetworkPolicy) never reaches you.

**Upgrading from 0.3.0 or older:** Warden now refuses alerts without its API
token. Until Alertmanager sends it, alerts get a 401 and are **not
investigated**. Follow the install notes (`helm get notes warden -n warden`)
right after the upgrade. The NetworkPolicy is also on by default, admitting
only `monitoring`, and the Ingress now routes only `/map`, `/services` and
`/console`.

Pin a version with `--version 0.y.z`; the chart's `appVersion` is the
image tag it runs (`image.tag` and `image.digest` override it). Then add the
Alertmanager receiver the install notes print. The journal lives on a 1Gi
PVC that `helm uninstall` keeps (`helm.sh/resource-policy: keep`).

Needs Kubernetes 1.25+ and a Prometheus-compatible query API (Prometheus,
kube-prometheus-stack, VictoriaMetrics). Argo CD is optional: without it,
investigations skip the Argo CD step and say so, and `/services` lists the
namespaces that have metrics.

## Values

| Key | Default | Meaning |
|-----|---------|---------|
| `image.repository` | `ghcr.io/blacklotus89898/warden` | image |
| `image.tag` | `""` (the chart's appVersion) | image tag |
| `image.digest` | `""` | `sha256:…`; wins over the tag |
| `image.pullPolicy` | `IfNotPresent` | |
| `warden.enabled` | `true` | `false`: alerts are journaled as skipped; nothing is investigated or pushed |
| `warden.dailyCap` | `40` | investigations per day; beyond it alerts are journaled as skipped |
| `metrics.url` | `http://kube-prometheus-stack-prometheus.monitoring.svc:9090` | Prometheus-compatible API for the alert's metric and the services page |
| `api.existingSecret` | `""` | Secret with a `token` key: the bearer token `/alerts` and `/investigations` need. Set it with Argo CD and other tools that only render the chart |
| `api.token` | `""` | or the token itself (16+ characters). Both empty: generated into Secret `<release>-api` and kept on upgrades |
| `auth.mode` | `local` | `local`, `header` or `oidc` (see Security) |
| `auth.localUser` | `admin` | the one user in local mode |
| `auth.userHeader` | `X-Authentik-Username` | header mode: the header holding the user |
| `auth.jwksUrl` | `""` | oidc: the provider's JWKS URL (required) |
| `auth.issuer` | `""` | oidc: expected `iss` |
| `auth.audience` | `""` | oidc: expected `aud` |
| `auth.jwtHeader` | `X-Authentik-Jwt` | oidc: the header your gateway puts the signed JWT in; `Authorization` takes a Bearer token (oauth2-proxy `--pass-authorization-header`, Pomerium `X-Pomerium-Jwt-Assertion`, Cloudflare Access `Cf-Access-Jwt-Assertion`, Google IAP `X-Goog-Iap-Jwt-Assertion`) |
| `auth.userClaim` | `preferred_username` | oidc: the claim shown as the user (`email` for Cloudflare Access and IAP); missing falls back to `sub` |
| `notify.ntfy.url` | `""` | ntfy server for digests; empty: no pushes |
| `notify.ntfy.topic` | `warden` | ntfy topic |
| `notify.webhook.existingSecret` | `""` | Secret with key `url` (Slack incoming webhook or JSON endpoint, https); every push also goes there. Empty: off |
| `notify.webhook.format` | `json` | `json` or `slack` |
| `journal.retentionDays` | `90` | prune journal events older than this (0: keep everything); diagnoses, fix records and their investigations are always kept |
| `backup.enabled` | `false` | nightly CronJob: a checked copy of the journal into `backup.existingClaim` as `warden-<UTC time>.db`; runs on Warden's node (the journal volume is ReadWriteOnce). Copies are not encrypted: move them off the cluster yourself |
| `backup.existingClaim` | `""` | PVC for the copies (required when enabled); must be writable by uid/gid 65532 |
| `backup.schedule` | `17 3 * * *` | cron schedule (cluster time zone) |
| `backup.keep` | `7` | copies kept |
| `kuma.url` | `off` | Uptime Kuma base URL; `off` disables it |
| `kuma.slug` | `""` | Uptime Kuma status page slug |
| `kb.roots` | `""` | knowledge-base folders to search (`name=path,…`), mounted with `extraVolumes`/`extraVolumeMounts` |
| `mapHosts` | `""` | status map hosts (README "Status map") |
| `publicUrl` | `""` | Warden's URL, for links in digests |
| `grafanaUrl` | `""` | Grafana base URL, for links from the console |
| `profilesUrl` | `""` | Grafana flame graph dashboard; `/services` rows and the console link to it per namespace |
| `summary.at` | `""` | daily summary time, `HH:MM` |
| `summary.tz` | `""` | its time zone, e.g. `America/Toronto` |
| `fix.enabled` | `false` | open suggested fixes as pull requests |
| `fix.repo` | `""` | `owner/repo` of your GitOps repo (required with fix) |
| `fix.folders` | `services/` | folders Warden may edit, comma-separated |
| `fix.rulesPath` | `.github/warden/fix-rules.yaml` | pre-approved rules, read from `fix.repo` |
| `fix.dailyCap` | `5` | fix PRs per day |
| `fix.ceiling` | `2Gi` | raise-memory never suggests above this (PRs on or off) |
| `fix.existingSecret` | `""` | Secret with a `token` key (preferred) |
| `fix.token` | `""` | or the token itself; the chart then creates the Secret |
| `credentials.json` | `""` | credentials inventory JSON (names and dates, never values) |
| `persistence.size` | `1Gi` | journal volume |
| `persistence.storageClass` | `""` | default class when empty |
| `persistence.existingClaim` | `""` | use this PVC instead |
| `resources` | requests 50m / 128Mi, limit 256Mi | `GOMEMLIMIT` is set to 85% of the memory limit, which must be a whole number of Mi or Gi |
| `service.port` | `8080` | |
| `ingress.enabled` | `false` | routes only `/map`, `/services` and `/console`; refused with `auth.mode=local` |
| `ingress.className` | `""` | |
| `ingress.host` | `""` | required with ingress |
| `ingress.annotations` | `{}` | |
| `ingress.tls` | `[]` | |
| `serviceMonitor.enabled` | `false` | Prometheus Operator scrape of `/metrics` |
| `vmServiceScrape.enabled` | `false` | VictoriaMetrics operator scrape |
| `prometheusRule.enabled` | `false` | Warden's own alerts: WardenDown, WardenNotifyFailing, WardenRejectingAlerts, WardenSkippingAlerts; needs `serviceMonitor.enabled` |
| `vmRule.enabled` | `false` | the same alerts as a VMRule; needs `vmServiceScrape.enabled` |
| `serviceMonitor.labels`, `vmServiceScrape.labels`, `prometheusRule.labels`, `vmRule.labels` | `{}` | extra labels; a stock kube-prometheus-stack selects only `release: <its release name>` |
| `networkPolicy.enabled` | `true` | only `allowedNamespaces` reach the pod (needs a CNI that enforces NetworkPolicy) |
| `networkPolicy.allowedNamespaces` | `[monitoring]` | Alertmanager's and Prometheus's namespaces, plus your ingress controller's; empty admits nobody |
| `nodeSelector`, `tolerations`, `affinity` | empty | scheduling |
| `podAnnotations` | `{}` | |
| `extraEnv` | `[]` | more `WARDEN_*` variables (README "Configuration") |
| `extraVolumes` | `[]` | more pod volumes (e.g. runbooks for `kb.roots`) |
| `extraVolumeMounts` | `[]` | their mounts in the Warden container |

`values.schema.json` rejects unknown keys and a bad `auth.mode`.

## Security

- **Read-only RBAC.** The ClusterRole grants only `get` and `list` on: pods,
  pods/log, events (core and `events.k8s.io`), nodes, namespaces, services,
  endpoints, persistentvolumeclaims; deployments, statefulsets, daemonsets,
  replicasets; jobs, cronjobs; and Argo CD applications. No secrets, no
  configmaps, no exec, attach, port-forward or proxy, no writes.
  `tests/clusterrole.golden.yaml` pins it and `boundary_test.go` checks it
  covers exactly what Warden's Kubernetes client calls.
- **Local mode is port-forward only.** Everyone who reaches the pod is
  `auth.localUser`, so the chart refuses an Ingress in this mode. Inside the
  cluster, only the NetworkPolicy keeps other pods off the console: don't use
  local mode on a shared cluster whose CNI ignores NetworkPolicy.
- **Header mode** trusts `auth.userHeader` as sent. It is only safe behind a
  proxy that strips that header from clients and sets it itself, with
  nothing else able to reach the pod (use the NetworkPolicy).
- **oidc mode** verifies a signed JWT (RS256 or ES256) from `auth.jwtHeader`
  against `auth.jwksUrl`, with expiry, `auth.audience` (required) and
  `auth.issuer`; use it for a shared install. Any gateway that signs a JWT
  works. The JWKS is cached 10 minutes and a new key ID refetches it (at most
  once a minute), so key rotation needs no restart. Warden does not run the
  login itself and does not use `.well-known` discovery: set the JWKS URL.
- **`/alerts` and `/investigations` need the API token** (`api.*`), sent as
  `Authorization: Bearer`. Refused alerts are counted in
  `warden_alerts_unauthorized_total` and raise WardenRejectingAlerts. To
  rotate, change the Secret in both namespaces: Warden and Alertmanager
  re-read it, no restart. Alert labels stay untrusted text either way.
- **The NetworkPolicy is on by default** and the Ingress never routes
  `/alerts`, `/investigations` or `/metrics`.
- The pod runs as non-root with a read-only root filesystem, no privilege
  escalation, all capabilities dropped and the RuntimeDefault seccomp profile.
- The GitHub token (fix PRs) is mounted as a file, mode 0440, never an
  environment variable. Scope it to one repo.

## Tests

`bash charts/warden/tests/run.sh` lints the chart, renders four value sets
through kubeconform, checks the defaults and the guards, and diffs the
ClusterRole against the golden file. Needs helm, kubeconform and yq.
