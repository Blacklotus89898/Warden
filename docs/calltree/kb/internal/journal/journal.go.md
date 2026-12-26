---
generated_by: calltree
---
# Warden · internal/journal/journal.go

## Open
Warden · `internal/journal/journal.go:55` · go
- Called by: `main` (cmd/warden-demo/main.go:41), `main` (main.go:44)
- Tests: `TestDemoGitHubOpensPRs` (internal/demo/demo_test.go:107), `TestFixerErrorStillJournalsAndNotifies` (internal/server/server_test.go:235), `TestOpenFailsOnABadPath` (internal/journal/journal_test.go:152), `TestReopenKeepsEvents` (internal/journal/journal_test.go:108), `TestSnapshotFileCopiesALiveJournal` (internal/journal/snapshot_test.go:10), `TestSnapshotFileRefuses` (internal/journal/snapshot_test.go:47), `open2` (internal/journal/journal_test.go:132), `open` (internal/journal/journal_test.go:14), `setupWith` (internal/server/server_test.go:79), `setup` (internal/fixer/fixer_test.go:126)
- Libraries: database, errors

## Journal.Close
Warden · `internal/journal/journal.go:71` · go
- Libraries: database

## Journal.Append
Warden · `internal/journal/journal.go:74` · go
- Called by: `Fixer.Handle`? (internal/fixer/fixer.go:179), `Fixer.Poll`? (internal/fixer/fixer.go:440), `Fixer.one`? (internal/fixer/fixer.go:190), `Fixer.skip`? (internal/fixer/fixer.go:345), `Server.Accept` (internal/server/server.go:218), `Server.SendSummary` (internal/server/summary.go:83), `Server.handleDiagnosis` (internal/server/console.go:384), `Server.handleInvestigate` (internal/server/console.go:315), `Server.hold` (internal/server/server.go:289), `Server.investigate` (internal/server/server.go:253), `Server.send` (internal/server/server.go:349), `Server.skip` (internal/server/server.go:211), `main`? (main.go:44)
- Tests: `TestAppendListByRefAndCounts`?? (internal/journal/journal_test.go:24), `TestAppendRejectsWhatJSONCannotEncode`?? (internal/journal/journal_test.go:142), `TestInvestigationShowsFixOutcome`?? (internal/server/console_test.go:244), `TestJournalIsAppendOnly`?? (internal/journal/journal_test.go:79), `TestListLimitIsBounded`?? (internal/journal/journal_test.go:62), `TestReopenKeepsEvents`?? (internal/journal/journal_test.go:108), `TestSnapshotFileCopiesALiveJournal`?? (internal/journal/snapshot_test.go:10), `flakyJournal.Append` (internal/fixer/fixer_test.go:423)
- Libraries: database, encoding, fmt, time

## Journal.Claim
Warden · `internal/journal/journal.go:92` · go
- Called by: `Server.Accept` (internal/server/server.go:218)
- Tests: `TestClaimOnce`? (internal/journal/journal_test.go:95), `TestReopenKeepsEvents`? (internal/journal/journal_test.go:108)
- Libraries: database, strings, time

## Journal.List
Warden · `internal/journal/journal.go:101` · go
- Called by: `Console.journalEntries`? (internal/console/console.go:241), `Server.Routes` (internal/server/server.go:403), `Server.investigationRows` (internal/server/console.go:277), `Server.mapJSON` (internal/server/server.go:559), `Server.withFixOutcomes` (internal/server/console.go:452), `list`? (internal/fixer/fixer.go:125)
- Calls: `Journal.query`
- Tests: `TestAppendListByRefAndCounts`?? (internal/journal/journal_test.go:24), `TestAppendRejectsWhatJSONCannotEncode`?? (internal/journal/journal_test.go:142), `TestConsoleUserComesFromVerifiedJWT`?? (internal/server/console_test.go:192), `TestDailyCap`?? (internal/fixer/fixer_test.go:287), `TestFixerErrorStillJournalsAndNotifies`?? (internal/server/server_test.go:235), `TestJournalIsAppendOnly`?? (internal/journal/journal_test.go:79), `TestListLimitIsBounded`?? (internal/journal/journal_test.go:62), `TestPollOutcomes`?? (internal/fixer/fixer_test.go:326), `TestReopenKeepsEvents`?? (internal/journal/journal_test.go:108), `flakyJournal.List` (internal/fixer/fixer_test.go:430), `kindCount` (internal/server/server_test.go:110), `kinds` (internal/fixer/fixer_test.go:146)

## Journal.ByRef
Warden · `internal/journal/journal.go:116` · go
- Called by: `Server.Routes` (internal/server/server.go:403), `Server.consoleRoutes` (internal/server/console.go:46), `Server.handleDiagnosis` (internal/server/console.go:384)
- Calls: `Journal.query`
- Tests: `TestAppendListByRefAndCounts`? (internal/journal/journal_test.go:24), `TestOperatorInvestigation`? (internal/server/console_test.go:69), `TestSnapshotFileCopiesALiveJournal`? (internal/journal/snapshot_test.go:10)

## Journal.CountSince
Warden · `internal/journal/journal.go:121` · go
- Called by: `Server.Accept` (internal/server/server.go:218), `Server.BuildSummary` (internal/server/summary.go:98), `Server.handleInvestigate` (internal/server/console.go:315), `Server.send` (internal/server/server.go:349), `Server.summaryLoop` (internal/server/summary.go:66)
- Tests: `TestAppendListByRefAndCounts`? (internal/journal/journal_test.go:24), `TestBuildSummary`? (internal/server/summary_test.go:52)
- Libraries: database, time

## Journal.Counts
Warden · `internal/journal/journal.go:129` · go
- Called by: `Server.Routes` (internal/server/server.go:403)
- Tests: `TestAppendListByRefAndCounts`? (internal/journal/journal_test.go:24)
- Libraries: database

## Journal.query
Warden · `internal/journal/journal.go:147` · go
- Called by: `Journal.ByRef` (internal/journal/journal.go:116), `Journal.List` (internal/journal/journal.go:101)
- Libraries: database, encoding
