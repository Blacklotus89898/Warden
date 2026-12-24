---
generated_by: calltree
---
# Warden · boundary_test.go

## TestKubeCatalogueIsReadOnlyAndClosed
Warden · `boundary_test.go:22` · go
- Calls: `Allowed` (internal/kube/kube.go:46)
- Libraries: testing

## TestKubeClientRefusesBeforeTheNetwork
Warden · `boundary_test.go:74` · go
- Calls: `Client.Get` (internal/kube/kube.go:92)
- Libraries: context, errors, net, testing

## TestCollectorCatalogueIsPinned
Warden · `boundary_test.go:96` · go
- Libraries: reflect, testing

## TestKumaReadsOnlyThePublicStatusPage
Warden · `boundary_test.go:105` · go
- Calls: `Client.Fetch` (internal/kuma/kuma.go:69), `Client.Paths` (internal/kuma/kuma.go:30)
- Libraries: context, net, reflect, strings, testing

## TestGitHubCatalogueIsClosed
Warden · `boundary_test.go:142` · go
- Calls: `Allowed` (internal/gh/gh.go:51)
- Libraries: testing

## catalogueGrant
Warden · `boundary_test.go:201` · go
- Tests: `TestChartRBACCoversCatalogue` (boundary_test.go:251)
- Libraries: strings

## goldenRules
Warden · `boundary_test.go:225` · go
- Tests: `TestChartRBACCoversCatalogue` (boundary_test.go:251)
- Libraries: os, strings, testing

## TestChartRBACCoversCatalogue
Warden · `boundary_test.go:251` · go
- Calls: `catalogueGrant`, `goldenRules`
- Libraries: strings, testing
