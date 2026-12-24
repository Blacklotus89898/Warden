---
generated_by: calltree
---
# Warden · internal/kube/kube_test.go

## TestAllowed
Warden · `internal/kube/kube_test.go:13` · go
- Calls: `Allowed` (internal/kube/kube.go:39)

## TestGetRefusesOutsideTheCatalogueWithoutARequest
Warden · `internal/kube/kube_test.go:35` · go
- Ambiguous: `internal/demo/demo.go::Source.Get`??, `internal/investigate/investigate_test.go::fakeKube.Get`??, `internal/kube/kube.go::Client.Get`??
- Libraries: context, errors, net

## TestGetSendsAGetWithTheTokenAndQuery
Warden · `internal/kube/kube_test.go:49` · go
- Ambiguous: `internal/demo/demo.go::Source.Get`??, `internal/investigate/investigate_test.go::fakeKube.Get`??, `internal/kube/kube.go::Client.Get`??
- Libraries: context, net

## TestGetReportsHTTPErrorsBriefly
Warden · `internal/kube/kube_test.go:71` · go
- Ambiguous: `internal/demo/demo.go::Source.Get`??, `internal/investigate/investigate_test.go::fakeKube.Get`??, `internal/kube/kube.go::Client.Get`??
- Libraries: context, net, strings

## TestGetJSONDecodeError
Warden · `internal/kube/kube_test.go:87` · go
- Libraries: context, net
