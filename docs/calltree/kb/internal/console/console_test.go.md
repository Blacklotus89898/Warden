---
generated_by: calltree
---
# Warden · internal/console/console_test.go

## fakeKube.GetJSON
Warden · `internal/console/console_test.go:21` · go
- Libraries: encoding, errors

## fakeVM.Query
Warden · `internal/console/console_test.go:36` · go
- Libraries: errors, strings

## fakeVM.QueryRange
Warden · `internal/console/console_test.go:48` · go

## fakeJournal.List
Warden · `internal/console/console_test.go:57` · go
- Tests: `TestAppendListByRefAndCounts`?? (internal/journal/journal_test.go:24), `TestAppendRejectsWhatJSONCannotEncode`?? (internal/journal/journal_test.go:142), `TestConsoleUserComesFromVerifiedJWT`?? (internal/server/console_test.go:189), `TestJournalIsAppendOnly`?? (internal/journal/journal_test.go:79), `TestListLimitIsBounded`?? (internal/journal/journal_test.go:62), `TestReopenKeepsEvents`?? (internal/journal/journal_test.go:108), `kindCount`?? (internal/server/server_test.go:109)

## ts
Warden · `internal/console/console_test.go:61` · go
- Tests: `TestTimeline` (internal/console/console_test.go:86)

## TestValidNamespace
Warden · `internal/console/console_test.go:63` · go
- Calls: `ValidNamespace` (internal/console/console.go:79)
- Guessed: `Console.Blast`? (internal/console/console.go:423), `Console.Timeline`? (internal/console/console.go:117), `Console.Traffic`? (internal/console/console.go:351)
- Libraries: context, strings

## TestTimeline
Warden · `internal/console/console_test.go:86` · go
- Calls: `ts`
- Guessed: `Console.Timeline`? (internal/console/console.go:117)
- Libraries: context, encoding, strings

## TestTimelineSourceFailsAlone
Warden · `internal/console/console_test.go:153` · go
- Guessed: `Console.Timeline`? (internal/console/console.go:117)
- Libraries: context

## TestTraffic
Warden · `internal/console/console_test.go:164` · go
- Guessed: `Console.Traffic`? (internal/console/console.go:351)
- Libraries: context, strings

## TestBlast
Warden · `internal/console/console_test.go:187` · go
- Guessed: `Console.Blast`? (internal/console/console.go:423)
- Libraries: context
