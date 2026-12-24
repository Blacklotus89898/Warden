---
generated_by: calltree
---
# Warden · internal/kube/kube_test.go

## TestAllowed
Warden · `internal/kube/kube_test.go:13` · go
- Calls: `Allowed` (internal/kube/kube.go:39)
- Libraries: testing

## TestGetRefusesOutsideTheCatalogueWithoutARequest
Warden · `internal/kube/kube_test.go:35` · go
- Calls: `Client.Get` (internal/kube/kube.go:85)
- Libraries: context, errors, net, testing

## TestGetSendsAGetWithTheTokenAndQuery
Warden · `internal/kube/kube_test.go:49` · go
- Calls: `Client.GetJSON` (internal/kube/kube.go:120)
- Libraries: context, net, testing

## TestGetReportsHTTPErrorsBriefly
Warden · `internal/kube/kube_test.go:71` · go
- Calls: `Client.Get` (internal/kube/kube.go:85)
- Libraries: context, net, strings, testing

## TestGetJSONDecodeError
Warden · `internal/kube/kube_test.go:87` · go
- Calls: `Client.GetJSON` (internal/kube/kube.go:120)
- Libraries: context, net, testing
