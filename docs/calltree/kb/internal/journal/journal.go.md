---
generated_by: calltree
---
# Warden · internal/journal/journal.go

## Open
Warden · `internal/journal/journal.go:72` · go
- Called by: `main` (cmd/warden-demo/main.go:42), `main` (main.go:45)
- Tests: `TestDemoGitHubOpensPRs` (internal/demo/demo_test.go:114), `TestFixerErrorStillJournalsAndNotifies` (internal/server/server_test.go:235), `TestOpenFailsOnABadPath` (internal/journal/journal_test.go:152), `TestOpenReplacesTheOldNoDeleteTrigger` (internal/journal/retention_test.go:148), `TestReopenKeepsEvents` (internal/journal/journal_test.go:108), `TestSnapshotFileCopiesALiveJournal` (internal/journal/snapshot_test.go:10), `TestSnapshotFileRefuses` (internal/journal/snapshot_test.go:47), `liveJournal` (internal/journal/rotate_test.go:11), `open2` (internal/journal/journal_test.go:132), `open` (internal/journal/journal_test.go:14), `setupWith` (internal/server/server_test.go:79), `setup` (internal/fixer/fixer_test.go:126)
- Libraries: database, errors

## Journal.Close
Warden · `internal/journal/journal.go:88` · go
- Libraries: database

## Journal.Append
Warden · `internal/journal/journal.go:91` · go
- Called by: `Fixer.Handle`? (internal/fixer/fixer.go:179), `Fixer.Poll`? (internal/fixer/fixer.go:440), `Fixer.one`? (internal/fixer/fixer.go:190), `Fixer.skip`? (internal/fixer/fixer.go:345), `Journal.Prune` (internal/journal/retention.go:30), `Server.Accept` (internal/server/server.go:234), `Server.SendSummary` (internal/server/summary.go:83), `Server.handleDiagnosis` (internal/server/console.go:404), `Server.handleInvestigate` (internal/server/console.go:335), `Server.hold` (internal/server/server.go:305), `Server.investigate` (internal/server/server.go:269), `Server.send` (internal/server/server.go:365), `Server.skip` (internal/server/server.go:227), `main`? (main.go:45)
- Tests: `TestAppendListByRefAndCounts`?? (internal/journal/journal_test.go:24), `TestAppendRejectsWhatJSONCannotEncode`?? (internal/journal/journal_test.go:142), `TestConsoleSetup`?? (internal/server/setup_test.go:20), `TestInvestigationShowsFixOutcome`?? (internal/server/console_test.go:293), `TestJournalIsAppendOnly`?? (internal/journal/journal_test.go:79), `TestListLimitIsBounded`?? (internal/journal/journal_test.go:62), `TestReopenKeepsEvents`?? (internal/journal/journal_test.go:108), `TestSnapshotFileCopiesALiveJournal`?? (internal/journal/snapshot_test.go:10), `flakyJournal.Append` (internal/fixer/fixer_test.go:423), `liveJournal`?? (internal/journal/rotate_test.go:11)
- Libraries: database, encoding, fmt, time

## Journal.Claim
Warden · `internal/journal/journal.go:109` · go
- Called by: `Server.Accept` (internal/server/server.go:234)
- Tests: `TestClaimOnce`? (internal/journal/journal_test.go:95), `TestPruneSeenKeys`? (internal/journal/retention_test.go:128), `TestReopenKeepsEvents`? (internal/journal/journal_test.go:108)
- Libraries: database, strings, time

## Journal.List
Warden · `internal/journal/journal.go:118` · go
- Called by: `Console.journalEntries`? (internal/console/console.go:241), `Server.Routes` (internal/server/server.go:419), `Server.investigationRows` (internal/server/console.go:297), `Server.mapJSON` (internal/server/server.go:576), `Server.setupInputs` (internal/server/setup.go:13), `Server.withFixOutcomes` (internal/server/console.go:472), `list`? (internal/fixer/fixer.go:125)
- Calls: `Journal.query`
- Tests: `TestAppendListByRefAndCounts`?? (internal/journal/journal_test.go:24), `TestAppendRejectsWhatJSONCannotEncode`?? (internal/journal/journal_test.go:142), `TestConsoleUserComesFromVerifiedJWT`?? (internal/server/console_test.go:192), `TestDailyCap`?? (internal/fixer/fixer_test.go:287), `TestFixerErrorStillJournalsAndNotifies`?? (internal/server/server_test.go:235), `TestJournalIsAppendOnly`?? (internal/journal/journal_test.go:79), `TestListLimitIsBounded`?? (internal/journal/journal_test.go:62), `TestPollOutcomes`?? (internal/fixer/fixer_test.go:326), `TestReopenKeepsEvents`?? (internal/journal/journal_test.go:108), `flakyJournal.List` (internal/fixer/fixer_test.go:430), `kindCount` (internal/server/server_test.go:110), `kinds` (internal/fixer/fixer_test.go:146)

## Journal.ByRef
Warden · `internal/journal/journal.go:133` · go
- Called by: `Server.Routes` (internal/server/server.go:419), `Server.consoleRoutes` (internal/server/console.go:46), `Server.handleDiagnosis` (internal/server/console.go:404)
- Calls: `Journal.query`
- Tests: `TestAppendListByRefAndCounts`? (internal/journal/journal_test.go:24), `TestOperatorInvestigation`? (internal/server/console_test.go:69), `TestSnapshotFileCopiesALiveJournal`? (internal/journal/snapshot_test.go:10)

## Journal.CountSince
Warden · `internal/journal/journal.go:138` · go
- Called by: `Server.Accept` (internal/server/server.go:234), `Server.BuildSummary` (internal/server/summary.go:98), `Server.handleInvestigate` (internal/server/console.go:335), `Server.send` (internal/server/server.go:365), `Server.summaryLoop` (internal/server/summary.go:66)
- Tests: `TestAppendListByRefAndCounts`? (internal/journal/journal_test.go:24), `TestBuildSummary`? (internal/server/summary_test.go:52)
- Libraries: database, time

## Journal.Counts
Warden · `internal/journal/journal.go:146` · go
- Called by: `Server.Routes` (internal/server/server.go:419), `Server.setupInputs` (internal/server/setup.go:13)
- Tests: `TestAppendListByRefAndCounts`? (internal/journal/journal_test.go:24), `TestPruneKeepsCountersMonotonic`? (internal/journal/retention_test.go:110)
- Libraries: database

## Journal.query
Warden · `internal/journal/journal.go:166` · go
- Called by: `Journal.ByRef` (internal/journal/journal.go:133), `Journal.List` (internal/journal/journal.go:118)
- Tests: `kinds` (internal/journal/retention_test.go:23)
- Libraries: database, encoding
