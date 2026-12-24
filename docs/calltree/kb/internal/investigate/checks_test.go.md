---
generated_by: calltree
---
# Warden · internal/investigate/checks_test.go

## objects
Warden · `internal/investigate/checks_test.go:13` · go
- Tests: `TestFindingsOrderAndCap` (internal/investigate/checks_test.go:103), `TestServiceNoEndpoints` (internal/investigate/checks_test.go:21)

## TestServiceNoEndpoints
Warden · `internal/investigate/checks_test.go:21` · go
- Calls: `checkServices` (internal/investigate/checks.go:45), `decode` (internal/investigate/changes_test.go:15), `objects`, `orderOnly`
- Libraries: strings, testing

## orderOnly
Warden · `internal/investigate/checks_test.go:43` · go
- Calls: `ordered` (internal/investigate/checks.go:129)
- Tests: `TestDeploymentUnavailable` (internal/investigate/checks_test.go:56), `TestServiceNoEndpoints` (internal/investigate/checks_test.go:21)

## TestPVCPending
Warden · `internal/investigate/checks_test.go:45` · go
- Calls: `checkPVCs` (internal/investigate/checks.go:66), `decode` (internal/investigate/changes_test.go:15), `ts` (internal/investigate/changes_test.go:13)
- Libraries: testing

## TestDeploymentUnavailable
Warden · `internal/investigate/checks_test.go:56` · go
- Calls: `checkDeployments` (internal/investigate/checks.go:81), `decode` (internal/investigate/changes_test.go:15), `orderOnly`
- Libraries: testing

## TestStatefulSetNotReady
Warden · `internal/investigate/checks_test.go:70` · go
- Calls: `checkStatefulSets` (internal/investigate/checks.go:105), `decode` (internal/investigate/changes_test.go:15)
- Libraries: testing

## TestJobFailed
Warden · `internal/investigate/checks_test.go:80` · go
- Calls: `checkJobs` (internal/investigate/checks.go:117), `decode` (internal/investigate/changes_test.go:15), `ts` (internal/investigate/changes_test.go:13)
- Libraries: testing

## TestChecksOneListFailsOthersStillRun
Warden · `internal/investigate/checks_test.go:90` · go
- Calls: `crashAlert` (internal/investigate/investigate_test.go:116), `harness` (internal/investigate/investigate_test.go:97)
- Ambiguous: `internal/investigate/investigate.go::Investigator.Run`??, `internal/server/server_test.go::fakeRunner.Run`??, `internal/server/server_test.go::fixRunner.Run`??
- Libraries: context, strings, testing

## TestFindingsOrderAndCap
Warden · `internal/investigate/checks_test.go:103` · go
- Calls: `objects`, `ordered` (internal/investigate/checks.go:129)
- Libraries: fmt, testing

## TestDeploymentsListedOncePerInvestigation
Warden · `internal/investigate/checks_test.go:120` · go
- Calls: `crashAlert` (internal/investigate/investigate_test.go:116), `harness` (internal/investigate/investigate_test.go:97)
- Ambiguous: `internal/investigate/investigate.go::Investigator.Run`??, `internal/server/server_test.go::fakeRunner.Run`??, `internal/server/server_test.go::fixRunner.Run`??
- Libraries: context, strings, testing
