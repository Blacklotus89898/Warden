# Fix proposals as pull requests: Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** When an investigation's facts match a fixed rule, Warden opens a one-file pull request in the Homelab repo with the fix; a person merges it, or a pre-approved rule lets a Homelab workflow turn on auto-merge.

**Architecture:** A pure `internal/fix` package turns the objects `Investigator.Run` already fetched into `Proposal`s, finds and edits the one manifest byte-for-byte, parses the rules file and validates a PR's diff. A narrow REST-only `internal/gh` client (catalogue pinned in `boundary_test.go`) is the only GitHub caller. `internal/fixer` applies the safety rules (dedup, 7-day block, once-a-day, daily cap, kill switches) using the journal as its state, opens the PR, and polls outcomes. `cmd/warden-fixcheck` is the same validation, run by the Homelab workflow before it enables auto-merge.

**Tech Stack:** Go 1.27 stdlib, `go.yaml.in/yaml/v3` (new, only dependency added), SQLite journal (existing), GitHub REST v3, GitHub Actions in Homelab.

**Spec:** `docs/superpowers/specs/2026-12-23-fix-proposals-design.md`

## Global Constraints

- The Kubernetes catalogue and `TestKubeCatalogueIsReadOnlyAndClosed` do not change. No write verb, no new Kubernetes path. Adding decoded fields to existing types is allowed only for `ownerReferences` on `kube.Pod`.
- No AI, scoring or "likely cause" text anywhere; a proposal names its rule and facts.
- `raise-memory`: new limit = 1.5 × current, rounded **up** to the next multiple of 64Mi, capped at the ceiling; default ceiling 2Gi; nothing proposed when current ≥ ceiling; request unchanged; only for a container-level limit (not pod-level, not "no memory limit").
- `revert-image`: Deployment only; failing pods (`CrashLoopBackOff`, `ImagePullBackOff`, `ErrImagePull`); exactly one image-changing rollout of that Deployment in the last 24h; previous-revision ReplicaSet known; alert `startsAt` after that rollout; image copied in full from the previous ReplicaSet.
- Safety: one open Warden PR per (kind, namespace, workload); a closed-unmerged PR blocks the same (kind, namespace, workload) for 7 days; pre-approved at most once per workload per 24h and never again if the alert returns within 24h of a pre-approved merge; `WARDEN_FIX_DAILY_CAP` default 5 PRs per UTC day.
- `WARDEN_ENABLED=false` → proposals journalled, no GitHub call. `WARDEN_FIX_ENABLED` default `false` → no proposals sent to GitHub. Rules file `enabled: false` → PRs open, never labelled pre-approved. A rules file that fails to parse → no pre-approval, error shown on the card (fail closed); unknown keys are an error.
- Only `services/` (configurable `WARDEN_FIX_FOLDERS`, comma list) is searched; `environments/` is never edited. Exactly one matching document or the proposal is text-only.
- Edits change only the one scalar's bytes; every other byte of the file is identical (comments, order, quoting, line endings).
- GitHub client: one repo (`WARDEN_FIX_REPO`, e.g. `Blacklotus89898/Homelab`), REST only; never merge, never GraphQL, never settings. Token read from a file (`WARDEN_FIX_TOKEN_FILE`), never logged, never in an error string.
- Labels: every Warden PR gets `warden`; pre-approved ones also get `warden:pre-approved`. Branch: `warden/<kind>/<namespace>/<workload>-<unix seconds>`.
- Untrusted text (alert labels, names) is redacted before it reaches a PR body, comment, digest or the card. Workload/namespace names must pass `validName` before use in a branch or path.
- README config table and boundary section updated; coverage floor (75%) not lowered.

## Review Focus

1. **Odd YAML in the manifest** (comments on the line, quoted values, flow style `limits: {memory: 256Mi}`, CRLF line endings, several documents in one file): edit must keep every other byte, or refuse with "text-only: cannot edit safely". Tests in Task 3.
2. **Memory written in other units** (`1Gi`, `512M`, `0.5Gi`, `268435456`): parsed correctly, or proposal skipped with a note; never a wrong number. Tests in Task 1.
3. **A pod with several containers, one OOM-killed, plus init containers**: only the killed app container is targeted; init containers ignored. Tests in Task 2.
4. **An alert storm on one workload**: one PR, at most one comment per PR per hour, daily cap respected and every skip journalled. Tests in Task 5.
5. **GitHub down, token missing or wrong, rate limited**: bundle still journalled and digest still sent; proposal state `error` with a redacted message; token never in any output. Tests in Tasks 4 and 5.

