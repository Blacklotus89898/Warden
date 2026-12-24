---
generated_by: calltree
---
# Warden · internal/vm/vm.go

## Client.Query
Warden · `internal/vm/vm.go:31` · go
- Called by: `Alert.Expr`?? (internal/alert/alert.go:72), `Builder.Build`?? (internal/services/services.go:160), `Builder.Build`?? (internal/statusmap/statusmap.go:177), `Console.Blast`?? (internal/console/console.go:423), `Investigator.metric`?? (internal/investigate/investigate.go:404), `Server.Routes`?? (internal/server/server.go:369), `Server.consoleRoutes`?? (internal/server/console.go:44), `Server.diskLine`?? (internal/server/summary.go:199)
- Libraries: encoding, fmt, net, sort, strings

## Client.QueryRange
Warden · `internal/vm/vm.go:82` · go
- Called by: `Builder.History`?? (internal/services/history.go:63), `Console.Traffic`?? (internal/console/console.go:351)
- Libraries: encoding, fmt, math, net, sort, strconv, strings
