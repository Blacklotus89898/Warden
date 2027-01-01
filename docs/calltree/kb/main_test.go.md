---
generated_by: calltree
---
# Warden · main_test.go

## env
Warden · `main_test.go:9` · go
- Tests: `TestAPITokenFromEnv` (main_test.go:54), `TestAuthFromEnvLocal` (main_test.go:18), `TestAuthFromEnvOIDC` (main_test.go:25), `TestAuthFromEnvRefusesBoth` (main_test.go:11), `TestAuthFromEnvUserClaim` (main_test.go:32)

## TestAuthFromEnvRefusesBoth
Warden · `main_test.go:11` · go
- Calls: `authFromEnv` (main.go:316), `env`
- Libraries: testing

## TestAuthFromEnvLocal
Warden · `main_test.go:18` · go
- Calls: `authFromEnv` (main.go:316), `env`
- Libraries: testing

## TestAuthFromEnvOIDC
Warden · `main_test.go:25` · go
- Calls: `authFromEnv` (main.go:316), `env`
- Libraries: testing

## TestAuthFromEnvUserClaim
Warden · `main_test.go:32` · go
- Calls: `authFromEnv` (main.go:316), `env`
- Libraries: testing

## TestLinkURL
Warden · `main_test.go:39` · go
- Calls: `linkURL` (main.go:249)
- Libraries: testing

## TestAPITokenFromEnv
Warden · `main_test.go:54` · go
- Calls: `apiTokenFromEnv` (main.go:294), `env`
- Libraries: os, path, testing
