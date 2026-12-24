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
- Calls: `firing` (internal/server/server_test.go:94), `setup` (internal/server/server_test.go:75), `waitFor` (internal/server/server_test.go:99)
- Guessed: `Journal.CountSince`? (internal/journal/journal.go:121), `Server.Accept`? (internal/server/server.go:214), `Server.BuildSummary`? (internal/server/summary.go:98), `Server.SendSummary`? (internal/server/summary.go:83), `fakeNotify.last`? (internal/server/server_test.go:58)
- Ambiguous: `internal/fixer/fixer_test.go::fakeGH.count`??, `internal/server/server_test.go::fakeNotify.count`??
- Libraries: context, strings, testing, time

## TestDigestHasButtons
Warden · `internal/server/summary_test.go:90` · go
- Calls: `firing` (internal/server/server_test.go:94), `setup` (internal/server/server_test.go:75), `waitFor` (internal/server/server_test.go:99)
- Guessed: `Server.Accept`? (internal/server/server.go:214)
- Ambiguous: `internal/fixer/fixer_test.go::fakeGH.count`??, `internal/server/server_test.go::fakeNotify.count`??
- Libraries: context, strings, testing, time
