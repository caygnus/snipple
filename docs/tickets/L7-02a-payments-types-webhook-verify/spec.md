---
id: L7-02a
title: "`pkg/payments` types and webhook verification"
lane: lane-7-billing
size_h: 1.5
waits_for: [A-GATE]
blocks: [L7-02b, L7-03]
features: []
split_from: L7-02
---

# L7-02a: `pkg/payments` types and webhook verification

## Why

Snipple must trust a payment webhook only when Dodo really signed it. This part gives the generic payments block its types and the `VerifyWebhook` method, plus test helpers that sign events the same way Dodo does, so the domain can test the real signature path.

## What it must do

- Define `Config`, `Status`, `Subscription`, `CheckoutRequest`, `EventKind`, `Event`, `ErrInvalidSignature`, `ErrNotFound` and the `Provider` interface (six methods).
- `NewDodo(cfg)` builds the Dodo client with an explicit base URL: `https://test.dodopayments.com/` for `test_mode`, `https://live.dodopayments.com/` for `live_mode`, or `cfg.BaseURL` when set. Any other `Environment` → error. `Timeout` 0 means 10 s.
- `VerifyWebhook` verifies with `standardwebhooks.NewWebhook(cfg.WebhookKey).Verify(body, h)` (the SDK's own dependency, now direct), not the SDK's `Webhooks.Unwrap`, which also unmarshals into the SDK union; any verify failure → `ErrInvalidSignature`. Timestamp tolerance is 5 minutes each way.
- After verifying, decode a minimal struct with `encoding/json` (not the SDK union): `type`, `data.subscription_id`, `data.subscription_ids`, `data.customer.customer_id`, `data.metadata`. A body that fails to decode after a good signature → `Kind: KindOther`, no error (Review Focus 1).
- `Kind`: `subscription.*` → `KindSubscription` with `[data.subscription_id]`; `payment.failed` → `KindPaymentFailed` with `data.subscription_ids`; anything else → `KindOther`. `ID` comes from the `webhook-id` header.
- A validly signed but unknown type is not an error (Review Focus 1).
- `dodotest`: `WebhookKey`, `Sign` (stdlib `crypto/hmac` + `crypto/sha256`, independent of the SDK), `Event` built from `testdata/events/<type>.json` for the eight handled types (it unmarshals the fixture and sets the ids and metadata; no placeholders), and `EventRaw(typ, data)` for unknown types, chosen `subscription_ids` lists and bad payloads. Fixtures use `test@example.com` / `Test`; without Phase A captures they are hand-written from the SDK shapes and marked synthetic.
- Tests: `TestVerifyWebhookValid`, `TestVerifyWebhookBadSignature`, `TestVerifyWebhookTimestampWindow`, `TestVerifyWebhookUnknownType`, `TestVerifyWebhookBadPayload`, `TestVerifyWebhookPaymentFailed`, `TestNewDodoRejectsBadEnvironment`.
- No Snipple imports; tests need no database (depguard).

## Gives

- Package `payments`: `Config`, `Status` (and its constants), `Subscription`, `CheckoutRequest`, `EventKind`, `Event`, `ErrInvalidSignature`, `ErrNotFound`, `Provider`, `NewDodo(cfg Config) (*Dodo, error)`, `(*Dodo).VerifyWebhook`.
- Package `dodotest`: `const WebhookKey`, `Sign(key, id string, ts time.Time, body []byte) http.Header`, `Event(typ, subscriptionID, customerID string, metadata map[string]string) []byte`, `EventRaw(typ string, data any) []byte`.

## Uses

- The `pkg/payments` skeleton and its depguard rule from A-07.
- Toolchain and `golangci-lint` config from A-01.
- `github.com/standard-webhooks/standard-webhooks/libraries` v1.4.2 (already in `go.sum` through the SDK).

## Out of scope

- `CreateCustomer`, `Checkout`, `Portal`, `Subscription`, `CancelAtPeriodEnd`, the `dodotest` fake server, `Module` and README: L7-02b.
- What the domain does with an event: L7-05a.

## Done when

`cd server && go test ./pkg/payments/... -run 'VerifyWebhook|NewDodoRejects' -count=1 && golangci-lint run ./pkg/payments/...` → `ok` and no lint output.

## Read first

- Lane overview: [docs/plans/lane-7-billing.md](../../plans/lane-7-billing.md) ("Global Constraints": Dodo client, webhook signature; "Review Focus" 1)
- Plan: [plan.md](plan.md)
- docs/architecture.md: "Blocks and layers" (Payments row), "Billing and quotas"; decisions 11, 19, 33, 41.
