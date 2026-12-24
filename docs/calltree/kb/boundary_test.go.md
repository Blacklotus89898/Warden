---
generated_by: calltree
---
# Warden · boundary_test.go

## TestKubeCatalogueIsReadOnlyAndClosed
Warden · `boundary_test.go:20` · go
- Calls: `Allowed` (internal/kube/kube.go:43)
- Libraries: testing

## TestKubeClientRefusesBeforeTheNetwork
Warden · `boundary_test.go:72` · go
- Calls: `Client.Get` (internal/kube/kube.go:89)
- Libraries: context, errors, net, testing

## TestCollectorCatalogueIsPinned
Warden · `boundary_test.go:94` · go
- Libraries: reflect, testing

## TestKumaReadsOnlyThePublicStatusPage
Warden · `boundary_test.go:103` · go
- Calls: `Client.Fetch` (internal/kuma/kuma.go:69), `Client.Paths` (internal/kuma/kuma.go:30)
- Libraries: context, net, reflect, strings, testing
