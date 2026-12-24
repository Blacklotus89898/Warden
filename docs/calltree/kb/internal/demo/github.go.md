---
generated_by: calltree
---
# Warden · internal/demo/github.go

## GitHub.Tree
Warden · `internal/demo/github.go:45` · go
- Called by: `Fixer.manifest`?? (internal/fixer/fixer.go:358)
- Tests: `TestCalls`?? (internal/gh/gh_test.go:33), `TestRefusedBeforeTheNetwork`?? (internal/gh/gh_test.go:107)

## GitHub.File
Warden · `internal/demo/github.go:49` · go
- Called by: `Fixer.manifest`?? (internal/fixer/fixer.go:358), `Fixer.one`?? (internal/fixer/fixer.go:190)
- Tests: `TestCalls`?? (internal/gh/gh_test.go:33), `TestErrorsNeverCarryTheToken`?? (internal/gh/gh_test.go:95), `TestRefusedBeforeTheNetwork`?? (internal/gh/gh_test.go:107)
- Libraries: fmt

## GitHub.Ref
Warden · `internal/demo/github.go:59` · go
- Called by: `Fixer.open`?? (internal/fixer/fixer.go:389)
- Tests: `TestCalls`?? (internal/gh/gh_test.go:33), `TestErrorsNeverCarryTheToken`?? (internal/gh/gh_test.go:95)

## GitHub.CreateBranch
Warden · `internal/demo/github.go:60` · go
- Called by: `Fixer.open`?? (internal/fixer/fixer.go:389)
- Tests: `TestCalls`?? (internal/gh/gh_test.go:33)
- Libraries: fmt, strings

## GitHub.PutFile
Warden · `internal/demo/github.go:66` · go
- Called by: `Fixer.open`?? (internal/fixer/fixer.go:389)
- Tests: `TestCalls`?? (internal/gh/gh_test.go:33)

## GitHub.OpenPR
Warden · `internal/demo/github.go:68` · go
- Called by: `Fixer.open`?? (internal/fixer/fixer.go:389)
- Tests: `TestCalls`?? (internal/gh/gh_test.go:33)
- Libraries: fmt, sync

## GitHub.AddLabels
Warden · `internal/demo/github.go:76` · go
- Called by: `Fixer.open`?? (internal/fixer/fixer.go:389)
- Tests: `TestCalls`?? (internal/gh/gh_test.go:33)

## GitHub.Comment
Warden · `internal/demo/github.go:77` · go
- Called by: `Fixer.one`?? (internal/fixer/fixer.go:190)
- Tests: `TestCalls`?? (internal/gh/gh_test.go:33)

## GitHub.PR
Warden · `internal/demo/github.go:78` · go
- Called by: `Fixer.Poll`?? (internal/fixer/fixer.go:440)
- Tests: `TestCalls`?? (internal/gh/gh_test.go:33)
