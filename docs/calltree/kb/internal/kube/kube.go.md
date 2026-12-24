---
generated_by: calltree
---
# Warden · internal/kube/kube.go

## Allowed
Warden · `internal/kube/kube.go:43` · go
- Called by: `Client.Get` (internal/kube/kube.go:89)
- Tests: `TestAllowed` (internal/kube/kube_test.go:14), `TestKubeCatalogueIsReadOnlyAndClosed` (boundary_test.go:20), `TestOnlyCatalogueReads` (internal/statusmap/statusmap_test.go:203)

## InCluster
Warden · `internal/kube/kube.go:62` · go
- Called by: `main` (main.go:40)
- Libraries: crypto, errors, os, strings

## Client.Get
Warden · `internal/kube/kube.go:89` · go
- Called by: `Alert.Expr`?? (internal/alert/alert.go:72), `Client.GetJSON` (internal/kube/kube.go:124), `Investigator.logs`?? (internal/investigate/investigate.go:310)
- Calls: `Allowed`
- Tests: `TestGetRefusesOutsideTheCatalogueWithoutARequest` (internal/kube/kube_test.go:36), `TestGetReportsHTTPErrorsBriefly` (internal/kube/kube_test.go:72), `TestKubeClientRefusesBeforeTheNetwork` (boundary_test.go:72), `TestQueryRangeDropsBadPoints`?? (internal/vm/vm_test.go:56)
- Libraries: fmt, io, net, strings

## Client.GetJSON
Warden · `internal/kube/kube.go:124` · go
- Called by: `Builder.Build`?? (internal/services/services.go:160), `Builder.Build`?? (internal/statusmap/statusmap.go:177), `Console.Blast`?? (internal/console/console.go:423), `Console.Timeline`?? (internal/console/console.go:117), `Investigator.applications`?? (internal/investigate/investigate.go:389), `Investigator.changes`?? (internal/investigate/changes.go:251), `Investigator.checks`?? (internal/investigate/checks.go:148), `Investigator.events`?? (internal/investigate/investigate.go:352), `Investigator.nodes`?? (internal/investigate/investigate.go:429), `Investigator.pods`?? (internal/investigate/investigate.go:212)
- Calls: `Client.Get`
- Tests: `TestGetJSONDecodeError` (internal/kube/kube_test.go:88), `TestGetSendsAGetWithTheTokenAndQuery` (internal/kube/kube_test.go:50)
- Libraries: encoding

## Revision.Revision
Warden · `internal/kube/kube.go:270` · go
- Tests: `TestDeploymentDecodesNoEnv` (internal/kube/kube_test.go:102)

## Revision.UnmarshalJSON
Warden · `internal/kube/kube.go:273` · go
- Libraries: encoding
