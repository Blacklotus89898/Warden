# Warden Helm chart and 10-minute quickstart — design

Date: 2026-12-24. Status: draft for owner approval.

## Intent

Warden should be a product a stranger can try, not just a part of one
homelab. Success: someone with Docker on a laptop runs one script, and in
about ten minutes sees Warden investigate a real alert on a throwaway cluster:
the evidence page, the pods and logs, and a suggested memory fix. Then they
install the same chart on their real cluster with `helm install`.

This is the first step of "startup ready" for Warden (the startup-readiness
assessment ranks it first). The owner's wider goal is that Warden, DaVinci
and the Homelab all reach the same level: the Homelab later installs Warden
from this same chart, so the owner runs what is sold.

## Decisions the owner made

- **Target stack: the Prometheus stack first** (option A). The quickstart
  uses kube-prometheus-stack; VictoriaMetrics is a values switch, not the
  default.
- **Packaging: a Helm chart in the Warden repo**, published to GHCR as an
  OCI chart with each release, plus a quickstart script (option 1). Not a
  single install YAML, and the chart does not edit the user's Alertmanager.
- The Homelab moving onto the chart is a later step, not this project.

## Goals

1. `charts/warden`: a Helm chart that installs Warden on any cluster with
   Prometheus-style monitoring, with safe defaults and every setting a value.
2. Published as `oci://ghcr.io/blacklotus89898/charts/warden`, versioned with
   Warden releases, and pinned to a matching image tag.
3. `scripts/quickstart.sh`: up, then see an investigation, then down. Needs
   only docker, kind, kubectl and helm.
4. Warden runs cleanly without the homelab's extras: no Argo CD, no ntfy, no
   Uptime Kuma, no knowledge base and no SSO.
5. The console works on the quickstart without SSO, through a single-user
   local mode that is only safe behind port-forward.
6. CI proves it: a chart lint and render check on every PR, and an end-to-end
   kind job that runs the quickstart and asserts an investigation appears.
7. Docs: `docs/quickstart.md`, the chart README with a values table, and the
   README's Getting started pointing at both.

## Non-goals

- Moving the Homelab onto the chart (a follow-up PR in Homelab).
- High availability. The journal is SQLite on one volume: one replica,
  `Recreate` strategy.
- SaaS, multi-cluster or multi-tenant.
- A native Windows quickstart. Bash only; WSL2 works.
- Publishing to Artifact Hub (later, once the chart has settled).

## Anti-goals (a failure even if it works)

- The chart grants Warden any write verb, or widens the read catalogue
  beyond today's `services/warden/rbac.yaml`. The boundary
  (`boundary_test.go`) is the product.
- The quickstart touches the user's existing kube context or clusters. It
  only ever uses its own kind cluster and context.
- Local single-user mode can end up exposed on a network by accident.
- A homelab-only value (authentik audience, `lab.home` hosts, the
  blacklotus Homelab repo) appears as a chart default.
- The quickstart prints a wall of errors (an Argo CD failure on every
  investigation, Kuma timeouts) that makes Warden look broken.

## Constraints

- **Image tags:** today `build-image.yaml` pushes only `:<sha>` tags, and
  Kyverno in the Homelab rejects `:latest`. Releases are `vX.Y.Z` git tags cut
  by `auto-release.yml`.
- The image is distroless `:nonroot` with a read-only root fs. The journal
  lives at `/data/warden.db`, and Warden runs in-cluster only
  (`kube.InCluster`).
- Settings are the 26 `WARDEN_*` env vars in `main.go`; the README's
  Configuration table documents them.
- Code defaults that assume the homelab (they stay, since the Homelab relies
  on them; the chart overrides them):
  - `WARDEN_VM_URL` defaults to `vmsingle-vmstack`;
  - `WARDEN_KUMA_URL` defaults to `uptime-kuma.monitoring` (`off` disables
    it);
  - `WARDEN_USER_HEADER` defaults to `X-Authentik-Username`.
