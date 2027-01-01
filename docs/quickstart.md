# Quickstart: Warden in ten minutes

This runs Warden on a throwaway [kind](https://kind.sigs.k8s.io) cluster with
kube-prometheus-stack, breaks a small app on purpose, and opens the
investigation Warden wrote about it. Nothing is installed on any other
cluster: every command names the `kind-warden-quickstart` context.

## You need

- [docker](https://docs.docker.com/get-docker/) (running), [kind](https://kind.sigs.k8s.io/docs/user/quick-start/#installation),
  [kubectl](https://kubernetes.io/docs/tasks/tools/), [helm](https://helm.sh/docs/intro/install/) 3.8 or later and [jq](https://jqlang.github.io/jq/download/)
- about 8 GB of free RAM, and a network connection (the Prometheus stack is
  the big download)
- a checkout of this repo: the script builds Warden's image from it. To use
  the published chart and image instead, add `--from-release`.

## Run it

On reruns, the script labels an existing shop investigation as reused. For a fresh
check use `QUICKSTART_REQUIRE_NEW=1 scripts/quickstart.sh up`. This waits for an ID
absent from the API list sampled before applying the demo. An unchanged app may
produce no new alert and time out. A new ID alone cannot prove what caused it.
Run `bash scripts/quickstart_test.sh` to test selection offline with Bash and jq.

```bash
scripts/quickstart.sh up
```

It creates the cluster, installs kube-prometheus-stack (with Warden as the
Alertmanager webhook), installs Warden from `charts/warden`, and starts
`shop/cart`: an app that asks for 100 MiB under a 64Mi memory limit, so it
is OOM-killed and restarts. A Prometheus rule fires on the first kill. The
script waits for Warden's investigation (usually 2–4 minutes after the
install), prints its ID and opens a port-forward:

```
==> open http://localhost:8080/console#/inv/<id>
```

On that page you'll see, in order:

1. **Alert**: `QuickstartContainerOOMKilled` for `shop/cart`, with the rule's
   expression.
2. **Pods**: the cart pod, its restarts, the last termination `OOMKilled`
   and the `64Mi` limit; its previous logs (`cart: loading the catalogue
   into memory`) and the pod's events.
3. **Nodes** and the metric behind the alert.
4. **Suggested fix**: `raise-memory` on `shop/Deployment/cart`, `64Mi → 128Mi`,
   with the facts it is based on. Fix PRs are off in the quickstart, so it
   says **Apply by hand**: the suggestion is a diff for you to read, not an
   action Warden takes.

Warden never changes the cluster. Everything on the page came from `get`
and `list` calls (the chart's ClusterRole is read-only).

```bash
scripts/quickstart.sh status   # pods and the latest investigations
scripts/quickstart.sh down     # delete the cluster
```

## Next: a real cluster

Install the chart from GHCR into a cluster that runs kube-prometheus-stack
(or VictoriaMetrics: set `metrics.url`):

```bash
helm install warden oci://ghcr.io/blacklotus89898/charts/warden -n warden --create-namespace
```

Then send alerts to it. The install notes print this receiver; add it to
Alertmanager and route to it with `continue: true`, so your existing
receivers still get every alert:

```yaml
receivers:
  - name: warden
    webhook_configs:
      - url: http://warden.warden.svc:8080/alerts
        send_resolved: false
        http_config:
          authorization:
            credentials_file: /etc/alertmanager/secrets/warden-api/token
```

Warden refuses alerts without its token (401). The chart generates one into
the Secret `warden-api`; the install notes print the command that copies it to
Alertmanager's namespace. With kube-prometheus-stack, mount it with
`alertmanager.alertmanagerSpec.secrets: [warden-api]`. The chart's
NetworkPolicy admits only the `monitoring` namespace: if Alertmanager runs
elsewhere, set `networkPolicy.allowedNamespaces`.

The chart starts in **local single-user mode**: everyone who reaches Warden
is `admin`, so open it only with `kubectl port-forward`. The chart refuses
an Ingress in this mode. For a shared install, use single sign-on with
`auth.mode=oidc` plus `auth.jwksUrl`, `auth.issuer` and `auth.audience`, and
enable `ingress` (add your ingress controller's namespace to
`networkPolicy.allowedNamespaces`). See [the chart README](../charts/warden/README.md).

**Fix pull requests:** to have Warden open its suggested fixes as PRs in
your GitOps repo (never merged by Warden), create a fine-grained GitHub
token for that one repo with *Contents* and *Pull requests* read and write,
store it as a Secret with a `token` key, and set:

```yaml
fix:
  enabled: true
  repo: your-org/your-gitops-repo
  existingSecret: warden-github
```

Pre-approved rules live in the repo at `fix.rulesPath`. The README's "Fix
proposals" section has the details.

## Troubleshooting

Start with **Setup** in the console (`/console/setup`). It checks
Kubernetes access, metrics, whether an alert has arrived, refused posts, the
API token, sign-in and notifications, and gives the fix for each problem.
**Download support export** saves those checks, the version and the names
of the `WARDEN_*` variables that are set (never their values) to attach to
a support request.

- **"no investigation after 600s"**: run `scripts/quickstart.sh status`. If
  the cart pod isn't restarting, the node may have enough memory headroom
  that the kill is slow: wait a minute and rerun `up` (it reuses the
  cluster). If Warden's pod isn't ready, see `kubectl --context
  kind-warden-quickstart -n warden logs deploy/warden`. On slow machines,
  set `QUICKSTART_TIMEOUT=1200`.
- **Your own cluster: alerts fire but Warden has no investigation**: check
  `warden_alerts_unauthorized_total` on `/metrics`. If it grows, Alertmanager
  sends no token or an old one. If it stays 0, the NetworkPolicy is blocking
  Alertmanager's namespace.
- **Port 8080 is in use**: stop the script's port-forward (Ctrl-C) and run
  `kubectl --context kind-warden-quickstart -n warden port-forward svc/warden 9090:8080`,
  then use `http://localhost:9090/console`.
- **Docker isn't running**: the script checks and says so; start Docker
  Desktop (or the daemon) and rerun.
