---
id: L7-08
title: "`CancelSubscription` (account deletion)"
lane: lane-7-billing
size_h: 0.5
waits_for: [L7-03]
blocks: [L7-09]
features: []
---

# L7-08: `CancelSubscription` (account deletion)

## Why

When a user deletes their account, Dodo must stop charging them. This ticket sets the subscription to cancel at period end (no refund, no further renewal, D16) and is safe to call again after a partial failure.

## What it must do

- `BILLING=off` → nil.
- Read `dodo_subscription_id` with `GetBillingUser` (`WithUser`, no lock); none → nil, no provider call.
- Call `pay.Subscription`:
  - status `cancelled`, `expired` or `failed`, or `CancelAtPeriodEnd` already true → nil;
  - `ErrNotFound` → nil, logged `billing_cancel_missing`;
  - otherwise `pay.CancelAtPeriodEnd(id)`.
- Other provider errors are returned; L7-10's `deleteMe` answers 502 `upstream_failed` (safe to retry).
- Replaces the stub `CancelSubscription` L7-03 put in `account.go`.
- Write no local columns: the user row is deleted right after.
- Later Dodo events for the deleted customer are recorded and ignored by the webhook (L7-05b `TestWebhookDeletedUserIgnored`).
- Tests: `TestCancelSubscriptionIdempotent`, `TestCancelAlreadyCancelled`, `TestCancelNoSubscription`, `TestCancelBillingOff`, `TestCancelProviderDown`, `TestCancelSubscriptionGone`.

## Gives

- `func (s *Service) CancelSubscription(ctx context.Context, userID uuid.UUID) error`, which satisfies `ports.BillingAccount`.

## Uses

- `Service`, `newServiceForTest` and the stub in `account.go` from L7-03.
- `payments.Provider` (`Subscription`, `CancelAtPeriodEnd`), `ErrNotFound`, `dodotest.NewServer` from L7-02b.
- `GetBillingUser` from L7-01 through `WithUser` (A-05); `ports.BillingAccount` from A-07.

## Out of scope

- The `deleteMe` endpoint that erases the user: L7-10 (it calls this through `ports.BillingAccount`, so it does not wait for this ticket).
- Ignoring later webhooks for the deleted user: L7-05b.

## Done when

`cd server && go test ./internal/service/billing/ -run Cancel -count=1` → `ok`.

## Read first

- Lane overview: [docs/plans/lane-7-billing.md](../../plans/lane-7-billing.md) ("Global Constraints": account deletion, `BILLING`)
- Plan: [plan.md](plan.md)
- docs/architecture.md: "Account deletion", "Billing and quotas"; decisions 12, 41.
- docs/plans/README.md: D16.
