# Startup readiness, 2027-01-01

Where Warden stands against a design-partner pilot. The bar and tickets (W01–W14, H01–H03) come from the product plan in #34. Re-score when a blocker closes.

Read from GitHub today: Warden v0.5.1 (everything in v0.4.0, plus #48 chart backup, #49 gateway sign-in, #51 replay suite, #52 setup checks; live in the homelab through Homelab #325), #34 (`docs/product/`, merged), DaVinci v0.4.0. Previous score: earlier on 2027-01-01 (v0.4.0).

## Three levels

| Level | Means | Status |
|---|---|---|
| 1. Homelab production | One operator; backed up, alerted, locked down | Met. Every backup restore-tested |
| 2. Design-partner pilot | Someone else installs it on their own cluster in under an hour; safe by default; data doesn't grow forever or vanish; useful answers | **Not met.** This is the startup bar |
| 3. Paid product | HA, multi-tenant, SOC 2, contracts | Not needed yet |

## Level 2 today

| Requirement | Status | Evidence |
|---|---|---|
| Installs without the homelab | Yes | Helm chart (#35, #37); `chart.yaml` CI runs the quickstart on kind, checks an investigation and asserts the setup checks pass; releases push the chart to ghcr |
| Guided first run | Yes | #52 (W02): `/console/setup` runs ten checks (Kubernetes access, metrics, alerts received and refused, token, journal-only, Argo CD, notifications, sign-in, runbooks, fix PRs), each problem with its chart remedy; a support export holds the checks, version and `WARDEN_*` names, never values |
| Works without this stack | Partial | Core runs with Prometheus only; /services, map and console assume Istio, Argo CD, Uptime Kuma, authentik |
| Safe by default | Yes | #41: the chart generates a bearer token for `/alerts` and `/investigations`, the NetworkPolicy is on and admits nobody until namespaces are listed, Ingress serves only public paths; `WardenRejectingAlerts` alerts on refused posts |
| Sign-in for other teams | Yes | #49 (W03): `auth.mode: oidc` takes the signed JWT from any gateway (`auth.jwtHeader`: authentik, oauth2-proxy, Pomerium, Cloudflare Access, Google IAP) and the user from `auth.userClaim`; same RS256/ES256, audience and expiry checks. Warden doesn't run the login itself: a gateway is required |
| Notifications | Yes | ntfy, plus a webhook (plain JSON or Slack) from #44; the URL is read from a Secret file and never logged (chart `notify.webhook`, #45) |
| Data lifecycle | Yes, for a pilot | Retention (#43): the chart defaults to 90 days, a database trigger keeps diagnoses, fix records and their investigations, and counters stay monotonic. Backup (#48): optional nightly CronJob into a PVC you provide; CI restores the copy on kind. Copies are not encrypted. The full H03 rehearsal (upgrade, rollback, measured loss window) is still open |
| Versioning | Partial | Weekly releases; the published chart and `Chart.yaml` both say 0.5.1. v0.5.0 shipped without #52 because the release took an older image; #53 makes the release wait for the nearest build, and v0.5.1 is correct. No upgrade/rollback promise |
| Proof of correct diagnosis | Yes, for the fix rules | #51 (H01/H02): 8 recorded cases run in CI (bad rollout, alert before rollout, two rollouts at once, history unreadable, image pull, OOM with limit, crash loop without rollout, PVC pending); all 8 correct, zero wrong revision links. It caught a false blame (two rollouts at once), now fixed. Recovery is not judged (W05, after the first pilot) |
| Proof of demand | No | Zero recorded diagnoses (W8), zero design partners |
| Who it's for | Partial | Small GitOps teams without overnight SRE (#34); not yet checked with interviews |
| Security docs | Yes | SECURITY.md, threat model (#36) |
| Supply chain | Yes | Pinned deps, SBOM, provenance, Trivy, govulncheck |

## Blockers, in order

Done since 2026-12-30: token and safe chart defaults (#41), journal retention (#43, #45), generic notifier (#44, #45), backup in the chart (#48), generic gateway sign-in (#49), replay suite at 8 cases (#51; the owner chose a reasonable number over the 20 in #34), setup checks and support export (#52).

No engineering blocker is left. What remains is the owner's:

1. Problem interviews (P01) with small GitOps teams.
2. Three outside installs. At least two must reach a useful investigation in 10 minutes without the author (#34 gate). `/console/setup` and the support export are how they get unstuck.
3. Paid pilot: US$250 for 30 days. Continue only if two unrelated teams pay.

These decide whether this is a startup at all. Engineering during the pilot follows what the installs hit; W05 (recovery check) and the H03 upgrade rehearsal come after the first pilot.

## Not needed yet

HA or multiple replicas, multi-tenant or multi-cluster, Postgres, SOC 2, ToS/privacy/DPA, billing, more adapters (PagerDuty, Teams), AI diagnosis.

**DaVinci:** unchanged since 2026-12-24. A feature of Warden (its knowledge base), not a separate product.
