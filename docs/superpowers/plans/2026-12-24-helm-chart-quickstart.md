# Warden Helm chart and quickstart Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A stranger installs Warden on any Prometheus-stack cluster with
`helm install`, or tries it in ten minutes with `scripts/quickstart.sh up`.

**Architecture:**
- Two small Go changes: Argo CD absent means "not installed", not an error,
  and there's a local single-user console mode.
- A Helm chart in `charts/warden` with a shell test runner, and a kind-based
  quickstart.
- CI jobs for both, and release publishing inline in `auto-release.yml`.

**Tech Stack:** Go 1.27 stdlib, Helm 3, kind, kube-prometheus-stack,
kubeconform, bash, GitHub Actions (pinned by commit).

**Spec:** `docs/superpowers/specs/2026-12-24-helm-chart-quickstart-design.md`

## Global Constraints

- **Read-only.** The chart's ClusterRole has exactly the rules in
  `charts/warden/tests/clusterrole.golden.yaml`, copied from Homelab
  `services/warden/rbac.yaml`. No write verbs, no secrets or configmaps.
  `boundary_test.go` is never weakened.
- **No homelab-only chart defaults:** no authentik audience, no `lab.home`
  hosts, no `Blacklotus89898/Homelab` repo.
- **Unchanged code defaults:** existing env defaults stay as they are, so the
  Homelab deployment is unaffected. The chart overrides them:
  - `WARDEN_VM_URL` → `metrics.url`;
  - `WARDEN_KUMA_URL` → `off`;
  - `WARDEN_USER_HEADER` → only in header mode.
- **Quickstart context:** every kubectl and helm call in the quickstart
  passes `--context kind-warden-quickstart`. It never reads or switches the
  user's current context.
- **Local mode:** `WARDEN_LOCAL_USER` and `WARDEN_AUTH_JWKS_URL` together →
  Warden exits at start. In local mode the user header is ignored.
- **Chart guards:**
  - `auth.mode=local` + `ingress.enabled=true` → template `fail`;
  - `fix.enabled=true` without `fix.repo` or a token source → `fail`.
- **Pinning:** actions are pinned to a commit with a `# vX` comment, and
  tool versions (kind, helm, kps chart, kubeconform) are pinned in the
  workflows.
- **Stdlib only:** no new Go dependency (stdlib-only; no YAML library).
- **Go CI:** gofmt clean (checkout is CRLF: check a CR-stripped copy), vet,
  `go test ./...`, and the 75% coverage floor.

## Review Focus

1. The services page, status map and console namespace view with Argo CD
   absent (404) must render normally, with no error banner. Other Argo errors
   (403) must still show. Pinned by the 403 cases in Task 1.
2. A forged `X-Authentik-Username` header in local mode must not change the
   user. Pinned by `TestLocalUserIgnoresHeader`, Task 2.
3. A chart rendered with fix PRs on must mount the token and set all fix
   envs; an `existingSecret` must not also create a Secret. Pinned by the
   `fix` value set in Task 3.
4. The quickstart re-run on an existing cluster (`up` twice) must not fail.
   It reuses the cluster and upgrades the installs. Pinned in Task 4's
   script checks.
5. Release publishing when the tagged commit has no image of its own must
   use the nearest ancestor image, or fail loudly. Pinned by the
   `find-image` dry-run test in Task 5.

---

### Task 1: Argo CD not installed is not an error

**Files:**
- Modify: `internal/kube/kube.go:117-118` (wrap a 404)
- Modify: `internal/investigate/investigate.go` (applications, step,
  Bundle), `internal/investigate/digest.go`
- Modify: `internal/services/services.go:167-170`,
  `internal/statusmap/statusmap.go:226-230`,
  `internal/console/console.go:141-145`
- Modify: `internal/console/console.html` (render skipped)
- Test: `internal/kube/kube_test.go`, `internal/investigate/*_test.go`,
  `internal/services/services_test.go`,
  `internal/statusmap/statusmap_test.go`,
  `internal/console/console_test.go`

