# Startup readiness, 2026-12-30

Where Warden stands against a design-partner pilot. The bar and tickets (W01–W14, H01–H03) come from the product plan in #34. Re-score when a blocker closes.

Read from GitHub today: Warden main (v0.3.0, chart #35/#37, SECURITY.md #36), open #41 and #34 (`docs/product/`), DaVinci v0.4.0.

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
| Safe by default | No | On main `/alerts` and `/investigations` are open and the chart NetworkPolicy is off; #41 (open) fixes it |
| Sign-in for other teams | Partial | Chart `auth.mode: oidc` exists but is shaped around authentik's header (backlog W03) |
| Notifications | No | ntfy only (W08) |
| Data lifecycle | No | No retention/pruning code (W2); backup is a Homelab CronJob, not in the chart (H03) |
| Versioning | Partial | Releases + published chart; `Chart.yaml` in git says 0.2.1; no upgrade/rollback promise |
| Proof of correct diagnosis | No | No replay cases yet; #34 gate: 18 of 20 correct, zero wrong revision links |
| Proof of demand | No | Zero recorded diagnoses (W8), zero design partners |
| Who it's for | Partial | Small GitOps teams without overnight SRE, in #34 (not merged) |
| Security docs | Yes | SECURITY.md, threat model (#36) |
| Supply chain | Yes | Pinned deps, SBOM, provenance, Trivy, govulncheck |

## Blockers, in order

1. Merge #41: token and safe chart defaults (the other session's PR).
2. Journal retention, plus backup in the chart.
3. Replay suite (H01/H02): 20 recorded failure cases in CI.
4. Generic OIDC (W03) and one generic notifier (webhook or Slack, W08).
5. Three outside installs. At least two must reach a useful investigation in 10 minutes without the author (#34 gate).
6. Paid pilot: US$250 for 30 days. Continue only if two unrelated teams pay.

Items 1–4 are about 4–6 weeks of engineering. Items 5–6 decide whether this is a startup at all.

## Not needed yet

HA or multiple replicas, multi-tenant or multi-cluster, Postgres, SOC 2, ToS/privacy/DPA, billing, more adapters (PagerDuty, Teams), AI diagnosis.

**DaVinci:** unchanged since 2026-12-24. A feature of Warden (its knowledge base), not a separate product.
