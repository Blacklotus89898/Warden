---
generated_by: calltree
---
# Warden · internal/server/summary.go

## Summary.enabled
Warden · `internal/server/summary.go:32` · go
- Called by: `Server.Start`? (internal/server/server.go:142)
- Tests: `TestParseSummaryAt`? (internal/server/summary_test.go:13)

## ParseSummaryAt
Warden · `internal/server/summary.go:35` · go
- Called by: `main` (main.go:40)
- Tests: `TestParseSummaryAt` (internal/server/summary_test.go:13), `TestSummaryNext` (internal/server/summary_test.go:31)
- Libraries: fmt, strconv, strings, time

## Summary.next
Warden · `internal/server/summary.go:57` · go
- Called by: `Server.summaryLoop`? (internal/server/summary.go:66)
- Tests: `TestSummaryNext`? (internal/server/summary_test.go:31)
- Libraries: time

## Server.summaryLoop
Warden · `internal/server/summary.go:66` · go
- Called by: `Server.Start` (internal/server/server.go:142)
- Calls: `Server.SendSummary`, `Server.now` (internal/server/server.go:173)
- Guessed: `Journal.CountSince`? (internal/journal/journal.go:121), `Summary.next`?
- Libraries: time

## Server.SendSummary
Warden · `internal/server/summary.go:83` · go
- Called by: `Server.summaryLoop` (internal/server/summary.go:66)
- Calls: `Server.BuildSummary`
- Guessed: `Journal.Append`? (internal/journal/journal.go:74), `Ntfy.Send`? (internal/notify/notify.go:65)
- Tests: `TestBuildSummary`? (internal/server/summary_test.go:52)
- Libraries: context

## Server.BuildSummary
Warden · `internal/server/summary.go:98` · go
- Called by: `Server.SendSummary` (internal/server/summary.go:83)
- Calls: `Server.diskLine`, `Server.investigationRows` (internal/server/console.go:270), `Server.now` (internal/server/server.go:173), `Server.pageActions` (internal/server/server.go:360), `Server.page` (internal/server/server.go:342), `String` (internal/redact/redact.go:22), `Truncate` (internal/redact/redact.go:34)
- Guessed: `Journal.CountSince`? (internal/journal/journal.go:121)
- Ambiguous: `internal/services/services.go::Builder.Build`??, `internal/statusmap/statusmap.go::Builder.Build`??
- Tests: `TestBuildSummary`? (internal/server/summary_test.go:52)
- Libraries: fmt, sort, strings, time

## Server.diskLine
Warden · `internal/server/summary.go:199` · go
- Called by: `Server.BuildSummary` (internal/server/summary.go:98)
- Ambiguous: `internal/demo/demo.go::Source.Query`??, `internal/vm/vm.go::Client.Query`??
- Libraries: fmt, sort, strconv, strings
