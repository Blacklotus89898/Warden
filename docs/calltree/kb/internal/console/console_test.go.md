---
generated_by: calltree
---
# Warden · internal/console/console_test.go

## fakeKube.GetJSON
Warden · `internal/console/console_test.go:21` · go
- Tests: `argoMissingKube.GetJSON` (internal/console/argo_absent_test.go:16)
- Libraries: encoding, errors

## fakeVM.Query
Warden · `internal/console/console_test.go:36` · go
- Libraries: errors, strings

## fakeVM.QueryRange
Warden · `internal/console/console_test.go:48` · go
- Libraries: sync, time

## fakeJournal.List
Warden · `internal/console/console_test.go:57` · go
- Tests: `TestAppendListByRefAndCounts`?? (internal/journal/journal_test.go:24), `TestAppendRejectsWhatJSONCannotEncode`?? (internal/journal/journal_test.go:142), `TestConsoleUserComesFromVerifiedJWT`?? (internal/server/console_test.go:192), `TestDailyCap`?? (internal/fixer/fixer_test.go:287), `TestFixerErrorStillJournalsAndNotifies`?? (internal/server/server_test.go:235), `TestJournalIsAppendOnly`?? (internal/journal/journal_test.go:79), `TestListLimitIsBounded`?? (internal/journal/journal_test.go:62), `TestPollOutcomes`?? (internal/fixer/fixer_test.go:326), `TestReopenKeepsEvents`?? (internal/journal/journal_test.go:108)

## ts
Warden · `internal/console/console_test.go:61` · go
- Called by: `Console.journalEntries` (registers) (internal/console/console.go:238)
- Tests: `TestTimeline` (internal/console/console_test.go:86)
- Libraries: time

## TestValidNamespace
Warden · `internal/console/console_test.go:63` · go
- Calls: `Console.Blast` (internal/console/console.go:426), `Console.Timeline` (internal/console/console.go:118), `Console.Traffic` (internal/console/console.go:354), `ValidNamespace` (internal/console/console.go:80)
- Libraries: context, strings, testing

## TestTimeline
Warden · `internal/console/console_test.go:86` · go
- Calls: `Console.Timeline` (internal/console/console.go:118), `ts`
- Libraries: context, encoding, strings, testing

## TestTimelineSourceFailsAlone
Warden · `internal/console/console_test.go:153` · go
- Calls: `Console.Timeline` (internal/console/console.go:118)
- Libraries: context, testing

## TestTraffic
Warden · `internal/console/console_test.go:164` · go
- Calls: `Console.Traffic` (internal/console/console.go:354)
- Libraries: context, strings, testing

## TestBlast
Warden · `internal/console/console_test.go:187` · go
- Calls: `Console.Blast` (internal/console/console.go:426)
- Libraries: context, testing

## TestConsoleHasChangeAndCheckCards
Warden · `internal/console/console_test.go:220` · go
- Libraries: strings, testing

## TestConsoleHasSuggestedFixCard
Warden · `internal/console/console_test.go:234` · go
- Libraries: strings, testing

## TestConsoleFixCardHasOutcomeWords
Warden · `internal/console/console_test.go:247` · go
- Libraries: strings, testing
