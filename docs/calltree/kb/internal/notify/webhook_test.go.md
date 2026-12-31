---
generated_by: calltree
---
# Warden · internal/notify/webhook_test.go

## urlFile
Warden · `internal/notify/webhook_test.go:18` · go
- Tests: `TestWebhookDoesNotFollowRedirects` (internal/notify/webhook_test.go:100), `TestWebhookErrorsNeverHoldTheURL` (internal/notify/webhook_test.go:117), `TestWebhookJSON` (internal/notify/webhook_test.go:33), `TestWebhookRereadsTheURLFile` (internal/notify/webhook_test.go:80), `TestWebhookSlackEscapesAlertText` (internal/notify/webhook_test.go:55)
- Libraries: os, path, testing

## TestWebhookJSON
Warden · `internal/notify/webhook_test.go:33` · go
- Calls: `urlFile`
- Libraries: encoding, net, testing

## TestWebhookSlackEscapesAlertText
Warden · `internal/notify/webhook_test.go:55` · go
- Calls: `urlFile`
- Libraries: encoding, net, strings, testing

## TestWebhookRereadsTheURLFile
Warden · `internal/notify/webhook_test.go:80` · go
- Calls: `Webhook.Send` (internal/notify/webhook.go:58), `urlFile`
- Libraries: net, os, sync, testing

## TestWebhookDoesNotFollowRedirects
Warden · `internal/notify/webhook_test.go:100` · go
- Calls: `urlFile`
- Libraries: net, sync, testing

## TestWebhookErrorsNeverHoldTheURL
Warden · `internal/notify/webhook_test.go:117` · go
- Calls: `urlFile`
- Libraries: net, strings, testing

## TestWebhookURLRules
Warden · `internal/notify/webhook_test.go:133` · go
- Calls: `checkURL` (internal/notify/webhook.go:116)
- Libraries: testing

## TestWebhookOffAndMissingFile
Warden · `internal/notify/webhook_test.go:147` · go
- Libraries: path, testing

## TestParseFormat
Warden · `internal/notify/webhook_test.go:157` · go
- Calls: `ParseFormat` (internal/notify/webhook.go:23)
- Libraries: testing

## fake.Send
Warden · `internal/notify/webhook_test.go:173` · go

## TestMultiSendsToAllAndJoinsErrors
Warden · `internal/notify/webhook_test.go:175` · go
- Libraries: errors, strings, testing
