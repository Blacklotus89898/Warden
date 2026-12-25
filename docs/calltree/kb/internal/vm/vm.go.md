---
generated_by: calltree
---
# Warden · internal/vm/vm.go

## Client.Query
Warden · `internal/vm/vm.go:31` · go
- Called by: `Alert.Expr`?? (internal/alert/alert.go:72), `Builder.Build`?? (internal/services/services.go:169), `Builder.Build`?? (internal/statusmap/statusmap.go:219), `Builder.diskBusy`?? (internal/statusmap/statusmap.go:179), `Console.Blast`?? (internal/console/console.go:426), `Investigator.metric`?? (internal/investigate/investigate.go:487), `Server.diskLine`?? (internal/server/summary.go:199)
- Libraries: encoding, fmt, net, sort, strings

## Client.QueryRange
Warden · `internal/vm/vm.go:82` · go
- Called by: `Builder.History`?? (internal/services/history.go:63), `Console.Traffic`?? (internal/console/console.go:354)
- Libraries: encoding, fmt, math, net, sort, strconv, strings, time
