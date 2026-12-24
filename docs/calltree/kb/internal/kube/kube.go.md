---
generated_by: calltree
---
# Warden · internal/kube/kube.go

## Allowed
Warden · `internal/kube/kube.go:39` · go
- Called by: `Client.Get` (internal/kube/kube.go:85)
- Tests: `TestAllowed` (internal/kube/kube_test.go:13), `TestKubeCatalogueIsReadOnlyAndClosed` (boundary_test.go:20), `TestOnlyCatalogueReads` (internal/statusmap/statusmap_test.go:203)

## InCluster
Warden · `internal/kube/kube.go:58` · go
- Called by: `main` (main.go:40)
- Libraries: crypto, errors, os, strings

## Client.Get
Warden · `internal/kube/kube.go:85` · go
- Called by: `Alert.Expr`?? (internal/alert/alert.go:72), `Client.GetJSON` (internal/kube/kube.go:120), `Investigator.logs`?? (internal/investigate/investigate.go:260), `Server.user`?? (internal/server/console.go:206), `Server.writeGuard`?? (internal/server/console.go:240)
- Calls: `Allowed`
- Tests: `TestGetRefusesOutsideTheCatalogueWithoutARequest`?? (internal/kube/kube_test.go:35), `TestGetReportsHTTPErrorsBriefly`?? (internal/kube/kube_test.go:71), `TestGetSendsAGetWithTheTokenAndQuery`?? (internal/kube/kube_test.go:49), `TestKubeClientRefusesBeforeTheNetwork`?? (boundary_test.go:56), `TestKumaReadsOnlyThePublicStatusPage`?? (boundary_test.go:87), `TestQueryRangeDropsBadPoints`?? (internal/vm/vm_test.go:56), `TestSendPublishesJSONWithButtons`?? (internal/notify/notify_test.go:11)
- Libraries: fmt, io, net, strings

## Client.GetJSON
Warden · `internal/kube/kube.go:120` · go
- Called by: `Builder.Build`?? (internal/services/services.go:160), `Builder.Build`?? (internal/statusmap/statusmap.go:177), `Console.Blast`?? (internal/console/console.go:423), `Console.Timeline`?? (internal/console/console.go:117), `Investigator.applications`?? (internal/investigate/investigate.go:339), `Investigator.events`?? (internal/investigate/investigate.go:302), `Investigator.nodes`?? (internal/investigate/investigate.go:379), `Investigator.pods`?? (internal/investigate/investigate.go:189)
- Calls: `Client.Get`
- Libraries: encoding
