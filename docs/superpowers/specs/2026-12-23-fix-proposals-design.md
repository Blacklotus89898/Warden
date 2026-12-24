# Fix proposals as pull requests, with pre-approved rules: design

2026-12-23. Status: draft, waiting for the owner's approval; builder check done. Approach A plus pre-approved rules, chosen by the owner.

## Intent

Today Warden lays out the evidence and the person does everything after that. Competitors (Robusta playbooks, Komodor, the AI SRE tools) go one step further: they fix things. The owner wants Warden to do that too, **without** giving up its two promises:

1. **No conclusions.** Warden never guesses a cause. A fix is proposed only when a fixed, named rule matches facts already in the evidence bundle, and the proposal says which rule and which facts.
2. **Never writes to the cluster.** The service account stays read-only. Every fix is a change to the Homelab git repo; Argo CD applies it, as it applies every other change (ADR 0011's "GitOps as the only write path").

A person approves every fix. Approval happens in one of two ways:

- **Per fix:** Warden opens a pull request, and the person merges it.
- **In advance:** the person merges a rule into the repo ("OOM kills in namespace X may get their memory raised up to 1Gi, once a day"). A fix that matches such a rule is merged automatically by GitHub once the repo's required checks pass. The rule itself got the person's approval when it was merged.

This is ADR 0011 phase 3 (fix proposals as PRs) and a git-based version of phase 5 (narrow self-approval for proven, reversible actions). It is also the startup pitch: "every fix is a reviewable pull request, and nothing touches your cluster except through git".

## Approaches

- **A. Fixes as pull requests; merging is the approval (chosen, plus pre-approved rules).** No cluster write rights; works with Argo CD instead of against it; every fix is reviewed, recorded and revertible. Cost: minutes until merge plus sync; needs a GitHub token; only helps GitOps users.
- **B. An Apply button in the console, carried out by a separate small service with narrow write rights.** Faster, but in this cluster Argo CD reverts direct rollbacks, so only restarts would stick; a new privileged service with its own login and audit. Deferred: a later option for teams without GitOps.
- **C. Warden itself gets write rights and the button.** Rejected: ends the "never writes" promise that ADR 0011 and the pitch rest on.

## Goals

1. **Two fix kinds in v1**, each a pure function from the bundle's facts to a proposal:
   - **`raise-memory`**: a container was OOM-killed **and** it has a container memory limit (the case `oomNote` already reports as `limit X`). Proposal: raise that container's limit to 1.5× the current value, rounded up to the next 64Mi, never above the rule's ceiling (default ceiling 2Gi when no rule applies). The request is left unchanged. Not proposed for a pod-level limit or "no memory limit" (node exhaustion), where raising a limit is not the fix.
   - **`revert-image`**: a Deployment's pods are failing (CrashLoopBackOff, ImagePullBackOff or ErrImagePull in `PodState.Problems`) **and** the change timeline shows a rollout of that Deployment in the last 24h that changed its image **and** the previous image is known from the Deployment's previous-revision ReplicaSet **and** the alert started after that rollout. Proposal: set the image back to the previous one, copied in full (digest included) from that ReplicaSet. Not proposed when the Deployment had more than one image change in the window (ambiguous). *(Builder's call: no "the old pods were ready" check; `kube.ReplicaSet` reads no status and adding it would widen the boundary. Reverting to the revision that ran before the alert is the safety rule instead.)*
2. **A pull request per proposal** against the Homelab repo's `main`, editing only the one manifest file that defines the workload, through the GitHub REST API (branch, one commit, PR). The PR body lists the rule, the facts with their bundle link, the exact diff, and how to undo it (revert the PR).
3. **Pre-approved rules** read from a file in the Homelab repo. A proposal that matches an enabled rule gets the `warden:pre-approved` label. A workflow in the Homelab repo then checks the PR **again, on its own**, against the rules file on `main` and turns on auto-merge only if it passes (see "Who turns on auto-merge"). Everything else waits for a person.
4. **The console and the digest show the proposal**: a "Suggested fix" card on the evidence page (rule, diff, PR link, state: open / merged by a person / merged by rule / closed), and one line in the ntfy digest.
5. **Every proposal and its outcome is journalled**, so the owner can later count how often fixes were proposed, merged, closed or reverted (the "proof it helps" metric from the startup assessment).

## Non-goals

- No AI, scoring or "likely cause" wording. A proposal names its rule and facts only.
- No write verb on the service account, no new Kubernetes API path. `TestKubeCatalogueIsReadOnlyAndClosed` stays as it is.
- No Apply button and no direct cluster action (approach B).
- No restart fix in v1 (no fixed rule tells "stuck" apart from "slow" without false alarms).
- No editing of Helm values (`apps/*/values.yaml`) or kustomize overlays in v1. Only workloads defined in plain manifests under `services/` get a PR; for anything else the card shows the proposal as text with "no plain manifest found, apply by hand".
- No other repos in v1. The repo, branch and search folders are configuration, so a customer can point Warden at their own repo later.

## Anti-goals (failure even if it works)

- **A fix loop.** Warden keeps raising memory, or keeps reverting, on its own. Guarded by the limits below.
- **A fight with Argo CD or with a person.** Warden edits a file a person is also changing, or reopens a fix a person closed.
- **A red `main`.** A Warden PR that breaks the repo's checks gets merged. Prevented because auto-merge waits for the required checks, and the PR touches one file.
- **Noise.** A PR per alert. Every proposal is deduplicated.

## Constraints and safety rules

- **One open Warden PR per (fix kind, namespace, workload).** If one is open, Warden comments the new alert's bundle link on it instead of opening another.
- **A closed-unmerged PR blocks the same proposal for 7 days.** The person said no.
- **Pre-approved fixes run at most once per workload per 24h.** *(Builder's call: the rule has no `per_day` key; one fixed limit is simpler to reason about.)* If the same alert fires again within 24h of a pre-approved fix merging, the next proposal needs a person (`needs a person: a pre-approved fix for this workload merged at <time> and the alert is back`).
- **`raise-memory` never exceeds the ceiling.** When 1.5× would exceed it, the proposal is capped at the ceiling; if the limit is already at the ceiling, nothing is proposed and the card says so.
- **`revert-image` only goes back to an image this Deployment ran before** (an older ReplicaSet of the same Deployment), never to an arbitrary tag.
- **Kill switch:** `WARDEN_ENABLED=false` keeps meaning "journal only" (proposals are journalled, no PR is opened). `WARDEN_FIX_ENABLED=false` (the default until the owner sets it) stops all proposals; `enabled: false` at the top of the rules file stops all auto-merge while still opening PRs.
- **Daily cap:** at most `WARDEN_FIX_DAILY_CAP` (default 5) PRs a day across the cluster, like the existing `WARDEN_DAILY_CAP`.
- **Token scope:** a fine-grained GitHub token limited to the Homelab repo with Contents read/write and Pull requests read/write only. Stored as a Kubernetes Secret, read from a file like the credentials file; never logged.
- **Repo setting:** GitHub auto-merge must be allowed on the Homelab repo (today `allow_auto_merge` is false). The owner turns it on; Warden only enables auto-merge on its own labelled PRs. Required checks on `main` already exist (8 contexts, no required reviews), so auto-merge waits for them.

## The rules file

Lives in the Homelab repo at `services/warden/fix-rules.yaml`. Warden reads it from `main` through the GitHub contents API each time it builds a proposal, so no ConfigMap is needed and a merged rule change takes effect at once. *(Builder's call: `services/warden` has no kustomization, and a hand-copied ConfigMap could drift from the file.)* Changing a rule is itself a PR that the owner merges, which is the advance approval.

```yaml
enabled: true
rules:
  - fix: raise-memory
    namespaces: [linkding, paste]
    ceiling: 1Gi
  - fix: revert-image
    namespaces: [petal]
```

Matching: a proposal is pre-approved when an enabled rule has the same `fix` and lists the namespace. `ceiling` overrides the default for `raise-memory`. A file that fails to parse disables all auto-merge and shows the parse error on the console (fail closed). Unknown keys are an error.

## How it fits the existing code (owner's choices and the facts they rest on)

- **Proposals are built from the objects `Investigator.Run` already fetched** (pods with their limits from #30, Deployments and ReplicaSets from #29/#31), not from the bundle's display text, which is redacted and truncated (image digests are cut to 12 characters). The proposal is a structured value (fix kind, namespace, workload, container, old value, new value, rule facts) that is stored in the bundle and journalled in full. No extra Kubernetes reads. *(Builder's call.)*
- **Finding the manifest:** search the configured folders (default `services/`) of the repo at `main` for a YAML document whose `kind` and `metadata.name` match the workload, and whose namespace matches: `metadata.namespace` when set, otherwise the folder name (`services/<namespace>/`). Exactly one match, or the proposal stays text-only. Read through the GitHub contents API, so no new volume is needed. A kustomize **base** under `services/` counts (for example `services/linkding`, which `environments/staging` builds on): the fix then reaches staging too, which is acceptable for a memory raise or a revert, and the PR body says so. Overlays (`environments/`) are never edited. *(Builder's call.)*
- **Renovate and image bumps:** Renovate does not auto-merge in Homelab, so a later bump that brings a reverted image back still needs a person. The revert PR body says which image was bad, so the person can close that Renovate PR. Warden does not edit Renovate's config. *(Builder's call.)*
- **Editing the file:** change only the one field (the container's `resources.limits.memory`, or the container's `image`) and keep the rest of the file byte for byte, including comments. A full YAML round-trip that rewrites the file is not acceptable.
- **Boundary:** the ADR 0011 amendment comes first, as last time. It records: the read-only service account is unchanged; the one new outbound destination is the GitHub API for the configured repo; and the PR and pre-approved-rule model. `boundary_test.go` gains a test that pins the GitHub client to that one repo and to REST calls for reading contents and refs, creating a branch, committing one file, opening a PR, adding a label and commenting, and refuses anything else (merge, settings, GraphQL, other repos). Warden never merges and never turns on auto-merge.
- **Who turns on auto-merge:** GitHub has no REST call for it, only a GraphQL mutation on an endpoint that can also merge and change settings, so Warden's client stays REST-only. Instead a workflow in the Homelab repo (`warden-preapproved.yaml`, on `pull_request` labelled `warden:pre-approved`) re-checks the PR with the repo's own token: author is Warden's token user, exactly one file changed, the diff changes only an image or a memory limit, the namespace and fix kind are allowed by an enabled rule in `services/warden/fix-rules.yaml` on `main`, and the new memory is within the ceiling. If every check passes it runs `gh pr merge --auto --squash`; otherwise it removes the label and comments why. So the approval rule is enforced in the repo, not only inside Warden. *(Builder's call.)*
- **Order of changes:** (1) ADR amendment in Homelab; (2) the Warden PR; (3) Homelab: image bump, the token Secret, the rules file, the `warden-preapproved.yaml` workflow, the env vars; (4) the owner turns on auto-merge in the repo settings.

## What's left to the builder

- Package layout and names (a `fix` package for the rules and proposals and a small GitHub client is the expected shape).
- How the console card and digest line look, within the existing style.
- The exact PR title and body wording, branch naming, and the journal event kinds.
- How the outcome (merged by a person, merged by rule, closed) is learned: polling the PR on each console view, or on a timer.
- The demo mode (`cmd/warden-demo`) gets a fake GitHub so the card can be shown without a token.
