---
generated_by: calltree
---
# Warden · internal/fix/propose_test.go

## ceil
Warden · `internal/fix/propose_test.go:14` · go
- Called by: `Check` (registers) (internal/fix/check.go:23)

## decode
Warden · `internal/fix/propose_test.go:16` · go
- Tests: `TestProposeRevertImageSkips` (internal/fix/propose_test.go:115), `TestRevertImageOtherRolloutNearby` (internal/fix/propose_test.go:139), `crashPod` (internal/fix/propose_test.go:86), `linkdingRS` (internal/fix/propose_test.go:35), `oomPod` (internal/fix/propose_test.go:25), `petalRS` (internal/fix/propose_test.go:80)
- Libraries: encoding, testing

## oomPod
Warden · `internal/fix/propose_test.go:25` · go
- Calls: `decode`
- Tests: `TestProposeRaiseMemorySkips` (internal/fix/propose_test.go:62), `TestProposeRaiseMemoryStatefulSet` (internal/fix/propose_test.go:55), `TestProposeRaiseMemory` (internal/fix/propose_test.go:41)

## linkdingRS
Warden · `internal/fix/propose_test.go:35` · go
- Calls: `decode`
- Tests: `TestProposeRaiseMemorySkips` (internal/fix/propose_test.go:62), `TestProposeRaiseMemory` (internal/fix/propose_test.go:41)

## TestProposeRaiseMemory
Warden · `internal/fix/propose_test.go:41` · go
- Calls: `Propose` (internal/fix/propose.go:37), `linkdingRS`, `oomPod`
- Libraries: strings, testing

## TestProposeRaiseMemoryStatefulSet
Warden · `internal/fix/propose_test.go:55` · go
- Calls: `Propose` (internal/fix/propose.go:37), `oomPod`
- Libraries: testing

## TestProposeRaiseMemorySkips
Warden · `internal/fix/propose_test.go:62` · go
- Calls: `Propose` (internal/fix/propose.go:37), `linkdingRS`, `oomPod`
- Libraries: testing

## petalRS
Warden · `internal/fix/propose_test.go:80` · go
- Calls: `decode`
- Tests: `TestExplainNotesWhyNot` (internal/fix/propose_test.go:174), `TestProposeRevertImageSkips` (internal/fix/propose_test.go:115), `TestProposeRevertImage` (internal/fix/propose_test.go:92), `TestRevertImageOtherRolloutNearby` (internal/fix/propose_test.go:139)
- Libraries: time

## crashPod
Warden · `internal/fix/propose_test.go:86` · go
- Calls: `decode`
- Tests: `TestExplainNotesWhyNot` (internal/fix/propose_test.go:174), `TestProposeRevertImageSkips` (internal/fix/propose_test.go:115), `TestProposeRevertImage` (internal/fix/propose_test.go:92), `TestRevertImageOtherRolloutNearby` (internal/fix/propose_test.go:139)

## TestProposeRevertImage
Warden · `internal/fix/propose_test.go:92` · go
- Calls: `Propose` (internal/fix/propose.go:37), `crashPod`, `petalRS`
- Libraries: testing

## TestProposeRevertImageSkips
Warden · `internal/fix/propose_test.go:115` · go
- Calls: `Propose` (internal/fix/propose.go:37), `crashPod`, `decode`, `petalRS`
- Libraries: testing

## TestRevertImageOtherRolloutNearby
Warden · `internal/fix/propose_test.go:139` · go
- Calls: `Explain` (internal/fix/propose.go:44), `crashPod`, `decode`, `petalRS`
- Libraries: strings, testing, time

## TestExplainNotesWhyNot
Warden · `internal/fix/propose_test.go:174` · go
- Calls: `Explain` (internal/fix/propose.go:44), `crashPod`, `petalRS`
- Libraries: strings, testing
