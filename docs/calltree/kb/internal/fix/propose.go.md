---
generated_by: calltree
---
# Warden · internal/fix/propose.go

## Propose
Warden · `internal/fix/propose.go:29` · go
- Called by: `Investigator.fixes` (internal/investigate/investigate.go:530)
- Calls: `failReason`, `podFailing`, `raiseMemory`, `revertImage`
- Ambiguous: `internal/alert/alert.go::Alert.Key`??, `internal/fix/fix.go::Proposal.Key`??
- Tests: `TestProposeRaiseMemorySkips` (internal/fix/propose_test.go:62), `TestProposeRaiseMemoryStatefulSet` (internal/fix/propose_test.go:55), `TestProposeRaiseMemory` (internal/fix/propose_test.go:41), `TestProposeRevertImageSkips` (internal/fix/propose_test.go:115), `TestProposeRevertImage` (internal/fix/propose_test.go:92)
- Libraries: fmt

## podFailing
Warden · `internal/fix/propose.go:93` · go
- Called by: `Propose` (internal/fix/propose.go:29)
- Calls: `failReason`

## failReason
Warden · `internal/fix/propose.go:95` · go
- Called by: `Propose` (internal/fix/propose.go:29), `podFailing` (internal/fix/propose.go:93)

## raiseMemory
Warden · `internal/fix/propose.go:106` · go
- Called by: `Propose` (internal/fix/propose.go:29)
- Calls: `FormatMi` (internal/fix/quantity.go:50), `ParseMi` (internal/fix/quantity.go:22), `Raised` (internal/fix/quantity.go:59)
- Libraries: fmt

## revertImage
Warden · `internal/fix/propose.go:136` · go
- Called by: `Propose` (internal/fix/propose.go:29)
- Calls: `changed`
- Registers: `diff` (internal/fix/check.go:91)
- Guessed: `Revision.Revision`? (internal/kube/kube.go:281)
- Libraries: fmt, strconv, time

## changed
Warden · `internal/fix/propose.go:196` · go
- Called by: `revertImage` (internal/fix/propose.go:136)
