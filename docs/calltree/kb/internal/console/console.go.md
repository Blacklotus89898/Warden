---
generated_by: calltree
---
# Warden · internal/console/console.go

## Console.now
Warden · `internal/console/console.go:68` · go
- Called by: `Console.Timeline` (internal/console/console.go:117), `Console.Traffic` (internal/console/console.go:351)
- Libraries: time

## ValidNamespace
Warden · `internal/console/console.go:79` · go
- Called by: `Console.Blast` (internal/console/console.go:423), `Console.Timeline` (internal/console/console.go:117), `Console.Traffic` (internal/console/console.go:351), `Server.digestActions` (internal/server/server.go:381)
- Tests: `TestValidNamespace` (internal/console/console_test.go:63)

## short
Warden · `internal/console/console.go:105` · go
- Called by: `Console.Timeline` (internal/console/console.go:117)

## clean
Warden · `internal/console/console.go:112` · go
- Called by: `Console.Blast` (internal/console/console.go:423), `Console.Timeline` (internal/console/console.go:117), `Console.Traffic` (internal/console/console.go:351), `Console.journalEntries` (internal/console/console.go:235)
- Calls: `String` (internal/redact/redact.go:22), `Truncate` (internal/redact/redact.go:34)

## Console.Timeline
Warden · `internal/console/console.go:117` · go
- Called by: `Server.consoleRoutes` (internal/server/console.go:46)
- Calls: `Console.journalEntries`, `Console.now`, `ValidNamespace`, `clean`, `short`
- Ambiguous: `internal/demo/demo.go::Source.GetJSON`??, `internal/kube/kube.go::Client.GetJSON`??
- Tests: `TestDemoServesEveryPage` (internal/demo/demo_test.go:24), `TestTimelineSourceFailsAlone` (internal/console/console_test.go:153), `TestTimeline` (internal/console/console_test.go:86), `TestValidNamespace` (internal/console/console_test.go:63)
- Libraries: fmt, sort, sync, time

## Console.journalEntries
Warden · `internal/console/console.go:235` · go
- Called by: `Console.Timeline` (internal/console/console.go:117)
- Calls: `clean`, `levelFor`
- Registers: `ts` (internal/console/console_test.go:61)
- Guessed: `Journal.List`? (internal/journal/journal.go:101)
- Libraries: encoding, time

## levelFor
Warden · `internal/console/console.go:286` · go
- Called by: `Console.journalEntries` (internal/console/console.go:235)

## TrafficQueries
Warden · `internal/console/console.go:329` · go
- Called by: `Console.Traffic` (internal/console/console.go:351)
- Libraries: fmt

## Console.Traffic
Warden · `internal/console/console.go:351` · go
- Called by: `Server.consoleRoutes` (internal/server/console.go:46)
- Calls: `Console.now`, `TrafficQueries`, `ValidNamespace`, `clean`
- Ambiguous: `internal/demo/demo.go::Source.QueryRange`??, `internal/vm/vm.go::Client.QueryRange`??
- Tests: `TestDemoServesEveryPage` (internal/demo/demo_test.go:24), `TestTraffic` (internal/console/console_test.go:164), `TestValidNamespace` (internal/console/console_test.go:63)
- Libraries: fmt, sort, sync

## BlastQueries
Warden · `internal/console/console.go:410` · go
- Called by: `Console.Blast` (internal/console/console.go:423)

## Console.Blast
Warden · `internal/console/console.go:423` · go
- Called by: `Server.consoleRoutes` (internal/server/console.go:46)
- Calls: `BlastQueries`, `ValidNamespace`, `clean`
- Ambiguous: `internal/demo/demo.go::Source.GetJSON`??, `internal/demo/demo.go::Source.Query`??, `internal/kube/kube.go::Client.GetJSON`??, `internal/vm/vm.go::Client.Query`??
- Tests: `TestBlast` (internal/console/console_test.go:187), `TestDemoServesEveryPage` (internal/demo/demo_test.go:24), `TestValidNamespace` (internal/console/console_test.go:63)
- Libraries: fmt, sort, strconv, strings, sync
