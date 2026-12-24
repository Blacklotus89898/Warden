---
generated_by: calltree
---
# Warden · internal/kb/kb.go

## doc.titleMatch
Warden · `internal/kb/kb.go:39` · go
- Called by: `Index.Search`? (internal/kb/kb.go:111)
- Libraries: strings

## tokens
Warden · `internal/kb/kb.go:58` · go
- Called by: `Index.Search` (internal/kb/kb.go:111), `Index.load` (internal/kb/kb.go:64)
- Libraries: strings, unicode

## Index.load
Warden · `internal/kb/kb.go:64` · go
- Called by: `Index.Search` (internal/kb/kb.go:111)
- Calls: `tokens`
- Guessed: `Alert.Name`? (internal/alert/alert.go:44)
- Libraries: os, path, strings, time

## Index.Search
Warden · `internal/kb/kb.go:111` · go
- Called by: `Investigator.kb`? (internal/investigate/investigate.go:431)
- Calls: `Index.load`, `tokens`
- Guessed: `doc.titleMatch`?
- Tests: `TestSearchRanksTheMatchingRunbook`?? (internal/kb/kb_test.go:9)
- Libraries: sort
