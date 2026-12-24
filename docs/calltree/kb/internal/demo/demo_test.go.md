---
generated_by: calltree
---
# Warden · internal/demo/demo_test.go

## TestDemoServesEveryPage
Warden · `internal/demo/demo_test.go:18` · go
- Calls: `New` (internal/demo/demo.go:66)
- Guessed: `Builder.History`? (internal/services/history.go:63), `Console.Blast`? (internal/console/console.go:423), `Console.Timeline`? (internal/console/console.go:117), `Console.Traffic`? (internal/console/console.go:351)
- Ambiguous: `internal/services/services.go::Builder.Build`??, `internal/statusmap/statusmap.go::Builder.Build`??
- Libraries: context, time

## TestWriteKB
Warden · `internal/demo/demo_test.go:66` · go
- Calls: `WriteKB` (internal/demo/kb.go:18)
- Libraries: os, path
