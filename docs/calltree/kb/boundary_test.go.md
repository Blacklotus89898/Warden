---
generated_by: calltree
---
# Warden · boundary_test.go

## TestKubeCatalogueIsReadOnlyAndClosed
Warden · `boundary_test.go:21` · go
- Calls: `Allowed` (internal/kube/kube.go:43)
- Libraries: testing

## TestKubeClientRefusesBeforeTheNetwork
Warden · `boundary_test.go:73` · go
- Calls: `Client.Get` (internal/kube/kube.go:89)
- Libraries: context, errors, net, testing

## TestCollectorCatalogueIsPinned
Warden · `boundary_test.go:95` · go
- Libraries: reflect, testing

## TestKumaReadsOnlyThePublicStatusPage
Warden · `boundary_test.go:104` · go
- Calls: `Client.Fetch` (internal/kuma/kuma.go:69), `Client.Paths` (internal/kuma/kuma.go:30)
- Libraries: context, net, reflect, strings, testing

## TestGitHubCatalogueIsClosed
Warden · `boundary_test.go:141` · go
- Calls: `Allowed` (internal/gh/gh.go:51)
- Libraries: testing
