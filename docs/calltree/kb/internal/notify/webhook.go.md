---
generated_by: calltree
---
# Warden · internal/notify/webhook.go

## ParseFormat
Warden · `internal/notify/webhook.go:23` · go
- Called by: `main` (main.go:44)
- Tests: `TestParseFormat` (internal/notify/webhook_test.go:157)
- Libraries: fmt, strings

## Webhook.Send
Warden · `internal/notify/webhook.go:58` · go
- Called by: `Multi.Send`?? (internal/notify/webhook.go:163), `Server.SendSummary`?? (internal/server/summary.go:83), `Server.send`?? (internal/server/server.go:358)
- Calls: `checkURL`, `slackText`
- Tests: `TestWebhookRereadsTheURLFile` (internal/notify/webhook_test.go:80)
- Libraries: bytes, encoding, errors, fmt, net, os, strings

## checkURL
Warden · `internal/notify/webhook.go:116` · go
- Called by: `Webhook.Send` (internal/notify/webhook.go:58)
- Tests: `TestWebhookURLRules` (internal/notify/webhook_test.go:133)
- Libraries: errors, net, strings

## slackText
Warden · `internal/notify/webhook.go:139` · go
- Called by: `Webhook.Send` (internal/notify/webhook.go:58)
- Libraries: strings

## Multi.Send
Warden · `internal/notify/webhook.go:163` · go
- Called by: `Server.SendSummary`?? (internal/server/summary.go:83), `Server.send`?? (internal/server/server.go:358)
- Ambiguous: `internal/notify/notify.go::Ntfy.Send`??, `internal/notify/webhook.go::Webhook.Send`??
- Libraries: errors