---

### Task 0: ADR 0011 amendment (Homelab repo)

**Files:**
- Modify (Homelab): `docs/adr/0011-warden-sre-agent.md`

- [ ] **Step 1:** In a Homelab worktree from `origin/main` (branch `docs/adr-0011-fix-proposals`), add an "Amendment 2026-12-23b: fix proposals" section stating: phase 3 starts; the SA and its ClusterRole are unchanged; the one new outbound destination is `api.github.com` for the Homelab repo only, with a fine-grained token (Contents RW, Pull requests RW, this repo only); Warden never merges and never enables auto-merge; pre-approval is a rules file in git, enforced again by the `warden-preapproved` workflow; the two fix kinds and the safety rules (copy from Global Constraints). Mark phase 3 and a git-based phase 5 in the phase table.
- [ ] **Step 2:** `yamllint`/docs checks are not affected; open the PR. **Stop: the owner merges it before Task 4's PR merges** (the boundary test's comment requires the ADR first).

### Task 1: Rules and quantities (`internal/fix`)

**Files:**
- Create: `internal/fix/fix.go`, `internal/fix/rules.go`, `internal/fix/quantity.go`
- Test: `internal/fix/rules_test.go`, `internal/fix/quantity_test.go`
- Modify: `go.mod`, `go.sum` (add `go.yaml.in/yaml/v3`)

**Interfaces:**
- Produces:
  - `type Kind string`; `const RaiseMemory Kind = "raise-memory"; RevertImage Kind = "revert-image"`
  - `type Proposal struct { Kind Kind; Namespace, WorkloadKind, Workload, Container string; Old, New string; Facts []string; File string; State string; Note string; PR int; PRURL string; PreApproved bool }` with snake_case json tags. States: `text-only`, `journal-only`, `blocked`, `open`, `pre-approved`, `merged-by-person`, `merged-by-rule`, `closed`, `error`.
  - `type Rule struct { Fix Kind; Namespaces []string; Ceiling string }`, `type Rules struct { Enabled bool; Rules []Rule }`
  - `func ParseRules(b []byte) (Rules, error)` (strict: unknown key → error; unknown `fix` → error; bad `ceiling` → error)
  - `func (r Rules) Match(k Kind, ns string) (Rule, bool)` (false when `!r.Enabled`)
  - `func ParseMi(q string) (int64, error)` (Ki, Mi, Gi, k/K, M, G, plain bytes, decimals like `0.5Gi`; result in MiB rounded up)
  - `func FormatMi(mi int64) string` (`"1Gi"` when divisible by 1024, else `"384Mi"`)
  - `func Raised(cur, ceiling int64) (int64, bool)`

- [ ] **Step 1: Write the failing tests**

