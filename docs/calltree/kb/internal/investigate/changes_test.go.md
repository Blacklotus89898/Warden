---
generated_by: calltree
---
# Warden · internal/investigate/changes_test.go

## ts
Warden · `internal/investigate/changes_test.go:13` · go
- Tests: `TestJobChanges` (internal/investigate/changes_test.go:111), `TestJobFailed` (internal/investigate/checks_test.go:80), `TestPVCPending` (internal/investigate/checks_test.go:45), `TestSyncFailedOperation` (internal/investigate/changes_test.go:102), `TestSyncsInWindow` (internal/investigate/changes_test.go:92), `TestSyncsMultiSource` (internal/investigate/changes_test.go:175), `progressed` (internal/investigate/changes_test.go:140), `rsJSON` (internal/investigate/changes_test.go:24)

## decode
Warden · `internal/investigate/changes_test.go:15` · go
- Tests: `TestDeploymentUnavailable` (internal/investigate/checks_test.go:56), `TestJobChanges` (internal/investigate/changes_test.go:111), `TestJobFailed` (internal/investigate/checks_test.go:80), `TestNewestFirstCaps` (internal/investigate/changes_test.go:120), `TestPVCPending` (internal/investigate/checks_test.go:45), `TestRolloutFirstRevision` (internal/investigate/changes_test.go:57), `TestRolloutNoImageChange` (internal/investigate/changes_test.go:65), `TestRolloutNoRollbackWhenTopIsNewest` (internal/investigate/changes_test.go:186), `TestRolloutRollbackNeedsRecentProgressOnThatReplicaSet` (internal/investigate/changes_test.go:158), `TestRolloutRollbackReusesReplicaSet` (internal/investigate/changes_test.go:148), `TestRolloutShowsImageChange` (internal/investigate/changes_test.go:39), `TestRolloutSkipsBareAndUnannotated` (internal/investigate/changes_test.go:49), `TestServiceNoEndpoints` (internal/investigate/checks_test.go:21), `TestStatefulSetNotReady` (internal/investigate/checks_test.go:70), `TestSyncFailedOperation` (internal/investigate/changes_test.go:102), `TestSyncsInWindow` (internal/investigate/changes_test.go:92), `TestSyncsMultiSource` (internal/investigate/changes_test.go:175)
- Libraries: encoding, testing

## rsJSON
Warden · `internal/investigate/changes_test.go:24` · go
- Calls: `ts`
- Tests: `TestNewestFirstCaps` (internal/investigate/changes_test.go:120), `TestRolloutFirstRevision` (internal/investigate/changes_test.go:57), `TestRolloutNoImageChange` (internal/investigate/changes_test.go:65), `TestRolloutNoRollbackWhenTopIsNewest` (internal/investigate/changes_test.go:186), `TestRolloutRollbackNeedsRecentProgressOnThatReplicaSet` (internal/investigate/changes_test.go:158), `TestRolloutRollbackReusesReplicaSet` (internal/investigate/changes_test.go:148), `TestRolloutShowsImageChange` (internal/investigate/changes_test.go:39), `TestRolloutSkipsBareAndUnannotated` (internal/investigate/changes_test.go:49)

## TestRolloutShowsImageChange
Warden · `internal/investigate/changes_test.go:39` · go
- Calls: `decode`, `rollouts` (internal/investigate/changes.go:93), `rsJSON`
- Libraries: testing

## TestRolloutSkipsBareAndUnannotated
Warden · `internal/investigate/changes_test.go:49` · go
- Calls: `decode`, `rollouts` (internal/investigate/changes.go:93), `rsJSON`
- Libraries: testing

## TestRolloutFirstRevision
Warden · `internal/investigate/changes_test.go:57` · go
- Calls: `decode`, `rollouts` (internal/investigate/changes.go:93), `rsJSON`
- Libraries: testing

## TestRolloutNoImageChange
Warden · `internal/investigate/changes_test.go:65` · go
- Calls: `decode`, `rollouts` (internal/investigate/changes.go:93), `rsJSON`
- Libraries: testing

## TestShortImage
Warden · `internal/investigate/changes_test.go:74` · go
- Calls: `shortImage` (internal/investigate/changes.go:33)
- Libraries: testing

## appJSON
Warden · `internal/investigate/changes_test.go:87` · go
- Tests: `TestSyncFailedOperation` (internal/investigate/changes_test.go:102), `TestSyncsInWindow` (internal/investigate/changes_test.go:92), `TestSyncsMultiSource` (internal/investigate/changes_test.go:175)

## TestSyncsInWindow
Warden · `internal/investigate/changes_test.go:92` · go
- Calls: `appJSON`, `decode`, `syncs` (internal/investigate/changes.go:176), `ts`
- Libraries: testing

## TestSyncFailedOperation
Warden · `internal/investigate/changes_test.go:102` · go
- Calls: `appJSON`, `decode`, `syncs` (internal/investigate/changes.go:176), `ts`
- Libraries: testing

## TestJobChanges
Warden · `internal/investigate/changes_test.go:111` · go
- Calls: `decode`, `jobChanges` (internal/investigate/changes.go:207), `newestFirst` (internal/investigate/changes.go:230), `ts`
- Libraries: testing

## TestNewestFirstCaps
Warden · `internal/investigate/changes_test.go:120` · go
- Calls: `decode`, `newestFirst` (internal/investigate/changes.go:230), `rollouts` (internal/investigate/changes.go:93), `rsJSON`
- Libraries: fmt, strings, testing, time

## progressed
Warden · `internal/investigate/changes_test.go:140` · go
- Calls: `ts`
- Tests: `TestRolloutNoRollbackWhenTopIsNewest` (internal/investigate/changes_test.go:186), `TestRolloutRollbackNeedsRecentProgressOnThatReplicaSet` (internal/investigate/changes_test.go:158), `TestRolloutRollbackReusesReplicaSet` (internal/investigate/changes_test.go:148)

## TestRolloutRollbackReusesReplicaSet
Warden · `internal/investigate/changes_test.go:148` · go
- Calls: `decode`, `progressed`, `rollouts` (internal/investigate/changes.go:93), `rsJSON`
- Libraries: testing

## TestRolloutRollbackNeedsRecentProgressOnThatReplicaSet
Warden · `internal/investigate/changes_test.go:158` · go
- Calls: `decode`, `progressed`, `rollouts` (internal/investigate/changes.go:93), `rsJSON`
- Libraries: testing

## TestSyncsMultiSource
Warden · `internal/investigate/changes_test.go:175` · go
- Calls: `appJSON`, `decode`, `syncs` (internal/investigate/changes.go:176), `ts`
- Libraries: testing

## TestRolloutNoRollbackWhenTopIsNewest
Warden · `internal/investigate/changes_test.go:186` · go
- Calls: `decode`, `progressed`, `rollouts` (internal/investigate/changes.go:93), `rsJSON`
- Libraries: testing