- Alerts arrive as an Alertmanager webhook at `POST /alerts`.
- Metrics go through the Prometheus HTTP API (`/api/v1/query`,
  `/api/v1/query_range`). It works against Prometheus as well as
  VictoriaMetrics.
- Repo rules (AGENTS.md):
  - no AI conclusions;
  - untrusted text is redacted;
  - actions are pinned to a commit;
  - every PR runs gofmt, vet, test and lint.

## Approaches considered

1. **Helm chart in the Warden repo, OCI on GHCR, plus a quickstart script.**
   Chosen. It's the standard way to install cluster tools, settings are
   values, and it fits Argo CD for the later Homelab move.
2. A single `install.yaml` for `kubectl apply`. Simplest to try, but every
   setting is a hand edit or a patch, and it fits Argo CD worse.
3. Chart plus a kube-prometheus-stack add-on that writes the Alertmanager
   route. Slicker, but it reaches into the user's Alertmanager config. The
   quickstart does that wiring instead, in its own cluster.

## Design

### 1. Warden code changes (small, TDD)

- **Argo CD not installed:** when the `argocd` collector's list call returns
  404 (CRD absent), the step records a skip ("Argo CD not installed"), not
  an error. The digest and the evidence page show it as a quiet line. The
  statusmap and services pages, which also read Argo apps, treat 404 as "no
  apps". Other errors (403, 5xx) still show as errors.
- **Local single-user mode:** a new `WARDEN_LOCAL_USER` (empty by default).
  - When set, and `WARDEN_AUTH_JWKS_URL` is empty, every request is that user.
  - Warden logs a warning at start: "local single-user mode: reach Warden
    only through port-forward".
  - It refuses to start if both `WARDEN_LOCAL_USER` and
    `WARDEN_AUTH_JWKS_URL` are set.
  - It's journaled in `service.started` (`"local_user": true`).
- No other behavior changes. Existing env defaults stay as they are, so the
  Homelab deployment is unaffected.

### 2. The chart (`charts/warden`)

**Templates:**
- ServiceAccount, ClusterRole and ClusterRoleBinding. The ClusterRole has
  exactly the rules in today's Homelab `rbac.yaml`, Argo rule included (it's
  harmless if the CRD is absent).
- PVC (`persistence.size`, default 1Gi; `persistence.existingClaim`
  optional).
- Deployment: one replica, `Recreate`.
  - Security context: non-root, read-only root fs, no privilege escalation,
    drop ALL capabilities, seccomp RuntimeDefault.
  - Resources: requests 50m/128Mi, limit 256Mi.
  - `GOMEMLIMIT` is set to about 85% of the memory limit.
  - Liveness and readiness on `/health`.
- Service: ClusterIP 8080.
- Optional, all off by default:
  - Ingress;
  - ServiceMonitor (Prometheus Operator) or VMServiceScrape (VM operator);
  - PrometheusRule or VMRule with Warden's own alerts (`WardenDown`,
    `WardenNotifyFailing`, `WardenSkippingAlerts`, ported from the
    Homelab's `observability.yaml`).
- Optional Secret mount for the GitHub token. Either `fix.existingSecret` or
  the chart creates one from `fix.token`.
- Optional ConfigMap for the credentials file and the fix-rules file.
- `NOTES.txt`: the port-forward command, the Alertmanager receiver snippet
  to paste, and whether local mode is on.

**Values** (grouped; each maps to one env var):
- `image.repository` and `image.tag`. The tag defaults to the chart's
  `appVersion`; a digest is optional.
- `warden.enabled` (journal-only switch) and `warden.dailyCap`.
- `metrics.url`, default
  `http://kube-prometheus-stack-prometheus.monitoring.svc:9090`.
- `auth.mode`:
  - `local` (default): sets `WARDEN_LOCAL_USER` from `auth.localUser`,
    default `admin`.
  - `header`: `auth.userHeader`.
  - `oidc`: `auth.jwksUrl`, `issuer` and `audience`.
