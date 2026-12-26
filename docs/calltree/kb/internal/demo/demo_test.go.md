---
generated_by: calltree
---
# Warden · internal/demo/demo_test.go

## TestDemoServesEveryPage
Warden · `internal/demo/demo_test.go:24` · go
- Calls: `Builder.Build` (internal/services/services.go:174), `Builder.History` (internal/services/history.go:63), `Console.Blast` (internal/console/console.go:431), `Console.Timeline` (internal/console/console.go:121), `Console.Traffic` (internal/console/console.go:359), `New` (internal/demo/demo.go:69)
- Libraries: context, testing, time

## TestWriteKB
Warden · `internal/demo/demo_test.go:72` · go
- Calls: `WriteKB` (internal/demo/kb.go:18)
- Libraries: os, path, testing

## TestDemoInvestigationHasChangesAndFindings
Warden · `internal/demo/demo_test.go:86` · go
- Calls: `Investigator.Run` (internal/investigate/investigate.go:145), `New` (internal/demo/demo.go:69)
- Libraries: context, strings, testing, time

## TestDemoGitHubOpensPRs
Warden · `internal/demo/demo_test.go:107` · go
- Calls: `Fixer.Handle` (internal/fixer/fixer.go:179), `Investigator.Run` (internal/investigate/investigate.go:145), `New` (internal/demo/demo.go:69), `Open` (internal/journal/journal.go:55)
- Libraries: context, path, testing, time
