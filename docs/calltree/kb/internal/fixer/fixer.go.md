---
generated_by: calltree
---
# Warden · internal/fixer/fixer.go

## Fixer.now
Warden · `internal/fixer/fixer.go:118` · go
- Called by: `Fixer.Handle` (internal/fixer/fixer.go:179), `Fixer.Poll` (internal/fixer/fixer.go:440), `Fixer.load` (internal/fixer/fixer.go:143), `Fixer.one` (internal/fixer/fixer.go:190), `Fixer.skip` (internal/fixer/fixer.go:345)
- Libraries: time

## list
Warden · `internal/fixer/fixer.go:125` · go
- Guessed: `Journal.List`? (internal/journal/journal.go:101)
- Libraries: encoding

## Fixer.load
Warden · `internal/fixer/fixer.go:143` · go
- Called by: `Fixer.Poll` (internal/fixer/fixer.go:440), `Fixer.one` (internal/fixer/fixer.go:190)
- Calls: `Fixer.now`
- Libraries: time

## Fixer.Handle
Warden · `internal/fixer/fixer.go:179` · go
- Called by: `Server.investigate`? (internal/server/server.go:249)
- Calls: `Fixer.now`, `Fixer.one`, `String` (internal/redact/redact.go:22), `Truncate` (internal/redact/redact.go:34)
- Guessed: `Journal.Append`? (internal/journal/journal.go:74)
- Tests: `TestDemoGitHubOpensPRs` (internal/demo/demo_test.go:107), `TestOnePreApprovedPerWorkload`?? (internal/fixer/fixer_test.go:473), `handle` (internal/fixer/fixer_test.go:142)

## Fixer.one
Warden · `internal/fixer/fixer.go:190` · go
- Called by: `Fixer.Handle` (internal/fixer/fixer.go:179)
- Calls: `Edit` (internal/fix/manifest.go:106), `Fixer.link`, `Fixer.load`, `Fixer.manifest`, `Fixer.now`, `Fixer.open`, `Fixer.skip`, `FormatMi` (internal/fix/quantity.go:50), `ParseMi` (internal/fix/quantity.go:22), `ParseRules` (internal/fix/rules.go:31), `Proposal.Key` (internal/fix/fix.go:48), `Rules.Match` (internal/fix/rules.go:52), `openPreApproved`, `recentRuleMerge`
- Guessed: `Journal.Append`? (internal/journal/journal.go:74), `Rule.CeilingMi`? (internal/fix/rules.go:65)
- Ambiguous: `internal/demo/github.go::GitHub.Comment`??, `internal/demo/github.go::GitHub.File`??, `internal/gh/gh.go::Client.Comment`??, `internal/gh/gh.go::Client.File`??
- Libraries: fmt, strconv, strings, sync

## openPreApproved
Warden · `internal/fixer/fixer.go:320` · go
- Called by: `Fixer.one` (internal/fixer/fixer.go:190)

## recentRuleMerge
Warden · `internal/fixer/fixer.go:329` · go
- Called by: `Fixer.one` (internal/fixer/fixer.go:190)
- Libraries: time

## Fixer.skip
Warden · `internal/fixer/fixer.go:345` · go
- Called by: `Fixer.one` (internal/fixer/fixer.go:190)
- Calls: `Fixer.now`, `Proposal.Key` (internal/fix/fix.go:48)
- Guessed: `Journal.Append`? (internal/journal/journal.go:74)

## Fixer.link
Warden · `internal/fixer/fixer.go:349` · go
- Called by: `Fixer.body` (internal/fixer/fixer.go:415), `Fixer.one` (internal/fixer/fixer.go:190)

## Fixer.manifest
Warden · `internal/fixer/fixer.go:358` · go
- Called by: `Fixer.one` (internal/fixer/fixer.go:190)
- Calls: `Locate` (internal/fix/manifest.go:77)
- Ambiguous: `internal/demo/github.go::GitHub.File`??, `internal/demo/github.go::GitHub.Tree`??, `internal/gh/gh.go::Client.File`??, `internal/gh/gh.go::Client.Tree`??
- Libraries: strings

## Fixer.open
Warden · `internal/fixer/fixer.go:389` · go
- Called by: `Fixer.one` (internal/fixer/fixer.go:190)
- Calls: `Fixer.body`, `Truncate` (internal/redact/redact.go:34)
- Ambiguous: `internal/demo/github.go::GitHub.AddLabels`??, `internal/demo/github.go::GitHub.CreateBranch`??, `internal/demo/github.go::GitHub.OpenPR`??, `internal/demo/github.go::GitHub.PutFile`??, `internal/demo/github.go::GitHub.Ref`??, `internal/gh/gh.go::Client.AddLabels`??, `internal/gh/gh.go::Client.CreateBranch`??, `internal/gh/gh.go::Client.OpenPR`??, `internal/gh/gh.go::Client.PutFile`??, `internal/gh/gh.go::Client.Ref`??
- Libraries: fmt

## Fixer.body
Warden · `internal/fixer/fixer.go:415` · go
- Called by: `Fixer.open` (internal/fixer/fixer.go:389)
- Calls: `Fixer.link`, `String` (internal/redact/redact.go:22), `Truncate` (internal/redact/redact.go:34)
- Libraries: fmt, strings

## Fixer.Poll
Warden · `internal/fixer/fixer.go:440` · go
- Called by: `Server.Start`? (internal/server/server.go:155)
- Calls: `Fixer.load`, `Fixer.now`
- Guessed: `Journal.Append`? (internal/journal/journal.go:74)
- Ambiguous: `internal/demo/github.go::GitHub.PR`??, `internal/gh/gh.go::Client.PR`??
- Tests: `TestPollOutcomes`?? (internal/fixer/fixer_test.go:326), `setOutcome` (internal/fixer/fixer_test.go:252)
- Libraries: slices, time
