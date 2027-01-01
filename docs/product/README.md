# Warden product implementation guide

Proposed work, 2026-12-24. No feature below is marked shipped by this plan. Keep this directory together when handing it off. Warden owns the product, DaVinci owns retrieval, CallTree supplies static code relationships, Homelab supplies disposable integration environments. Each repository keeps its own release process.

## The decision

Start with small GitOps teams that lack a dedicated overnight SRE. Sell one measurable outcome. An on-call engineer can identify the relevant change, review evidence, propose a reversible fix and confirm recovery without giving Warden cluster write access.

The biggest failure would be shipping a polished page that confidently blames the wrong commit. A static path shows possible reachability. A memory increase can hide a leak. A successful sync can leave customers seeing errors. A runbook written by an agent can preserve a bad diagnosis for years. The design must expose uncertainty at each step.

## Where to start

- [Delivery backlog](BACKLOG.md) contains claimable tickets with dependencies and acceptance criteria.
- [CallTree contract](CALLTREE.md) specifies artifact production, release identity, privacy, graph traversal and examples.
- [Pilot and release gates](RELEASE.md) defines the evaluation protocol, launch criteria and commercial experiments.
- [Readiness score](readiness.md) is the dated view of what has shipped and what still blocks a pilot.

First independent assignments are W01, C01, H01, D01 and P01. Start W01 and H01 before investing in a graph UI. The first integration demo should show an alert, a matched deployment, a short code path, a relevant runbook and a verified outcome. Repeat with the wrong revision and a failed recovery. The latter two cases decide whether to ship.

## How an agent takes work

1. Read this guide, the ticket, its dependencies and the target repository's current AGENTS.md, CI and ADRs. Refresh main and inspect existing work first. Preserve local edits. Skip equivalent completed work with links to the evidence.
2. Claim one ID in the shared tracker or branch and record owner, base SHA, dependencies and status. Use one repository per PR. For cross-repo changes ship compatible readers first, then producers, then deployment configuration. Reference related PRs by ID.
3. Write a failing acceptance test using synthetic data. Implement the smallest vertical change. Split large tickets into testable PRs before starting. Keep integrations opt-in, version persisted formats and support rollback to the previous release.
4. Keep Warden's read-only Kubernetes catalogue, journal-only switch, rate limits, redaction, authenticated console and GitHub write boundary. No generic network fetch, arbitrary shell, direct cluster mutations, direct main commits or automatic merges by Warden. New fix types require the ADR amendment first. Never send private evidence into public pages, notifications, fixtures or CI logs.
5. Run the repository's actual CI commands. Warden includes gofmt, vet, build, race tests, lint and its coverage floor. Extend the demo and screenshots for UI changes. Document configuration, upgrade, rollback, degraded behavior and operator-visible errors.
6. Record tests run, untested assumptions, before/after measurements and rollback proof. Mark done only after acceptance evidence is attached. This plan grants no permission to publish, deploy, change production or contact customers.

### Copyable work request

> Take ticket [ID] from Warden/docs/product/BACKLOG.md. Check dependencies against current main. Follow the handoff rules and linked contracts. Build one reviewable change with tests. Report changed files, acceptance evidence, remaining risks and the next unblocked ticket. If an invariant conflicts with the implementation, document the conflict and propose an ADR before changing the invariant.

## Reference snapshot

Reviewed GitHub main at [Warden ace8dd2](https://github.com/Blacklotus89898/Warden/tree/ace8dd278db53afb2584f126f01df084c4534f61), [DaVinci 1cd7243](https://github.com/Blacklotus89898/DaVinci/tree/1cd7243db54a739cb3c825fc59b2d0644630a628), [Homelab 98504a6](https://github.com/Blacklotus89898/Homelab/tree/98504a6046cbdf497da1f5296775d67866a800fa) and [CallTree e7cc9b5](https://github.com/Blacklotus89898/CallTree/tree/e7cc9b5c2497b1148a1672eefa6b8ab13f91899c). Verify interfaces against current source. The previous readiness scores and effort estimates are opinions. Use measured release gates for decisions.
