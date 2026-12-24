# Product backlog

All items start open. Each row defines a deliverable and its completion test. Dependencies are ticket IDs. A dash means work can start independently. Read [handoff rules](README.md), [pilot gates](RELEASE.md) and [code map contract](CALLTREE.md). File locations are starting points. Recheck on current main.

## Warden — first paid workflow

| ID | Needs | Implementation | Acceptance |
|---|---|---|---|
| W01 | — | Package a minimal Helm chart in charts/warden. Inventory required flags against main.go and Homelab services/warden. Remove lab-specific defaults. Pin images, use minimal RBAC, private ingress, persistent journal, optional collectors and no fix writes by default. | Fresh k3d install, upgrade, rollback and uninstall pass. No lab DNS, external identity or Git credentials needed for a loopback-only demo. Boundary tests cover rendered permissions. |
| W02 | W01 | Add setup diagnostics and guided onboarding in internal/server and internal/demo. Connect one alert source, show missing capabilities, test a sample incident and offer redacted support export. | New operator reaches evidence in ten minutes. Missing metrics, invalid credentials and disabled inputs have specific remedies. No tokens in export. |
| W03 | W01 | Extend internal/authjwt and internal/server for generic OIDC gateway identity. Separate private console from public routes. Document issuer, audience, key rotation and data flow. | Wrong issuer, audience, expired token, spoofed headers and unavailable keys deny private access. Existing Authentik stays compatible. Public pages expose no investigation data. |
| W04 | H01 | In internal/investigate and internal/console correlate one failed rollout with event time, previous image, alert and missing evidence. Reuse existing PR proposal logic. Show competing explanations and evidence links. | Replay a true bad image, two simultaneous changes, a preexisting alert and unavailable history. No false blame or duplicate proposals. Unsupported Helm and Kustomize edits stay manual. |
| W05 | W04 | Build a journal-backed outcome check using existing allowed evidence. Track proposal, observed deployment, healthy replicas, original alert, user-facing error or latency signal and elapsed observation window. | A sync alone cannot resolve an incident. Require five healthy minutes by default. Missing signals yield unknown, regression reopens, restart resumes, duplicate events are idempotent. No automatic rollback. |

## Warden — team release and expansion

| ID | Needs | Implementation | Acceptance |
|---|---|---|---|
| W06 | W03 | Add scoped viewer, responder and administrator roles plus audit events. Enforce access in handlers, exports, searches, notifications and history. | Table tests cover all roles, revoked membership, direct URLs and cross-scope IDs. Deny by default. Public status remains separately configurable. |
| W07 | W05,W06 | Add incident ownership, severity, acknowledge, investigate, mitigation, verified resolution, reopening, comments, tasks and Markdown postmortem export. Persist append-only events. | Concurrent edits detect conflicts. Export reconstructs ordered evidence, actions, unknowns and owners. Operator override is visibly distinct from verified recovery. |
| W08 | W07 | Add opt-in Slack delivery through an approved integration boundary with scoped console links, deduplication, retry limits and delivery health. | One incident thread through reopening. Rate limits and outages cannot stall investigation. No raw evidence leaves the console. Test against a fake receiver. |
| W09 | W06,H03 | Design cluster identity and scoped storage before adding multiple collectors. Include per-cluster limits, connection health, environment filter and credential rotation. | Identical namespace and incident IDs on two clusters never collide. Offline cluster produces stale state. Single-cluster upgrade preserves history. |
| W10 | W07 | Add dependency history, service ownership, configurable SLO windows, burn alerts and investigation metrics. Separate observed traffic from configured relationships. | Simulated gaps appear as unknown. Compare a known outage to hand-calculated error budget and remove high-cardinality labels. |
| W11 | W08 | Add requested adapters one at a time for Teams, PagerDuty, Grafana, logs and escalation schedules. Define capability and failure contracts per adapter. | A named customer validates each adapter. Outage, replay, revoked identity and duplicate delivery tests pass. |
| W12 | W05,H02 | Evaluate more fixes and manifest support offline. Start with rendered diff previews for Helm or Kustomize. Require ADR approval per new rule. | Ambiguous source ownership or unrelated rendered changes block edits. Revert instructions, independent checks and a negative replay exist for every supported change. |
| W13 | D04,H02 | Optional local model summaries over redacted cited evidence only. No tools, writes or policy decisions. | Compare against deterministic baseline. Unsupported claims, malicious document instructions, timeout and model removal cannot change evidence, authority or fixes. |
| W14 | W07 | Review mobile and keyboard response workflows, contrast, empty states and failure copy. Update demo and screenshots. | A responder can acknowledge, inspect, assign and export with keyboard only and on a narrow screen. Focus and error state survive refresh. |

## Code context — optional, per CALLTREE.md

