# Threat model

What Warden protects, who might attack it, what stops them today, and what does not.
It describes `main` as of 2026-12-29. When a change moves a boundary below, update this
page in the same PR. Report a break of any promise here as in [SECURITY.md](../../SECURITY.md).

## What Warden is, as a security object

One process with a ServiceAccount that can **read** a fixed slice of the cluster, a
journal of what it saw, and three outputs: ntfy pushes, its own web pages and API, and
(only with `WARDEN_FIX_ENABLED=true`) pull requests on one GitOps repo. It never writes
to the cluster.

```mermaid
flowchart LR
  subgraph untrusted["Attacker-influenced text"]
    AL[alert labels and annotations]
    LG[container logs]
    EV[events, status messages]
  end
  AM[Alertmanager] -->|POST /alerts| W[Warden]
  AL --> AM
  W -->|GET, catalogue only| API[(Kubernetes API)]
  LG --> API
  EV --> API
  W -->|instant query| VM[(Prometheus-compatible API)]
  W --> J[(journal, append-only SQLite)]
  W -->|redacted digest| N[ntfy]
  W -->|fix PR, 9 calls| GH[(one GitHub repo)]
  U[operator] -->|signed identity token| C[console]
  C --> W
```

## Assets

| Asset | Why it matters |
|---|---|
| Cluster read access | The ServiceAccount can list pods, logs and events in every namespace. Misused, it maps the cluster and reads whatever apps log. |
| Secrets in the cluster | Warden must never become a path to them. |
| The journal | The record of every alert, bundle and diagnosis, and the future eval set. Losing or editing it destroys the audit trail. |
| The fix token | Write access to one repo's branches and PRs. With auto-merge rules, a merged PR changes production. |
| Operator trust in pushes | People act on a push. A forged or misleading one is an attack on the operator. |

## Boundaries and their controls

Each control below is enforced in code, and the ones marked **pinned** fail CI if
weakened (`boundary_test.go`, `charts/warden/tests/clusterrole.golden.yaml`).

### 1. Warden → Kubernetes API

- `internal/kube` is the only client. It issues `GET` only, on a closed path catalogue,
  and refuses anything else **before** the request leaves the process: Secrets,
  ConfigMaps, exec, attach, proxy, port-forward, path traversal (`..`), single named
  objects outside the catalogue, scale and status subresources. **Pinned**
  (`TestKubeCatalogueIsReadOnlyAndClosed`, `TestKubeClientRefusesBeforeTheNetwork`).
- The ClusterRole grants the same set and nothing more, so a bug in the catalogue still
  meets RBAC. **Pinned** (`TestChartRBACCoversCatalogue` and the golden ClusterRole).
- Workload types decode only the fields Warden uses: container names and images, never
  `env`, labels or annotations beyond the revision. A Deployment's env holding a secret
  value never enters memory.
- Residual: pod logs are readable cluster-wide. An app that logs a secret puts it in
  Warden's memory and, after redaction (section 4), in the journal.

### 2. Alert intake (`POST /alerts`)

- Payloads are capped at 1 MiB. Labels are treated as untrusted text throughout.
- An alert decides **which namespace** is read, never **what kind** of thing: the
  collectors and the catalogue are fixed (`TestCollectorCatalogueIsPinned`). A label
  naming `kube-system` gets kube-system's pods and events, which the ClusterRole already
  allows, and nothing else.
- Volume is bounded: dedup by fingerprint and `startsAt`, one worker, a bounded queue, a
  daily push cap and a daily intake bound of 4x that cap. Every skip is journaled.
- With `WARDEN_API_TOKEN_FILE` set, a post needs that bearer token, compared in constant
  time. An unreadable or empty token refuses every post, and Warden won't start without
  one (`TestTokenFailsClosed`, `TestAPITokenFromEnv`). Refused posts are counted, never
  journaled. The Helm chart always sets a token.
- The chart's NetworkPolicy, on by default, admits only listed namespaces
  (`networkPolicy.allowedNamespaces`, default `monitoring`).
- Residual: an install **without** the token (Warden run from its own manifests) trusts
  every pod that reaches its Service. Warden logs a warning at startup.
- Residual: Alertmanager holds the token, so whoever controls Alertmanager, or can read
  Secrets in its namespace, can forge alerts within the caps and read `/investigations`.

### 3. Pages and API

| Route | Meant for | What it shows |
|---|---|---|
| `/map`, `/services` (+ JSON) | anyone the front door admits | health of doors and services, golden signals. No logs, no bundles. |
| `/console` | signed-in users only | investigations, evidence, changes, diagnoses |
| `/investigations`, `/investigations/{id}` | holders of the API token | full journaled bundles (already redacted) |
| `/alerts` | Alertmanager only | intake, section 2 |
| `/health`, `/metrics` | in-cluster callers (`/health` may be public) | version, counters |

Warden enforces the token on `/investigations` and `/alerts` when one is configured
(section 2). It does not guard `/health` and `/metrics`. The front door must still route
only the public paths: the Homelab gateway does (`/map`, `/services`, `/console`,
`/health`), and so does the Helm chart's ingress (`/map`, `/services`, `/console`).

