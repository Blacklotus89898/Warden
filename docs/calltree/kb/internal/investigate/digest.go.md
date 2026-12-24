---
generated_by: calltree
---
# Warden · internal/investigate/digest.go

## Bundle.Digest
Warden · `internal/investigate/digest.go:16` · go
- Called by: `Server.investigate`? (internal/server/server.go:222)
- Calls: `String` (internal/redact/redact.go:22), `Truncate` (internal/redact/redact.go:34), `labelString`, `line` (internal/investigate/changes.go:28), `nodeSuffix`
- Guessed: `Alert.Name`? (internal/alert/alert.go:44)
- Tests: `TestBundleFromACrashLoop`? (internal/investigate/investigate_test.go:124), `TestCollectorFailureIsRecordedNotFatal`? (internal/investigate/investigate_test.go:190), `TestDigestShowsChecksAndLastChange` (internal/investigate/digest_checks_test.go:9), `TestFrontDoorAlertResolvesToItsNamespace`? (internal/investigate/investigate_test.go:219)
- Libraries: fmt, sort, strings

## nodeSuffix
Warden · `internal/investigate/digest.go:140` · go
- Called by: `Bundle.Digest` (internal/investigate/digest.go:16)

## labelString
Warden · `internal/investigate/digest.go:147` · go
- Called by: `Bundle.Digest` (internal/investigate/digest.go:16)
- Calls: `String` (internal/redact/redact.go:22), `Truncate` (internal/redact/redact.go:34)
- Libraries: sort, strings
