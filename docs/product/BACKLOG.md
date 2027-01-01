# Product backlog

**Start here:** [First five working days](#first-five-working-days) · [Additional tickets](#additional-tickets)

**Status, 2027-01-01:** W01 done (chart, #41, #45, #47), W03 done (#49), H03 partly done (chart backup with CI restore, #48; the upgrade and rollback rehearsal is still open). H01 done at 8 cases and H02 runs them on every PR (#51; no separate scheduled run, as the suite takes under a second), W02 done (#52), W04: its four acceptance replays pass and the console says which fix rules did not apply and why (#51). W05 waits until after the first pilot. Live scores are in [readiness.md](readiness.md).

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

## Expansion decisions and next actions

The first pilot still tests one failed rollout. The tickets below extend the roadmap without making every feature a pilot prerequisite. Prioritize evidence integrity, safe diagnostics and recovery over predictive features. Treat future capabilities as hypotheses in sales conversations.

### First five working days

| Day | Owner | Deliverable | Decision |
|---|---|---|---|
| 1 | Founder, P01 | List ten eligible teams privately. Ask three for a 20-minute walkthrough using the invitation below. | Count scheduled replays separately from interviews. |
| 1–2 | Homelab, H01 | Commit the first two synthetic cases below with expected outputs and a disposable runner guard. | Stop if tests require real credentials. |
| 1–2 | Warden, W01 | Inventory mandatory flags and lab dependencies. Render a minimal chart and test a loopback demo in an empty cluster. | Record elapsed time and every manual intervention. |
| 3 | Warden, W04 | Run the two cases through existing collectors and record evidence gaps. Scope this as a fixture spike until H01 completes. | Wrong revision attribution blocks further pilot rollout. |
| 4 | Founder and responder | Compare current workflow with the demo on matched variants. | Record mistakes and missing evidence before discussing features. |
| 5 | Founder | Review replay bookings, install friction and timed results. | Pick one blocker for week two. Follow RELEASE.md for the full cohort decision. |

Invitation draft for founder review, no outreach automated

> Could you walk me through your last failed Kubernetes deployment? I’m studying where responders lose time between an alert and a safe next action. A 20-minute call with a sanitized timeline would help. No cluster access or logs needed. If useful, we could schedule a separate replay with synthetic data.

Private scorecard fields — team alias, role, incident frequency, existing tools, baseline seconds, prototype seconds, correct action, unsupported claims, intervention count, missing evidence, recovery time, buyer, replay date and renewal decision. Keep identities, raw logs and customer figures outside this repository.

### First H01 acceptance fixtures

Use a synthetic checkout Deployment with one container, previously healthy image A and trusted revision metadata. Use UTC offsets relative to rollout start and a fixed clock. The desired output is a proposal or an abstention. Never apply a change.

| Case | Inputs | Expected |
|---|---|---|
| R01 | A to B at minute 0, only rollout in 24 hours. B enters CrashLoopBackOff at +1. Alert at +2. Human reverts at +4. Sync at +5. Replicas healthy, alert clear and errors normal from +7. | Show A as the reviewable revert target with timeline evidence. No verified recovery before +12. |
| R02 | Same rollout, but alert started at −3. At +7 replicas are healthy and the user-facing error signal is missing. | Preserve preexisting alert time. No image revert recommendation. Recovery remains unknown even at +12. |

A second responder should reverse case order. These are smoke tests, not the full 20-case benchmark. Save sanitized expected and actual results and the failing assertion when behavior differs.

## Additional tickets

| ID | Needs | Deliverable | Acceptance |
|---|---|---|---|
| W15 | W04 | Reconstruct incident timelines from retained journal events. Label facts, correlations, hypotheses, missing observations and source freshness. | Replay out-of-order events and a clock skew. Keep original and ingestion times. Never reconstruct missing historical state from current state. |
| W16 | W15,D07 | Add scoped recurring incident fingerprints. Version normalized failure class, workload, container and reason. Keep release, call paths and outcomes as evidence. | Same failure after pod rename remains a candidate. Different tenants never match. Common errors alone never imply the same cause. Operator can reject a match. |
| W17 | C06,W15 | Generate an advisory PR impact preview with changed functions, possible callers, observed service dependencies, CODEOWNERS hints and scoped incident references. | Show evidence for every warning. Missing graph or test data yields unknown. Test absence claims require explicit coverage data. No public private evidence, merge gate or new Warden write scope. |
| W18 | W05,W15 | Compare approved GitOps desired state, observed drift and pre/post rollout health using existing read permissions. | Distinguish pending sync, controller defaults and persistent drift. Missing baselines abstain. Never auto-correct drift. |
| W19 | W02,W03 | Add offline support bundle with allowlisted diagnostic fields, preview, explicit export, expiry guidance and telemetry disabled by default. | Seed synthetic sensitive values. Verify bundles omit raw logs, tokens, customer identifiers and private code. Confirm no outbound support traffic. |
| W20 | H05 | Document queue, disk and memory budgets, graceful shutdown, restart reconciliation, self-monitoring and independent heartbeat. | Under pressure keep the UI responsive, report dropped work and preserve journal integrity. Repeated restarts produce no duplicate side effects. |
| W21 | W20,H03 | Evaluate high availability only after customers specify recovery targets. Compare tested single-instance restore with shared storage and leader election. | Record recovery time and data loss. Require failover and split-brain tests before claiming HA. Never share writable SQLite across replicas. |
| W22 | W06 | Define versioned OpenAPI and configuration schemas. Prototype a read-only CLI and scoped MCP queries. Gate SDK and Terraform work on repeated demand. | Old clients pass compatibility tests. Enforce the same permissions and pagination as the console. No arbitrary queries, commands or writes. |
| C06 | C01 | CallTree, compare trusted base and candidate definition sets in CI. Preserve separate provenance for each revision. | Renames, deleted callers, unsupported syntax and ambiguous edges have fixtures. Report uncertainty and never equate a static path with execution. |
| D07 | D01,D02 | DaVinci, benchmark incident similarity against labeled positive and hard-negative pairs. Partition evaluation by service and time. | Report precision at three, false matches and abstentions against keyword baseline. No future resolutions or unauthorized documents in results. |
| D08 | D03 | DaVinci, validate runbook freshness, ownership, referenced paths and last successful replay. Queue conflicts for human review. | Stale, contradictory and failed instructions lose verified status. Never execute commands extracted from Markdown. |
| H05 | H01 | Homelab, add isolated alert storm, disk quota, restart, migration interruption and dependency outage exercises. | Bound runtime and resources. Refuse host disks and real targets. Report dropped events, recovery delay, journal consistency and rollback results. |
| H06 | H03 | Homelab, verify pinned release signatures, SBOMs, build provenance, repeatable build inputs and restore key ownership across repositories. | Produce a per-repo evidence matrix. Missing provenance is visible. Reject unsigned fixtures in the verification test. Test restore with operator-managed keys. |
| P05 | P01 | Maintain competitor comparison, positioning and distribution experiments. Compare manual workflow, Komodor, HolmesGPT and incident coordination tools on the same incident. | Date and source every capability. Mark unverified cells unknown. Track booked replays by GitHub demo, article and community referral. |
| P06 | P02 | Create monthly customer value report with verified outcomes, recurrence, support cost, onboarding friction and optional downtime estimates. | Separate observed duration from modeled cost. Use only customer-supplied rates, avoid double counting and report margin and renewal intent privately. |
| P07 | W03 | Publish threat model, trust diagram, deletion policy, audit integrity design, key ownership, disclosure and independent assessment plan. | Record controls and residual risks for every boundary. Demonstrate revoked access, retention expiry, backup handling and audit tamper detection before making enterprise claims. |
| P08 | P01 | Review brand clearance, license rights, agreements, support escalation, pricing and buyer requirements before wider commercial rollout. | Assign an owner and evidence to each decision. Obtain qualified review where needed. Avoid unsupported SLA or compliance claims. |

## Decision rules for expansion

- Before customer data enters a pilot, complete the P07 data-flow review and W19 redaction checks or keep the pilot synthetic. Document browser, identity gateway, collector, journal, GitOps, knowledge mounts and optional exports. Mark trust direction, authorized readers, retention and deletion at each boundary.
- Keep prediction advisory. Evaluate W17 offline on a time-ordered set of failed and healthy deployments using only information available before each merge. Record false warnings per 100 healthy changes, missed regressions and reviewer time against a changed-files baseline. Keep it off if it adds noise without improving decisions. Publish summaries through a separately approved CI job only.
- Measure time to correct action first. Track install completion, verified recovery, false attribution, repeat usage, paid conversion, renewal and support hours. Do not infer revenue saved from a hypothetical outage.
- Preserve the existing non-goals in [RELEASE.md](RELEASE.md). Defer hosted operations, autonomous fixes, generic observability replacement, new model training and provider expansion until customers establish a shared need.
