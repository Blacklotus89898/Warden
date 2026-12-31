---
generated_by: calltree
---
# Warden · main_test.go

## env
Warden · `main_test.go:9` · go
- Tests: `TestAPITokenFromEnv` (main_test.go:47), `TestAuthFromEnvLocal` (main_test.go:18), `TestAuthFromEnvOIDC` (main_test.go:25), `TestAuthFromEnvRefusesBoth` (main_test.go:11)

## TestAuthFromEnvRefusesBoth
Warden · `main_test.go:11` · go
- Calls: `authFromEnv` (main.go:291), `env`
- Libraries: testing

## TestAuthFromEnvLocal
Warden · `main_test.go:18` · go
- Calls: `authFromEnv` (main.go:291), `env`
- Libraries: testing

## TestAuthFromEnvOIDC
Warden · `main_test.go:25` · go
- Calls: `authFromEnv` (main.go:291), `env`
- Libraries: testing

## TestLinkURL
Warden · `main_test.go:32` · go
- Calls: `linkURL` (main.go:224)
- Libraries: testing

## TestAPITokenFromEnv
Warden · `main_test.go:47` · go
- Calls: `apiTokenFromEnv` (main.go:269), `env`
- Libraries: os, path, testing
