---
generated_by: calltree
---
# Warden · internal/fixer/fixer_test.go

## newGH
Warden · `internal/fixer/fixer_test.go:45` · go
- Tests: `TestBadRulesFailClosed` (internal/fixer/fixer_test.go:304), `TestClosedBlocks7Days` (internal/fixer/fixer_test.go:257), `TestDailyCap` (internal/fixer/fixer_test.go:287), `TestDedupStormCommentsHourly` (internal/fixer/fixer_test.go:232), `TestFailedAttemptsCountTowardCap` (internal/fixer/fixer_test.go:381), `TestGitHubErrorFailsSoft` (internal/fixer/fixer_test.go:313), `TestJournalOnlyWhenDisabled` (internal/fixer/fixer_test.go:154), `TestLabelFailureStillTracksPR` (internal/fixer/fixer_test.go:362), `TestOnePreApprovedPerWorkload` (internal/fixer/fixer_test.go:473), `TestOpensOnePR` (internal/fixer/fixer_test.go:168), `TestPollOutcomes` (internal/fixer/fixer_test.go:326), `TestPreApprovedLabel` (internal/fixer/fixer_test.go:214), `TestPreApprovedMergedByAnyoneCountsForGap` (internal/fixer/fixer_test.go:402), `TestPreApprovedOncePerDayAndAlertBack` (internal/fixer/fixer_test.go:272), `TestRuleCeilingLowersTheRaise` (internal/fixer/fixer_test.go:223), `TestTextOnlyWhenNoManifest` (internal/fixer/fixer_test.go:191), `TestUnreadableJournalFailsClosed` (internal/fixer/fixer_test.go:448), `TestUnrecordedPRHaltsFixer` (internal/fixer/fixer_test.go:458), `TestUnsafeNameTextOnly` (internal/fixer/fixer_test.go:204)

## fakeGH.rec
Warden · `internal/fixer/fixer_test.go:54` · go
- Tests: `fakeGH.AddLabels` (internal/fixer/fixer_test.go:96), `fakeGH.Comment` (internal/fixer/fixer_test.go:104), `fakeGH.CreateBranch` (internal/fixer/fixer_test.go:76), `fakeGH.File` (internal/fixer/fixer_test.go:64), `fakeGH.OpenPR` (internal/fixer/fixer_test.go:91), `fakeGH.PR` (internal/fixer/fixer_test.go:105), `fakeGH.PutFile` (internal/fixer/fixer_test.go:81), `fakeGH.Ref` (internal/fixer/fixer_test.go:72), `fakeGH.Tree` (internal/fixer/fixer_test.go:56)
- Libraries: sync

## fakeGH.Tree
Warden · `internal/fixer/fixer_test.go:56` · go
- Calls: `fakeGH.rec`
- Tests: `TestCalls`?? (internal/gh/gh_test.go:33), `TestRefusedBeforeTheNetwork`?? (internal/gh/gh_test.go:107)

## fakeGH.File
Warden · `internal/fixer/fixer_test.go:64` · go
- Calls: `fakeGH.rec`
- Tests: `TestCalls`?? (internal/gh/gh_test.go:33), `TestErrorsNeverCarryTheToken`?? (internal/gh/gh_test.go:95), `TestRefusedBeforeTheNetwork`?? (internal/gh/gh_test.go:107)
- Libraries: errors

## fakeGH.Ref
Warden · `internal/fixer/fixer_test.go:72` · go
- Calls: `fakeGH.rec`
- Tests: `TestCalls`?? (internal/gh/gh_test.go:33), `TestErrorsNeverCarryTheToken`?? (internal/gh/gh_test.go:95)

## fakeGH.CreateBranch
Warden · `internal/fixer/fixer_test.go:76` · go
- Calls: `fakeGH.rec`
- Tests: `TestCalls`?? (internal/gh/gh_test.go:33)

## fakeGH.PutFile
Warden · `internal/fixer/fixer_test.go:81` · go
- Calls: `fakeGH.rec`
- Tests: `TestCalls`?? (internal/gh/gh_test.go:33)
- Libraries: errors, strings

