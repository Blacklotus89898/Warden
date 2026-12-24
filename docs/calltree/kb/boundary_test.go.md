---
generated_by: calltree
---
# Warden · boundary_test.go

## TestKubeCatalogueIsReadOnlyAndClosed
Warden · `boundary_test.go:20` · go
- Calls: `Allowed` (internal/kube/kube.go:39)

## TestKubeClientRefusesBeforeTheNetwork
Warden · `boundary_test.go:56` · go
- Ambiguous: `internal/demo/demo.go::Source.Get`??, `internal/investigate/investigate_test.go::fakeKube.Get`??, `internal/kube/kube.go::Client.Get`??
- Libraries: context, errors, net

## TestCollectorCatalogueIsPinned
Warden · `boundary_test.go:78` · go
- Libraries: reflect

## TestKumaReadsOnlyThePublicStatusPage
Warden · `boundary_test.go:87` · go
- Guessed: `Client.Paths`? (internal/kuma/kuma.go:30)
- Ambiguous: `internal/demo/demo.go::Source.Fetch`??, `internal/demo/demo.go::Source.Get`??, `internal/investigate/investigate_test.go::fakeKube.Get`??, `internal/kube/kube.go::Client.Get`??, `internal/kuma/kuma.go::Client.Fetch`??, `internal/services/services_test.go::fakeKuma.Fetch`??
- Libraries: context, net, reflect, strings
