---
generated_by: calltree
---
# Warden · internal/fix/propose.go

## Propose
Warden · `internal/fix/propose.go:37` · go
- Calls: `Explain`
- Tests: `TestProposeRaiseMemorySkips` (internal/fix/propose_test.go:62), `TestProposeRaiseMemoryStatefulSet` (internal/fix/propose_test.go:55), `TestProposeRaiseMemory` (internal/fix/propose_test.go:41), `TestProposeRevertImageSkips` (internal/fix/propose_test.go:115), `TestProposeRevertImage` (internal/fix/propose_test.go:92)

## Explain
Warden · `internal/fix/propose.go:44` · go
- Called by: `Investigator.fixes` (internal/investigate/investigate.go:534), `Propose` (internal/fix/propose.go:37)
- Calls: `failReason`, `podFailing`, `raiseMemory`, `revertImage`
- Ambiguous: `internal/alert/alert.go::Alert.Key`??, `internal/fix/fix.go::Proposal.Key`??
- Tests: `TestExplainNotesWhyNot` (internal/fix/propose_test.go:174), `TestRevertImageOtherRolloutNearby` (internal/fix/propose_test.go:139)
- Libraries: fmt

## podFailing
Warden · `internal/fix/propose.go:116` · go
- Called by: `Explain` (internal/fix/propose.go:44)
- Calls: `failReason`

## failReason
Warden · `internal/fix/propose.go:118` · go
- Called by: `Explain` (internal/fix/propose.go:44), `podFailing` (internal/fix/propose.go:116)

## raiseMemory
Warden · `internal/fix/propose.go:129` · go
- Called by: `Explain` (internal/fix/propose.go:44)
- Calls: `FormatMi` (internal/fix/quantity.go:50), `ParseMi` (internal/fix/quantity.go:22), `Raised` (internal/fix/quantity.go:59)
- Libraries: fmt

## revertImage
Warden · `internal/fix/propose.go:161` · go
- Called by: `Explain` (internal/fix/propose.go:44)
- Calls: `changed`, `deploymentsOf`, `hours`, `imageRollouts`, `stamp`
- Registers: `diff` (internal/fix/check.go:91)
- Libraries: fmt, time

## stamp
Warden · `internal/fix/propose.go:214` · go
- Called by: `revertImage` (internal/fix/propose.go:161)
- Libraries: time

## hours
Warden · `internal/fix/propose.go:216` · go
- Called by: `revertImage` (internal/fix/propose.go:161)
- Libraries: fmt, time

## imageRollouts
Warden · `internal/fix/propose.go:230` · go
- Called by: `revertImage` (internal/fix/propose.go:161)
- Calls: `changed`
- Guessed: `Revision.Revision`? (internal/kube/kube.go:281)
- Libraries: strconv, time

## deploymentsOf
Warden · `internal/fix/propose.go:261` · go
- Called by: `revertImage` (internal/fix/propose.go:161)
- Libraries: sort

## changed
Warden · `internal/fix/propose.go:278` · go
- Called by: `imageRollouts` (internal/fix/propose.go:230), `revertImage` (internal/fix/propose.go:161)