## fakeGH.OpenPR
Warden · `internal/fixer/fixer_test.go:91` · go
- Calls: `fakeGH.rec`, `itoa`
- Tests: `TestCalls`?? (internal/gh/gh_test.go:33)

## fakeGH.AddLabels
Warden · `internal/fixer/fixer_test.go:96` · go
- Calls: `fakeGH.rec`
- Tests: `TestCalls`?? (internal/gh/gh_test.go:33)
- Libraries: strings

## fakeGH.Comment
Warden · `internal/fixer/fixer_test.go:104` · go
- Calls: `fakeGH.rec`
- Tests: `TestCalls`?? (internal/gh/gh_test.go:33)

## fakeGH.PR
Warden · `internal/fixer/fixer_test.go:105` · go
- Calls: `fakeGH.rec`
- Tests: `TestCalls`?? (internal/gh/gh_test.go:33)

## itoa
Warden · `internal/fixer/fixer_test.go:110` · go
- Tests: `fakeGH.OpenPR` (internal/fixer/fixer_test.go:91)
- Libraries: strconv

## fakeGH.count
Warden · `internal/fixer/fixer_test.go:112` · go
- Tests: `TestBuildSummary`?? (internal/server/summary_test.go:52), `TestDailyCap`?? (internal/server/server_test.go:158), `TestDedupStormCommentsHourly`?? (internal/fixer/fixer_test.go:232), `TestDigestHasButtons`?? (internal/server/summary_test.go:90), `TestDisabledJournalsAndDoesNothing`?? (internal/server/server_test.go:145), `TestEachFiringIsInvestigatedOnce`?? (internal/server/server_test.go:118), `TestOpensOnePR`?? (internal/fixer/fixer_test.go:168), `TestPreApprovedLabel`?? (internal/fixer/fixer_test.go:214), `TestSameNamespaceIsGrouped`?? (internal/server/server_test.go:178), `TestStormIsOneNotice`?? (internal/server/server_test.go:193), `TestTextOnlyWhenNoManifest`?? (internal/fixer/fixer_test.go:191)
- Libraries: strings

## clock.now
Warden · `internal/fixer/fixer_test.go:124` · go

## setup
Warden · `internal/fixer/fixer_test.go:126` · go
- Calls: `Open` (internal/journal/journal.go:72)
- Tests: `TestBadRulesFailClosed` (internal/fixer/fixer_test.go:304), `TestClosedBlocks7Days` (internal/fixer/fixer_test.go:257), `TestDailyCap` (internal/fixer/fixer_test.go:287), `TestDedupStormCommentsHourly` (internal/fixer/fixer_test.go:232), `TestFailedAttemptsCountTowardCap` (internal/fixer/fixer_test.go:381), `TestGitHubErrorFailsSoft` (internal/fixer/fixer_test.go:313), `TestJournalOnlyWhenDisabled` (internal/fixer/fixer_test.go:154), `TestLabelFailureStillTracksPR` (internal/fixer/fixer_test.go:362), `TestOnePreApprovedPerWorkload` (internal/fixer/fixer_test.go:473), `TestOpensOnePR` (internal/fixer/fixer_test.go:168), `TestPollOutcomes` (internal/fixer/fixer_test.go:326), `TestPreApprovedLabel` (internal/fixer/fixer_test.go:214), `TestPreApprovedMergedByAnyoneCountsForGap` (internal/fixer/fixer_test.go:402), `TestPreApprovedOncePerDayAndAlertBack` (internal/fixer/fixer_test.go:272), `TestRuleCeilingLowersTheRaise` (internal/fixer/fixer_test.go:223), `TestTextOnlyWhenNoManifest` (internal/fixer/fixer_test.go:191), `TestUnreadableJournalFailsClosed` (internal/fixer/fixer_test.go:448), `TestUnrecordedPRHaltsFixer` (internal/fixer/fixer_test.go:458), `TestUnsafeNameTextOnly` (internal/fixer/fixer_test.go:204)
- Libraries: context, path, testing, time

