---
generated_by: calltree
---
# Warden · internal/kube/kube.go

## Allowed
Warden · `internal/kube/kube.go:46` · go
- Called by: `Client.Get` (internal/kube/kube.go:92)
- Tests: `TestAllowed` (internal/kube/kube_test.go:14), `TestKubeCatalogueIsReadOnlyAndClosed` (boundary_test.go:22), `TestOnlyCatalogueReads` (internal/statusmap/statusmap_test.go:203)

## InCluster
Warden · `internal/kube/kube.go:65` · go
- Called by: `main` (main.go:43)
- Libraries: crypto, errors, os, strings

## Client.Get
Warden · `internal/kube/kube.go:92` · go
- Called by: `Alert.Expr`?? (internal/alert/alert.go:72), `Client.GetJSON` (internal/kube/kube.go:130), `Client.do`?? (internal/gh/gh.go:68), `Investigator.logs`?? (internal/investigate/investigate.go:335)
- Calls: `Allowed`
- Tests: `TestGetRefusesOutsideTheCatalogueWithoutARequest` (internal/kube/kube_test.go:36), `TestGetReportsHTTPErrorsBriefly` (internal/kube/kube_test.go:72), `TestGetWrapsNotFound` (internal/kube/notfound_test.go:11), `TestKubeClientRefusesBeforeTheNetwork` (boundary_test.go:74), `TestQueryRangeDropsBadPoints`?? (internal/vm/vm_test.go:56)
- Libraries: fmt, io, net, strings

## Client.GetJSON
Warden · `internal/kube/kube.go:130` · go
- Called by: `Builder.Build`?? (internal/services/services.go:161), `Builder.Build`?? (internal/statusmap/statusmap.go:178), `Console.Blast`?? (internal/console/console.go:426), `Console.Timeline`?? (internal/console/console.go:118), `Investigator.applications`?? (internal/investigate/investigate.go:414), `Investigator.changes`?? (internal/investigate/changes.go:252), `Investigator.checks`?? (internal/investigate/checks.go:148), `Investigator.events`?? (internal/investigate/investigate.go:377), `Investigator.nodes`?? (internal/investigate/investigate.go:462), `Investigator.pods`?? (internal/investigate/investigate.go:237)
- Calls: `Client.Get`
- Tests: `TestGetJSONDecodeError` (internal/kube/kube_test.go:88), `TestGetSendsAGetWithTheTokenAndQuery` (internal/kube/kube_test.go:50)
- Libraries: encoding

## Revision.Revision
Warden · `internal/kube/kube.go:281` · go
- Called by: `revertImage`? (internal/fix/propose.go:136)
- Tests: `TestDeploymentDecodesNoEnv` (internal/kube/kube_test.go:102)

## Revision.UnmarshalJSON
Warden · `internal/kube/kube.go:284` · go
- Libraries: encoding
