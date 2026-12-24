---
generated_by: calltree
---
# Warden · internal/investigate/digest.go

## Bundle.Digest
Warden · `internal/investigate/digest.go:16` · go
- Called by: `Server.investigate`? (internal/server/server.go:222)
- Calls: `String` (internal/redact/redact.go:22), `Truncate` (internal/redact/redact.go:34), `labelString`, `nodeSuffix`
- Guessed: `Alert.Name`? (internal/alert/alert.go:44)
- Tests: `TestBundleFromACrashLoop`? (internal/investigate/investigate_test.go:101), `TestCollectorFailureIsRecordedNotFatal`? (internal/investigate/investigate_test.go:159), `TestFrontDoorAlertResolvesToItsNamespace`? (internal/investigate/investigate_test.go:188)
- Libraries: fmt, sort, strings

## nodeSuffix
Warden · `internal/investigate/digest.go:124` · go
- Called by: `Bundle.Digest` (internal/investigate/digest.go:16)

## labelString
Warden · `internal/investigate/digest.go:131` · go
- Called by: `Bundle.Digest` (internal/investigate/digest.go:16)
- Calls: `String` (internal/redact/redact.go:22), `Truncate` (internal/redact/redact.go:34)
- Libraries: sort, strings
