---
generated_by: calltree
---
# Warden · internal/authjwt/authjwt_test.go

## b64
Warden · `internal/authjwt/authjwt_test.go:29` · go
- Called by: `Verifier.fetch` (internal/authjwt/authjwt.go:205)
- Tests: `TestVerify` (internal/authjwt/authjwt_test.go:73), `jwks` (internal/authjwt/authjwt_test.go:31), `sign` (internal/authjwt/authjwt_test.go:48)
- Libraries: encoding

## jwks
Warden · `internal/authjwt/authjwt_test.go:31` · go
- Calls: `b64`
- Tests: `TestJWKSCachedAndRateLimited` (internal/authjwt/authjwt_test.go:116), `TestNoAudienceRefusesEverything` (internal/authjwt/authjwt_test.go:143), `TestVerify` (internal/authjwt/authjwt_test.go:73)
- Libraries: encoding, math, net, sync

## sign
Warden · `internal/authjwt/authjwt_test.go:48` · go
- Calls: `b64`
- Tests: `TestJWKSCachedAndRateLimited` (internal/authjwt/authjwt_test.go:116), `TestJWKSDown` (internal/authjwt/authjwt_test.go:134), `TestNoAudienceRefusesEverything` (internal/authjwt/authjwt_test.go:143), `TestVerify` (internal/authjwt/authjwt_test.go:73)
- Libraries: crypto, encoding

## good
Warden · `internal/authjwt/authjwt_test.go:66` · go
- Tests: `TestJWKSCachedAndRateLimited` (internal/authjwt/authjwt_test.go:116), `TestJWKSDown` (internal/authjwt/authjwt_test.go:134), `TestNoAudienceRefusesEverything` (internal/authjwt/authjwt_test.go:143), `TestVerify` (internal/authjwt/authjwt_test.go:73), `with` (internal/authjwt/authjwt_test.go:71)

## with
Warden · `internal/authjwt/authjwt_test.go:71` · go
- Calls: `good`
- Tests: `TestVerify` (internal/authjwt/authjwt_test.go:73)

## TestVerify
Warden · `internal/authjwt/authjwt_test.go:73` · go
- Calls: `b64`, `good`, `jwks`, `sign`, `with`
- Guessed: `Verifier.Verify`? (internal/authjwt/authjwt.go:88)
- Libraries: context, encoding, errors, strings

## TestJWKSCachedAndRateLimited
Warden · `internal/authjwt/authjwt_test.go:116` · go
- Calls: `good`, `jwks`, `sign`
- Guessed: `Verifier.Verify`? (internal/authjwt/authjwt.go:88)
- Libraries: context

## TestJWKSDown
Warden · `internal/authjwt/authjwt_test.go:134` · go
- Calls: `good`, `sign`
- Guessed: `Verifier.Verify`? (internal/authjwt/authjwt.go:88)
- Libraries: context, net

## TestNoAudienceRefusesEverything
Warden · `internal/authjwt/authjwt_test.go:143` · go
- Calls: `good`, `jwks`, `sign`
- Guessed: `Verifier.Verify`? (internal/authjwt/authjwt.go:88)
- Libraries: context, errors