## mem
Warden · `internal/fixer/fixer_test.go:138` · go
- Tests: `TestBadRulesFailClosed` (internal/fixer/fixer_test.go:304), `TestClosedBlocks7Days` (internal/fixer/fixer_test.go:257), `TestDailyCap` (internal/fixer/fixer_test.go:287), `TestDedupStormCommentsHourly` (internal/fixer/fixer_test.go:232), `TestFailedAttemptsCountTowardCap` (internal/fixer/fixer_test.go:381), `TestGitHubErrorFailsSoft` (internal/fixer/fixer_test.go:313), `TestJournalOnlyWhenDisabled` (internal/fixer/fixer_test.go:154), `TestLabelFailureStillTracksPR` (internal/fixer/fixer_test.go:362), `TestOnePreApprovedPerWorkload` (internal/fixer/fixer_test.go:473), `TestOpensOnePR` (internal/fixer/fixer_test.go:168), `TestPollOutcomes` (internal/fixer/fixer_test.go:326), `TestPreApprovedLabel` (internal/fixer/fixer_test.go:214), `TestPreApprovedMergedByAnyoneCountsForGap` (internal/fixer/fixer_test.go:402), `TestPreApprovedOncePerDayAndAlertBack` (internal/fixer/fixer_test.go:272), `TestRuleCeilingLowersTheRaise` (internal/fixer/fixer_test.go:223), `TestTextOnlyWhenNoManifest` (internal/fixer/fixer_test.go:191), `TestUnreadableJournalFailsClosed` (internal/fixer/fixer_test.go:448), `TestUnrecordedPRHaltsFixer` (internal/fixer/fixer_test.go:458), `TestUnsafeNameTextOnly` (internal/fixer/fixer_test.go:204)

## handle
Warden · `internal/fixer/fixer_test.go:142` · go
- Calls: `Fixer.Handle` (internal/fixer/fixer.go:179)
- Tests: `TestBadRulesFailClosed` (internal/fixer/fixer_test.go:304), `TestClosedBlocks7Days` (internal/fixer/fixer_test.go:257), `TestDailyCap` (internal/fixer/fixer_test.go:287), `TestDedupStormCommentsHourly` (internal/fixer/fixer_test.go:232), `TestFailedAttemptsCountTowardCap` (internal/fixer/fixer_test.go:381), `TestGitHubErrorFailsSoft` (internal/fixer/fixer_test.go:313), `TestJournalOnlyWhenDisabled` (internal/fixer/fixer_test.go:154), `TestLabelFailureStillTracksPR` (internal/fixer/fixer_test.go:362), `TestOpensOnePR` (internal/fixer/fixer_test.go:168), `TestPollOutcomes` (internal/fixer/fixer_test.go:326), `TestPreApprovedLabel` (internal/fixer/fixer_test.go:214), `TestPreApprovedMergedByAnyoneCountsForGap` (internal/fixer/fixer_test.go:402), `TestPreApprovedOncePerDayAndAlertBack` (internal/fixer/fixer_test.go:272), `TestRuleCeilingLowersTheRaise` (internal/fixer/fixer_test.go:223), `TestTextOnlyWhenNoManifest` (internal/fixer/fixer_test.go:191), `TestUnreadableJournalFailsClosed` (internal/fixer/fixer_test.go:448), `TestUnrecordedPRHaltsFixer` (internal/fixer/fixer_test.go:458), `TestUnsafeNameTextOnly` (internal/fixer/fixer_test.go:204)
- Libraries: context

## kinds
Warden · `internal/fixer/fixer_test.go:146` · go
- Calls: `Journal.List` (internal/journal/journal.go:118)
- Tests: `TestDedupStormCommentsHourly` (internal/fixer/fixer_test.go:232), `TestGitHubErrorFailsSoft` (internal/fixer/fixer_test.go:313), `TestJournalOnlyWhenDisabled` (internal/fixer/fixer_test.go:154), `TestLabelFailureStillTracksPR` (internal/fixer/fixer_test.go:362), `TestOpensOnePR` (internal/fixer/fixer_test.go:168), `TestPollOutcomes` (internal/fixer/fixer_test.go:326)
- Libraries: context, testing

