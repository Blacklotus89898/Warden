---
generated_by: calltree
---
# Warden · internal/kuma/kuma.go

## Client.Paths
Warden · `internal/kuma/kuma.go:30` · go
- Called by: `Client.Fetch` (internal/kuma/kuma.go:69)
- Tests: `TestFetch`? (internal/kuma/kuma_test.go:23), `TestKumaReadsOnlyThePublicStatusPage`? (boundary_test.go:87)
- Libraries: net

## state
Warden · `internal/kuma/kuma.go:54` · go
- Called by: `Client.Fetch` (internal/kuma/kuma.go:69)

## Client.Fetch
Warden · `internal/kuma/kuma.go:69` · go
- Called by: `Builder.Build`?? (internal/services/services.go:160)
- Calls: `Client.Paths`, `Client.get`, `String` (internal/redact/redact.go:22), `Truncate` (internal/redact/redact.go:34), `certDays`, `state`
- Tests: `TestFetch`?? (internal/kuma/kuma_test.go:23), `TestKumaReadsOnlyThePublicStatusPage`?? (boundary_test.go:87)
- Libraries: strconv

## certDays
Warden · `internal/kuma/kuma.go:137` · go
- Called by: `Client.Fetch` (internal/kuma/kuma.go:69)
- Libraries: strconv

## Client.get
Warden · `internal/kuma/kuma.go:148` · go
- Called by: `Client.Fetch` (internal/kuma/kuma.go:69)
- Libraries: encoding, fmt, net, strings
