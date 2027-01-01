# Warden

[![CI](https://github.com/Blacklotus89898/Warden/actions/workflows/ci.yaml/badge.svg)](https://github.com/Blacklotus89898/Warden/actions/workflows/ci.yaml)
[![image](https://github.com/Blacklotus89898/Warden/actions/workflows/build-image.yaml/badge.svg)](https://github.com/Blacklotus89898/Warden/actions/workflows/build-image.yaml)
[![release](https://img.shields.io/github/v/release/Blacklotus89898/Warden)](https://github.com/Blacklotus89898/Warden/releases)
[![Go 1.27](https://img.shields.io/badge/go-1.27-00ADD8?logo=go)](go.mod)
[![image](https://img.shields.io/badge/image-ghcr.io%2Fblacklotus89898%2Fwarden-2496ED?logo=docker)](https://github.com/Blacklotus89898/Warden/pkgs/container/warden)
[![last commit](https://img.shields.io/github/last-commit/Blacklotus89898/Warden)](https://github.com/Blacklotus89898/Warden/commits/main)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue)](LICENSE)

A read-only incident investigator for the homelab. When an alert fires, Warden
collects the evidence (pods, logs, events, ArgoCD, nodes, the alert's metric,
runbooks), journals it and pushes a short digest to your phone. Its pages
show the platform's state, each service's golden signals and history, and a
console where **you** investigate and record what happened. **It reads the
cluster but never writes to it**, and it draws no conclusions: it lays out the
evidence and you decide. When a fixed rule matches (an OOM kill, a bad
rollout), it can open a pull request against the GitOps repo; a person merges
it, or a rule you wrote in advance does ([Fix proposals](#fix-proposals)).

- Decision record: [Homelab ADR 0011](https://github.com/Blacklotus89898/Homelab/blob/main/docs/adr/0011-warden-sre-agent.md)
- Deployment: [Homelab `services/warden`](https://github.com/Blacklotus89898/Homelab/tree/main/services/warden)
- When it misbehaves: [DaVinci runbook `warden.md`](https://github.com/Blacklotus89898/DaVinci/blob/main/docs/runbooks/warden.md)
- Live (LAN only): https://warden.lab.home opens the [map](https://warden.lab.home/map) · [services](https://warden.lab.home/services) · [console](https://warden.lab.home/console) (authentik sign-in) · [health](https://warden.lab.home/health). `/investigations` and `/metrics` are in-cluster only (the console replaces the first)

**Try it without a cluster:** `go run ./cmd/warden-demo`, then open
http://localhost:8080/map. See [Getting started](#getting-started).

## The pages

Screenshots are from `warden-demo`, a made-up homelab where a new linkding
revision is being OOM-killed and the tulip front door is failing.

### Status map: what is broken right now

![Status map: front doors above the Proxmox host, nodes holding platform, observability and app namespaces, a red linkding box and a failing tulip door with its arrow](docs/images/map.png)

The whole platform on one screen, worst first, with a "likely causes" banner.
Front doors sit on top. Nodes nest inside the host, and namespaces nest inside
the nodes with one dot per pod. Clicking a box shows why it has that colour.
[Details](#status-map).

### Services: golden signals and how they moved

![Services page: one row per namespace with traffic, 5xx share, p95, CPU and memory, a sparkline under each, Uptime Kuma monitors on the right, and linkding expanded into five 24h charts](docs/images/services.png)

One row per service with traffic, errors, latency and saturation, plus its
Uptime Kuma monitors. Under every number is a 6h to 30d sparkline. It turns
amber with its peak when the series spiked (peak at least 3× the median) or
crossed the paging threshold. Click a service for full-size charts.
[Details](#services).

### Console: where you investigate

![Console home: an investigate-now form, the services needing a look, and the investigations list with source and diagnosis state](docs/images/console.png)

Every investigation, from an alert or started by you, and whether you have
diagnosed it yet. Behind authentik. [Details](#console).

![One investigation: the alert, your diagnosis, the crash-looping pod with its last log lines, warning events and ArgoCD state](docs/images/investigation.png)

One investigation holds the evidence bundle (the pod, how its last
container died, with the memory limit for an OOM kill or "no memory
limit" when the node itself ran out, that container's last log lines, warning events, ArgoCD, the alert's rule
evaluated now, matching runbooks) and your diagnosis: what happened, why,
and what fixed it. Diagnoses are append-only, and they become
the eval set for later phases.

![Namespace view: current signals and monitors, blast radius from observed mesh traffic, a what-changed timeline from deploy to OOM kill, and traffic charts](docs/images/namespace.png)

A namespace shows **what changed** (deploys, restarts, events, alerts,
diagnoses), its **blast radius** (who calls it and what it calls, from
observed mesh traffic) and its **traffic** over 1h to 7d.

**Setup** (`/console/setup`) checks a new install: Kubernetes read access,
metrics, alerts received and refused, the API token, journal-only mode,
Argo CD, notifications, sign-in, runbooks and fix PRs. Every problem shows
its specific remedy, with the chart value to change. The support export
downloads the checks, the version and the names of the `WARDEN_*`
variables that are set, never their values. The checks use only reads
Warden already makes (nodes and Argo CD Applications from the catalogue,
one `up` query).

## How it works

```mermaid
flowchart LR
  VA[vmalert] --> AM[alertmanager]
  AM -->|homelab-alerts| N1[ntfy: the page]
  AM -->|webhook, continue| W[Warden]
  W -->|GET, fixed catalogue| K8S[(API server: pods, logs,<br/>events, nodes, ArgoCD apps,<br/>workload lists)]
  W -->|instant query| VM[(vmsingle)]
  W -->|read| KB[(knowledge base<br/>git-synced docs)]
  W --> J[(journal: append-only SQLite)]
  W -->|warden| N2[ntfy: the evidence]
```

For each **firing** alert, Warden runs once and collects an evidence bundle.
A front-door alert (SLO burn, door down) has a probe URL in `instance`
instead of a namespace. Warden resolves it to the namespace behind the door
the same way the status map does (in-cluster service DNS, then
`WARDEN_MAP_HOSTS`, then namespace or ArgoCD app name), so the namespace
collectors run on the right app. Collectors run independently, and a failure
is recorded without stopping the rest:

| Collector | What |
|---|---|
| pods | the alert's pod, or the namespace's unhealthy pods: phase, restarts, waiting/terminated reasons |
| logs | last 30 lines of troubled containers; the **previous** instance after a restart (that's where the crash is) |
| events | Warning events in the namespace, last 2h, merged per object+reason |
| argocd | the Applications deploying into the namespace (cluster-wide alert: every app not Synced/Healthy) |
| changes | **What changed (last 24h)**, newest first, at most 10: Deployment rollouts with the image change from the previous revision (a rollback that reuses an earlier ReplicaSet included), Argo CD syncs and failed sync operations, Jobs started or failed |
| checks | five fixed rules on the namespace, at most 10 findings, each naming its rule: `service-no-endpoints`, `pvc-pending` (over 5 min), `deployment-unavailable` (0 available, or a stalled rollout), `statefulset-not-ready`, `job-failed` (last 24h). No rule matched means none of these five fired, not that the namespace is healthy |
| nodes | the alert's node, plus any node NotReady, cordoned or under pressure |
| metric | the alert's own expression, evaluated now (narrowed to the alert's `instance` when it has one) |
| kb | the alert's `runbook_url`, plus the top knowledge-base hits for the alert name, namespace and problem reasons |

The full bundle is journaled. That record is the future eval set. A
redacted, truncated digest goes to ntfy topic `warden`. Each push has buttons: **Investigation**, **What changed** (the
namespace in the console) and **Grafana**; a storm notice gets **Status map**,
**Services** and **Console**. With `WARDEN_SUMMARY_AT` set, one low-priority
**daily summary** lists services that are not green, the last 24h of
investigations and pushes, alerts not yet diagnosed (7d) and node disk use;
it is journaled (`summary.sent`), sent once even across a restart, and
outside the digest cap.

## The boundary (pinned by `boundary_test.go`)

- **API access:** `internal/kube` only issues `GET` on eight path patterns
  (the latest three, namespace-scoped lists of Services, Endpoints, PVCs,
  Deployments, ReplicaSets, StatefulSets and Jobs, came with the Homelab ADR
  0011 amendment of 2026-12-23; their types decode container names and
  images, never `env`, and keep no annotation but the revision).
  Secrets, configmaps, exec, attach, proxy and port-forward are refused
  before any request leaves the process. Separately, the ServiceAccount's
  ClusterRole (`warden-read`) grants the same set and nothing more.
- **Tools:** there is no shell, no generic HTTP fetch and no write path to
  the cluster. Warden's outputs are its journal, ntfy, an optional webhook
  (`WARDEN_WEBHOOK_URL_FILE`) and, when `WARDEN_FIX_ENABLED=true`, fix pull
  requests.
- **GitHub (fix PRs only):** `internal/gh` reaches one repo
  (`WARDEN_FIX_REPO`) on nine REST calls: read the tree, a file and `main`'s
  head; create a `warden/…` branch, commit one file to it, open a PR, label
  it, comment, read a PR. It never merges, never pushes to `main` and never
  calls GraphQL (`TestGitHubCatalogueIsClosed`).
- **Uptime Kuma:** two fixed `GET` paths on its *public* status page
  (`/api/status-page/<slug>` and `.../heartbeat/<slug>`), no credentials.
  It sees exactly what a browser on the LAN sees.
- **Untrusted input:** alert labels, events and logs are all treated as
  untrusted. Everything leaving the journal is redacted, because ntfy is
  unauthenticated on the LAN. The webhook gets the same redacted push; in
  Slack format, `&`, `<` and `>` are escaped so alert text can't form links
  or mentions.
- **Alert intake:** with `WARDEN_API_TOKEN_FILE` set, `POST /alerts` and
  `GET /investigations` need its bearer token. A refused alert is counted
  (`warden_alerts_unauthorized_total`), never journaled.
- **Rate limits:** one investigation per firing (deduplicated by
  fingerprint and `startsAt`), one worker, a bounded queue, a daily cap on
  pushes and a daily intake bound of 4x that cap. Every skip is journaled.
- **Off switch:** `WARDEN_ENABLED=false` journals alerts and does nothing
  else. The console's "investigate now" is refused too.
- **Console writes** reach only Warden's own journal: an operator
  investigation (the same read-only collectors, one at a time, ≥10s apart,
  bounded per day like alert intake) and a diagnosis (append-only,
  redacted). They need `Content-Type: application/json`, the
  `X-Warden-Request: 1` header (CSRF) and a signed-in user.
- **Who is signed in** comes only from authentik's signed `X-Authentik-Jwt`,
  verified against the provider's public JWKS (RS256/ES256, expiry, issuer,
  audience). A username header alone is ignored, so neither a LAN client nor
  a pod calling Warden's Service can claim to be someone. One fixed `GET` to
  the JWKS URL, cached.

What each boundary protects, the known gaps and how to report a break:
[threat model](docs/security/threat-model.md) and [SECURITY.md](SECURITY.md).

## Fix proposals

Two fixed rules, applied to what the collectors already read (no extra
requests). Each names facts, never a cause:

| Rule | Matches | Proposes |
|---|---|---|
| `raise-memory` | a container's last termination was `OOMKilled` and it has a memory limit | the limit ×1.5, rounded up to 64Mi, capped at the ceiling (`WARDEN_FIX_CEILING`, 2Gi) |
| `revert-image` | a Deployment's pods are failing, exactly one rollout in the last 24h changed one container's image, the alert started after it, and no other Deployment in the namespace changed its image from 15 minutes before that rollout until the alert | the image the previous ReplicaSet ran |

A proposal shows as **Suggested fix** on the evidence page and as one line
in the digest. When `revert-image` does not apply to a failing Deployment,
the evidence page says which condition did not hold (**No fix suggested**,
`fix_notes` in the bundle): the alert started first, two changes could be
the cause, the history could not be read, and so on.

**Replay suite:** `internal/investigate/testdata/replay/` holds recorded,
synthetic incidents (bad rollout, alert before the rollout, two rollouts at
once, missing history, image pull, OOM, crash loop without a rollout,
pending volume). `go test ./internal/investigate -run Replay -v` runs each
through the real investigator with a fixed clock and no cluster, checks
what Warden must and must never propose, and logs one report line per
snapshot. CI runs it on every pull request. How to add a case:
[its README](internal/investigate/testdata/replay/README.md). With `WARDEN_FIX_ENABLED=true` Warden finds the workload's
manifest under `services/<namespace>/` in the GitOps repo, edits that one
value (keeping quotes and comments) on a new `warden/…` branch, and opens a
pull request labelled `warden` with the facts, the diff, a link to the
evidence and how to undo it (revert the PR). A manifest it can't edit
safely (Kustomize patches, Helm values, flow style, anchors) makes the
proposal **apply by hand**.

**Who approves:** you, by merging; or a rule you wrote in advance in the
GitOps repo's `services/warden/fix-rules.yaml`:

```yaml
enabled: true            # false stops every pre-approval
rules:
  - fix: raise-memory
    namespaces: [linkding, paste]
    ceiling: 1Gi         # above this, a person merges
```

A matching PR also gets `warden:pre-approved`. The GitOps repo's workflow
re-checks the diff on its own (`cmd/warden-fixcheck`: one file under
`services/`, one value, a rule that matches, a revert only to the same image
repository) and turns on auto-merge, which still waits for the
required checks. Warden never merges.

**Safety:** one open PR per fix (a repeat alert comments on it, at most once
an hour); a PR you close blocks the same fix for 7 days; a pre-approved fix
merges at most once per workload a day, and if the alert comes back the
next fix needs a person; at most `WARDEN_FIX_DAILY_CAP` (5) PRs a day; a bad
rules file pre-approves nothing. Every skip is journalled. Outcomes
(merged by a person, merged by a rule, closed) are polled every 10 minutes
and journalled.

## Grouping

One outage fires many alerts. The power-outage recovery on 2026-11-05 sent 23
digests in 8 minutes; replayed through these rules, it sends 6. Every alert
is still investigated and journaled, because reads are cheap and the bundles
are the eval set. Only the pushes are grouped:

- **Same namespace within 15 minutes** (or the same alertname, if there is no
  namespace): one push. The later bundles are journaled as `alert.grouped`
  with the id they fold into.
- **Storm:** once 4 digests have gone out within 10 minutes, the next alert
  sends one notice instead, carrying the status map's likely causes. The
  rest are held for 10 minutes.

Grouping state is in memory, so a restart costs at most one extra push.

## Status map

`/map` is a nested graph, like mermaid subgraphs: the Proxmox host box holds
the node boxes, each node holds Platform / Observability / Apps groups, each
group holds the namespaces with pods on that node, and each namespace shows
its ArgoCD apps and one dot per pod. A namespace on two nodes appears in both,
coloured by its pods *on that node*. Front doors sit above the host; arrows
into their namespace are drawn for failing doors and the selection ("show
all links" draws every one). Pods no node will take get their own "not
placed" box. A List view (cards by tier) is one click away. Statuses are
red / amber / green, grey = suspended on purpose, worst first, plus a
"likely causes" banner. A namespace on a NotReady node is red *because of the
node*, so the node is named as the cause and its namespaces are not.
Clicking a box draws its dependency lines and shows why, its ArgoCD apps,
where its pods run and Warden's latest investigation of it.

It reads through the same catalogue as the collectors (nodes, ArgoCD
Applications, per-namespace pods) plus two queries, `probe_success` and each
node's disk busy share (`node_disk_io_time_seconds_total`, named through
`node_uname_info`), so the boundary above is unchanged. A node whose disk was
busy more than 90% of the last 5 minutes is amber, with the share as its reason. Proxmox is not observable from inside the
cluster; its box is inferred from the nodes. Like everything in Warden, the
map runs on the worker: when the worker is down, so is the map (the GitHub
heartbeat watchdog covers that case).

## Console

`/console` is where you, the operator, investigate. The gateway puts it
behind authentik; Warden takes who you are from authentik's signed JWT.

- **Investigations:** every bundle, from an alert or started by you, with
  filters (source, namespace, not yet diagnosed). A push on the `warden`
  topic opens its investigation here (`WARDEN_PUBLIC_URL`).
- **One investigation:** the alert, unhealthy pods with their last log
  lines, warning events, what changed in the last 24h, the rule checks,
  ArgoCD, nodes, the alert's metric now, knowledge-base
  hits, the journal trail, and **your diagnosis**: what happened, why, what
  fixed it. Diagnoses are append-only and become phase 2's eval set.
- **Investigate now:** run the collectors on a namespace, pod or node with no
  alert. Nothing is pushed.
- **A namespace:** its signals and Kuma monitors now; **blast radius** from
  observed mesh traffic over 24h (who calls it, what it calls, whether users
  reach it through the gateway, which nodes it runs on); **what changed**
  (ArgoCD deploys and failed syncs, restarts with their reason, warning and
  scaling events, alerts, investigations and diagnoses, newest first, 6h to
  7d); and **traffic** over 1h to 7d (requests by status class, 5xx share,
  p95, CPU and memory against limits, restarts) with a link to Grafana.

Blast radius is observed, not declared: a dependency appears only if traffic
crossed the ambient mesh in the last 24h. Namespaces outside the mesh and
calls leaving the cluster are invisible to it. Warden draws no conclusions:
the console lays the evidence out and you decide.

**From k9s:** [`contrib/k9s`](contrib/k9s/README.md) adds `Shift-W` (open the
console for this namespace) and `Shift-I` (investigate this pod, namespace or
node now). It is a client of the API above and signs in with an authentik app
password; Warden never sees your kubeconfig.

## Services

`/services` is one row per namespace that ArgoCD deploys, worst first, with
the four golden signals over the last 5 minutes and that service's Uptime
Kuma monitors:

| Signal | Source |
|---|---|
| Traffic | requests/s at the Istio gateway (`istio_requests_total`, reporter=source) |
| Errors | 5xx share of those requests |
| Latency | p95 at the gateway (`istio_request_duration_milliseconds_bucket`) |
| Saturation | the busiest container's CPU and the fullest container's memory, each against its limit |
| Disk writes | bytes/s all the namespace's containers write (`container_fs_writes_bytes_total`); not graded, it shows who loads the shared disk |
| Uptime Kuma | per monitor: state, 24h uptime, latest ping, cert days, the last 30 checks |

Traffic, errors and latency exist only for services with a `*.lab.home`
route; the rest show "–". Amber means a paging threshold in Homelab's
`golden-signals-rules.yaml` is getting close (5xx > 10%, p95 > 3s, > 90% of a
limit), and a monitor that is down makes its service red. Nothing is
concluded or acted on: it is evidence for the person investigating.

Under each number is its history over 6h, 24h, 7d or 30d (one point per 2m,
10m, 1h or 4h; each point's rate window is its step, at least 5m, and memory
is the peak within it, so a burst between two points still shows). A
sparkline turns amber, with its peak, when the peak is at least 3× the median
or crossed the threshold. Clicking a service opens full-size charts with
min/median/max and when the peak happened. The view is linkable:
`/services#range=7d&open=linkding,kavita`. A service that has never served a
5xx reads 0%, not "–".

A monitor joins a namespace by its name: as a front-door host
(`kavita.lab.home`), as a namespace or app name (`Sealed Secrets` →
`sealed-secrets`), or through `WARDEN_KUMA_MAP`. Monitors that join nothing
(the Proxmox host, LXCs, the router) are listed under "Outside the cluster",
grouped as on the Kuma status page.

## API

| | |
|---|---|
| `POST /alerts` | alertmanager webhook (receiver `warden`); needs the API token when `WARDEN_API_TOKEN_FILE` is set |
| `GET /investigations` | recent investigations (same token) |
| `GET /investigations/{id}` | one bundle with its journal trail (same token) |
| `GET /map` | the status map page: host → nodes → platform → observability → apps → front doors |
| `GET /map.json` | the data behind it (rebuilt at most every 15s) |
| `GET /console` | the operator console (behind authentik at the gateway) |
| `GET /console/credentials` | credentials calendar: due dates, where each is stored, affected services (needs `WARDEN_CREDENTIALS_FILE`) |
| `GET /console/api/credentials` | the inventory with due date and days left; names and dates only, never values |
| `GET /console/api/whoami` | the signed-in user, `WARDEN_ENABLED` and the version |
| `GET /console/api/investigations[/{id}]` | investigations with source and diagnosis state; one bundle with its trail and diagnoses |
| `POST /console/api/investigate` | `{"namespace","pod","node"}`: run the collectors now (journal only, no push) |
| `POST /console/api/investigations/{id}/diagnosis` | `{"text"}`: append your diagnosis |
| `GET /console/api/namespaces/{ns}/timeline?hours=` | what changed (default 24h, max 7d) |
| `GET /console/api/namespaces/{ns}/traffic?range=` | `1h`, `6h`, `24h` or `7d` |
| `GET /console/api/namespaces/{ns}/blast` | observed callers and callees over 24h |
| `GET /services` | the services page: golden signals + Uptime Kuma per namespace |
| `GET /services.json` | the data behind it (rebuilt at most every 30s) |
| `GET /services/history.json?range=6h\|24h\|7d\|30d` | per-namespace signal history behind the graphs (reused for one step, at most 5m) |
| `GET /metrics` | journal events by kind, `warden_enabled`, `warden_alerts_unauthorized_total` |
| `GET /health` | liveness |

## Configuration

Flags: `-addr` (`:8080`) and `-db` (`data/warden.db`, the journal). `-snapshot <new file>`
writes a checked copy of the journal and exits: it opens `-db` read-only, so the nightly backup
job can run it beside a live Warden (Homelab `services/warden/backup.yaml`). `-snapshot-dir <dir>`
does the same into `<dir>/warden-<UTC time>.db` and then deletes its own older copies beyond
`-keep` (7); the chart's `backup.enabled` CronJob runs it. The rest is env:

| env | default | |
|---|---|---|
| `WARDEN_ENABLED` | `true` | `false` = journal only |
| `WARDEN_DAILY_CAP` | `40` | pushes per UTC day; intake (investigations) is bounded at 4x |
| `WARDEN_API_TOKEN_FILE` | — | file holding the bearer token `POST /alerts` and `GET /investigations` need (`Authorization: Bearer …`; Alertmanager: `http_config.authorization.credentials_file`). Re-read per request, so a rotated Secret needs no restart. Set but missing or empty: Warden refuses to start. Unset: anything that reaches the port may call both. The Helm chart always sets it |
| `WARDEN_NTFY_URL` / `WARDEN_NTFY_TOPIC` | — / `warden` | digest push (empty URL = off) |
| `WARDEN_RETENTION_DAYS` | `0` (keep everything) | prune journal events and dedup keys older than this many days, at start and every 24h. Diagnoses, fix records and every event of their investigations are kept forever (the database refuses to delete them); each run journals `journal.pruned`. `/metrics` counters include pruned events, so they never drop. The file stops growing but doesn't shrink |
| `WARDEN_WEBHOOK_URL_FILE` / `WARDEN_WEBHOOK_FORMAT` | — / `json` | also send every push to the URL in this file (a mounted Secret; re-read per send, never logged). `slack` = Slack incoming-webhook text, `json` = `{title, body, priority, click, actions}`. https only, or http to a cluster `.svc`; redirects are not followed. Same daily cap as ntfy; a failure is journaled as `notify.error` |
| `WARDEN_GRAFANA_URL` | — | dashboard the digest's **Grafana** button opens (empty = no button) |
| `WARDEN_PROFILES_URL` | — | Grafana flame graph (Pyroscope) dashboard. Each `/services` row and the console's Traffic card link to it with `var-namespace` and the shown range (empty or not an absolute http(s) URL = no links) |
| `WARDEN_SUMMARY_AT` / `WARDEN_SUMMARY_TZ` | — / `UTC` | daily summary push at `HH:MM` in an IANA zone (empty = off) |
| `WARDEN_VM_URL` | `http://vmsingle-vmstack.monitoring.svc:8428` | instant queries |
| `WARDEN_KB_ROOTS` | — | `label=dir,label=dir` (git-synced markdown) |
| `WARDEN_KUMA_URL` / `WARDEN_KUMA_SLUG` | `http://uptime-kuma.monitoring.svc:3001` / `homelab` | public status page read by `/services` (`off` = no monitors) |
| `WARDEN_KUMA_MAP` | — | `Monitor name=namespace;…` for monitors whose name resolves to no namespace (`VictoriaMetrics=monitoring`). `;`-separated because names can hold commas |
| `WARDEN_CREDENTIALS_FILE` | — | JSON credentials inventory (Homelab `services/warden/credentials.yaml`, a ConfigMap mounted as a file; re-read per request). Enables `/console/credentials` and the `warden_credential_days_left` metric the Homelab alert rule pages on. Unknown fields are refused so no value can slip in |
| `WARDEN_PUBLIC_URL` | — | where the console is reached (`https://warden.lab.home`); pushes link to their investigation |
| `WARDEN_AUTH_JWKS_URL` | — | authentik provider JWKS (`http://authentik.default.svc:9000/application/o/<slug>/jwks/`). Set in production: the console user then comes only from a verified `X-Authentik-Jwt` |
| `WARDEN_AUTH_AUDIENCE` | — | **required with a JWKS URL**: the provider's client ID, which must be in `aud`. Without it the console refuses every sign-in (a token minted for another authentik app would otherwise pass); the rest of Warden runs |
| `WARDEN_AUTH_ISSUER` | — | optional exact `iss` |
| `WARDEN_AUTH_JWT_HEADER` | `X-Authentik-Jwt` | the header the gateway puts the signed JWT in; `Authorization` takes a `Bearer` token. Only this header counts |
| `WARDEN_AUTH_USER_CLAIM` | `preferred_username` | the string claim that is the console user (e.g. `email`); missing or empty falls back to `sub` |
| `WARDEN_USER_HEADER` | `X-Authentik-Username` | **development only**, used when no JWKS is set: the header is trusted as-is. Every console API call requires a user either way, so a missing gateway policy fails closed |
| `WARDEN_LOCAL_USER` | empty | Single-user mode: every console request is this user and the user header is ignored. Only behind `kubectl port-forward` (the Helm chart refuses an Ingress with it); refused together with `WARDEN_AUTH_JWKS_URL` |
| `WARDEN_MAP_HOSTS` | — | `label=namespace,…` for front-door hosts whose first label isn't a namespace or app name (`grafana=monitoring`). Used by both the map and front-door investigations |
| `WARDEN_FIX_ENABLED` | `false` | `true` opens fix pull requests (below). Off, proposals still show on the evidence page; with `WARDEN_ENABLED=false` they are journalled only |
| `WARDEN_FIX_REPO` | — | `owner/name` of the GitOps repo fix PRs go to (the only repo the GitHub client may reach) |
| `WARDEN_FIX_TOKEN_FILE` | — | file holding a fine-grained token for that repo only: Contents and Pull requests read/write. Never logged |
| `WARDEN_FIX_FOLDERS` | `services/` | comma list; a workload's manifest is searched in `<folder><namespace>/` only |
| `WARDEN_FIX_RULES` | `services/warden/fix-rules.yaml` | the pre-approved rules file, read from `main` |
| `WARDEN_FIX_DAILY_CAP` | `5` | fix PRs per UTC day; every skip is journalled |
| `WARDEN_FIX_CEILING` | `2Gi` | highest memory limit `raise-memory` proposes when no rule sets a ceiling |

## Getting started

**Try it on a cluster in ten minutes:** `scripts/quickstart.sh up` makes a
kind cluster with kube-prometheus-stack, installs Warden from
`charts/warden`, breaks a demo app and opens Warden's investigation of it
([docs/quickstart.md](docs/quickstart.md)). To install on your own cluster:

```bash
helm install warden oci://ghcr.io/blacklotus89898/charts/warden -n warden --create-namespace
```

Values, auth modes and the RBAC it grants: [charts/warden/README.md](charts/warden/README.md).

**Work on Warden's code:** you need **Go 1.27** (see `go.mod`). Warden has one dependency (a pure-Go
SQLite driver) and no cgo.

```bash
git clone https://github.com/Blacklotus89898/Warden && cd Warden
go run ./cmd/warden-demo          # every page on a made-up homelab, no cluster needed
#   http://localhost:8080/map · /services · /console   (-addr to change the port)
```

The demo uses the real server, journal, collectors and pages, with fake
Kubernetes, VictoriaMetrics and Uptime Kuma sources (`internal/demo`). It
seeds an alert investigation (with its rule expression and knowledge-base
hits from a small stand-in KB), an operator investigation and a diagnosis,
and signs you into the console as `demo`. Nothing is pushed, and its journal
is a temporary file that is removed on exit. Use it to work on a page:
change the HTML, rerun, and reload.

```bash
gofmt -l .        # must print nothing
go vet ./...
go test ./...     # includes boundary_test.go: never weaken it to make a change pass
go build .        # the real binary; it only runs in-cluster (kube.InCluster)
```

**Screenshots** in `docs/images/` come from the demo:
`scripts/screenshots.sh` (needs `python3` and `firefox`) starts it, captures
the five pages at 1440px wide and stops it. Rerun it after a visible UI
change and commit the images with the change.

**Ship:** merge to `main`. `build-image.yaml` publishes
`ghcr.io/blacklotus89898/warden:<sha>`. Bump that SHA in Homelab
`services/warden/deployment.yaml` with a PR there, and ArgoCD syncs it. Never
`:latest`, never `kubectl apply`. CI (`ci.yaml`) runs vet, build and test on
every PR.

### Layout

```
main.go                wiring and env config for the in-cluster binary
cmd/warden-demo        the demo: real server + pages on internal/demo's fake sources
cmd/warden-fixcheck    re-checks a pre-approved PR in the GitOps repo's workflow
boundary_test.go       pins the boundary (kube verbs and paths, the GitHub catalogue, no cluster writes)
internal/alert         alertmanager payload, fingerprint/dedup
internal/investigate   the collectors; a failing collector is recorded, never fatal
internal/kube          the ONLY Kubernetes client: GET on a fixed path catalogue
internal/fix           fix rules, the manifest edit and the diff check (no I/O)
internal/fixer         opens fix PRs: dedup, caps, pre-approval, outcomes
internal/gh            the ONLY GitHub client: one repo, nine REST calls
internal/vm            VictoriaMetrics instant and range queries
internal/kb            knowledge-base search over git-synced markdown
internal/kuma          Uptime Kuma public status page (two fixed GETs)
internal/door          front-door URL → namespace
internal/journal       append-only SQLite (deletes only by retention)
internal/redact        redaction before anything leaves the journal
internal/notify        ntfy digest
internal/statusmap     /map (+ map.html)
internal/services      /services and its history (+ services.html)
internal/console       /console data: timeline, traffic, blast radius (+ console.html)
internal/creds         credentials inventory and /console/credentials (names and dates, never values)
internal/authjwt       verifies authentik's X-Authentik-Jwt against the provider JWKS
internal/server        HTTP handlers, grouping, rate limits, console guards
internal/demo          fake sources for cmd/warden-demo (not used by the real binary)
scripts/screenshots.sh regenerates docs/images from the demo
scripts/quickstart.sh  kind + kube-prometheus-stack + Warden + a broken demo app (scripts/quickstart/)
charts/warden          the Helm chart; tests/run.sh lints it and pins its read-only ClusterRole
contrib/k9s            k9s plugin + warden-k9s client script (not part of the binary)
```

Pages are single embedded HTML files with inline JS (no build step, no
framework), and they only use `textContent`. Contributor rules are in
[AGENTS.md](AGENTS.md).

## Roadmap

These are the ADR 0011 phases: 1a evidence (this) → 1b model summary over
the bundle → 2 replay eval → 3 fixes as PRs → 4 gated live actions →
5 narrow self-approval. **On hold from 1b (2026-11-24):** no model step for
now. The operator investigates and approves; Warden gathers and presents
evidence. Phase 3 (fixes as PRs, from fixed rules rather than a model) came
with the ADR 0011 amendment of 2026-12-23 (2).
