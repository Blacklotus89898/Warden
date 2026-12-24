---
generated_by: calltree
---
# Warden · internal/gh/gh_test.go

## server
Warden · `internal/gh/gh_test.go:18` · go
- Tests: `TestCalls` (internal/gh/gh_test.go:33), `TestErrorsNeverCarryTheToken` (internal/gh/gh_test.go:95), `TestRefusedBeforeTheNetwork` (internal/gh/gh_test.go:107)
- Libraries: io, net, testing

## TestCalls
Warden · `internal/gh/gh_test.go:33` · go
- Calls: `server`
- Ambiguous: `internal/demo/github.go::GitHub.AddLabels`??, `internal/demo/github.go::GitHub.Comment`??, `internal/demo/github.go::GitHub.CreateBranch`??, `internal/demo/github.go::GitHub.File`??, `internal/demo/github.go::GitHub.OpenPR`??, `internal/demo/github.go::GitHub.PR`??, `internal/demo/github.go::GitHub.PutFile`??, `internal/demo/github.go::GitHub.Ref`??, `internal/demo/github.go::GitHub.Tree`??, `internal/fixer/fixer_test.go::fakeGH.AddLabels`??, `internal/fixer/fixer_test.go::fakeGH.Comment`??, `internal/fixer/fixer_test.go::fakeGH.CreateBranch`??, `internal/fixer/fixer_test.go::fakeGH.File`??, `internal/fixer/fixer_test.go::fakeGH.OpenPR`??, `internal/fixer/fixer_test.go::fakeGH.PR`??, `internal/fixer/fixer_test.go::fakeGH.PutFile`??, `internal/fixer/fixer_test.go::fakeGH.Ref`??, `internal/fixer/fixer_test.go::fakeGH.Tree`??, `internal/gh/gh.go::Client.AddLabels`??, `internal/gh/gh.go::Client.Comment`??, `internal/gh/gh.go::Client.CreateBranch`??, `internal/gh/gh.go::Client.File`??, `internal/gh/gh.go::Client.OpenPR`??, `internal/gh/gh.go::Client.PR`??, `internal/gh/gh.go::Client.PutFile`??, `internal/gh/gh.go::Client.Ref`??, `internal/gh/gh.go::Client.Tree`??
- Libraries: context, encoding, testing

## TestErrorsNeverCarryTheToken
Warden · `internal/gh/gh_test.go:95` · go
- Calls: `server`
- Ambiguous: `internal/demo/github.go::GitHub.File`??, `internal/demo/github.go::GitHub.Ref`??, `internal/fixer/fixer_test.go::fakeGH.File`??, `internal/fixer/fixer_test.go::fakeGH.Ref`??, `internal/gh/gh.go::Client.File`??, `internal/gh/gh.go::Client.Ref`??
- Libraries: context, strings, testing

## TestRefusedBeforeTheNetwork
Warden · `internal/gh/gh_test.go:107` · go
- Calls: `server`
- Ambiguous: `internal/demo/github.go::GitHub.File`??, `internal/demo/github.go::GitHub.Tree`??, `internal/fixer/fixer_test.go::fakeGH.File`??, `internal/fixer/fixer_test.go::fakeGH.Tree`??, `internal/gh/gh.go::Client.File`??, `internal/gh/gh.go::Client.Tree`??
- Libraries: context, testing
