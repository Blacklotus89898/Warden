# CallTree integration contract v1 — proposed

## What exists

[Warden](https://github.com/Blacklotus89898/Warden/blob/ace8dd278db53afb2584f126f01df084c4534f61/.github/workflows/calltree.yml) and [DaVinci](https://github.com/Blacklotus89898/DaVinci/blob/1cd7243db54a739cb3c825fc59b2d0644630a628/.github/workflows/calltree.yml) already generate diagrams and KB pages. These describe those repositories. To investigate a customer's checkout service, run the action on the checkout source. A Warden graph cannot explain a checkout failure.

[Action inputs](https://github.com/Blacklotus89898/CallTree/blob/e7cc9b5c2497b1148a1672eefa6b8ab13f91899c/action.yml), [serializer](https://github.com/Blacklotus89898/CallTree/blob/e7cc9b5c2497b1148a1672eefa6b8ab13f91899c/calltree/render.py) and [model](https://github.com/Blacklotus89898/CallTree/blob/e7cc9b5c2497b1148a1672eefa6b8ab13f91899c/calltree/model.py) confirm graph.json contains defs and edges. KB pages truncate lists, omit unresolved calls and lack commit IDs. Use those for discovery in DaVinci. Keep structured graphs separate from runbook ranking in Warden.

## C01 — Source build

Add this step to the trusted application image build after checking out the exact built revision. Use a separate temporary output outside the image context. The step generates files only. Publication and provenance require C02.

```yaml
- name: Generate code map
  uses: Blacklotus89898/CallTree@e7cc9b5c2497b1148a1672eefa6b8ab13f91899c
  with:
    path: "."
    out: "${{ runner.temp }}/warden-map"
    args: "--json"
    kb: "false"
    commit: "false"
    summary: "false"
```

Use read-only contents permission for analysis. Keep PR validation separate from trusted release publication. Never accept artifacts from fork jobs as deployment evidence. Do not give graphs a public URL by default. Keep existing Markdown jobs compatible. Record the actual checked-out source SHA, never the subsequent bot commit.

## C02 — Release identity

Trusted release automation publishes a versioned manifest plus graph.json after the image digest is known. Proposed required fields are schema (integer 1), repository (owner/name), source_sha (full Git SHA), image_digest (immutable sha256 digest), generator_sha (pinned CallTree revision), graph_sha256 (hex digest of exact bytes), source_root (relative POSIX directory), and built_at (UTC RFC3339). Bind these values to trusted build provenance. A hash alone does not establish origin. Use the customer's existing authenticated delivery mechanism. Fail closed if trust cannot be established.

Homelab stages verified bundles into a dedicated read-only mount via separate delivery automation. Publish atomically and retain active and previous digests for rollback. No Warden GitHub token extension, source clone, new outbound call or Kubernetes permission. Use an operator-managed allowlist mapping cluster, namespace, workload and container to repository and source root. For MVP deploy digest-pinned images. Verify the existing collector exposes an immutable digest, otherwise disable matching until an approved release mapping exists. Never resolve a mutable tag at investigation time. Distinguish image index and platform digests. Require verified mapping or abstain.

## C03 — Reader and traversal

Create internal/codemap with a local-only lookup by authorized scope, repository and digest. Read a consistent snapshot. Reject unsupported schemas, duplicates, absolute paths, traversal, symlink escapes, invalid checksums, mismatched repo or digest, and unknown edge kinds. Suggested initial caps are 8 MiB per graph, 25,000 definitions, 100,000 edges, three hops, 20 displayed nodes and 100 ms lookup after indexing. Bound aggregate cache memory and measure cold load separately. Index outside the alert path. Never load unbounded files.

Synthetic graph fixture matching the existing serializer

```json
{
  "defs": [
    {"id":"api.go::Serve","name":"Serve","cls":null,"file":"api.go","line":8,"lang":"go"},
    {"id":"db.go::Save","name":"Save","cls":null,"file":"db.go","line":21,"lang":"go"}
  ],
  "edges":[{"src":"api.go::Serve","dst":"db.go::Save","kind":"resolved"}]
}
```

Start with an exact source file and symbol from a sanitized frame, or an operator-selected definition for this image. Do not infer an executing function from an alert name. A line number on a definition is not a function range. If no exact seed exists, offer manual lookup. Traverse resolved edges in both directions with a visited set, stable sorting and explicit truncation. Label callback edges as registrations only. Keep guessed and ambiguous matches outside primary paths, hidden by default. Do not traverse external or unresolved targets. The graph may omit dynamic dispatch, reflection, library calls and network boundaries. Keep service dependencies and static edges separate.

## C04 — Presentation and acceptance

Display “Possible callers” and “Possible callees” in the private console, with repository, abbreviated source SHA, digest, edge kind and a permission-checked immutable source link built from trusted configuration. For Save the fixture should show Serve as a possible caller. Never assert that Serve executed. No symbols, paths or private links on public pages, metrics, notifications or error strings. Store only a bounded reference in the journal. Reauthorize on read. Removal of an artifact leaves the investigation usable.

| Fixture | Required behavior |
|---|---|
| Matching repo, digest, seed and trusted artifact | Correct direction, pinned line link and provenance |
| Old pod during rollout | Use its old artifact or abstain |
| Multiple revisions with no pod identity | No single attributed path |
| Correct digest and unauthorized repository | No graph and no existence disclosure |
| Missing, corrupt, stale or oversized artifact | Bounded skip reason, core evidence unchanged |
| Same name in two files, recursive callbacks, guessed edges | No arbitrary choice, cycle or hidden promotion |
| Alert with no stack frame | Manual symbol picker, no automatic claim |
| Untrusted publication or unsupported language | No code attribution or fix |
| Feature switched off | No reads, new permissions or payload changes |

Future extension C05 may intersect a trusted revision diff with reachable definitions. Keep “changed” and “executed” separate. Never trigger fix selection, approval or merge from static code relationships.
