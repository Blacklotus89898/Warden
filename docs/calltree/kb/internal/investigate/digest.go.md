---
generated_by: calltree
---
# Warden · internal/investigate/digest.go

## Bundle.Digest
Warden · `internal/investigate/digest.go:17` · go
- Called by: `Server.investigate`? (internal/server/server.go:253)
- Calls: `String` (internal/redact/redact.go:22), `Truncate` (internal/redact/redact.go:34), `fixStatus`, `labelString`, `line` (internal/investigate/changes.go:28), `nodeSuffix`
- Guessed: `Alert.Name`? (internal/alert/alert.go:44)
- Tests: `TestArgoNotInstalledIsSkipped`? (internal/investigate/argo_absent_test.go:29), `TestBundleFromACrashLoop`? (internal/investigate/investigate_test.go:124), `TestCollectorFailureIsRecordedNotFatal`? (internal/investigate/investigate_test.go:190), `TestDigestShowsChecksAndLastChange` (internal/investigate/digest_checks_test.go:11), `TestDigestSuggestedFix` (internal/investigate/digest_checks_test.go:43), `TestFrontDoorAlertResolvesToItsNamespace`? (internal/investigate/investigate_test.go:219)
- Libraries: fmt, sort, strings

## nodeSuffix
Warden · `internal/investigate/digest.go:154` · go
- Called by: `Bundle.Digest` (internal/investigate/digest.go:17)

## labelString
Warden · `internal/investigate/digest.go:161` · go
- Called by: `Bundle.Digest` (internal/investigate/digest.go:17)
- Calls: `String` (internal/redact/redact.go:22), `Truncate` (internal/redact/redact.go:34)
- Libraries: sort, strings

## fixStatus
Warden · `internal/investigate/digest.go:178` · go
- Called by: `Bundle.Digest` (internal/investigate/digest.go:17)
- Calls: `Truncate` (internal/redact/redact.go:34)
- Libraries: fmt