- `notify.ntfy.url` and `topic`; empty means off.
- `kuma.url`, default `off`; also `kuma.slug`.
- `kb.roots` (empty).
- `mapHosts`, `publicUrl`, `grafanaUrl` and `summary.at` / `summary.tz`,
  all empty by default.
- `fix.enabled` (false), `fix.repo`, `fix.folders`, `fix.rules`,
  `fix.dailyCap`, `fix.ceiling` and `fix.existingSecret` / `fix.token`.
- `credentials.json`, for the credential inventory, empty by default.
- `resources`, `nodeSelector`, `tolerations`, `affinity`, `podAnnotations`
  and `extraEnv`.

**Safety checks in templates** (`fail` with a clear message):
- `auth.mode=local` with `ingress.enabled=true`: refused. Local mode is
  port-forward only.
- `fix.enabled=true` without a repo or a token source: refused.

A `values.schema.json` checks the types and the enums (`auth.mode`).

### 3. Images and publishing

- On each `vX.Y.Z` release, `auto-release.yml` (or a new workflow triggered
  by the release) does three things:
  1. Re-tags the existing `:<sha>` image as `:vX.Y.Z` with
     `docker buildx imagetools create`. It's the same digest, so no rebuild
     and no new scan is needed.
  2. Sets chart `version` and `appVersion` to `X.Y.Z` / `vX.Y.Z`.
  3. Pushes the chart to `oci://ghcr.io/blacklotus89898/charts/warden`.
- `Chart.yaml` in git stays at the last released version. The release job
  writes the new one in its own checkout only, so there's no bump commit.
- **Owner step:** the first chart push creates a private package. The owner
  makes it public once, as was done for the image.

### 4. Quickstart (`scripts/quickstart.sh`)

`./scripts/quickstart.sh up | down | status`. Bash with `set -euo pipefail`.
It checks for docker, kind, kubectl and helm first and says what's missing.

`up`:
1. `kind create cluster --name warden-quickstart`. Every kubectl and helm
   call uses `--context kind-warden-quickstart` explicitly, so the user's
   current context is never read or changed.
2. Installs kube-prometheus-stack (pinned chart version) into `monitoring`,
   with a small values file (`scripts/quickstart/kps-values.yaml`):
   - Grafana is off, to save time and memory.
   - Alertmanager has one webhook receiver,
     `http://warden.warden.svc:8080/alerts`, with short group_wait and
     group_interval.
3. Installs Warden from the repo's `charts/warden` (local path, so it tests
   this checkout) with `auth.mode=local`. `--from-release` installs from OCI
   instead.
4. Applies `scripts/quickstart/demo.yaml`:
   - namespace `shop`, with a Deployment `cart` whose container allocates
     memory past a 64Mi limit and gets OOM-killed;
   - a PrometheusRule `QuickstartContainerOOMKilled` on
     `kube_pod_container_status_last_terminated_reason{reason="OOMKilled"}`
     with `for: 0m`, so it fires within a couple of scrape intervals. The
     stock KubePodCrashLooping takes about 15 minutes, too slow for this.
5. Waits (a timeout with a progress line) until Warden's `/investigations`
   API lists an investigation for the alert.
6. Starts a port-forward to `localhost:8080` and prints the evidence-page
   URL. The page shows pods, previous logs, events and the suggested
   `raise-memory` fix (64Mi → 128Mi). With fix PRs off, it reads "Apply by
   hand".

`down` deletes the kind cluster. `status` prints pods and the latest
investigation.

Target: under 10 minutes on a laptop with images not cached. Mostly image
pulls; kps is the big one.

### 5. CI

- **`chart.yaml` workflow** (on chart or quickstart changes, and on PRs):
  - `helm lint`;
  - `helm template` with three value sets (default, oidc+ingress,
    fix+servicemonitor);
  - `kubeconform` on the output;
  - a check that the two `fail` guards fire.
  - A test asserts the rendered ClusterRole equals the pinned rule list, so
    widening RBAC fails CI. This is the chart's boundary test.
