---
generated_by: calltree
---
# Warden · internal/server/summary_test.go

## TestParseSummaryAt
Warden · `internal/server/summary_test.go:13` · go
- Calls: `ParseSummaryAt` (internal/server/summary.go:35)
- Guessed: `Summary.enabled`? (internal/server/summary.go:32)
- Libraries: testing

## TestSummaryNext
Warden · `internal/server/summary_test.go:31` · go
- Calls: `ParseSummaryAt` (internal/server/summary.go:35)
- Guessed: `Summary.next`? (internal/server/summary.go:57)
- Libraries: testing, time

## fakeDisk.Query
Warden · `internal/server/summary_test.go:50` · go

## TestBuildSummary
Warden · `internal/server/summary_test.go:52` · go
- Calls: `firing` (internal/server/server_test.go:93), `setup` (internal/server/server_test.go:74), `waitFor` (internal/server/server_test.go:98)
- Guessed: `Journal.CountSince`? (internal/journal/journal.go:121), `Server.Accept`? (internal/server/server.go:187), `Server.BuildSummary`? (internal/server/summary.go:98), `Server.SendSummary`? (internal/server/summary.go:83), `fakeNotify.count`? (internal/server/server_test.go:43), `fakeNotify.last`? (internal/server/server_test.go:57)
- Libraries: context, strings, testing, time

## TestDigestHasButtons
Warden · `internal/server/summary_test.go:90` · go
- Calls: `firing` (internal/server/server_test.go:93), `setup` (internal/server/server_test.go:74), `waitFor` (internal/server/server_test.go:98)
- Guessed: `Server.Accept`? (internal/server/server.go:187), `fakeNotify.count`? (internal/server/server_test.go:43)
- Libraries: context, strings, testing, time
