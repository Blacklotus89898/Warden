---
generated_by: calltree
---
# Warden · internal/investigate/argo_absent_test.go

## argoKube.GetJSON
Warden · `internal/investigate/argo_absent_test.go:22` · go
- Calls: `fakeKube.GetJSON` (internal/investigate/investigate_test.go:33)

## TestArgoNotInstalledIsSkipped
Warden · `internal/investigate/argo_absent_test.go:29` · go
- Calls: `crashAlert` (internal/investigate/investigate_test.go:116), `harness` (internal/investigate/investigate_test.go:97)
- Guessed: `Bundle.Digest`? (internal/investigate/digest.go:17)
- Ambiguous: `internal/investigate/investigate.go::Investigator.Run`??, `internal/server/server_test.go::fakeRunner.Run`??, `internal/server/server_test.go::fixRunner.Run`??
- Libraries: context, fmt, strings, testing

## TestArgoForbiddenStillErrors
Warden · `internal/investigate/argo_absent_test.go:44` · go
- Calls: `crashAlert` (internal/investigate/investigate_test.go:116), `harness` (internal/investigate/investigate_test.go:97)
- Ambiguous: `internal/investigate/investigate.go::Investigator.Run`??, `internal/server/server_test.go::fakeRunner.Run`??, `internal/server/server_test.go::fixRunner.Run`??
- Libraries: context, errors, testing
