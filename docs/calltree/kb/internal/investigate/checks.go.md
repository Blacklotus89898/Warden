---
generated_by: calltree
---
# Warden · internal/investigate/checks.go

## finding
Warden · `internal/investigate/checks.go:31` · go
- Called by: `checkDeployments` (internal/investigate/checks.go:81), `checkJobs` (internal/investigate/checks.go:117), `checkPVCs` (internal/investigate/checks.go:66), `checkServices` (internal/investigate/checks.go:45), `checkStatefulSets` (internal/investigate/checks.go:105)
- Calls: `String` (internal/redact/redact.go:22), `Truncate` (internal/redact/redact.go:34)

## replicas
Warden · `internal/investigate/checks.go:36` · go
- Called by: `checkDeployments` (internal/investigate/checks.go:81), `checkStatefulSets` (internal/investigate/checks.go:105)

## checkServices
Warden · `internal/investigate/checks.go:45` · go
- Called by: `Investigator.checks` (internal/investigate/checks.go:148)
- Calls: `finding`
- Tests: `TestServiceNoEndpoints` (internal/investigate/checks_test.go:21)

## checkPVCs
Warden · `internal/investigate/checks.go:66` · go
- Called by: `Investigator.checks` (internal/investigate/checks.go:148)
- Calls: `finding`
- Tests: `TestPVCPending` (internal/investigate/checks_test.go:45)
- Libraries: fmt, time

## checkDeployments
Warden · `internal/investigate/checks.go:81` · go
- Called by: `Investigator.checks` (internal/investigate/checks.go:148)
- Calls: `finding`, `replicas`
- Tests: `TestDeploymentUnavailable` (internal/investigate/checks_test.go:56)
- Libraries: fmt

## checkStatefulSets
Warden · `internal/investigate/checks.go:105` · go
- Called by: `Investigator.checks` (internal/investigate/checks.go:148)
- Calls: `finding`, `replicas`
- Tests: `TestStatefulSetNotReady` (internal/investigate/checks_test.go:70)
- Libraries: fmt

## checkJobs
Warden · `internal/investigate/checks.go:117` · go
- Called by: `Investigator.checks` (internal/investigate/checks.go:148)
- Calls: `failed` (internal/investigate/changes.go:220), `finding`
- Tests: `TestJobFailed` (internal/investigate/checks_test.go:80)

## ordered
Warden · `internal/investigate/checks.go:129` · go
- Called by: `Investigator.checks` (internal/investigate/checks.go:148)
- Tests: `TestFindingsOrderAndCap` (internal/investigate/checks_test.go:103), `orderOnly` (internal/investigate/checks_test.go:43)
- Libraries: sort

## Investigator.checks
Warden · `internal/investigate/checks.go:148` · go
- Called by: `Investigator.Run` (internal/investigate/investigate.go:143)
- Calls: `Investigator.now` (internal/investigate/investigate.go:125), `checkDeployments`, `checkJobs`, `checkPVCs`, `checkServices`, `checkStatefulSets`, `ordered`
- Ambiguous: `internal/demo/demo.go::Source.GetJSON`??, `internal/kube/kube.go::Client.GetJSON`??
- Libraries: errors, fmt, path
