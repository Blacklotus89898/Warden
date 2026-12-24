---
generated_by: calltree
---
# Warden · internal/gh/gh.go

## Allowed
Warden · `internal/gh/gh.go:51` · go
- Called by: `Client.do` (internal/gh/gh.go:68)
- Tests: `TestGitHubCatalogueIsClosed` (boundary_test.go:141)
- Libraries: strings

## Client.do
Warden · `internal/gh/gh.go:68` · go
- Called by: `Client.AddLabels` (internal/gh/gh.go:209), `Client.Comment` (internal/gh/gh.go:214), `Client.CreateBranch` (internal/gh/gh.go:186), `Client.File` (internal/gh/gh.go:157), `Client.OpenPR` (internal/gh/gh.go:197), `Client.PR` (internal/gh/gh.go:228), `Client.PutFile` (internal/gh/gh.go:191), `Client.Ref` (internal/gh/gh.go:173), `Client.Tree` (internal/gh/gh.go:133)
- Calls: `Allowed`, `String` (internal/redact/redact.go:22), `Truncate` (internal/redact/redact.go:34)
- Ambiguous: `internal/demo/demo.go::Source.Get`??, `internal/kube/kube.go::Client.Get`??
- Libraries: bytes, encoding, fmt, io, net, strings

## Client.repo
Warden · `internal/gh/gh.go:130` · go
- Called by: `Client.AddLabels` (internal/gh/gh.go:209), `Client.Comment` (internal/gh/gh.go:214), `Client.CreateBranch` (internal/gh/gh.go:186), `Client.File` (internal/gh/gh.go:157), `Client.OpenPR` (internal/gh/gh.go:197), `Client.PR` (internal/gh/gh.go:228), `Client.PutFile` (internal/gh/gh.go:191), `Client.Ref` (internal/gh/gh.go:173), `Client.Tree` (internal/gh/gh.go:133)

## Client.Tree
Warden · `internal/gh/gh.go:133` · go
- Called by: `Fixer.manifest`?? (internal/fixer/fixer.go:358)
- Calls: `Client.do`, `Client.repo`
- Tests: `TestCalls`?? (internal/gh/gh_test.go:33), `TestRefusedBeforeTheNetwork`?? (internal/gh/gh_test.go:107)
- Libraries: fmt

## Client.File
Warden · `internal/gh/gh.go:157` · go
- Called by: `Fixer.manifest`?? (internal/fixer/fixer.go:358), `Fixer.one`?? (internal/fixer/fixer.go:190)
- Calls: `Client.do`, `Client.repo`
- Tests: `TestCalls`?? (internal/gh/gh_test.go:33), `TestErrorsNeverCarryTheToken`?? (internal/gh/gh_test.go:95), `TestRefusedBeforeTheNetwork`?? (internal/gh/gh_test.go:107)
- Libraries: encoding, fmt, strings

## Client.Ref
Warden · `internal/gh/gh.go:173` · go
- Called by: `Fixer.open`?? (internal/fixer/fixer.go:389)
- Calls: `Client.do`, `Client.repo`
- Tests: `TestCalls`?? (internal/gh/gh_test.go:33), `TestErrorsNeverCarryTheToken`?? (internal/gh/gh_test.go:95)

## Client.CreateBranch
Warden · `internal/gh/gh.go:186` · go
- Called by: `Fixer.open`?? (internal/fixer/fixer.go:389)
- Calls: `Client.do`, `Client.repo`
- Tests: `TestCalls`?? (internal/gh/gh_test.go:33)

## Client.PutFile
Warden · `internal/gh/gh.go:191` · go
- Called by: `Fixer.open`?? (internal/fixer/fixer.go:389)
- Calls: `Client.do`, `Client.repo`
- Tests: `TestCalls`?? (internal/gh/gh_test.go:33)
- Libraries: encoding

## Client.OpenPR
Warden · `internal/gh/gh.go:197` · go
- Called by: `Fixer.open`?? (internal/fixer/fixer.go:389)
- Calls: `Client.do`, `Client.repo`
- Tests: `TestCalls`?? (internal/gh/gh_test.go:33)

## Client.AddLabels
Warden · `internal/gh/gh.go:209` · go
- Called by: `Fixer.open`?? (internal/fixer/fixer.go:389)
- Calls: `Client.do`, `Client.repo`
- Tests: `TestCalls`?? (internal/gh/gh_test.go:33)
- Libraries: strconv

## Client.Comment
Warden · `internal/gh/gh.go:214` · go
- Called by: `Fixer.one`?? (internal/fixer/fixer.go:190)
- Calls: `Client.do`, `Client.repo`
- Tests: `TestCalls`?? (internal/gh/gh_test.go:33)
- Libraries: strconv

## Client.PR
Warden · `internal/gh/gh.go:228` · go
- Called by: `Fixer.Poll`?? (internal/fixer/fixer.go:440)
- Calls: `Client.do`, `Client.repo`
- Tests: `TestCalls`?? (internal/gh/gh_test.go:33)
- Libraries: strconv
