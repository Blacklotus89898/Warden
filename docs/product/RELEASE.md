# First 90 days and release decisions

These are proposed thresholds to test, not observed results or promises. Calendar dates never override a failed safety gate.

## Days 1–14 — Find an expensive recurring problem

Owner P01. Recruit ten platform leads at companies with 10–100 engineers using Kubernetes, Argo CD, GitHub and Prometheus. Prefer teams with multiple production deploys a week and a small on-call rotation. The buyer is the engineering or platform lead, the user is the responder. Avoid regulated or air-gapped procurement for the first cohort.

Ask them to walk through their last failed rollout with sanitized timestamps. Which screen came first? When did they identify the responsible revision? What evidence convinced them? When did users recover? What did the handoff cost? What already solves this well? Who can authorize a read-only pilot and spend money? Ask for a scheduled replay of a real incident. Record objections and dates without collecting secrets.

Build one five-minute demo from H01. A bad image rolls out, an alert fires, Warden links the revision and evidence, an engineer reviews the proposed revert, and Warden checks recovery. Repeat with a simultaneous unrelated change. Show uncertainty. Present the optional CallTree panel last to measure its incremental value.

Continue if at least five teams report repeated costly incidents and three book replays. Otherwise narrow the segment or change the problem. A compliment, star or waitlist entry counts as zero bookings.

## Days 15–45 — Prove one workflow

Owners W01–W05, H01–H02. Install into disposable or customer-approved isolated environments first. Use a single cluster and one team per installation. No automated changes. Run C01–C04 in parallel only if teams lose time locating code. Keep the graph behind a switch. If installation consumes most pilot time, stop building integrations and fix installation.

Measure from the visible alert to the first correct, evidence-supported next action. Also track time to verified recovery separately so approval delays stay visible. Compare the customer's existing tools against Warden on matched incident variants, alternating order and responders to reduce learning effects. Predefine the correct evidence and acceptable abstentions. Log tool version, scenario, operator experience, elapsed seconds, missing sources, wrong actions and failures. Count timeouts as failures and report them separately. Use a 30-minute cap for timing summaries. Report raw counts, median and p90. Keep customer data local and use consented aggregate results only.

Pilot gates
- Three independent installs. At least two reach the first useful investigation in ten minutes without the author operating the terminal. Count prerequisite setup separately.
- Twenty replay cases with at least two variants per failure class. All must pass boundary and redaction checks. At least 18 must produce the expected evidence or correctly abstain. Zero wrong-revision links, unsupported fix proposals or false recoveries in the negative controls.
- At least twelve matched comparisons across three teams. Seek a 30% median reduction in time to a correct next action without increasing wrong actions. Report each team's results separately. This is directional pilot evidence.
- Compare graph on/off for code-related cases. If paths add no useful decision or delay triage, keep code context optional. Never make graph availability a condition of core investigation.

## Days 46–90 — Ask for money

Owner P02. Offer a 30-day self-hosted pilot for US$250 per team, one cluster, guided setup, weekly review, fixed scope and no 24/7 SLA. Test willingness to renew at the same monthly price. This is a pricing experiment. Record the decision maker, procurement blocker, actual usage, support hours, recurring value and renewal date. Keep core safety and export free. Review MIT obligations and ownership before any paid distribution. Start with paid support and onboarding. Defer billing automation, license servers and four pricing tiers.

Continue if two unrelated customers pay and at least one renews or commits budget for continued use. If pilots like it but nobody pays, inspect buying authority and the cost of the problem before adding features. If the outcome is valuable but integrations block every sale, build the one shared blocker. If all usage requires the founder, prioritize onboarding and diagnostics.

## Release checklist

Private pilot requires W01–W05, H01–H02 and explicit customer approval. Use isolated installs, named users, manual approvals, documented data flows, retention and removal. Disable unproven optional features. Roll back by disabling integrations, reverting the pinned chart and restoring the tested snapshot if required.

Shared team release additionally requires W06–W08, H03 and P03. Require tested denies across roles and clusters, identity revocation, backup recovery, upgrade rollback, accessibility review, support ownership, disclosure contact and published compatibility. Claim only platforms actually tested. Require D01–D04 before enabling shared knowledge and C01–C04 before enabling code paths.

Stop rollout immediately on leaked evidence, cross-team visibility, unexpected writes, incorrect revision attribution or a false recovery. Preserve sanitized evidence, turn off the affected feature, notify the responsible operator through the agreed incident process, add a regression and rerun the failed gate.

## What remains deliberately deferred

Multi-cluster follows a second-cluster request from paying customers. Add Teams, PagerDuty or another log provider only after recurring demand. Hosted SaaS requires a separate isolation, operations and cost review. Keep deterministic investigations available without a model. No autonomous production changes. Do not commercialize Homelab separately during this experiment.