- Console identity comes only from a signed identity token, read from one configured
  header (`WARDEN_AUTH_JWT_HEADER`, default `X-Authentik-Jwt`; `Authorization` must be
  `Bearer`) and verified against the provider's public JWKS: RS256 or ES256, expiry,
  issuer, audience. A bare username header, or a token in any other header, is ignored,
  so a pod calling the Service directly cannot claim to be someone. The username is one
  claim (`WARDEN_AUTH_USER_CLAIM`, default `preferred_username`, else `sub`).
  **Pinned** (`TestConsoleUserComesFromVerifiedJWT`, `TestConsoleJWTFromConfiguredHeader`,
  `TestVerify`, `TestUserClaim`, `TestJWKSDown`).
- Data flow: the gateway signs in the user and forwards the JWT; Warden fetches only the
  JWKS URL the operator set (one `GET`, cached 10 minutes, an unknown key ID refetches at
  most once a minute, so key rotation needs no restart). No `.well-known` discovery, no
  client secret, no login redirect in Warden. If the JWKS is unreachable, sign-in is
  refused; the public pages keep working.
- Console writes need `Content-Type: application/json`, the `X-Warden-Request: 1` header
  (CSRF) and a signed-in user. They reach only Warden's own journal: an operator
  investigation (the same read-only collectors, rate-limited) or a diagnosis
  (append-only, redacted). Bodies are capped at 4 KiB and 16 KiB.
- Residual: in single-user mode (`WARDEN_LOCAL_USER`, the chart's default) every caller
  is the user, so the console API shows bundles to anything that reaches the port. The
  chart refuses an Ingress in this mode; inside the cluster its NetworkPolicy is the only
  barrier, and only with a CNI that enforces it. Use `oidc` on a shared cluster.

### 4. Redaction (everything that leaves the collectors)

- Logs, event and status messages, Argo CD messages and change lines are redacted
  **when collected**, so the journal holds no raw copy. Pushes are redacted and
  truncated again.
- Patterns (`internal/redact`): `key=value` pairs whose key looks like a credential
  (token, secret, password, api key, cookie, session, authorization…), PEM private keys,
  JWTs, GitHub, OpenAI-style and AWS access-key tokens, `user:pass@` in URLs, and any
  opaque run of 40+ base64-like characters.
- **Residual:** regex redaction is best effort. A secret without a recognisable key or
  shape (a short password on its own, a value split across lines, an encoding Warden
  does not know) passes through. Treat the journal and pushes as sensitive, and keep
  secrets out of logs at the source.

### 5. Outputs: ntfy

- A push carries a redacted digest and links to Warden's own pages, never raw logs.
- Residual: Warden cannot prove to the phone that a push came from Warden. Whether
  others can publish to the same topic, and who can subscribe, is the ntfy server's
  access control. Give Warden a write token and deny anonymous publishing.

### 5b. Outputs: webhook (optional)

- The same redacted push as ntfy, `POST` to one URL the operator mounts as a file
  (`WARDEN_WEBHOOK_URL_FILE`). The URL is treated as a credential: re-read per send,
  never in a log or journaled error. https only (plain http only to a cluster `.svc`),
  no redirects, so a compromised receiver can't bounce the digest elsewhere.
- Slack format escapes `&`, `<` and `>`: alert text can't become a link or a mention.
  **Pinned** (`TestWebhookSlackEscapesAlertText`, `TestWebhookErrorsNeverHoldTheURL`).
- Residual: whoever reads the receiving channel reads the digests.

### 5c. Outputs: journal copies (optional)

- The chart's `backup.enabled` CronJob runs `warden -snapshot-dir`: it opens the journal
  read-only, writes a checked copy to the operator's PVC and deletes only its own
  `warden-<UTC time>.db` files beyond `backup.keep`. No service account token, no network,
  not selected by Warden's Service or NetworkPolicy.
  **Pinned** (`TestSnapshotRotateKeepsTheNewest`, chart `tests/run.sh`).
- Residual: the copies hold the whole journal (evidence bundles, redacted log lines) and
  are **not encrypted**. Whoever can read that PVC reads them; encrypting and moving
  them off the cluster is the operator's job.

### 6. Outputs: fix pull requests

- `internal/gh` is the only GitHub client: one repo, nine REST calls, no GraphQL, never
  a merge or a push to `main`. **Pinned** (`TestGitHubCatalogueIsClosed`).
- A PR changes one value in one file under `services/`, from two fixed rules that name
  facts (an OOMKilled container's memory limit, the image the previous ReplicaSet ran).
  The memory rule has a ceiling. Caps: one open PR per fix, 7-day block after a close,
  at most 5 a day.
- Pre-approval is a rules file in the GitOps repo, re-checked there by
  `cmd/warden-fixcheck`; auto-merge still waits for the repo's required checks.
- The token should be fine-grained to that one repo: Contents and Pull requests
  read/write. Residual: anyone holding it can push branches and open PRs there, and a
  PR that matches a pre-approval rule can merge without a person.

### 7. Supply chain

- Actions and base images pinned by commit or digest; distroless image; Trivy fails the
  build on fixable HIGH/CRITICAL; SBOM and provenance attached to each image;
  govulncheck in CI.
- Not yet: signed images (cosign) and a published per-release SBOM outside the
  registry.

## Out of scope

- An attacker with cluster-admin, or control of the node Warden runs on: they already
  have more than Warden.
- The identity provider, Alertmanager, the metrics store and ntfy themselves: Warden
  relies on them but does not harden them.
- Availability under a deliberate flood: the caps keep Warden bounded, but it will then
  skip real alerts (journaled as skips).

## Open items

1. Sign images with cosign (section 7).
2. Let the operator add redaction patterns without a release (section 4).
