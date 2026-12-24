---
generated_by: calltree
---
# Warden · internal/journal/journal.go

## Open
Warden · `internal/journal/journal.go:55` · go
- Called by: `main` (cmd/warden-demo/main.go:40), `main` (main.go:40)
- Tests: `TestOpenFailsOnABadPath` (internal/journal/journal_test.go:152), `TestReopenKeepsEvents` (internal/journal/journal_test.go:108), `open2` (internal/journal/journal_test.go:132), `open` (internal/journal/journal_test.go:14), `setupWith` (internal/server/server_test.go:78)
- Libraries: database, errors

## Journal.Close
Warden · `internal/journal/journal.go:71` · go
- Libraries: database

## Journal.Append
Warden · `internal/journal/journal.go:74` · go
- Called by: `Server.Accept` (internal/server/server.go:187), `Server.SendSummary` (internal/server/summary.go:83), `Server.handleDiagnosis` (internal/server/console.go:377), `Server.handleInvestigate` (internal/server/console.go:308), `Server.hold` (internal/server/server.go:255), `Server.investigate` (internal/server/server.go:222), `Server.send` (internal/server/server.go:315), `Server.skip` (internal/server/server.go:180), `main`? (main.go:40)
- Tests: `TestAppendListByRefAndCounts`? (internal/journal/journal_test.go:24), `TestAppendRejectsWhatJSONCannotEncode`? (internal/journal/journal_test.go:142), `TestJournalIsAppendOnly`? (internal/journal/journal_test.go:79), `TestListLimitIsBounded`? (internal/journal/journal_test.go:62), `TestReopenKeepsEvents`? (internal/journal/journal_test.go:108)
- Libraries: database, encoding, fmt, time

## Journal.Claim
Warden · `internal/journal/journal.go:92` · go
- Called by: `Server.Accept` (internal/server/server.go:187)
- Tests: `TestClaimOnce`? (internal/journal/journal_test.go:95), `TestReopenKeepsEvents`? (internal/journal/journal_test.go:108)
- Libraries: database, strings, time

## Journal.List
Warden · `internal/journal/journal.go:101` · go
- Called by: `Console.journalEntries`? (internal/console/console.go:235), `Server.Routes` (internal/server/server.go:369), `Server.investigationRows` (internal/server/console.go:270), `Server.mapJSON` (internal/server/server.go:525)
- Calls: `Journal.query`
- Tests: `TestAppendListByRefAndCounts`?? (internal/journal/journal_test.go:24), `TestAppendRejectsWhatJSONCannotEncode`?? (internal/journal/journal_test.go:142), `TestConsoleUserComesFromVerifiedJWT`?? (internal/server/console_test.go:189), `TestJournalIsAppendOnly`?? (internal/journal/journal_test.go:79), `TestListLimitIsBounded`?? (internal/journal/journal_test.go:62), `TestReopenKeepsEvents`?? (internal/journal/journal_test.go:108), `kindCount` (internal/server/server_test.go:109)

## Journal.ByRef
Warden · `internal/journal/journal.go:116` · go
- Called by: `Server.Routes` (internal/server/server.go:369), `Server.consoleRoutes` (internal/server/console.go:44), `Server.handleDiagnosis` (internal/server/console.go:377)
- Calls: `Journal.query`
- Tests: `TestAppendListByRefAndCounts`? (internal/journal/journal_test.go:24), `TestOperatorInvestigation`? (internal/server/console_test.go:66)

## Journal.CountSince
Warden · `internal/journal/journal.go:121` · go
- Called by: `Server.Accept` (internal/server/server.go:187), `Server.BuildSummary` (internal/server/summary.go:98), `Server.handleInvestigate` (internal/server/console.go:308), `Server.send` (internal/server/server.go:315), `Server.summaryLoop` (internal/server/summary.go:66)
- Tests: `TestAppendListByRefAndCounts`? (internal/journal/journal_test.go:24), `TestBuildSummary`? (internal/server/summary_test.go:52)
- Libraries: database, time

## Journal.Counts
Warden · `internal/journal/journal.go:129` · go
- Called by: `Server.Routes` (internal/server/server.go:369)
- Tests: `TestAppendListByRefAndCounts`? (internal/journal/journal_test.go:24)
- Libraries: database

## Journal.query
Warden · `internal/journal/journal.go:147` · go
- Called by: `Journal.ByRef` (internal/journal/journal.go:116), `Journal.List` (internal/journal/journal.go:101)
- Libraries: database, encoding
