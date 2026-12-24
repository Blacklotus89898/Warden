---
generated_by: calltree
---
# Warden · internal/investigate/changes.go

## line
Warden · `internal/investigate/changes.go:28` · go
- Called by: `Bundle.Digest` (internal/investigate/digest.go:16), `jobChanges` (internal/investigate/changes.go:141), `rollouts` (internal/investigate/changes.go:55), `syncs` (internal/investigate/changes.go:117)
- Calls: `String` (internal/redact/redact.go:22), `Truncate` (internal/redact/redact.go:34)
- Libraries: time

## shortImage
Warden · `internal/investigate/changes.go:33` · go
- Called by: `rollouts` (internal/investigate/changes.go:55)
- Tests: `TestShortImage` (internal/investigate/changes_test.go:74)
- Libraries: strings

## deploymentOwner
Warden · `internal/investigate/changes.go:44` · go
- Called by: `rollouts` (internal/investigate/changes.go:55)

## rollouts
Warden · `internal/investigate/changes.go:55` · go
- Called by: `Investigator.changes` (internal/investigate/changes.go:179)
- Calls: `deploymentOwner`, `line`, `shortImage`
- Tests: `TestNewestFirstCaps` (internal/investigate/changes_test.go:120), `TestRolloutFirstRevision` (internal/investigate/changes_test.go:57), `TestRolloutNoImageChange` (internal/investigate/changes_test.go:65), `TestRolloutShowsImageChange` (internal/investigate/changes_test.go:39), `TestRolloutSkipsBareAndUnannotated` (internal/investigate/changes_test.go:49)
- Libraries: fmt, strconv, strings

## syncs
Warden · `internal/investigate/changes.go:117` · go
- Called by: `Investigator.changes` (internal/investigate/changes.go:179)
- Calls: `String` (internal/redact/redact.go:22), `Truncate` (internal/redact/redact.go:34), `line`
- Tests: `TestSyncFailedOperation` (internal/investigate/changes_test.go:102), `TestSyncsInWindow` (internal/investigate/changes_test.go:92)

## jobChanges
Warden · `internal/investigate/changes.go:141` · go
- Called by: `Investigator.changes` (internal/investigate/changes.go:179)
- Calls: `failed`, `line`
- Tests: `TestJobChanges` (internal/investigate/changes_test.go:111)

## failed
Warden · `internal/investigate/changes.go:154` · go
- Called by: `checkJobs` (internal/investigate/checks.go:117), `jobChanges` (internal/investigate/changes.go:141)

## newestFirst
Warden · `internal/investigate/changes.go:164` · go
- Called by: `Investigator.changes` (internal/investigate/changes.go:179)
- Tests: `TestJobChanges` (internal/investigate/changes_test.go:111), `TestNewestFirstCaps` (internal/investigate/changes_test.go:120)
- Libraries: sort

## Investigator.changes
Warden · `internal/investigate/changes.go:179` · go
- Called by: `Investigator.Run` (internal/investigate/investigate.go:137)
- Calls: `Investigator.now` (internal/investigate/investigate.go:119), `jobChanges`, `newestFirst`, `rollouts`, `syncs`
- Ambiguous: `internal/demo/demo.go::Source.GetJSON`??, `internal/kube/kube.go::Client.GetJSON`??
- Libraries: errors, fmt