## TestJournalOnlyWhenDisabled
Warden · `internal/fixer/fixer_test.go:154` · go
- Calls: `handle`, `kinds`, `mem`, `newGH`, `setup`
- Libraries: testing

## TestOpensOnePR
Warden · `internal/fixer/fixer_test.go:168` · go
- Calls: `handle`, `kinds`, `mem`, `newGH`, `setup`
- Ambiguous: `internal/fixer/fixer_test.go::fakeGH.count`??, `internal/server/server_test.go::fakeNotify.count`??
- Libraries: strings, testing

## TestTextOnlyWhenNoManifest
Warden · `internal/fixer/fixer_test.go:191` · go
- Calls: `handle`, `mem`, `newGH`, `setup`
- Ambiguous: `internal/fixer/fixer_test.go::fakeGH.count`??, `internal/server/server_test.go::fakeNotify.count`??
- Libraries: testing

## TestUnsafeNameTextOnly
Warden · `internal/fixer/fixer_test.go:204` · go
- Calls: `handle`, `mem`, `newGH`, `setup`
- Libraries: testing

## TestPreApprovedLabel
Warden · `internal/fixer/fixer_test.go:214` · go
- Calls: `handle`, `mem`, `newGH`, `setup`
- Ambiguous: `internal/fixer/fixer_test.go::fakeGH.count`??, `internal/server/server_test.go::fakeNotify.count`??
- Libraries: testing

## TestRuleCeilingLowersTheRaise
Warden · `internal/fixer/fixer_test.go:223` · go
- Calls: `handle`, `mem`, `newGH`, `setup`
- Libraries: strings, testing

## TestDedupStormCommentsHourly
Warden · `internal/fixer/fixer_test.go:232` · go
- Calls: `handle`, `kinds`, `mem`, `newGH`, `setup`
- Ambiguous: `internal/fixer/fixer_test.go::fakeGH.count`??, `internal/server/server_test.go::fakeNotify.count`??
- Libraries: testing

## setOutcome
Warden · `internal/fixer/fixer_test.go:252` · go
- Calls: `Fixer.Poll` (internal/fixer/fixer.go:440)
- Tests: `TestClosedBlocks7Days` (internal/fixer/fixer_test.go:257), `TestPollOutcomes` (internal/fixer/fixer_test.go:326), `TestPreApprovedMergedByAnyoneCountsForGap` (internal/fixer/fixer_test.go:402), `TestPreApprovedOncePerDayAndAlertBack` (internal/fixer/fixer_test.go:272)
- Libraries: context

## TestClosedBlocks7Days
Warden · `internal/fixer/fixer_test.go:257` · go
- Calls: `handle`, `mem`, `newGH`, `setOutcome`, `setup`
- Libraries: testing

## TestPreApprovedOncePerDayAndAlertBack
Warden · `internal/fixer/fixer_test.go:272` · go
- Calls: `handle`, `mem`, `newGH`, `setOutcome`, `setup`
- Libraries: strings, testing

## TestDailyCap
Warden · `internal/fixer/fixer_test.go:287` · go
- Calls: `handle`, `mem`, `newGH`, `setup`
- Ambiguous: `internal/console/console_test.go::fakeJournal.List`??, `internal/fixer/fixer_test.go::flakyJournal.List`??, `internal/journal/journal.go::Journal.List`??
- Libraries: context, strings, testing

## TestBadRulesFailClosed
Warden · `internal/fixer/fixer_test.go:304` · go
- Calls: `handle`, `mem`, `newGH`, `setup`
- Libraries: strings, testing

## TestGitHubErrorFailsSoft
Warden · `internal/fixer/fixer_test.go:313` · go
- Calls: `handle`, `kinds`, `mem`, `newGH`, `setup`
- Libraries: errors, strings, testing

## TestPollOutcomes
Warden · `internal/fixer/fixer_test.go:326` · go
- Calls: `handle`, `kinds`, `mem`, `newGH`, `setOutcome`, `setup`
- Ambiguous: `internal/console/console_test.go::fakeJournal.List`??, `internal/fixer/fixer.go::Fixer.Poll`??, `internal/fixer/fixer_test.go::flakyJournal.List`??, `internal/journal/journal.go::Journal.List`??, `internal/server/server_test.go::failingFixer.Poll`??
- Libraries: context, strings, testing