```go
func TestRaised(t *testing.T) {
	cases := []struct{ cur, ceil, want int64; ok bool }{
		{256, 2048, 384, true}, {300, 2048, 512, true}, // 450 → next 64 = 512
		{1536, 2048, 2048, true}, {2048, 2048, 0, false}, {4096, 2048, 0, false},
	}
	for _, c := range cases {
		got, ok := Raised(c.cur, c.ceil)
		if got != c.want || ok != c.ok { t.Errorf("Raised(%d,%d) = %d,%v", c.cur, c.ceil, got, ok) }
	}
}
func TestParseMi(t *testing.T) {
	for in, want := range map[string]int64{"256Mi": 256, "1Gi": 1024, "0.5Gi": 512, "512M": 489, "268435456": 256, "1024Ki": 1} {
		if got, err := ParseMi(in); err != nil || got != want { t.Errorf("%s → %d, %v", in, got, err) }
	}
	for _, bad := range []string{"", "lots", "-1Gi", "1Ti5"} {
		if _, err := ParseMi(bad); err == nil { t.Errorf("%q must fail", bad) }
	}
}
func TestParseRulesStrict(t *testing.T) {
	r, err := ParseRules([]byte("enabled: true\nrules:\n  - fix: raise-memory\n    namespaces: [linkding]\n    ceiling: 1Gi\n"))
	if err != nil || !r.Enabled { t.Fatal(err) }
	if _, ok := r.Match(RaiseMemory, "linkding"); !ok { t.Error("must match") }
	if _, ok := r.Match(RevertImage, "linkding"); ok { t.Error("kind must match") }
	for _, bad := range []string{"enabled: true\nrules:\n  - fix: restart\n", "enabled: true\nper_day: 1\n", "rules: [", "enabled: true\nrules:\n  - fix: raise-memory\n    ceiling: big\n"} {
		if _, err := ParseRules([]byte(bad)); err == nil { t.Errorf("%q must fail", bad) }
	}
	off, _ := ParseRules([]byte("enabled: false\nrules:\n  - fix: revert-image\n    namespaces: [petal]\n"))
	if _, ok := off.Match(RevertImage, "petal"); ok { t.Error("disabled file matches nothing") }
}
```

- [ ] **Step 2:** `go test ./internal/fix/` → FAIL (undefined).
- [ ] **Step 3:** Implement. `ParseRules` uses `yaml.Decoder` with `KnownFields(true)`. `512M` = 512·10⁶ bytes → 489 MiB rounded up.
- [ ] **Step 4:** `go test ./internal/fix/` → PASS.
- [ ] **Step 5:** Commit `feat(fix): rules file and memory quantities`.

### Task 2: Proposals from the fetched objects (`internal/fix`, `internal/kube`, `internal/investigate`)

**Files:**
- Create: `internal/fix/propose.go`; Test: `internal/fix/propose_test.go`
- Modify: `internal/kube/kube.go` (Pod.Metadata gains `OwnerReferences []struct{Kind, Name string}`), `internal/investigate/changes.go` (`nsLists` gains `rs *kube.List[kube.ReplicaSet]`), `internal/investigate/investigate.go` (`Bundle.Fixes []fix.Proposal json:"fixes,omitempty"`; `Collectors` gains `"fixes"` after `"checks"`; `Investigator.Ceiling int64` default 2048), the collector-order test.

**Interfaces:**
- Consumes: Task 1 types, `Raised`, `ParseMi`, `FormatMi`.
- Produces: `type Input struct { Pods []kube.Pod; ReplicaSets []kube.ReplicaSet; Deployments []kube.Deployment; AlertStart time.Time; Now time.Time; Ceiling func(ns string) int64 }`; `func Propose(in Input) []Proposal` (state `""`; Facts are short human lines, e.g. `"pod linkding-7d9f-abc12 container app last terminated: OOMKilled (exit 137)"`, `"limit 256Mi"`, `"Deployment petal rolled out revision 7 at 14:02, image a→b"`). Workload resolved Pod → ReplicaSet (`ownerReferences`) → Deployment, or Pod → StatefulSet. One proposal per (kind, workload, container).

- [ ] **Step 1: Failing tests** (table, fixtures built in the test file):
  - `TestProposeRaiseMemory`: OOM in container `app` with limit `256Mi`, sidecar `proxy` healthy, init container OOM ignored → exactly one proposal `{RaiseMemory, ns, "Deployment", "linkding", "app", "256Mi", "384Mi"}`.
  - `TestProposeRaiseMemorySkips`: pod-level limit only → none; no limit → none; limit at ceiling → none; pod with no owner → none.
  - `TestProposeRevertImage`: Deployment `petal` revisions 6 (image `petal:aaa@sha256:<64 hex>`) and 7 (`petal:bbb`) created 2h ago, alert started 1h ago, pod CrashLoopBackOff → `{RevertImage, "petal", "Deployment", "petal", "app", "petal:bbb", "petal:aaa@sha256:<full>"}` (full digest kept).
  - `TestProposeRevertImageSkips`: two image changes in 24h → none; alert started before the rollout → none; rollout 25h ago → none; no previous revision → none; StatefulSet → none.
  - Existing `TestCollectorsOrder` updated to include `"fixes"`.
