---
generated_by: calltree
---
# Warden · internal/journal/journal_test.go

## open
Warden · `internal/journal/journal_test.go:14` · go
- Calls: `Open` (internal/journal/journal.go:55)
- Tests: `TestAppendListByRefAndCounts` (internal/journal/journal_test.go:24), `TestAppendRejectsWhatJSONCannotEncode` (internal/journal/journal_test.go:142), `TestClaimOnce` (internal/journal/journal_test.go:95), `TestJournalIsAppendOnly` (internal/journal/journal_test.go:79), `TestListLimitIsBounded` (internal/journal/journal_test.go:62)
- Libraries: path, testing

## TestAppendListByRefAndCounts
Warden · `internal/journal/journal_test.go:24` · go
- Calls: `open`
- Guessed: `Journal.ByRef`? (internal/journal/journal.go:116), `Journal.CountSince`? (internal/journal/journal.go:121), `Journal.Counts`? (internal/journal/journal.go:129)
- Ambiguous: `internal/console/console_test.go::fakeJournal.List`??, `internal/fixer/fixer_test.go::flakyJournal.Append`??, `internal/fixer/fixer_test.go::flakyJournal.List`??, `internal/journal/journal.go::Journal.Append`??, `internal/journal/journal.go::Journal.List`??
- Libraries: testing, time

## TestListLimitIsBounded
Warden · `internal/journal/journal_test.go:62` · go
- Calls: `open`
- Ambiguous: `internal/console/console_test.go::fakeJournal.List`??, `internal/fixer/fixer_test.go::flakyJournal.Append`??, `internal/fixer/fixer_test.go::flakyJournal.List`??, `internal/journal/journal.go::Journal.Append`??, `internal/journal/journal.go::Journal.List`??
- Libraries: testing

## TestJournalIsAppendOnly
Warden · `internal/journal/journal_test.go:79` · go
- Calls: `open`
- Ambiguous: `internal/console/console_test.go::fakeJournal.List`??, `internal/fixer/fixer_test.go::flakyJournal.Append`??, `internal/fixer/fixer_test.go::flakyJournal.List`??, `internal/journal/journal.go::Journal.Append`??, `internal/journal/journal.go::Journal.List`??
- Libraries: strings, testing

## TestClaimOnce
Warden · `internal/journal/journal_test.go:95` · go
- Calls: `open`
- Guessed: `Journal.Claim`? (internal/journal/journal.go:92)
- Libraries: errors, testing

## TestReopenKeepsEvents
Warden · `internal/journal/journal_test.go:108` · go
- Calls: `Open` (internal/journal/journal.go:55), `open2`
- Guessed: `Journal.Claim`? (internal/journal/journal.go:92)
- Ambiguous: `internal/console/console_test.go::fakeJournal.List`??, `internal/fixer/fixer_test.go::flakyJournal.Append`??, `internal/fixer/fixer_test.go::flakyJournal.List`??, `internal/journal/journal.go::Journal.Append`??, `internal/journal/journal.go::Journal.List`??
- Libraries: errors, path, testing

## open2
Warden · `internal/journal/journal_test.go:132` · go
- Calls: `Open` (internal/journal/journal.go:55)
- Tests: `TestReopenKeepsEvents` (internal/journal/journal_test.go:108)
- Libraries: testing

## TestAppendRejectsWhatJSONCannotEncode
Warden · `internal/journal/journal_test.go:142` · go
- Calls: `open`
- Ambiguous: `internal/console/console_test.go::fakeJournal.List`??, `internal/fixer/fixer_test.go::flakyJournal.Append`??, `internal/fixer/fixer_test.go::flakyJournal.List`??, `internal/journal/journal.go::Journal.Append`??, `internal/journal/journal.go::Journal.List`??
- Libraries: testing

## TestOpenFailsOnABadPath
Warden · `internal/journal/journal_test.go:152` · go
- Calls: `Open` (internal/journal/journal.go:55)
- Libraries: path, testing
