---
generated_by: calltree
---
# Warden · internal/server/summary.go

## Summary.enabled
Warden · `internal/server/summary.go:32` · go
- Called by: `Server.Start` (internal/server/server.go:155)
- Tests: `TestParseSummaryAt`? (internal/server/summary_test.go:13)

## ParseSummaryAt
Warden · `internal/server/summary.go:35` · go
- Called by: `main` (main.go:43)
- Tests: `TestParseSummaryAt` (internal/server/summary_test.go:13), `TestSummaryNext` (internal/server/summary_test.go:31)
- Libraries: fmt, strconv, strings, time

## Summary.next
Warden · `internal/server/summary.go:57` · go
- Called by: `Server.summaryLoop` (internal/server/summary.go:66)
- Tests: `TestSummaryNext`? (internal/server/summary_test.go:31)
- Libraries: time

## Server.summaryLoop
Warden · `internal/server/summary.go:66` · go
- Called by: `Server.Start` (internal/server/server.go:155)
- Calls: `Journal.CountSince` (internal/journal/journal.go:121), `Server.SendSummary`, `Server.now` (internal/server/server.go:200), `Summary.next`
- Libraries: context, time

## Server.SendSummary
Warden · `internal/server/summary.go:83` · go
- Called by: `Server.summaryLoop` (internal/server/summary.go:66)
- Calls: `Journal.Append` (internal/journal/journal.go:74), `Server.BuildSummary`
- Guessed: `Ntfy.Send`? (internal/notify/notify.go:65)
- Tests: `TestBuildSummary`? (internal/server/summary_test.go:52)
- Libraries: context

## Server.BuildSummary
Warden · `internal/server/summary.go:98` · go
- Called by: `Server.SendSummary` (internal/server/summary.go:83)
- Calls: `Builder.Build` (internal/services/services.go:160), `Journal.CountSince` (internal/journal/journal.go:121), `Server.diskLine`, `Server.investigationRows` (internal/server/console.go:272), `Server.now` (internal/server/server.go:200), `Server.pageActions` (internal/server/server.go:390), `Server.page` (internal/server/server.go:372), `String` (internal/redact/redact.go:22), `Truncate` (internal/redact/redact.go:34)
- Tests: `TestBuildSummary`? (internal/server/summary_test.go:52)
- Libraries: fmt, sort, strings, time

## Server.diskLine
Warden · `internal/server/summary.go:199` · go
- Called by: `Server.BuildSummary` (internal/server/summary.go:98)
- Ambiguous: `internal/demo/demo.go::Source.Query`??, `internal/vm/vm.go::Client.Query`??
- Libraries: fmt, sort, strconv, strings