- [ ] **Step 2:** `go test ./internal/fix/ ./internal/investigate/` → FAIL.
- [ ] **Step 3:** Implement `Propose`; in `Run` add `step("fixes", ...)` after checks calling `fix.Propose` with the pods and `lists`, `AlertStart: a.StartsAt`, ceiling `iv.Ceiling` (0 → 2048). Keep `rs` in `nsLists`.
- [ ] **Step 4:** `go test ./...` → PASS (boundary test untouched and green).
- [ ] **Step 5:** Commit `feat(fix): propose raise-memory and revert-image from evidence`.

### Task 3: Find and edit the manifest; validate a diff (`internal/fix`)

**Files:**
- Create: `internal/fix/manifest.go`, `internal/fix/check.go`; Test: `internal/fix/manifest_test.go`, `internal/fix/check_test.go`

**Interfaces:**
- Produces:
  - `func Locate(files map[string][]byte, kind, ns, name string) (string, error)` — path → content; namespace from `metadata.namespace`, else the folder `services/<ns>/`; error unless exactly one document matches.
  - `func Edit(src []byte, p Proposal) ([]byte, error)` — finds the document (kind+name), the container by name under `spec.template.spec.containers`, then `resources.limits.memory` (RaiseMemory) or `image` (RevertImage); the value must equal `p.Old` (memory compared by `ParseMi`); replaces only that scalar's bytes using the yaml node's line/column; refuses flow-style parents, missing keys and anchors/aliases.
  - `func Check(r Rules, path string, base, head []byte) (Proposal, error)` — derives the single change between base and head (must differ in exactly one scalar, and that scalar is a container `image` or `resources.limits.memory`; all other bytes equal), then requires `r.Match(kind, ns)`, and for memory `new > old` and `new ≤ rule ceiling (default 2048)`.

- [ ] **Step 1: Failing tests:**
  - `TestEditKeepsEveryOtherByte`: fixture with comments, a trailing comment on the memory line, quoted image, two documents, CRLF variant → output equals input with only the value replaced (compare with `bytes.Replace` of the one occurrence on that line).
  - `TestEditRefuses`: flow style `limits: {memory: 256Mi}`; value ≠ `p.Old`; container missing; limits key missing → error, output nil.
  - `TestLocate`: one match → path; doc without namespace in `services/linkding/` → match for ns `linkding`; two matches → error; only under `environments/` (not in map) → error.
  - `TestCheck`: valid memory raise within ceiling → ok; above ceiling → error; lower memory → error; two scalars changed → error; a non-image/non-memory change (replicas) → error; namespace not in rule → error; rules `enabled: false` → error.
- [ ] **Step 2:** `go test ./internal/fix/` → FAIL.
- [ ] **Step 3:** Implement with `yaml.Node` (decode each document, walk mapping nodes, use `Line`/`Column` of the value node, splice the bytes of that line only).
- [ ] **Step 4:** `go test ./internal/fix/` → PASS.
- [ ] **Step 5:** Commit `feat(fix): byte-preserving manifest edit and diff check`.

### Task 4: The narrow GitHub client and its boundary (`internal/gh`, `boundary_test.go`)

**Files:**
- Create: `internal/gh/gh.go`; Test: `internal/gh/gh_test.go`
- Modify: `boundary_test.go` (new test only; existing tests unchanged)

