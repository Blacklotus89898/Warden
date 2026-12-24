# What changed, and rule checks, in every investigation: design

2026-12-23. Status: approved by the owner (2026-12-23). Approach A, chosen by the owner.

## Intent

When an alert fires, the evidence page should answer the first two questions an on-call person asks, without opening kubectl: **what changed recently** in this namespace, and **what is plainly broken** in it. Free tools each cover part of this. Argo CD shows sync history, `kubectl rollout history` shows rollouts, and k8sgpt runs rule checks. Warden collects these into the one page that is ready when the alert arrives. This is the core of the startup pitch: read-only incident evidence, collected automatically. The person still does the diagnosis (the operator writes the diagnosis, as today; no model involved): Warden shows facts and fixed-rule findings, and never guesses at a cause.

## Approaches

- **A. Richer evidence at alert time (chosen).** Each investigation also builds a change timeline and runs rule checks, on the alert's namespace only, and shows them on the same evidence page. It is the smallest change and the closest fit to the product.
- **B. A standing sweep.** The same checks run on a timer across all namespaces, on their own console page. Rejected for now: it reads far more of the cluster and overlaps with alerts.
- **C. A now, B later on the same rule code.** This stays possible. A's checks are pure functions over listed objects, so a sweep can reuse them.

## Goals

1. A **"What changed"** card: the alert namespace's last 24 hours, newest first, at most 10 lines.
   - Deployment rollouts, with the image change.
   - Argo CD syncs of the apps that deploy into the namespace.
   - Jobs that started or failed.
2. A **"Checks"** card: fixed-rule findings on the alert's namespace (the rules are listed below).
3. The phone digest (ntfy) gains at most 2 findings and the latest change.
4. The boundary is widened deliberately: an amendment to Homelab ADR 0011, plus new allowed paths that `boundary_test.go` pins.

## Non-goals and anti-goals

- No writes, no exec, no Secrets or ConfigMaps. Everything that is refused today stays refused.
- No model, scoring, or "likely cause" text. A finding states a fact and the rule that produced it.
- No cluster-wide reads for this feature. Every new path is namespace-scoped and lists one kind.
- No probe-misconfiguration rule. It cannot be judged from fixed rules without false alarms.
- **Failure even if it works:**
  - Findings that cry wolf, for example "0 endpoints" on a Service that is meant to be idle. Every rule needs a clear signal, and the cases it must not fire on are in the tests.
  - Leaking a value from a pod template's `env` through a Deployment read. Covered under Constraints.

## Constraints

- **Permissions are already in place.** The `warden-read` ClusterRole (Homelab `services/warden/rbac.yaml`) already grants get and list on services, endpoints, persistentvolumeclaims, deployments, statefulsets, replicasets and jobs. No RBAC change is needed. Only Warden's own catalogue, `internal/kube/kube.go`, holds it back.
- **New catalogue paths.** All are lists, anchored like the existing paths, and each uses the `name` pattern for `{ns}`:
  - `/api/v1/namespaces/{ns}/services`
  - `/api/v1/namespaces/{ns}/endpoints`
  - `/api/v1/namespaces/{ns}/persistentvolumeclaims`
  - `/apis/apps/v1/namespaces/{ns}/deployments`
  - `/apis/apps/v1/namespaces/{ns}/replicasets`
  - `/apis/apps/v1/namespaces/{ns}/statefulsets`
  - `/apis/batch/v1/namespaces/{ns}/jobs`

  `boundary_test.go` adds all seven to `allowed`, and adds to `refused` the single-object, sub-resource and write-shaped neighbours: `…/deployments/x`, `…/deployments/x/scale`, `…/services/x/proxy`, `…/replicasets/x/status`, `/apis/apps/v1/deployments` (cluster-wide), `/api/v1/persistentvolumes`, and `/apis/batch/v1/namespaces/x/cronjobs`.
