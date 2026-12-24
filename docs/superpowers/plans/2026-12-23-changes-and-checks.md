# What changed + rule checks: implementation plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Every namespace investigation shows a 24-hour change timeline and five fixed-rule findings, on the console and in the phone digest.

**Architecture:** Seven namespace-scoped list paths join Warden's kube catalogue, pinned by `boundary_test.go`. Two new collectors in `internal/investigate` turn the lists into `Changes` and `Findings` on the Bundle. The rules and the timeline are pure functions over decoded objects, so they test without a server.

**Tech Stack:** Go 1.27 stdlib (no new dependencies); embedded vanilla JS console; Homelab ADR markdown.

**Spec:** `docs/superpowers/specs/2026-12-23-changes-and-checks-design.md`

## Global Constraints

- Only the seven paths in the spec are added. Every refused path in `boundary_test.go` stays refused.
- No model, scoring or "likely cause" text. A finding is a fact plus its rule name.
- Window: 24 h. Both lists are capped at 10, with a "more" count.
- Kube types decode only these fields: container names and images, replicas and ready/available counts, conditions, owner references, creation time, the `deployment.kubernetes.io/revision` annotation, and the Argo CD history. Never `env` or other annotations. Raw bodies are never stored.
- Every string from the API goes through `redact.Truncate(redact.String(s), n)` before it reaches the Bundle. The console adds it as text nodes only.
- Empty Checks card: `No rule matched.` Empty timeline: `No changes in the last 24h.`
- The digest gets at most 2 findings and 1 change.
- Public repo: fixtures use only `petal`, `tulip` and made-up images.
- Commit trailer: `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>` and `Claude-Session: https://claude.ai/code/session_01XVAZiipAVxGapMxeb17cd1`.

## Review Focus

1. **A ReplicaSet with no revision annotation, or with no Deployment owner** (a bare RS): skipped, never a crash or a "revision 0" line. Test in Task 3.
2. **An image on a registry with a port** (`registry.lab:5000/petal:1.2`), or one with a digest: shortened correctly, and the port isn't taken as the tag. Test in Task 3.
3. **A Service with a selector but no Endpoints object at all**: a finding, not a crash. A headless Service is treated the same. Test in Task 4.
4. **One list refused or failing** (for example 403 on statefulsets): the other rules still give findings, and `Errors["checks"]` names the failing path. Test in Task 4.
5. **A busy namespace** (50 ReplicaSets, most older than 24 h): only the ones in the window, capped at 10 with the right "more" count. Test in Task 3.

---

### Task 1: ADR amendment (Homelab)

**Files:**
- Modify: `docs/adr/0011-warden-sre-agent.md` in Homelab-mtl (worktree from `origin/main`): append `## Amendment — 2026-12-23: change timeline and rule checks`.

- [ ] **Step 1:** Write the amendment in the style of the earlier ones:
  - **Context:** the evidence page lacks "what changed" and plainly broken objects.
  - **Decision:** list the seven paths verbatim from the spec; namespace-scoped lists only.
  - **Boundary (§2):**
    - RBAC is unchanged (already granted).
    - Still refused: single-object reads, sub-resources, cluster-wide lists, Secrets, ConfigMaps, and every write.
    - The env-value rule: only named fields are decoded, and a test plants a fake secret.
  - **Consequences:** one more GET per kind per namespace alert, and the Endpoints → EndpointSlice move later.
- [ ] **Step 2:** Open the PR. After the owner merges it, Task 2 can merge.

### Task 2: Catalogue, boundary test, kube types (Warden)

**Files:**
- Modify: `internal/kube/kube.go` (Catalogue, and new types after `Application`), `boundary_test.go`
- Test: `boundary_test.go`, `internal/kube/kube_test.go`