**Interfaces:**
- Produces:
  - `kube.ErrNotFound = errors.New("kube: not found")`. `Get` returns
    `fmt.Errorf("kube: GET %s: HTTP 404: …: %w", …, ErrNotFound)` on 404, so
    `errors.Is(err, kube.ErrNotFound)` holds. Other statuses are unchanged.
  - `investigate.Bundle.Skipped map[string]string` (`json:"skipped,omitempty"`):
    collector → reason, nil when empty, like `Errors`.
  - `investigate.ErrNotInstalled` (a type `notInstalled string` implementing
    error). When a step returns it, `step` records `b.Skipped[name] = reason`
    instead of an error.

- [ ] **Step 1: Failing tests**
  - `TestGetWrapsNotFound` (kube): a fake API returning 404 makes
    `errors.Is(err, ErrNotFound)` true; a 403 makes it false.
  - `TestArgoNotInstalledIsSkipped` (investigate): a fake kube 404s the
    applications path. Then `b.Errors["argocd"]` is absent,
    `b.Skipped["argocd"] == "Argo CD not installed"`, and the digest contains
    the line `Skipped: argocd (Argo CD not installed)`.
  - `TestArgoForbiddenStillErrors`: on a 403, `b.Errors["argocd"]` is set.
  - `TestServicesWithoutArgo` (services): on a 404, Build returns no error
    and lists namespaces from the other sources. On a 403 it still returns an
    error.
  - `TestMapWithoutArgo` (statusmap): on a 404, `m.Errors` is empty; on a
    403, `m.Errors` has the argocd line.
  - `TestConsoleNamespaceWithoutArgo`: on a 404, no `argocd` failure entry.
- [ ] **Step 2: Run, expect FAIL** —
  `go test ./internal/kube ./internal/investigate ./internal/services ./internal/statusmap ./internal/console`.
  Expected: undefined `ErrNotFound` / `Skipped`.