**Interfaces:**
- Produces: `type Client struct { Repo, Token, BaseURL string; HTTP *http.Client }` (BaseURL default `https://api.github.com`), `func Allowed(method, path, repo string) bool`, and methods, each checking `Allowed` before sending:
  - `Tree(ctx, ref string) ([]string, error)` — `GET /repos/{repo}/git/trees/{ref}?recursive=1`
  - `File(ctx, path, ref string) (content []byte, sha string, err error)` — `GET /repos/{repo}/contents/{path}?ref=`
  - `Ref(ctx, branch string) (string, error)` — `GET /repos/{repo}/git/ref/heads/{branch}`
  - `CreateBranch(ctx, name, sha string) error` — `POST /repos/{repo}/git/refs`
  - `PutFile(ctx, branch, path string, content []byte, sha, msg string) error` — `PUT /repos/{repo}/contents/{path}`
  - `OpenPR(ctx, head, base, title, body string) (int, string, error)` — `POST /repos/{repo}/pulls`
  - `AddLabels(ctx, n int, labels ...string) error` — `POST /repos/{repo}/issues/{n}/labels`
  - `Comment(ctx, n int, body string) error` — `POST /repos/{repo}/issues/{n}/comments`
  - `PR(ctx, n int) (PRState, error)` — `GET /repos/{repo}/pulls/{n}`; `type PRState struct { State string; Merged bool; MergedBy string; Labels []string; ClosedAt time.Time }`
  - Errors carry status code and GitHub's `message` (redacted, truncated to 200), never the token or request headers.

- [ ] **Step 1: Failing tests:**
  - `gh_test.go`: against `httptest.Server` — each method sends the right method/path/body and `Authorization: Bearer <token>`; a 401 error string does not contain the token; a 403 rate-limit returns an error mentioning `rate limit`.
  - `boundary_test.go` `TestGitHubCatalogueIsClosed`: allowed list (the nine calls above for `Blacklotus89898/Homelab`) → true; refused → false: `PUT /repos/Blacklotus89898/Homelab/pulls/3/merge`, `POST /graphql`, `PATCH /repos/Blacklotus89898/Homelab`, `DELETE /repos/Blacklotus89898/Homelab/git/refs/heads/main`, any call on `Blacklotus89898/Warden`, `GET /user`, a path containing `..`. Comment at top: "Homelab ADR 0011 amendment 2026-12-23b".
- [ ] **Step 2:** `go test ./internal/gh/ .` → FAIL.
- [ ] **Step 3:** Implement `Allowed` as a fixed method+pattern table anchored to `/repos/<repo>/`; reject `..` and encoded slashes.
- [ ] **Step 4:** `go test ./...` → PASS.
- [ ] **Step 5:** Commit `feat(gh): REST-only GitHub client pinned to one repo`.

### Task 5: The fixer: safety rules, PRs, outcomes (`internal/fixer`, `internal/server`, `main.go`)

**Files:**
- Create: `internal/fixer/fixer.go`; Test: `internal/fixer/fixer_test.go`
- Modify: `internal/server/server.go` (field `Fixer FixHandler`; call after `Run`, before journalling the bundle; start `Poll` every 10 min in `Start`), `main.go` (env wiring), `README.md` config table.

**Interfaces:**
- Consumes: Tasks 1–4.
- Produces:
  - `type GitHub interface` = the `gh.Client` method set used here (so tests use a fake).
  - `type Fixer struct { GH GitHub; J *journal.Journal; Send bool /* WARDEN_ENABLED */; On bool /* WARDEN_FIX_ENABLED */; DailyCap int; Base string /* "main" */; Folders []string; RulesPath string /* services/warden/fix-rules.yaml */; Now func() time.Time }`
  - `func (f *Fixer) Handle(ctx context.Context, id string, ps []fix.Proposal) []fix.Proposal`
  - `func (f *Fixer) Poll(ctx context.Context)`
  - `type FixHandler interface { Handle(context.Context, string, []fix.Proposal) []fix.Proposal; Poll(context.Context) }` in `server`.
  - Journal kinds: `fix.proposed` (every proposal, any state), `fix.opened` (`{kind, namespace, workload, container, pr, url, branch, pre_approved}`), `fix.commented`, `fix.outcome` (`{pr, state, merged_by}`), `fix.skipped` (`{reason}`).