**Interfaces:**
- Produces in `package kube` (JSON tags as in the API; only these fields):
  - `type Meta struct { Name string; CreationTimestamp time.Time; Annotations map[string]string; OwnerReferences []struct{ Kind, Name string } }`. `Annotations` is decoded but read only for the revision key. See the ruling note in Step 3.
  - `type Container struct { Name, Image string }`
  - `type ReplicaSet struct { Metadata Meta; Spec struct{ Template struct{ Spec struct{ Containers []Container } } } }`
  - `type Deployment struct { Metadata Meta; Spec struct{ Replicas *int32 }; Status struct{ AvailableReplicas int32; Conditions []Condition } }`
  - `type StatefulSet struct { Metadata Meta; Spec struct{ Replicas *int32 }; Status struct{ ReadyReplicas int32 } }`
  - `type Service struct { Metadata Meta; Spec struct{ Selector map[string]string; Type string } }`
  - `type Endpoints struct { Metadata Meta; Subsets []struct{ Addresses []struct{ IP string } } }`
  - `type PVC struct { Metadata Meta; Status struct{ Phase string } }`
  - `type Job struct { Metadata Meta; Status struct{ StartTime *time.Time; Conditions []Condition } }`
  - `type Condition struct { Type, Status, Reason, Message string; LastTransitionTime time.Time }`
  - `Application.Status.History []struct{ Revision string; DeployedAt time.Time }`

- [ ] **Step 1: Write the failing tests.**
  - In `TestKubeCatalogueIsReadOnlyAndClosed`, add to `allowed`: the seven paths with `petal` as `{ns}`. Add to `refused`:
    - `/apis/apps/v1/namespaces/petal/deployments/x`
    - `/apis/apps/v1/namespaces/petal/deployments/x/scale`
    - `/api/v1/namespaces/petal/services/x/proxy`
    - `/apis/apps/v1/namespaces/petal/replicasets/x/status`
    - `/apis/apps/v1/deployments`
    - `/api/v1/persistentvolumes`
    - `/apis/batch/v1/namespaces/petal/cronjobs`
    - `/api/v1/namespaces/petal/endpoints/x`
  - `internal/kube/kube_test.go`: `TestDeploymentDecodesNoEnv`. Unmarshal a Deployment JSON whose pod template holds `env: [{name: PASSWORD, value: "hunter2-deploy"}]` and a `kubectl.kubernetes.io/last-applied-configuration` annotation holding the same string. Re-marshal the struct, and assert that `hunter2-deploy` isn't in the output.
- [ ] **Step 2: Run** `go test ./... -run 'Catalogue|DecodesNoEnv'`. Expected: FAIL (paths refused, type missing).
- [ ] **Step 3: Implement** the catalogue entries and the types. **Ruling note:** `Annotations` as a map would keep last-applied (and its env values). So decode `Metadata.Annotations` with a custom type `revisionOnly` whose `UnmarshalJSON` keeps only `deployment.kubernetes.io/revision`. That makes the env test pass for the annotation too.
- [ ] **Step 4: Run** `go test -race ./...`. Expected: PASS.
- [ ] **Step 5: Commit** `feat(kube): read-only lists for the change timeline and rule checks (ADR 0011 amendment)`.

### Task 3: Change timeline (Warden)

**Files:**
- Create: `internal/investigate/changes.go`, `internal/investigate/changes_test.go`
- Modify: `internal/investigate/investigate.go` (Bundle fields, Run wiring, the `argocd` signature, and the harness fixtures in `investigate_test.go`)

**Interfaces:**
- Consumes: Task 2 types.
- Produces:
  - `type ChangeLine struct { At time.Time \`json:"at"\`; Kind string \`json:"kind"\` /* rollout|sync|job */; Text string \`json:"text"\` }`
  - Bundle: `Changes []ChangeLine \`json:"changes,omitempty"\``, `ChangesMore int \`json:"changes_more,omitempty"\``
  - `func rollouts(rs []kube.ReplicaSet, since time.Time) []ChangeLine`
  - `func syncs(apps []kube.Application, ns string, since time.Time) []ChangeLine`
  - `func jobChanges(jobs []kube.Job, since time.Time) []ChangeLine`
  - `func shortImage(s string) string`
  - `func newestFirst(lines []ChangeLine, max int) (kept []ChangeLine, more int)`. Sort by `At` descending, ties broken by `Text`.
  - `func (iv *Investigator) changes(ctx context.Context, b *Bundle, apps *kube.List[kube.Application]) (*kube.List[kube.Job], error)`. It returns the jobs list for Task 4.
  - `argocd` becomes `func (iv *Investigator) argocd(b *Bundle, apps *kube.List[kube.Application])`. `Run`'s `argocd` step fetches `apps` once if it is nil, and the same list goes to `changes`.