- **`quickstart-e2e` job:** runs `scripts/quickstart.sh up` on ubuntu-latest
  (kind works there), asserts the investigation exists and that its bundle
  has a `raise-memory` fix, then runs `down`. It runs on PRs touching the
  chart, scripts or Go code, and nightly.

### 6. Docs

- `docs/quickstart.md`: the 10-minute path, what you'll see (with a
  screenshot of the evidence page from the quickstart), and next steps.
  Next steps cover installing on a real cluster with the Alertmanager
  receiver snippet, turning on SSO (oidc mode) and turning on fix PRs.
- `charts/warden/README.md`: install, upgrade, the values table, and
  security notes (read-only RBAC, local mode is port-forward only).
- README: Getting started leads with the quickstart; the demo stays as the
  no-cluster option. The Configuration table notes `WARDEN_LOCAL_USER`.

## Calls made after the builder check (mine, for the owner to check)

1. **Which binary a checkout runs.** The chart's default tag is its
   `appVersion` (the release). `quickstart.sh up` from a checkout builds the
   image locally (`docker build`, then `kind load docker-image`) and installs
   with `image.tag=dev`, so a PR always tests its own code. Only
   `--from-release` pulls the published chart and image. The e2e job uses the
   checkout path, so it works before any release exists.
2. **Release publishing lives inline in `auto-release.yml`.** A release made
   with `GITHUB_TOKEN` doesn't trigger other workflows. After the tag, the
   same job:
   - walks back from the tagged commit to the nearest ancestor whose
     `:<sha>` image exists (at most 50 commits);
   - re-tags that digest as `:vX.Y.Z`, then packages and pushes the chart.
   - It fails loudly if no image is found, or if the tagged commit's own
     image build is still running (it checks that commit's
     `build-image.yaml` run and waits up to 15 minutes).
3. **Local mode overrides the header.** With `WARDEN_LOCAL_USER` set, the
   user header is ignored entirely, so a spoofed header can't become another
   user. `auth.mode=header` stays allowed. The chart README says it's only
   safe behind a proxy that strips and sets that header, and NOTES.txt warns
   about it.
4. **`/alerts` stays unauthenticated in v1**, as it is in the Homelab.
   - The chart ships an optional NetworkPolicy, off by default. It admits
     the Warden port only from `networkPolicy.allowedNamespaces` (default
     `[monitoring]`) and from ingress-controller namespaces if listed.
   - The README's security notes say that alerts are untrusted input and are
     redacted, and that a forged alert can only trigger a bounded, read-only
     investigation.
   - A shared-secret webhook is a later item.
5. **Versions:** the chart and the next release continue the existing
   series. The first chart release is whatever `auto-release` cuts next
   (`v0.3.0` or similar). 0.y.z is fine before 1.0. CI doesn't test
   `--from-release` until the first chart release exists and the owner has
   made the package public.
6. **The e2e job is not a required check at first.** It runs on PRs that
   touch the chart, scripts or Go code, and nightly. It becomes required
   once it has two weeks of green nightlies.
7. **RBAC parity:** a golden file `charts/warden/tests/clusterrole.golden.yaml`
   (copied from the Homelab `rbac.yaml` on 2026-12-24). Chart CI renders the
   ClusterRole and diffs it against the golden file. `boundary_test.go`
   gains a test that every kube catalogue path is covered by a golden-file
   rule, so the code and the chart can't drift apart silently.

## Left to the builder

- Exact template helper names, label conventions (standard
  `app.kubernetes.io/*`) and values layout within the groups above.
- The demo container's image and how it allocates memory. A small pinned
  public image (for example busybox or python-slim with a one-liner) is
  fine; no new image to publish.
- The kube-prometheus-stack pinned version (latest stable at build time).
- How the e2e job waits and reads the investigation (curl through
  port-forward or `kubectl get --raw` through the service proxy).
- Whether the image re-tag lives in `auto-release.yml` or in a separate
  release-triggered workflow.
- Splitting into PRs. Suggested:
  1. code changes;
  2. chart and chart CI;
  3. quickstart, e2e and docs;
  4. release publishing.
