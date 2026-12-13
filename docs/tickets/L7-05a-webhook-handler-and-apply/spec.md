---
id: L7-05a
title: "Webhook handler and `applySubscription`"
lane: lane-7-billing
size_h: 1.75
waits_for: [L7-01, L7-03]
blocks: [L7-05b, L7-07]
features: []
split_from: L7-05
---

# L7-05a: Webhook handler and `applySubscription`

## Why

After a user pays, Dodo tells us by webhook. This part takes a signed event, asks Dodo for the real subscription state, and writes the user's plan, so a paid user gets the paid limits and their waiting items are requeued.

## What it must do

- `POST /v1/payments/webhook`, no auth, raw body ≤ 64 KB. `BILLING=off` → 404 `not_found`.
- Read the headers from `contract.DodoWebhookInput`'s `WebhookID`, `WebhookTimestamp`, `WebhookSignature` and the body from `RawBody`.
- Follow the plan's algorithm in order:
  - Verify with `VerifyWebhook`; failure → 400 `invalid_signature`, logged `billing_webhook_rejected`, no provider call.
  - `webhook-id` already in `payment_events` → 200 at once.
  - Find the user by `app.user_for_dodo_customer`, else by `metadata.user_id`.
  - No subscription ids (`KindOther` or empty list) or unknown user → record the event (`WithSystem`) → 200; warn `billing_webhook_unknown_user` when there were ids.
  - Otherwise, in one `WithUser` transaction: insert the event (0 rows → done), lock the user row, re-fetch each subscription (`ErrNotFound` → log, skip; other error → fail), `applySubscription`.
  - Any error → `s.an.CaptureError` with `webhook_id`, `event_type`, `op`; return the raw error (not `contract.Err`) so A-03's handler answers 500 `internal_error`; rolled back so Dodo retries.
  - Track `plan_changed {from, to}` only after the commit.
- `applySubscription`: customer guard (`billing_customer_mismatch`, logged and captured, return nil); `decide` then `UpdatePlan`; on free → paid, insert `jobs.RequeueOverQuota{UserID}` in the same transaction; log `billing_plan_changed` and return `{from, to}`.
- Plan state comes only from `Provider.Subscription`. Never log keys, signatures or emails.
- Tests: `TestWebhookBadSignature`, `TestWebhookStaleTimestamp`, `TestWebhookReplayAppliedOnce`, `TestWebhookCheckoutActivePaidAndRequeue`, `TestWebhookMetadataFallback`, `TestWebhookPaymentFailedRefetches`, `TestWebhookUnknownTypeRecorded`, `TestWebhookUnknownCustomer`, `TestWebhookBillingOff404`, `TestIsolationWebhookTouchesOnlyOwner`.

## Gives

- `func (s *Service) dodoWebhook(rc *river.Client[pgx.Tx]) func(context.Context, *contract.DodoWebhookInput) (*contract.DodoWebhookOutput, error)`.
- `func (s *Service) applySubscription(ctx context.Context, tx pgx.Tx, rc *river.Client[pgx.Tx], userID uuid.UUID, u dbgen.GetBillingUserForUpdateRow, sub payments.Subscription) (planChange *[2]string, err error)` (L7-07 reuses it).
- The `DodoWebhook` field in `newHandlers`.

## Uses

- `PaymentEventSeen`, `InsertPaymentEvent`, `GetBillingUserForUpdate`, `UpdatePlan`, `app.user_for_dodo_customer` from L7-01.
- `Service`, `decide`, `track`, `newServiceForTest`, `newRiverForTest`, `jobsFor` from L7-03; `newHandlers` from L7-04 (whichever merges second adds its field: a one-line merge).
- `payments.Provider` (`VerifyWebhook`, `Subscription`), `dodotest.Sign`, `dodotest.Event`, `dodotest.EventRaw` from L7-02a; `dodotest.NewServer` from L7-02b.
- `contract.DodoWebhookInput/Output` from A-03; `jobs.RequeueOverQuota`, insert-only `*river.Client[pgx.Tx]` from A-07; `(*analytics.Client).CaptureError` from A-02.

## Out of scope

- The stale-subscription guard and the reordering, provider-down, deleted-user and concurrency tests; the C-02 gate: L7-05b.
- Running the requeue job: L7-06.

## Done when

`cd server && go test ./internal/service/billing/ -run 'TestWebhook(BadSignature|StaleTimestamp|ReplayAppliedOnce|CheckoutActivePaidAndRequeue|MetadataFallback|PaymentFailedRefetches|UnknownTypeRecorded|UnknownCustomer|BillingOff404)|TestIsolationWebhook' -count=1` → `ok`.

## Read first

- Lane overview: [docs/plans/lane-7-billing.md](../../plans/lane-7-billing.md) ("Global Constraints": webhook route, dedupe, source of truth, analytics; "Review Focus" 1)
- Plan: [plan.md](plan.md)
- docs/architecture.md: "Billing and quotas", "Logging", "Product analytics, errors and flags (PostHog)"; decisions 11, 19, 30, 35.
- docs/plans/README.md: D14.
