---
generated_by: calltree
---
# Warden · main_test.go

## env
Warden · `main_test.go:5` · go
- Tests: `TestAuthFromEnvLocal` (main_test.go:14), `TestAuthFromEnvOIDC` (main_test.go:21), `TestAuthFromEnvRefusesBoth` (main_test.go:7)

## TestAuthFromEnvRefusesBoth
Warden · `main_test.go:7` · go
- Calls: `authFromEnv` (main.go:242), `env`
- Libraries: testing

## TestAuthFromEnvLocal
Warden · `main_test.go:14` · go
- Calls: `authFromEnv` (main.go:242), `env`
- Libraries: testing

## TestAuthFromEnvOIDC
Warden · `main_test.go:21` · go
- Calls: `authFromEnv` (main.go:242), `env`
- Libraries: testing

## TestLinkURL
Warden · `main_test.go:28` · go
- Calls: `linkURL` (main.go:197)
- Libraries: testing