- [ ] **Step 3: Implement.**
  - `applications()` maps `kube.ErrNotFound` to
    `notInstalled("Argo CD not installed")`.
  - services, statusmap and console treat `errors.Is(err, kube.ErrNotFound)`
    as an empty app list.
  - The digest prints the Skipped lines after the Errors block, sorted.
  - `console.html` renders `b.skipped` entries as a muted line ("Skipped
    argocd: Argo CD not installed"), class `muted`, next to `errors(...)` at
    line 259.
- [ ] **Step 4: Run, expect PASS**, then `go test ./...` (the demo and
  boundary tests stay green).
- [ ] **Step 5: Commit** —
  `fix(investigate): Argo CD not installed is a skip, not an error`.

### Task 2: Local single-user console mode

**Files:**
- Modify: `internal/server/server.go:100-107` (field),
  `internal/server/console.go:208-230`
- Modify: `main.go:108-125` and the `service.started` payload (~line 160)
- Modify: `README.md` Configuration table (after the `WARDEN_USER_HEADER`
  row, line 356)
- Test: `internal/server/console_test.go`, `main_test.go` (create if absent)

**Interfaces:**
- Produces:
  - `server.Server.LocalUser string`: when non-empty and `Auth == nil`,
    `user(r)` returns `trimUser(LocalUser)` for every request, ignoring
    `UserHeader`.
  - `signInRequired()` is unchanged (it is true when a user is needed;
    LocalUser satisfies it).
  - `func authFromEnv(getenv func(string) string) (auth *authjwt.Verifier, localUser string, err error)`
    in `main.go` returns an error
    `"WARDEN_LOCAL_USER and WARDEN_AUTH_JWKS_URL are both set: pick one"`
    when both are set.

- [ ] **Step 1: Failing tests**
  - `TestLocalUserSignsEveryoneIn`: with `LocalUser: "admin"`,
    `GET /console/api/whoami` has user `admin` and no header.
  - `TestLocalUserIgnoresHeader`: `X-Authentik-Username: mallory` still
    gives `admin`.
  - `TestLocalUserIgnoredWithVerifier`: with Auth set and LocalUser set, no
    token gives user `""`.
  - `TestAuthFromEnvRefusesBoth`: both envs set → error with that exact
    text.
  - `TestAuthFromEnvLocal`: only `WARDEN_LOCAL_USER=admin` → nil verifier,
    `"admin"`.
- [ ] **Step 2: Run, expect FAIL** — `go test ./internal/server . -run 'Local|AuthFromEnv'`.
- [ ] **Step 3: Implement.**
  - Move the auth block of `main()` into `authFromEnv`. Exit 1 with the
    error.
  - Log warn `"local single-user mode: reach Warden only through port-forward"`
    `user=<name>`.
  - Add `"local_user": localUser != ""` to the `service.started` payload.
  - README row: `WARDEN_LOCAL_USER` | empty | "Single-user mode: every
    console request is this user and the user header is ignored. Only behind
    `kubectl port-forward`; refused together with `WARDEN_AUTH_JWKS_URL`."
- [ ] **Step 4: Run, expect PASS**, then `go test ./...`.
- [ ] **Step 5: Commit** — `feat(console): local single-user mode (WARDEN_LOCAL_USER)`.

### Task 3: The chart and its tests

**Files:**
- Create: `charts/warden/Chart.yaml`
  - `apiVersion: v2`, `name: warden`, `type: application`;
  - `version: 0.2.1`, `appVersion: v0.2.1`;
  - description, home, sources and the MIT license annotation.
- Create: `charts/warden/values.yaml`, `charts/warden/values.schema.json`
- Create: `charts/warden/templates/`:
  - `_helpers.tpl`, `serviceaccount.yaml`, `clusterrole.yaml`,
    `clusterrolebinding.yaml`, `pvc.yaml`, `deployment.yaml`, `service.yaml`;
  - `ingress.yaml`, `servicemonitor.yaml`, `vmservicescrape.yaml`,
    `prometheusrule.yaml`, `vmrule.yaml`, `networkpolicy.yaml`;
  - `secret-github.yaml`, `configmap.yaml` (credentials.json, fix-rules),
    `NOTES.txt`, `validate.yaml` (the guards).
- Create: `charts/warden/tests/clusterrole.golden.yaml`
  - Its `rules:` are exactly the five rules in Homelab `rbac.yaml`
    (2026-12-24), in flow style, one `apiGroups:`, `resources:` and `verbs:`
    line each.
- Create: `charts/warden/tests/values-{oidc-ingress,fix-servicemonitor,vm}.yaml`
  and `charts/warden/tests/run.sh`.
- Create: `.github/workflows/chart.yaml`
- Modify: `boundary_test.go` (add `TestChartRBACCoversCatalogue`)

**Interfaces:**
- Produces the values names that Tasks 4 and 6 use:
  - `image.repository` (default `ghcr.io/blacklotus89898/warden`),
    `image.tag` (default empty → `.Chart.AppVersion`), `image.digest`,
    `image.pullPolicy`.
  - `warden.enabled` (true), `warden.dailyCap` (40).
  - `metrics.url` (`http://kube-prometheus-stack-prometheus.monitoring.svc:9090`).
  - `auth.mode` (`local` | `header` | `oidc`, default `local`),
    `auth.localUser` (`admin`), `auth.userHeader`, `auth.jwksUrl`,
    `auth.issuer`, `auth.audience`.
  - `notify.ntfy.url` (""), `notify.ntfy.topic` (`warden`).
  - `kuma.url` (`off`), `kuma.slug`.
  - `kb.roots`, `mapHosts`, `publicUrl`, `grafanaUrl`, `summary.at`,
    `summary.tz` (all "").
  - `fix.enabled` (false), `fix.repo`, `fix.folders` (`services/`),
    `fix.rules` (YAML string, rendered to a ConfigMap and mounted at
    `/etc/warden-fix/fix-rules.yaml`), `fix.dailyCap` (5), `fix.ceiling`
    (`2Gi`), `fix.existingSecret`, `fix.token`.
  - `credentials.json` ("").
  - `persistence.size` (`1Gi`), `persistence.storageClass`,
    `persistence.existingClaim`.
  - `resources` (requests 50m/128Mi, limits 256Mi);
    `GOMEMLIMIT = floor(limitMi × 0.85)MiB`, computed in `_helpers.tpl`
    from a Mi or Gi limit.
  - `ingress.*` (enabled false, className, host, tls).
  - `serviceMonitor.enabled`, `vmServiceScrape.enabled`,
    `prometheusRule.enabled`, `vmRule.enabled` (all false).
  - `networkPolicy.enabled` (false), `networkPolicy.allowedNamespaces`
    (`[monitoring]`).
  - `nodeSelector`, `tolerations`, `affinity`, `podAnnotations`, `extraEnv`.
- `charts/warden/tests/run.sh` exits non-zero on any failure. Task 5's CI
  and the reviewer use it.

- [ ] **Step 1: Failing tests.**
  - `run.sh` (bash, `set -euo pipefail`) does the following, and must fail
    now because the chart doesn't exist:
    1. `helm lint charts/warden`.
    2. `helm template` with the defaults and with each `tests/values-*.yaml`,
       each piped to `kubeconform -strict -ignore-missing-schemas -summary`.
    3. Asserts on the defaults render:
       - env `WARDEN_LOCAL_USER=admin`, `WARDEN_KUMA_URL=off` and
         `WARDEN_VM_URL` set to the kps URL;
       - no `WARDEN_AUTH_JWKS_URL`;
       - no Secret, Ingress or NetworkPolicy;
       - `strategy.type: Recreate`, `readOnlyRootFilesystem: true` and
         `GOMEMLIMIT` `217MiB`.
    4. Asserts on the fix values render:
       - `WARDEN_FIX_ENABLED=true` and `WARDEN_FIX_TOKEN_FILE` set;
       - a volume from Secret `my-gh`;
       - no `kind: Secret` rendered (`existingSecret: my-gh`);
       - a ServiceMonitor.
    5. Asserts on the oidc+ingress render: an Ingress and
       `WARDEN_AUTH_JWKS_URL`, and no `WARDEN_LOCAL_USER`.
    6. Guards:
       - `--set ingress.enabled=true` with the defaults must fail, with
         stderr containing `auth.mode=local is port-forward only`;
       - `--set fix.enabled=true` with no repo must fail, with stderr
         containing `fix.repo`.
    7. RBAC: the rendered ClusterRole's `rules` equal the golden file's.
       Normalise both with `yq -o=json '.rules'` and diff.
  - `TestChartRBACCoversCatalogue` in `boundary_test.go`:
    - It parses `charts/warden/tests/clusterrole.golden.yaml` with a small
      line reader (flow-style lists).
    - For each entry of a test-local table mapping every `kube.Catalogue`
      pattern to `(apiGroup, resource)`, it asserts the golden file grants
      `get` and `list` on it.
    - It asserts the golden file contains no verb other than `get` or
      `list`, and no `secrets`, `configmaps`, `pods/exec`, `pods/attach`,
      `pods/portforward` or `*/proxy`.
    - It asserts the table has one row per `kube.Catalogue` entry, so a new
      catalogue path fails until it's mapped.
- [ ] **Step 2: Run, expect FAIL** — `bash charts/warden/tests/run.sh`
  (chart missing); `go test -run TestChartRBACCoversCatalogue .` (golden
  missing).
- [ ] **Step 3: Write the golden file**, then the chart from the Interfaces
  block:
  - Labels are standard `app.kubernetes.io/*`.
  - The pod security context matches the spec. The deployment mounts the
    PVC at `/data`, ConfigMap keys at `/etc/warden/credentials.json` and
    `/etc/warden-fix/fix-rules.yaml`, and the Secret at
    `/var/run/warden-github/token`.
  - The prometheusrule and vmrule templates carry `WardenDown` (expr
    `absent(up{namespace="{{ .Release.Namespace }}", job=~".*warden.*"} == 1)`,
    `for: 10m`), `WardenNotifyFailing` and `WardenSkippingAlerts`, copied
    from Homelab `observability.yaml` with the Homelab-specific description
    text made generic.
  - NOTES.txt prints:
    - the port-forward command;
    - the Alertmanager receiver snippet
      (`url: http://<fullname>.<ns>.svc:8080/alerts`, `send_resolved: false`);
    - a local-mode warning when `auth.mode=local`.
- [ ] **Step 4: Run, expect PASS** — `bash charts/warden/tests/run.sh` and
  `go test ./...`. The CI step in Task 5 runs the same script; locally,
  helm and kubeconform exist and yq is installed.
- [ ] **Step 5: `.github/workflows/chart.yaml`.**
  - Trigger: PRs and pushes touching `charts/**`, `scripts/**` or the
    workflow.
  - Job `chart`: checkout; install helm (`azure/setup-helm`, pinned SHA,
    helm v3 latest at build time), kubeconform (pinned release tarball) and
    yq (pinned); then run `bash charts/warden/tests/run.sh`.
- [ ] **Step 6: Commit** — `feat(chart): Helm chart with read-only RBAC golden test`.

### Task 4: Quickstart and the end-to-end job

**Files:**
- Create: `scripts/quickstart.sh`
- Create: `scripts/quickstart/kps-values.yaml`
- Create: `scripts/quickstart/demo.yaml`
- Modify: `.github/workflows/chart.yaml` (add job `quickstart-e2e`)

**Interfaces:**
- Consumes: the chart values from Task 3 (`image.repository`, `image.tag`,
  `image.pullPolicy`, `auth.mode`), and `GET /investigations` plus
  `GET /investigations/{id}`, whose JSON has `fixes[].kind == "raise-memory"`.
- Produces: `scripts/quickstart.sh up|down|status [--from-release]`. Exit 0
  on success. Env `QUICKSTART_TIMEOUT` (seconds, default 600) bounds the
  wait. Env `QUICKSTART_NO_FORWARD=1` skips the final port-forward (CI).

- [ ] **Step 1: Write `scripts/quickstart.sh`.**
  - **Preflight:** check for docker, kind, kubectl and helm, and print
    `missing: <tool> (install: <url>)` for each one missing. Set
    `CTX=kind-warden-quickstart`, and pass `--context "$CTX"` (or
    `--kube-context`) on every call.
  - `up`:
    1. Create cluster `warden-quickstart` unless `kind get clusters` lists
       it, so `up` can run twice.
    2. `helm upgrade --install kps prometheus-community/kube-prometheus-stack --version <pinned> -n monitoring --create-namespace -f scripts/quickstart/kps-values.yaml --wait`.
       The release name is `kps`, and the values set
       `fullnameOverride: kube-prometheus-stack` so that `metrics.url`'s
       default resolves.
    3. Without `--from-release`: `docker build -t warden:dev .`, then
       `kind load docker-image warden:dev --name warden-quickstart`, then
       `helm upgrade --install warden charts/warden -n warden --create-namespace --set image.repository=warden --set image.tag=dev --set image.pullPolicy=Never --wait`.
       With `--from-release`:
       `helm upgrade --install warden oci://ghcr.io/blacklotus89898/charts/warden -n warden --create-namespace --wait`.
    4. `kubectl apply -f scripts/quickstart/demo.yaml`.
    5. Poll every 10s, up to `QUICKSTART_TIMEOUT`, with
       `kubectl get --raw /api/v1/namespaces/warden/services/warden:8080/proxy/investigations`
       until an entry has `Alert == "QuickstartContainerOOMKilled"`. Print
       `waiting for the first investigation… (Ns)`.
    6. Unless `QUICKSTART_NO_FORWARD`, background
       `kubectl port-forward svc/warden 8080:8080 -n warden` and print
       `open http://localhost:8080/console/investigations/<id>`.
  - `down`: `kind delete cluster --name warden-quickstart`.
  - `status`: print the pods in `warden` and `shop`, and the latest
    investigation's ID and alert.
- [ ] **Step 2: `scripts/quickstart/kps-values.yaml`.**
  - `grafana.enabled: false`;
  - `alertmanager.config`: route to receiver `warden` (webhook
    `http://warden.warden.svc:8080/alerts`, `send_resolved: false`), with
    `group_wait: 10s`, `group_interval: 30s` and `repeat_interval: 1h`, and
    a `null` receiver for `Watchdog`;
  - `prometheus.prometheusSpec.ruleSelectorNilUsesHelmValues: false`, so the
    demo PrometheusRule is picked up;
  - `evaluationInterval: 15s` and `scrapeInterval: 15s`.
- [ ] **Step 3: `scripts/quickstart/demo.yaml`.**
  - Namespace `shop`.
  - Deployment `cart`: 1 replica; image `python:3.13-alpine` pinned by
    digest; command
    `python -c "b=bytearray(100*1024*1024); import time; time.sleep(3600)"`;
    `resources.limits.memory: 64Mi`, `requests.memory: 64Mi`. It's
    OOM-killed and restarts.
  - PrometheusRule `quickstart` in `monitoring`, alert
    `QuickstartContainerOOMKilled`:
    `max by (namespace, pod, container) (kube_pod_container_status_last_terminated_reason{reason="OOMKilled", namespace="shop"}) == 1`,
    `for: 0m`, `severity: warning`, with a summary annotation.
- [ ] **Step 4: Job `quickstart-e2e`** in `chart.yaml`.
  - Runs on `ubuntu-latest`, on PRs touching `charts/**`, `scripts/**`,
    `**.go` or `Dockerfile`, and on `schedule: cron "23 6 * * *"`. It's not
    a required check.
  - Steps:
    1. Checkout. Install kind with `helm/kind-action`, pinned SHA,
       `install_only: true`. Install helm.
    2. Run `QUICKSTART_NO_FORWARD=1 QUICKSTART_TIMEOUT=600 bash scripts/quickstart.sh up`.
    3. Then read the investigation by ID through the service proxy and
       assert with `jq -e` that `.fixes[] | select(.kind=="raise-memory")`
       exists.
    4. Run `bash scripts/quickstart.sh up` a second time and expect exit 0
       (Review Focus 4).
    5. On failure, run `status` and dump the Warden logs. Always run
       `down`.
- [ ] **Step 5: Verify.**
  - Locally: `bash -n scripts/quickstart.sh` and `shellcheck` if present.
    kind isn't installed here, so the e2e proof is the CI job on the PR.
  - Run `kubeconform -strict -ignore-missing-schemas scripts/quickstart/demo.yaml`.
  - Expected: syntax OK; the CI job is green on the PR. Ledger the result.
- [ ] **Step 6: Commit** — `feat(quickstart): ten-minute kind quickstart with an end-to-end job`.

### Task 5: Release publishing

**Files:**
- Create: `.github/scripts/publish-chart.sh`
- Modify: `.github/workflows/auto-release.yml` (permissions `packages: write`;
  a step after the release step)
- Modify: `.github/scripts/auto-release.sh` only if it must expose the new
  tag. Today it prints or sets it: reuse whichever it does.

**Interfaces:**
- Produces: `publish-chart.sh <tag> [--dry-run]`. It assumes `GH_TOKEN` and
  that `docker login ghcr.io` was done by the workflow.
  - `find_image`: walk `git rev-list --max-count=50 <tag>`. For each SHA,
    `docker buildx imagetools inspect ghcr.io/blacklotus89898/warden:<sha>`.
    The first hit wins.
  - Before walking, if the tagged commit has a `build-image.yaml` run in
    progress (`gh run list -w build-image.yaml -c <sha> --json status`),
    wait for it, polling 30s up to 15 minutes.
  - No hit → exit 1 with `no warden image for <tag> or its 50 ancestors`.
  - Then:
    - `docker buildx imagetools create -t ghcr.io/blacklotus89898/warden:<tag> ghcr.io/blacklotus89898/warden:<sha>`;
    - `yq -i` Chart.yaml `version=<tag without v>` and `appVersion=<tag>`;
    - `helm package charts/warden`;
    - `helm push warden-<ver>.tgz oci://ghcr.io/blacklotus89898/charts`.
  - With `--dry-run`, it prints the commands and the chosen SHA instead of
    running them.

- [ ] **Step 1: Failing test.**
  - `.github/scripts/publish-chart_test.sh` stubs `docker` and `gh` with
    PATH shims in a temp dir. `imagetools inspect` succeeds only for a given
    SHA; `gh run list` returns `[]`.
  - It runs `publish-chart.sh v9.9.9 --dry-run` in a temp git repo with
    three commits, where only the oldest has an "image".
  - It asserts the output names the oldest SHA and contains
    `helm push warden-9.9.9.tgz`.
  - A second case with no image anywhere must exit 1 with the message
    above.
- [ ] **Step 2: Run, expect FAIL** — `bash .github/scripts/publish-chart_test.sh` (script missing).
- [ ] **Step 3: Implement `publish-chart.sh`.**
- [ ] **Step 4: Run, expect PASS.**
- [ ] **Step 5: Wire it into `auto-release.yml`.**
  - Add `packages: write`.
  - Add these steps, only when a release was cut: login to GHCR with
    `docker/login-action` (pinned SHA, `GITHUB_TOKEN`), set up helm, then
    run `bash .github/scripts/publish-chart.sh "$TAG"`.
  - Add `publish-chart_test.sh` to `chart.yaml` as a step.
- [ ] **Step 6: Commit** — `ci(release): publish the chart and a version image tag with each release`.

### Task 6: Docs

**Files:**
- Create: `docs/quickstart.md`, `charts/warden/README.md`
- Modify: `README.md` (Getting started leads with the quickstart; Layout
  lists `charts/` and `scripts/quickstart*`); `AGENTS.md` (Commands: the
  `charts/warden/tests/run.sh` line; Layout: charts)

- [ ] **Step 1: `docs/quickstart.md`.**
  - Needs: docker, kind, kubectl and helm, with install links; about 8 GB
    of RAM free.
  - Steps: `up`, what you'll see (the evidence page sections in order:
    alert, pods with the OOM kill and the 64Mi limit, previous logs, events,
    "Suggested fix: raise-memory 64Mi → 128Mi", "Apply by hand").
  - Then `down`.
  - Next steps: install on a real cluster. Cover `helm install` from OCI,
    the Alertmanager receiver snippet from NOTES.txt, `auth.mode=oidc` for
    SSO, and fix PRs (`fix.*` plus a fine-grained token with Contents and
    Pull requests RW on one repo).
  - Troubleshooting: the wait timed out → `status`; ports in use →
    `kubectl port-forward` on another port.
- [ ] **Step 2: `charts/warden/README.md`.**
  - Install and upgrade.
  - A values table covering every key in Task 3's Interfaces.
  - Security notes:
    - read-only RBAC, listing the rules;
    - local mode is port-forward only, and the chart refuses an Ingress
      with it;
    - header mode is only safe behind a proxy that strips and sets the
      header;
    - `/alerts` is unauthenticated (alerts are untrusted, redacted input,
      and a forged alert triggers at most a bounded read-only
      investigation), with the optional NetworkPolicy.
- [ ] **Step 3: README and AGENTS.md edits** as listed.
- [ ] **Step 4: Verify** — every value key in `values.yaml` appears in the
  chart README:
  `yq -o=props charts/warden/values.yaml | cut -d' ' -f1 | sed 's/\.[0-9]*$//' | sort -u`,
  then check each with `grep -F`. Expected: no key is missing.
- [ ] **Step 5: Commit** — `docs: quickstart page and chart README`.
