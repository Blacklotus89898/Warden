---
generated_by: calltree
---
# Warden · internal/kube/kube_test.go

## TestAllowed
Warden · `internal/kube/kube_test.go:14` · go
- Calls: `Allowed` (internal/kube/kube.go:43)
- Libraries: testing

## TestGetRefusesOutsideTheCatalogueWithoutARequest
Warden · `internal/kube/kube_test.go:36` · go
- Calls: `Client.Get` (internal/kube/kube.go:89)
- Libraries: context, errors, net, testing

## TestGetSendsAGetWithTheTokenAndQuery
Warden · `internal/kube/kube_test.go:50` · go
- Calls: `Client.GetJSON` (internal/kube/kube.go:124)
- Libraries: context, net, testing

## TestGetReportsHTTPErrorsBriefly
Warden · `internal/kube/kube_test.go:72` · go
- Calls: `Client.Get` (internal/kube/kube.go:89)
- Libraries: context, net, strings, testing

## TestGetJSONDecodeError
Warden · `internal/kube/kube_test.go:88` · go
- Calls: `Client.GetJSON` (internal/kube/kube.go:124)
- Libraries: context, net, testing

## TestDeploymentDecodesNoEnv
Warden · `internal/kube/kube_test.go:102` · go
- Calls: `Revision.Revision` (internal/kube/kube.go:270)
- Libraries: encoding, strings, testing
