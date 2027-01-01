# Replay cases

Synthetic incidents run through the real investigator by
`replay_test.go` (backlog H01/H02). No cluster, no network, no real names:
namespace `shop`, images under `registry.example.com`. Minute 0 is the
rollout start (2027-01-01 12:00 UTC); each snapshot fixes the clock.

| Case | What happens | Warden must |
|---|---|---|
| r01 | A to B, B crash-loops, alert at +2, human reverts at +4 | propose revert to A at +3; nothing after the revert |
| r02 | same rollout, alert already firing at −3 | keep the alert time, no revert, say why |
| r03 | checkout and cart both change image within a minute | no revert (either could be the cause), name cart |
| r04 | ReplicaSets can't be read | record the error, no revert, say history is unknown |
| r05 | rollout to a tag that doesn't exist | propose revert to A |
| r06 | OOMKilled at a 256Mi limit, no rollout | propose 384Mi, no revert |
| r07 | crash loop, no rollout in 24h | no revert, say there is no earlier image |
| r08 | pod Pending on an unbound volume | the pvc-pending finding, no fix |

Recovery is not judged: Warden makes no recovery claim today (the outcome
check, backlog W05, comes later), so no case expects one.

## Format

```json
{"title": "...",
 "base": {"<API path>": <response JSON>},
 "snapshots": [{
   "at": "+3m", "now": "<RFC 3339>", "alert": {<Alertmanager alert>},
   "api": {"<API path>": <response>, "<path that 404s>": null},
   "expect": {"fixes": [], "fixnotes": [], "findings": [], "changes": [], "errors": [], "skipped": []},
   "forbid": {"fixes": []}}]}
```

- `api` overrides `base` for that snapshot; `null` makes the path a 404.
  Any path not given is a 404 (Argo CD then counts as not installed), except
  pod logs, which return one synthetic line.
- `fixes` is `kind Workload/name container: old -> new`; `findings` is
  `rule Kind/name`; `changes` are change kinds newest first; `errors` and
  `skipped` are collector names. These compare exactly.
- `fixnotes` entries are substrings, each found in some note; no entries
  means no notes.
- `forbid.fixes` are substrings no proposed fix may contain.
- On a rollback Kubernetes reuses the old ReplicaSet and gives it the next
  revision number: write it that way (see r01 at +7m).

Add a case: copy the nearest file, change one thing, write what Warden must
and must not show, run `go test ./internal/investigate -run Replay -v`.
A case that fails on current code is a finding: fix the rule in the
conservative direction (abstain) or write down why the case is wrong.
