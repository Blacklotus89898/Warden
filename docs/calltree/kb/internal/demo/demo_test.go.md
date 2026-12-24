---
generated_by: calltree
---
# Warden · internal/demo/demo_test.go

## TestDemoServesEveryPage
Warden · `internal/demo/demo_test.go:21` · go
- Calls: `Builder.Build` (internal/services/services.go:160), `Builder.History` (internal/services/history.go:63), `Console.Blast` (internal/console/console.go:423), `Console.Timeline` (internal/console/console.go:117), `Console.Traffic` (internal/console/console.go:351), `New` (internal/demo/demo.go:66)
- Libraries: context, testing, time

## TestWriteKB
Warden · `internal/demo/demo_test.go:69` · go
- Calls: `WriteKB` (internal/demo/kb.go:18)
- Libraries: os, path, testing

## TestDemoInvestigationHasChangesAndFindings
Warden · `internal/demo/demo_test.go:83` · go
- Calls: `Investigator.Run` (internal/investigate/investigate.go:137), `New` (internal/demo/demo.go:66)
- Libraries: context, strings, testing, time
