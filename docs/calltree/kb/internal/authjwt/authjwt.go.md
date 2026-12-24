---
generated_by: calltree
---
# Warden · internal/authjwt/authjwt.go

## audience.UnmarshalJSON
Warden · `internal/authjwt/authjwt.go:59` · go
- Libraries: encoding

## invalid
Warden · `internal/authjwt/authjwt.go:76` · go
- Called by: `Verifier.Verify` (internal/authjwt/authjwt.go:88), `Verifier.key` (internal/authjwt/authjwt.go:173)
- Libraries: fmt

## Verifier.now
Warden · `internal/authjwt/authjwt.go:80` · go
- Called by: `Verifier.Verify` (internal/authjwt/authjwt.go:88), `Verifier.key` (internal/authjwt/authjwt.go:173)
- Libraries: time

## Verifier.Verify
Warden · `internal/authjwt/authjwt.go:88` · go
- Called by: `Server.user` (internal/server/console.go:208)
- Calls: `Verifier.key`, `Verifier.now`, `decodeJSON`, `invalid`
- Tests: `TestJWKSCachedAndRateLimited` (internal/authjwt/authjwt_test.go:116), `TestJWKSDown` (internal/authjwt/authjwt_test.go:134), `TestNoAudienceRefusesEverything` (internal/authjwt/authjwt_test.go:143), `TestVerify` (internal/authjwt/authjwt_test.go:73)
- Libraries: crypto, encoding, strings

## decodeJSON
Warden · `internal/authjwt/authjwt.go:163` · go
- Called by: `Verifier.Verify` (internal/authjwt/authjwt.go:88)
- Libraries: encoding

## Verifier.key
Warden · `internal/authjwt/authjwt.go:173` · go
- Called by: `Verifier.Verify` (internal/authjwt/authjwt.go:88)
- Calls: `Verifier.fetch`, `Verifier.now`, `invalid`
- Libraries: fmt, sync

## Verifier.fetch
Warden · `internal/authjwt/authjwt.go:205` · go
- Called by: `Verifier.key` (internal/authjwt/authjwt.go:173)
- Calls: `b64` (internal/authjwt/authjwt_test.go:29)
- Libraries: crypto, encoding, errors, fmt, net