| ID | Needs | Repository and implementation | Acceptance |
|---|---|---|---|
| C01 | — | CallTree, add serializer compatibility tests and document versioned export in calltree/render.py and action examples. Keep existing JSON working. | Generate Go, Python and TS fixtures twice. Compare normalized definitions and edge kinds. Markdown-only jobs remain unchanged. |
| C02 | C01 | Homelab, add synthetic app release pipeline and verified read-only bundle delivery for services/warden. Include immutable source and digest mapping. | Old and new images resolve to separate bundles. Untrusted or partial publication never activates. No new Warden network capability. |
| C03 | C01 | Warden, implement bounded local internal/codemap resolver and table tests using synthetic artifacts. | All reader and traversal cases in the contract pass, including memory limits and cycle handling. |
| C04 | C02,C03,W06 | Warden, add opt-in investigation panel, provenance, authorized links and manual symbol selection. | Pass the full contract matrix and graph on/off timing trial. Default installation remains usable without maps. |
| C05 | C04 | Warden, compare release changes to possible callers and expose separately labeled test references when supported. | Rename, missing base and unrelated changes abstain. No change to remediation decisions. |

## DaVinci — verified knowledge

| ID | Needs | Implementation | Acceptance |
|---|---|---|---|
| D01 | — | Build a retrieval benchmark around internal/store/search.go. Include exact errors, paraphrases, obsolete runbooks, duplicate symbols, conflicting instructions and irrelevant queries. Separate code and runbook results. | Publish recall at five, reciprocal rank, p95 latency, peak memory and rebuild time at 1k, 5k and 25k chunks for keyword and hybrid modes. Record hardware and provider. |
| D02 | D01 | Add principal and corpus permissions before ranking, including MCP tools, HTTP, vector candidates, caches, listing, write and delete. Keep personal stdio simple. | A denied high-scoring document never appears in snippets, counts, citations or cached answers. Test permission revocation and read-only mounts. |
| D03 | D02,W05 | Create a reviewed incident import format in DaVinci. Include sanitized evidence references, outcome, scope, owner, source ID, last verification, expiry and supersession. Import through an authorized reviewer outside Warden. | Reimport is idempotent. Failed, unknown and unreviewed outcomes never rank as verified. Conflicts require review. Warden keeps zero KB write access. |
| D04 | D03,W06 | Warden, consume approved scoped Markdown snapshots in internal/kb. Separate verified fixes, general runbooks and code references. | Show provenance, age and contradictions. Missing snapshot falls back to authorized local evidence. Exclude expired and unauthorized recommendations. |
| D05 | D01 | DaVinci, add incremental sync, deletes, tag filters and index freshness diagnostics. Benchmark indexed vector options only after measuring a bottleneck. | Compare incremental index with clean rebuild after rename, deletion and interrupted sync. Preserve local SQLite mode and verify ranking against D01. |
| D06 | D02,D05 | DaVinci, add one demanded connector and administration view for sync lag, permissions, retries, duplicates and review queue. | Source deletion and revoked rights propagate within the documented window. Fail closed on stale authorization. Show last successful sync and retry safely. |

## Homelab — integration and operations

| ID | Needs | Implementation | Acceptance |
|---|---|---|---|
| H01 | — | Build isolated replay fixtures for bad rollout, OOM, crash loop, image pull, DNS, pending pod, disk, certificate, database saturation and policy regression. Prefer synthetic collectors for destructive scenarios. | Two variants each, known timeline, expected evidence and forbidden conclusions. Refuse non-disposable targets. No production credentials or dependencies. |
| H02 | H01,W04 | Connect replay suite to Warden CI with fast regressions per PR and full scheduled run. Store sanitized results and demo scripts. | Reproduce an intentionally incorrect diagnosis as a failing test. Report misses, false recommendations, collection latency and resource use. |
| H03 | W01 | Rehearse journal snapshot, encrypted backup, retention pruning, restore, version migration and rollback on disposable clusters. Document what Git cannot restore. | Restore to an empty installation and compare incident counts, history, authorization and pending outcomes. Report measured data loss window and recovery time. |
| H04 | H03 | Build compatibility matrix for Kubernetes versions and managed providers, upgrade failures, alert storms and degraded dependencies. | Publish tested versions, CPU, memory, dropped events, queue bounds and p95 under documented load. Untested clouds remain explicitly unverified. |

## Founder and commercial work — track in Warden

| ID | Needs | Deliverable | Acceptance |
|---|---|---|---|
| P01 | — | Run discovery protocol in RELEASE.md. Define baseline, buyer and repeated incident type. | Ten interviews, dated replay commitments and explicit continue or pivot decision. Keep customer notes private. |
| P02 | P01,W02,W03,W05,H02 | Prepare short demo, landing page, pilot agreement, pricing experiment and weekly scorecard. Founder handles outreach and commitments. | Record paid conversions, renewals, support effort and objections. Publish no customer details or unsupported performance claims. |
| P03 | P02,H03,W14 | Package installation docs, supported versions, data inventory, retention, export, deletion, upgrade, incident response, disclosure channel, license review and support terms. | Independent reviewer installs, restores and removes the product using public instructions. Assign owners for support and releases. |
| P04 | P03,W09,H04 | Decision memo for paid entitlements, subscriptions, enterprise identity provisioning, offline distribution and optional hosted service. | Document paid demand, unit economics, tenant isolation, audit, deletion, residency, operational coverage and exit path. No hosted build without a separate go decision. |