- Behaviour, in order per proposal: `!Send` → `journal-only`; `!On` → `journal-only`; read tree + `Locate` + `File` + `Edit` (failure → `text-only` with the reason); open PR for same key in journal (no later `fix.outcome`) → comment the bundle link (at most once per PR per hour, else skip-journal) and return `open`; closed-unmerged for same key within 7 days → `blocked`; daily cap reached → `blocked` + `fix.skipped`; read rules (`File(RulesPath)`; parse error → note on card, no pre-approval); pre-approved if `Match` and no `merged-by-rule` for this workload in 24h and no `merged-by-rule` for it whose alert came back (any proposal for the same key within 24h of such a merge → `needs a person: ...` note); create branch from `Ref(Base)`, `PutFile` (never on `Base`), `OpenPR`, `AddLabels("warden"[, "warden:pre-approved"])`. GitHub error → state `error`, redacted note, bundle still journalled.
  - `Poll`: for each `fix.opened` without an outcome, `PR(n)`; merged → `merged-by-rule` if it carried `warden:pre-approved` and the merger is `github-actions[bot]` or the auto-merge actor, else `merged-by-person`; closed → `closed` with `ClosedAt`.
- Env: `WARDEN_FIX_ENABLED` (false), `WARDEN_FIX_REPO`, `WARDEN_FIX_TOKEN_FILE`, `WARDEN_FIX_FOLDERS` (`services/`), `WARDEN_FIX_DAILY_CAP` (5), `WARDEN_FIX_CEILING` (`2Gi`). Missing repo or token file with `WARDEN_FIX_ENABLED=true` → logged, fixer off (Warden still runs).

- [ ] **Step 1: Failing tests** (fake GitHub recording calls, real journal in `t.TempDir()`):
  - `TestJournalOnlyWhenDisabled` (`Send=false`, then `On=false`): zero GitHub calls, state `journal-only`, `fix.proposed` written.
  - `TestOpensOnePR` (also asserts `PutFile` is never called with branch `main`): calls in order tree→file→ref→branch→put (branch ≠ main)→pulls→labels `warden`; state `open`; `fix.opened` written.
  - `TestPreApprovedLabel`: rules match → labels include `warden:pre-approved`, state `pre-approved`.
  - `TestDedupStormCommentsHourly`: 5 proposals for the same key within an hour → one PR, one comment, 3 `fix.skipped`.
  - `TestClosedBlocks7Days`: outcome `closed` 6 days ago → `blocked`; 8 days ago → new PR.
  - `TestPreApprovedOncePerDayAndAlertBack`: `merged-by-rule` 3h ago for the workload → PR without the pre-approved label, note starts `needs a person`.
  - `TestDailyCap`: cap 1 → second distinct proposal `blocked`, `fix.skipped` reason names the cap.
  - `TestBadRulesFailClosed`: rules file `per_day: 1` → PR opens, not pre-approved, note contains the parse error.
  - `TestGitHubErrorFailsSoft`: PutFile 500 → state `error`, note has no token; server test: bundle still journalled and digest still sent.
  - `TestPollOutcomes`: merged by `github-actions[bot]` with the label → `merged-by-rule`; merged by `alice` → `merged-by-person`; closed → `closed`.
- [ ] **Step 2:** `go test ./internal/fixer/ ./internal/server/` → FAIL.
- [ ] **Step 3:** Implement; wire in `server.go` and `main.go`; README table rows for the six env vars.
- [ ] **Step 4:** `go test -race ./...` → PASS.
- [ ] **Step 5:** Commit `feat(fixer): open fix PRs with dedup, caps and pre-approved rules`.

### Task 6: Show it: console card, digest line, demo (`internal/console`, `internal/investigate`, `internal/demo`)

**Files:**
- Modify: `internal/console/console.html` (a "Suggested fix" card after "Checks"), `internal/investigate/digest.go` (one line), `internal/demo/demo.go` (a bundle with one `open` raise-memory and one `text-only` revert), `internal/investigate/digest_checks_test.go`, `README.md` (pages section + boundary section), `AGENTS.md` (Non-negotiables: the GitHub client is the only outbound write, catalogue in `boundary_test.go`), screenshot via `scripts/screenshots.sh`.

**Interfaces:**
- Consumes: `Bundle.Fixes` (Task 2), states (Task 1).
- Produces: digest line format `Suggested fix: <kind> <ns>/<workload> <container> <old> → <new> (<state words>[, PR #n])`, at most one line (first proposal); state words: `open` → `waiting for you`, `pre-approved` → `pre-approved, merges when checks pass`, `text-only` → `apply by hand`, `blocked`/`error` → the note, truncated to 120.

