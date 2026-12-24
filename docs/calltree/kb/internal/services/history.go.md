---
generated_by: calltree
---
# Warden · internal/services/history.go

## Builder.History
Warden · `internal/services/history.go:63` · go
- Called by: `Server.historyJSON` (internal/server/server.go:587)
- Calls: `QueriesFor` (internal/services/services.go:81), `trend`
- Ambiguous: `internal/demo/demo.go::Source.QueryRange`??, `internal/vm/vm.go::Client.QueryRange`??
- Tests: `TestDemoServesEveryPage` (internal/demo/demo_test.go:21), `TestHistory` (internal/services/history_test.go:38)
- Libraries: fmt, sort, strconv, sync

## trend
Warden · `internal/services/history.go:114` · go
- Called by: `Builder.History` (internal/services/history.go:63)
- Libraries: sort
