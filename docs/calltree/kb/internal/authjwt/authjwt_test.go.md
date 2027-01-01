---
generated_by: calltree
---
# Warden · internal/authjwt/authjwt_test.go

## b64
Warden · `internal/authjwt/authjwt_test.go:29` · go
- Called by: `Verifier.fetch` (internal/authjwt/authjwt.go:226)
- Tests: `TestVerify` (internal/authjwt/authjwt_test.go:73), `jwks` (internal/authjwt/authjwt_test.go:31), `sign` (internal/authjwt/authjwt_test.go:48)
- Libraries: encoding

## jwks
Warden · `internal/authjwt/authjwt_test.go:31` · go
- Calls: `b64`
- Tests: `TestJWKSCachedAndRateLimited` (internal/authjwt/authjwt_test.go:116), `TestNoAudienceRefusesEverything` (internal/authjwt/authjwt_test.go:143), `TestUserClaim` (internal/authjwt/authjwt_test.go:156), `TestVerify` (internal/authjwt/authjwt_test.go:73)
- Libraries: encoding, math, net, sync, testing

## sign
Warden · `internal/authjwt/authjwt_test.go:48` · go
- Calls: `b64`
- Tests: `TestJWKSCachedAndRateLimited` (internal/authjwt/authjwt_test.go:116), `TestJWKSDown` (internal/authjwt/authjwt_test.go:134), `TestNoAudienceRefusesEverything` (internal/authjwt/authjwt_test.go:143), `TestUserClaim` (internal/authjwt/authjwt_test.go:156), `TestVerify` (internal/authjwt/authjwt_test.go:73)
- Libraries: crypto, encoding

## good
Warden · `internal/authjwt/authjwt_test.go:66` · go
- Tests: `TestJWKSCachedAndRateLimited` (internal/authjwt/authjwt_test.go:116), `TestJWKSDown` (internal/authjwt/authjwt_test.go:134), `TestNoAudienceRefusesEverything` (internal/authjwt/authjwt_test.go:143), `TestUserClaim` (internal/authjwt/authjwt_test.go:156), `TestVerify` (internal/authjwt/authjwt_test.go:73), `with` (internal/authjwt/authjwt_test.go:71)

## with
Warden · `internal/authjwt/authjwt_test.go:71` · go
- Calls: `good`
- Tests: `TestVerify` (internal/authjwt/authjwt_test.go:73)

## TestVerify
Warden · `internal/authjwt/authjwt_test.go:73` · go
- Calls: `Verifier.Verify` (internal/authjwt/authjwt.go:92), `b64`, `good`, `jwks`, `sign`, `with`
- Libraries: context, encoding, errors, strings, testing

## TestJWKSCachedAndRateLimited
Warden · `internal/authjwt/authjwt_test.go:116` · go
- Calls: `Verifier.Verify` (internal/authjwt/authjwt.go:92), `good`, `jwks`, `sign`
- Libraries: context, testing

## TestJWKSDown
Warden · `internal/authjwt/authjwt_test.go:134` · go
- Calls: `Verifier.Verify` (internal/authjwt/authjwt.go:92), `good`, `sign`
- Libraries: context, net, testing

## TestNoAudienceRefusesEverything
Warden · `internal/authjwt/authjwt_test.go:143` · go
- Calls: `Verifier.Verify` (internal/authjwt/authjwt.go:92), `good`, `jwks`, `sign`
- Libraries: context, errors, testing

## TestUserClaim
Warden · `internal/authjwt/authjwt_test.go:156` · go
- Calls: `good`, `jwks`, `sign`
- Guessed: `Verifier.Verify`? (internal/authjwt/authjwt.go:92)
- Libraries: context, errors, testing