- [ ] **Step 1: Failing tests:** `TestDigestSuggestedFix` (exact line for `open` with PR 12; no line when no fixes; redacted workload); `TestDemoServesEveryPage` still green with the new demo bundle; console test that the bundle JSON served includes `fixes`.
- [ ] **Step 2:** `go test ./internal/investigate/ ./internal/demo/ ./internal/server/` → FAIL.
- [ ] **Step 3:** Implement; card columns: Fix, Change (`old → new`), State, PR (link when set), Facts (list), Note. Empty state: "No fix rule matched."
- [ ] **Step 4:** `gofmt -l .` empty, `go vet ./...`, `go test -race ./...` → PASS; `go run ./cmd/warden-demo` and check the card renders; refresh screenshots.
- [ ] **Step 5:** Commit `feat(console): suggested fix card and digest line`.

### Task 7: `warden-fixcheck` for the Homelab workflow (`cmd/warden-fixcheck`)

**Files:**
- Create: `cmd/warden-fixcheck/main.go`; Test: `cmd/warden-fixcheck/main_test.go`

**Interfaces:**
- Consumes: `fix.ParseRules`, `fix.Check` (Tasks 1, 3).
- Produces: CLI `warden-fixcheck -rules <file> -path <repo path> -base <file> -head <file>`; exit 0 and prints `ok: <kind> <ns>/<workload> <old> → <new>`; exit 1 and prints `refused: <reason>`.

- [ ] **Step 1: Failing test:** `TestRun` calling an exported `run(args []string, out io.Writer) int` with temp files: valid raise → 0 and `ok:`; above ceiling → 1 and `refused:`; missing flag → 2.
- [ ] **Step 2:** `go test ./cmd/warden-fixcheck/` → FAIL.
- [ ] **Step 3:** Implement.
- [ ] **Step 4:** `go test ./...` → PASS.
- [ ] **Step 5:** Commit `feat(fixcheck): CLI to re-check a pre-approved fix PR`; open the Warden PR (after Task 0 merged), CI green, Codex review addressed.

### Task 8: Homelab wiring (Homelab repo, after the Warden PR merges)

**Files (Homelab):**
- Create: `services/warden/fix-rules.yaml` (`enabled: true`, `rules: []` — the owner adds rules later by PR), `.github/workflows/warden-preapproved.yaml`
- Modify: `services/warden/deployment.yaml` (image SHA, env `WARDEN_FIX_ENABLED=true`, `WARDEN_FIX_REPO`, `WARDEN_FIX_TOKEN_FILE=/var/run/warden-github/token` from Secret `warden-github` key `token`, volume + mount, read-only)

- [ ] **Step 1:** Workflow: `on: pull_request: types: [opened, labeled, synchronize]`; job runs only `if: contains(github.event.pull_request.labels.*.name, 'warden:pre-approved') && startsWith(github.head_ref, 'warden/')`; permissions `contents: write, pull-requests: write`; actions pinned by SHA (copy pins already used in the repo); steps: checkout with `fetch-depth: 0`; `gh pr diff --name-only` must be exactly one file; `git show origin/main:<path>` → base, `git show HEAD:<path>` → head, `git show origin/main:services/warden/fix-rules.yaml` → rules; `actions/setup-go`; `go run github.com/Blacklotus89898/Warden/cmd/warden-fixcheck@<merged sha> ...`; pass → `gh pr merge --auto --squash "$PR"`; fail → `gh pr merge --disable-auto "$PR" || true`, `gh pr edit --remove-label warden:pre-approved`, `gh pr comment` with the `refused:` line.
- [ ] **Step 2:** `yamllint` and `actionlint` on the workflow (normalized copy if CRLF); open the Homelab PR with the image bump and env.
- [ ] **Step 3: Owner steps (not done by the agent), listed in the PR body:** create the fine-grained token (Homelab only; Contents RW, Pull requests RW) and the Secret `warden-github` in namespace `warden`; turn on "Allow auto-merge" in the Homelab repo settings; add the first rule by PR when ready.
- [ ] **Step 4:** After the owner merges and Argo CD syncs: confirm `service.started` in the journal, and that the console shows the card on the next investigation with a matching fact (or via the demo).
