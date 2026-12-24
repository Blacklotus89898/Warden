---
generated_by: calltree
---
# Warden · internal/vm/vm_test.go

## serve
Warden · `internal/vm/vm_test.go:11` · go
- Tests: `TestQueryErrors` (internal/vm/vm_test.go:44), `TestQueryRangeDropsBadPoints` (internal/vm/vm_test.go:56), `TestQueryRangeError` (internal/vm/vm_test.go:75), `TestQuerySortsAndCaps` (internal/vm/vm_test.go:26)
- Libraries: net, testing

## TestQuerySortsAndCaps
Warden · `internal/vm/vm_test.go:26` · go
- Calls: `serve`
- Libraries: context, net, testing

## TestQueryErrors
Warden · `internal/vm/vm_test.go:44` · go
- Calls: `serve`
- Libraries: context, testing

## TestQueryRangeDropsBadPoints
Warden · `internal/vm/vm_test.go:56` · go
- Calls: `serve`
- Ambiguous: `internal/demo/demo.go::Source.Get`??, `internal/investigate/investigate_test.go::fakeKube.Get`??, `internal/kube/kube.go::Client.Get`??
- Libraries: context, net, testing, time

## TestQueryRangeError
Warden · `internal/vm/vm_test.go:75` · go
- Calls: `serve`
- Libraries: context, testing, time