Text, exactly:
- Rollout: `Deployment <dep> rolled out revision <n>: <container> <old> → <new>`. Several changed containers are joined with `; `. No image change: `Deployment <dep> rolled out revision <n> (no image change)`. No earlier revision listed: `Deployment <dep> rolled out revision <n> (first revision listed): <container> <image>`.
- Sync: `Argo CD synced <app> to <rev[:7]>`. An operation whose phase is not `Succeeded`, started in the window: `Argo CD sync of <app> <phase>: <message, truncated to 120>`.
- Job: `Job <name> started`, and `Job <name> failed: <reason>` (stamped with the Failed condition's `LastTransitionTime`).

- [ ] **Step 1: Write the failing tests** (`now` = 2026-10-27 15:00 UTC, `since = now-24h`):
  - `TestRolloutShowsImageChange`: RS `petal-b` (rev 7, image `ghcr.io/x/petal:1.5`, created 1 h ago) and `petal-a` (rev 6, `ghcr.io/x/petal:1.4`, created 3 days ago), both owned by Deployment `petal`. Expect exactly one line: `Deployment petal rolled out revision 7: petal ghcr.io/x/petal:1.4 → ghcr.io/x/petal:1.5`, with `At` = rev 7's creation time.
  - `TestRolloutSkipsBareAndUnannotated`: a RS with no owner, and a RS without the revision annotation, give no lines.
  - `TestRolloutFirstRevision`: a lone rev 1 in the window gives the `(first revision listed)` text.
  - `TestShortImage`, as a table:
    - `registry.lab:5000/petal:1.2` → `registry.lab:5000/petal:1.2`
    - `ghcr.io/x/petal@sha256:0123456789abcdef0123` → `ghcr.io/x/petal@sha256:0123456789ab`
    - `petal` → `petal`
  - `TestSyncsInWindow`: app `petal` (destination `petal`) with history entries 2 h ago (rev `abcdef123456`) and 2 days ago, plus app `tulip` (destination `tulip`) 1 h ago. Expect only `Argo CD synced petal to abcdef1`.
  - `TestSyncFailedOperation`: operationState phase `Failed`, started 10 min ago, message `one or more objects failed`, gives `Argo CD sync of petal Failed: one or more objects failed`.
  - `TestJobChanges`: a job started 3 h ago and failed 2 h ago (reason `BackoffLimitExceeded`) gives two lines, newest first after `newestFirst`.
  - `TestNewestFirstCaps`: 50 rollouts, 12 of them in the window, give 10 kept and `more == 2`, newest first.
  - In `investigate_test.go`, add to `harness()`: the 7 new paths for `petal`. ReplicaSets get the rev 6/7 pair above. The other lists are empty (`{"items":[]}`), except one Deployment with an env secret `hunter2-deploy`. `TestBundleFromACrashLoop` additionally asserts that `b.Changes[0].Kind == "rollout"`, and that `hunter2-deploy` is in neither `json.Marshal(b)` nor `b.Digest()`.
- [ ] **Step 2: Run** `go test ./internal/investigate/`. Expected: FAIL (undefined).
- [ ] **Step 3: Implement.** For the previous revision: the same owner's ReplicaSet with the highest revision below `n`, in the full list (not just the window). Compare containers by name. Then wire Run: `step("changes", ...)` runs right after `argocd`, only when `b.Namespace != ""`, and sets `b.Changes, b.ChangesMore = newestFirst(all, 10)`.
- [ ] **Step 4: Run** `go test -race ./...`. Expected: PASS, including `TestClusterWideAlertSkipsNamespaceCollectors` (no `changes` key in `Errors`).
- [ ] **Step 5: Commit** `feat: what changed in the last 24h, in every namespace investigation`.

### Task 4: Rule checks (Warden)

**Files:**
- Create: `internal/investigate/checks.go`, `internal/investigate/checks_test.go`
- Modify: `internal/investigate/investigate.go` (Bundle fields, Run wiring)

**Interfaces:**
- Consumes: Task 2 types; the jobs list from Task 3's `changes`.
- Produces:
  - `type Finding struct { Rule string \`json:"rule"\`; Object string \`json:"object"\`; Message string \`json:"message"\` }`
  - Bundle: `Findings []Finding \`json:"findings,omitempty"\``, `FindingsMore int \`json:"findings_more,omitempty"\``
  - `func checkServices(svcs []kube.Service, eps []kube.Endpoints) []Finding`
  - `func checkPVCs(pvcs []kube.PVC, now time.Time) []Finding`
  - `func checkDeployments(ds []kube.Deployment) []Finding`
  - `func checkStatefulSets(ss []kube.StatefulSet) []Finding`
  - `func checkJobs(jobs []kube.Job, since time.Time) []Finding`
  - `func (iv *Investigator) checks(ctx context.Context, b *Bundle, jobs *kube.List[kube.Job]) error`. A failed list skips only its own rules. The errors are joined with `errors.Join`, each naming its path.

Rule names, objects and messages, exactly (rule order = this order; then by object):
1. `service-no-endpoints`, object `Service/<n>`: `Service <n> selects pods but has no ready endpoints`. It fires when the Service has a non-empty selector and its Endpoints object (same name) is missing or has no address. Services with no selector, and `ExternalName` Services, are skipped.
2. `pvc-pending`, object `PersistentVolumeClaim/<n>`: `PersistentVolumeClaim <n> Pending for <m>m`. It fires when the phase is `Pending` and the claim is more than 5 min old.
3. `deployment-unavailable`, object `Deployment/<n>`:
   - Condition `Progressing=False` with reason `ProgressDeadlineExceeded`: `Deployment <n>: rollout stalled (ProgressDeadlineExceeded)`.
   - Otherwise, replicas > 0 (nil counts as 1) and 0 available: `Deployment <n>: 0/<r> available`.
4. `statefulset-not-ready`, object `StatefulSet/<n>`: `StatefulSet <n>: <ready>/<r> ready`, when replicas > 0 and ready < replicas.
5. `job-failed`, object `Job/<n>`: `Job <n> failed: <reason>`, when a `Failed=True` condition has a `LastTransitionTime` after `since`.

- [ ] **Step 1: Write the failing tests:**
  - `TestServiceNoEndpoints` covers:
    - a selector Service whose Endpoints has no addresses → a finding;
    - a selector Service with no Endpoints object → a finding;
    - a headless (`clusterIP: None`) selector Service with no addresses → a finding;
    - a Service with no selector → none;
    - `ExternalName` → none;
    - one address → none.
  - `TestPVCPending`: Pending for 3 min → none. Pending for 12 min → `PersistentVolumeClaim data Pending for 12m`. Bound → none.
  - `TestDeploymentUnavailable`: scaled to 0 → none. 0/2 → `Deployment petal: 0/2 available`. Stalled → the stalled text only, once. 1/2 available and not stalled → none.
  - `TestStatefulSetNotReady`: 1/3 → a finding; 0 replicas → none.
  - `TestJobFailed`: failed 2 h ago → a finding; failed 2 days ago → none.
  - `TestChecksOneListFailsOthersStillRun`: in the harness, remove the statefulsets path and give a 0/2 Deployment. Expect the Deployment finding to be present, and `b.Errors["checks"]` to contain `statefulsets`.
  - `TestFindingsOrderAndCap`: 12 findings over 3 rules give 10 kept, `FindingsMore == 2`, in rule order then object order.
- [ ] **Step 2: Run** `go test ./internal/investigate/`. Expected: FAIL.
- [ ] **Step 3: Implement,** then wire Run: `step("checks", ...)` right after `changes`, only with a namespace, using the jobs that `changes` returned (nil → `checks` fetches jobs itself).
- [ ] **Step 4: Run** `go test -race ./...`. Expected: PASS. The coverage floor of 75% still holds (`go test -coverprofile`, then the total).
- [ ] **Step 5: Commit** `feat: fixed-rule checks on the alert's namespace`.

### Task 5: Console cards, digest, docs (Warden)

**Files:**
- Modify: `internal/console/console.html` (two cards after "Warning events"), `internal/investigate/digest.go`, `README.md`, `AGENTS.md`, `internal/demo` (one rollout and one finding in the demo investigation, per AGENTS.md), `docs/images/investigation.png` (via `scripts/screenshots.sh`)
- Test: `internal/investigate/investigate_test.go` (digest), `internal/console/console_test.go`

**Interfaces:**
- Consumes: the Bundle JSON keys `changes`, `changes_more`, `findings` and `findings_more`, from Tasks 3–4.

- [ ] **Step 1: Write the failing tests:**
  - `TestDigestShowsChecksAndLastChange`: a Bundle with 3 findings and 2 changes. The digest holds `\nChecks:`, then exactly 2 `• <rule> <object>: <message>` lines, then `   … 1 more`, then `\nLast change: 14:00 <text>` (the newest change, `HH:MM` in UTC).
  - `TestDigestNoChecksNoSection`: with no findings and no changes, neither header appears.
  - `TestConsoleHasChangeAndCheckCards`: the embedded HTML contains `What changed (last 24h)`, `No changes in the last 24h.`, `Checks` and `No rule matched.`, and none of `innerHTML`, `outerHTML`, `insertAdjacentHTML`.
- [ ] **Step 2: Run** `go test ./internal/...`. Expected: FAIL.
- [ ] **Step 3: Implement.**
  - The cards use the existing `card`/`table`/`tr`/`el`/`when` helpers.
  - Changes table: `When | What`.
  - Checks table: `Rule | Object | Finding`.
  - A `… N more` line follows a capped table.
  - Digest: the Checks block after the pod lines, then the last-change line.
  - README: in the evidence list, one sentence for each card.
  - AGENTS: the catalogue sentence now names the seven new list paths and the ADR amendment.
- [ ] **Step 4: Run** `go test -race ./...` and `gofmt -l .` (with `GOTOOLCHAIN=go1.27.5`). Expected: PASS, and no files listed. Then `go test ./internal/demo/ -run TestDemoServesEveryPage`, run `go run ./cmd/warden-demo`, and open the investigation page to see both cards render. Rerun `scripts/screenshots.sh` and commit the refreshed `docs/images/investigation.png`.
- [ ] **Step 5: Commit** `feat(console): what-changed and checks cards; digest lines`. Open the Warden PR (Tasks 2–5) after Task 1 has merged.

### Task 6: Deploy and verify (Homelab)

- [ ] **Step 1:** After the Warden PR merges and its image is built, bump `services/warden/deployment.yaml` to the new image SHA. Then PR, merge, and hard-refresh the Argo CD app.
- [ ] **Step 2: Verify.** Pod ready, `/health` 200. Run the console's manual "Investigate" on namespace `warden` (it has a rollout from this very deploy). The "What changed" card shows `Deployment warden rolled out revision …` with the old → new image, and the Checks card shows `No rule matched.` (or real findings). `kubectl -n warden logs deploy/warden` shows no 403s for the new paths.

## PRs

1. Homelab: Task 1 (ADR amendment).
2. Warden: Tasks 2–5.
3. Homelab: Task 6 (image bump).
