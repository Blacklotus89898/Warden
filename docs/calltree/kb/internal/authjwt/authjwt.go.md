---
generated_by: calltree
---
# Warden · internal/authjwt/authjwt.go

## audience.UnmarshalJSON
Warden · `internal/authjwt/authjwt.go:63` · go
- Libraries: encoding

## invalid
Warden · `internal/authjwt/authjwt.go:80` · go
- Called by: `Verifier.Verify` (internal/authjwt/authjwt.go:92), `Verifier.key` (internal/authjwt/authjwt.go:194)
- Libraries: fmt

## Verifier.now
Warden · `internal/authjwt/authjwt.go:84` · go
- Called by: `Verifier.Verify` (internal/authjwt/authjwt.go:92), `Verifier.key` (internal/authjwt/authjwt.go:194)
- Libraries: time

## Verifier.Verify
Warden · `internal/authjwt/authjwt.go:92` · go
- Called by: `Server.user` (internal/server/console.go:227)
- Calls: `Verifier.key`, `Verifier.now`, `decodeJSON`, `invalid`, `stringClaim`
- Tests: `TestJWKSCachedAndRateLimited` (internal/authjwt/authjwt_test.go:116), `TestJWKSDown` (internal/authjwt/authjwt_test.go:134), `TestNoAudienceRefusesEverything` (internal/authjwt/authjwt_test.go:143), `TestUserClaim`? (internal/authjwt/authjwt_test.go:156), `TestVerify` (internal/authjwt/authjwt_test.go:73)
- Libraries: crypto, encoding, strings

## stringClaim
Warden · `internal/authjwt/authjwt.go:172` · go
- Called by: `Verifier.Verify` (internal/authjwt/authjwt.go:92)
- Calls: `decodeJSON`
- Libraries: encoding

## decodeJSON
Warden · `internal/authjwt/authjwt.go:184` · go
- Called by: `Verifier.Verify` (internal/authjwt/authjwt.go:92), `stringClaim` (internal/authjwt/authjwt.go:172)
- Libraries: encoding

## Verifier.key
Warden · `internal/authjwt/authjwt.go:194` · go
- Called by: `Verifier.Verify` (internal/authjwt/authjwt.go:92)
- Calls: `Verifier.fetch`, `Verifier.now`, `invalid`
- Libraries: fmt, sync

## Verifier.fetch
Warden · `internal/authjwt/authjwt.go:226` · go
- Called by: `Verifier.key` (internal/authjwt/authjwt.go:194)
- Calls: `b64` (internal/authjwt/authjwt_test.go:29)
- Libraries: crypto, encoding, errors, fmt, net
