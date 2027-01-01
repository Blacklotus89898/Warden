---
generated_by: calltree
---
# Warden · internal/investigate/replay_test.go

## replayKube.Get
Warden · `internal/investigate/replay_test.go:62` · go
- Tests: `replayKube.GetJSON` (internal/investigate/replay_test.go:77)
- Libraries: encoding, fmt, strings

## replayKube.GetJSON
Warden · `internal/investigate/replay_test.go:77` · go
- Calls: `replayKube.Get`
- Libraries: encoding

## noMetrics.Query
Warden · `internal/investigate/replay_test.go:87` · go

## noKB.Search
Warden · `internal/investigate/replay_test.go:91` · go

## replay
Warden · `internal/investigate/replay_test.go:94` · go
- Calls: `Investigator.Run` (internal/investigate/investigate.go:149)
- Tests: `TestReplayCatchesAWrongExpectation` (internal/investigate/replay_test.go:211), `TestReplay` (internal/investigate/replay_test.go:188)
- Libraries: context, fmt, sort

## compare
Warden · `internal/investigate/replay_test.go:127` · go
- Tests: `TestReplayCatchesAWrongExpectation` (internal/investigate/replay_test.go:211), `TestReplay` (internal/investigate/replay_test.go:188)
- Libraries: fmt, slices, strings, time

## loadReplayCases
Warden · `internal/investigate/replay_test.go:160` · go
- Tests: `TestReplayCatchesAWrongExpectation` (internal/investigate/replay_test.go:211), `TestReplay` (internal/investigate/replay_test.go:188)
- Libraries: encoding, os, path, strings, testing

## TestReplay
Warden · `internal/investigate/replay_test.go:188` · go
- Calls: `compare`, `loadReplayCases`, `replay`
- Libraries: sort, testing

## TestReplayCatchesAWrongExpectation
Warden · `internal/investigate/replay_test.go:211` · go
- Calls: `compare`, `loadReplayCases`, `replay`
- Libraries: testing
