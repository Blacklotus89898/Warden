# Startup readiness, 2027-01-01

Where Warden stands against a design-partner pilot. The bar and tickets (W01–W14, H01–H03) come from the product plan in #34. Re-score when a blocker closes.

Read from GitHub today: Warden v0.4.0 (#41 token and safe chart defaults, #43 retention, #44 webhook, #45 chart defaults) and main after it (#48 chart backup, #49 gateway sign-in; in the next release), open #34 (`docs/product/`), DaVinci v0.4.0. Previous score: 2026-12-30 (v0.3.0).

## Three levels

| Level | Means | Status |
|---|---|---|
| 1. Homelab production | One operator; backed up, alerted, locked down | Met. Every backup restore-tested |
| 2. Design-partner pilot | Someone else installs it on their own cluster in under an hour; safe by default; data doesn't grow forever or vanish; useful answers | **Not met.** This is the startup bar |
| 3. Paid product | HA, multi-tenant, SOC 2, contracts | Not needed yet |

## Level 2 today

| Requirement | Status | Evidence |
|---|---|---|
| Installs without the homelab | Yes | Helm chart (#35, #37); `chart.yaml` CI runs the quickstart on kind and checks an investigation; releases push the chart to ghcr |
| Works without this stack | Partial | Core runs with Prometheus only; /services, map and console assume Istio, Argo CD, Uptime Kuma, authentik |
| Safe by default | Yes | #41: the chart generates a bearer token for `/alerts` and `/investigations`, the NetworkPolicy is on and admits nobody until namespaces are listed, Ingress serves only public paths; `WardenRejectingAlerts` alerts on refused posts |
| Sign-in for other teams | Yes | #49 (W03): `auth.mode: oidc` takes the signed JWT from any gateway (`auth.jwtHeader`: authentik, oauth2-proxy, Pomerium, Cloudflare Access, Google IAP) and the user from `auth.userClaim`; same RS256/ES256, audience and expiry checks. Warden doesn't run the login itself: a gateway is required |
| Notifications | Yes | ntfy, plus a webhook (plain JSON or Slack) from #44; the URL is read from a Secret file and never logged (chart `notify.webhook`, #45) |
| Data lifecycle | Yes, for a pilot | Retention (#43): the chart defaults to 90 days, a database trigger keeps diagnoses, fix records and their investigations, and counters stay monotonic. Backup (#48): optional nightly CronJob into a PVC you provide; CI restores the copy on kind. Copies are not encrypted. The full H03 rehearsal (upgrade, rollback, measured loss window) is still open |
| Versioning | Partial | Weekly releases; the published chart and `Chart.yaml` in git both say 0.4.0 (bumped by hand after each release, #47); no upgrade/rollback promise |
| Proof of correct diagnosis | No | No replay cases yet; #34 gate: 18 of 20 correct, zero wrong revision links |
| Proof of demand | No | Zero recorded diagnoses (W8), zero design partners |
| Who it's for | Partial | Small GitOps teams without overnight SRE, in #34 (not merged) |
| Security docs | Yes | SECURITY.md, threat model (#36) |
| Supply chain | Yes | Pinned deps, SBOM, provenance, Trivy, govulncheck |

## Blockers, in order

Done since 2026-12-30: token and safe chart defaults (#41), journal retention (#43, #45), generic notifier (#44, #45), backup in the chart (#48), generic gateway sign-in (#49).

1. Replay suite (H01/H02): 20 recorded failure cases in CI. #34 defines the first two.
2. Three outside installs. At least two must reach a useful investigation in 10 minutes without the author (#34 gate).
3. Paid pilot: US$250 for 30 days. Continue only if two unrelated teams pay.

Item 1 is about 2–3 weeks of engineering. Items 2–3 decide whether this is a startup at all.

## Not needed yet

HA or multiple replicas, multi-tenant or multi-cluster, Postgres, SOC 2, ToS/privacy/DPA, billing, more adapters (PagerDuty, Teams), AI diagnosis.

**DaVinci:** unchanged since 2026-12-24. A feature of Warden (its knowledge base), not a separate product.