## TestLabelFailureStillTracksPR
Warden · `internal/fixer/fixer_test.go:362` · go
- Calls: `handle`, `kinds`, `mem`, `newGH`, `setup`
- Libraries: errors, strings, testing

## TestFailedAttemptsCountTowardCap
Warden · `internal/fixer/fixer_test.go:381` · go
- Calls: `handle`, `mem`, `newGH`, `setup`
- Libraries: errors, strings, testing

## TestPreApprovedMergedByAnyoneCountsForGap
Warden · `internal/fixer/fixer_test.go:402` · go
- Calls: `handle`, `mem`, `newGH`, `setOutcome`, `setup`
- Libraries: strings, testing

## flakyJournal.Append
Warden · `internal/fixer/fixer_test.go:423` · go
- Calls: `Journal.Append` (internal/journal/journal.go:91)
- Tests: `TestAppendListByRefAndCounts`?? (internal/journal/journal_test.go:24), `TestAppendRejectsWhatJSONCannotEncode`?? (internal/journal/journal_test.go:142), `TestConsoleSetup`?? (internal/server/setup_test.go:20), `TestInvestigationShowsFixOutcome`?? (internal/server/console_test.go:293), `TestJournalIsAppendOnly`?? (internal/journal/journal_test.go:79), `TestListLimitIsBounded`?? (internal/journal/journal_test.go:62), `TestReopenKeepsEvents`?? (internal/journal/journal_test.go:108), `TestSnapshotFileCopiesALiveJournal`?? (internal/journal/snapshot_test.go:10), `liveJournal`?? (internal/journal/rotate_test.go:11)
- Libraries: errors

## flakyJournal.List
Warden · `internal/fixer/fixer_test.go:430` · go
- Calls: `Journal.List` (internal/journal/journal.go:118)
- Tests: `TestAppendListByRefAndCounts`?? (internal/journal/journal_test.go:24), `TestAppendRejectsWhatJSONCannotEncode`?? (internal/journal/journal_test.go:142), `TestConsoleUserComesFromVerifiedJWT`?? (internal/server/console_test.go:192), `TestDailyCap`?? (internal/fixer/fixer_test.go:287), `TestFixerErrorStillJournalsAndNotifies`?? (internal/server/server_test.go:235), `TestJournalIsAppendOnly`?? (internal/journal/journal_test.go:79), `TestListLimitIsBounded`?? (internal/journal/journal_test.go:62), `TestPollOutcomes`?? (internal/fixer/fixer_test.go:326), `TestReopenKeepsEvents`?? (internal/journal/journal_test.go:108)
- Libraries: errors

## writes
Warden · `internal/fixer/fixer_test.go:437` · go
- Tests: `TestUnreadableJournalFailsClosed` (internal/fixer/fixer_test.go:448), `TestUnrecordedPRHaltsFixer` (internal/fixer/fixer_test.go:458)
- Libraries: strings

## TestUnreadableJournalFailsClosed
Warden · `internal/fixer/fixer_test.go:448` · go
- Calls: `handle`, `mem`, `newGH`, `setup`, `writes`
- Libraries: testing

## TestUnrecordedPRHaltsFixer
Warden · `internal/fixer/fixer_test.go:458` · go
- Calls: `handle`, `mem`, `newGH`, `setup`, `writes`
- Libraries: strings, testing

## TestOnePreApprovedPerWorkload
Warden · `internal/fixer/fixer_test.go:473` · go
- Calls: `imageIn`, `mem`, `newGH`, `setup`
- Ambiguous: `internal/fixer/fixer.go::Fixer.Handle`??, `internal/server/server_test.go::failingFixer.Handle`??
- Libraries: context, strings, testing

## imageIn
Warden · `internal/fixer/fixer_test.go:485` · go
- Tests: `TestOnePreApprovedPerWorkload` (internal/fixer/fixer_test.go:473)
- Libraries: strings
