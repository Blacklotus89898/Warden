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
- Called by: `main` (main.go:45)
- Libraries: crypto, errors, os, strings

## Client.Get
Warden · `internal/kube/kube.go:92` · go
- Called by: `Alert.Expr`?? (internal/alert/alert.go:72), `Client.GetJSON` (internal/kube/kube.go:130), `Client.do`?? (internal/gh/gh.go:68), `Investigator.logs`?? (internal/investigate/investigate.go:339)
- Calls: `Allowed`
- Tests: `TestGetRefusesOutsideTheCatalogueWithoutARequest` (internal/kube/kube_test.go:36), `TestGetReportsHTTPErrorsBriefly` (internal/kube/kube_test.go:72), `TestGetWrapsNotFound` (internal/kube/notfound_test.go:11), `TestKubeClientRefusesBeforeTheNetwork` (boundary_test.go:74)
- Libraries: fmt, io, net, strings

## Client.GetJSON
Warden · `internal/kube/kube.go:130` · go
- Called by: `Builder.Build`?? (internal/services/services.go:174), `Builder.Build`?? (internal/statusmap/statusmap.go:219), `Console.Blast`?? (internal/console/console.go:431), `Console.Timeline`?? (internal/console/console.go:121), `Investigator.applications`?? (internal/investigate/investigate.go:418), `Investigator.changes`?? (internal/investigate/changes.go:252), `Investigator.checks`?? (internal/investigate/checks.go:148), `Investigator.events`?? (internal/investigate/investigate.go:381), `Investigator.nodes`?? (internal/investigate/investigate.go:466), `Investigator.pods`?? (internal/investigate/investigate.go:241), `argocd`?? (internal/setup/setup.go:199), `kubernetes`?? (internal/setup/setup.go:115)
- Calls: `Client.Get`
- Tests: `TestGetJSONDecodeError` (internal/kube/kube_test.go:88), `TestGetSendsAGetWithTheTokenAndQuery` (internal/kube/kube_test.go:50)
- Libraries: encoding

## Revision.Revision
Warden · `internal/kube/kube.go:281` · go
- Called by: `imageRollouts`? (internal/fix/propose.go:230)
- Tests: `TestDeploymentDecodesNoEnv` (internal/kube/kube_test.go:102)

## Revision.UnmarshalJSON
Warden · `internal/kube/kube.go:284` · go
- Libraries: encoding
