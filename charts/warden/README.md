# Warden Helm chart

Warden is a read-only incident investigator: Alertmanager sends it alerts,
it collects the evidence (pods, logs, events, Argo CD, nodes, the alert's
metric, your knowledge base), journals it, and suggests fixes for a human to
apply. Try it first on kind: [docs/quickstart.md](../../docs/quickstart.md).

## Install and upgrade

```bash
helm install warden oci://ghcr.io/blacklotus89898/charts/warden -n warden --create-namespace
helm upgrade warden oci://ghcr.io/blacklotus89898/charts/warden -n warden --reuse-values
```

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
| `auth.mode` | `local` | `local`, `header` or `oidc` (see Security) |
| `auth.localUser` | `admin` | the one user in local mode |
| `auth.userHeader` | `X-Authentik-Username` | header mode: the header holding the user |
| `auth.jwksUrl` | `""` | oidc: the provider's JWKS URL (required) |
| `auth.issuer` | `""` | oidc: expected `iss` |
| `auth.audience` | `""` | oidc: expected `aud` |
| `notify.ntfy.url` | `""` | ntfy server for digests; empty: no pushes |
| `notify.ntfy.topic` | `warden` | ntfy topic |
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
| `ingress.enabled` | `false` | refused with `auth.mode=local` |
| `ingress.className` | `""` | |
| `ingress.host` | `""` | required with ingress |
| `ingress.annotations` | `{}` | |
| `ingress.tls` | `[]` | |
| `serviceMonitor.enabled` | `false` | Prometheus Operator scrape of `/metrics` |
| `vmServiceScrape.enabled` | `false` | VictoriaMetrics operator scrape |
| `prometheusRule.enabled` | `false` | Warden's own alerts: WardenDown, WardenNotifyFailing, WardenSkippingAlerts; needs `serviceMonitor.enabled` |
| `vmRule.enabled` | `false` | the same alerts as a VMRule; needs `vmServiceScrape.enabled` |
| `serviceMonitor.labels`, `vmServiceScrape.labels`, `prometheusRule.labels`, `vmRule.labels` | `{}` | extra labels; a stock kube-prometheus-stack selects only `release: <its release name>` |
| `networkPolicy.enabled` | `false` | only `allowedNamespaces` reach the pod |
| `networkPolicy.allowedNamespaces` | `[monitoring]` | Alertmanager's namespace, plus your ingress controller's |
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
  `auth.localUser`, so the chart refuses an Ingress in this mode.
- **Header mode** trusts `auth.userHeader` as sent. It is only safe behind a
  proxy that strips that header from clients and sets it itself, with
  nothing else able to reach the pod (use the NetworkPolicy).
- **oidc mode** verifies a signed JWT against `auth.jwksUrl`; use it for a
  shared install.
- **`/alerts` is unauthenticated**, like most Alertmanager webhooks. Alert
  labels are treated as untrusted text and redacted before anything leaves
  the journal, and a forged alert costs at most one bounded, read-only
  investigation under the daily cap. To limit who can post, enable
  `networkPolicy` with Alertmanager's namespace.
- The pod runs as non-root with a read-only root filesystem, no privilege
  escalation, all capabilities dropped and the RuntimeDefault seccomp profile.
- The GitHub token (fix PRs) is mounted as a file, mode 0440, never an
  environment variable. Scope it to one repo.

## Tests

`bash charts/warden/tests/run.sh` lints the chart, renders four value sets
through kubeconform, checks the defaults and the guards, and diffs the
ClusterRole against the golden file. Needs helm, kubeconform and yq.