- **Order of changes.** The ADR amendment merges first, because the test's own comment says a boundary change needs the ADR. Then the Warden PR. Then the Homelab image bump.
- **Pod templates carry env values.** Deployment, ReplicaSet and StatefulSet objects arrive with their full pod template, including any inline `env` values, and Argo CD's `last-applied` style annotations.
  - The Go types decode only the fields this design names: container names and images, replicas, ready and available counts, conditions, owner references, creation time, and the `deployment.kubernetes.io/revision` annotation. Nothing else is kept, logged or stored.
  - Raw bodies are never journalled.
  - A test feeds a Deployment whose env holds a fake secret, and asserts that the string never appears in the bundle JSON or the digest.
- Endpoints is deprecated in favour of EndpointSlices, but it is still served and is what the ClusterRole grants. Use Endpoints, and note the move as a later change.
- The current limits stay: 20 s per collector, collector errors kept in `Errors`, and one more list per kind per alert.
- Public repo: test fixtures use the existing made-up names (`petal`, `tulip`) only.

## Design

### "What changed" (collector `changes`)

- **Rollouts.**
  - Find the ReplicaSets owned by a Deployment and created in the last 24 hours.
  - A line reads: `<time> Deployment <name> rolled out revision <n>: <container> <old image> → <new image>`.
  - The old image comes from the same owner's ReplicaSet with the previous revision, if one is listed. Otherwise the line says `first revision listed`.
  - The image is shortened to `repo:tag` or `repo@sha256:<first 12>`.
- **Argo CD syncs.**
  - Use the apps whose destination is the namespace, from the list the `argocd` collector already fetches. Reuse it instead of fetching twice.
  - Decode `status.history[]` (`deployedAt`, `revision`) and `operationState`, and show entries inside the window: `<time> Argo CD synced <app> to <revision first 7>`.
  - A failed or running operation is shown with its phase.
- **Jobs.** `<time> Job <name> started` and `<time> Job <name> failed: <condition reason>`, inside the window.
- Lines are sorted newest first and capped at 10, with `… N more` when capped. Nothing in the window gives `No changes in the last 24h.`

### Checks (collector `checks`)

Each rule is a pure function over the listed objects. It returns `Finding{Rule, Object, Message}`. Rules:

1. `service-no-endpoints`: a Service with a selector whose Endpoints has no ready address in any subset. Services without a selector are skipped (ExternalName or manual endpoints).
2. `pvc-pending`: a PVC in phase `Pending` created more than 5 minutes ago.
3. `deployment-unavailable`: a Deployment with `spec.replicas > 0` and `status.availableReplicas == 0`, or with condition `Progressing=False` and reason `ProgressDeadlineExceeded`. Deployments scaled to 0 are skipped.
4. `statefulset-not-ready`: `readyReplicas < replicas`, with `replicas > 0`.
5. `job-failed`: condition `Failed=True` inside the 24 h window.

Findings are sorted by rule order, then by object name, and capped at 10. No findings gives `No rule matched.`, which is shown as plain text and not as a green "all clear", because the rules don't cover everything.

### Where it shows

- **Bundle:** new fields `Changes []ChangeLine` and `Findings []Finding`, with `omitempty`.
- **Console:** two cards after "Warning events": "What changed (last 24h)" and "Checks".
  - Use the same `el` and `table` helpers. All text goes in as text nodes, never as HTML, because everything from the API is untrusted (as the existing comment says).
  - Each finding shows its rule name, so the person can see which fixed rule spoke.
- **Digest:** after the pod lines, at most 2 findings, then the newest change.
- **The console's manual "Investigate"** runs the new collectors too, as it runs the others.

## Order (each its own PR)

1. Homelab: an amendment to ADR 0011 (dated 2026-12-23): the seven paths, why, and the env-value rule.
2. Warden: the catalogue, the boundary test, the kube types, both collectors, the console cards, the digest, the tests, and the README/AGENTS lines.
3. Homelab: the image bump. Then verify on a test alert, using the console's manual "Investigate" on a namespace with a known recent rollout.

## Calls made without the owner (correct any)

- The window is 24 hours, and both lists are capped at 10.
- The five rules above, and no probe rule.
- Endpoints, not EndpointSlices, because it needs no RBAC change.
- An empty Checks card says "No rule matched.", never "healthy".
- The digest gets at most 2 findings and 1 change, to keep the phone message short.

## Left to the builder

Type names, the wording of lines, the console layout details, the `warden-demo` fixtures for the new data, and how the image shortening handles registries with ports.
