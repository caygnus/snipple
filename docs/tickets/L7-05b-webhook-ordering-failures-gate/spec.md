---
id: L7-05b
title: "Webhook ordering, failures and deploy gate"
lane: lane-7-billing
size_h: 1.25
waits_for: [L7-05a]
blocks: [L7-09]
features: []
split_from: L7-05
---

# L7-05b: Webhook ordering, failures and deploy gate

## Why

Dodo retries and reorders webhooks, and a user can re-subscribe or delete their account between events. This part proves the webhook still ends in Dodo's real state in those cases, and it owns the payments deploy gate that C-02 runs.

## What it must do

- Add the stale-subscription guard to `applySubscription`: if the stored `dodo_subscription_id` is set and differs from `sub.ID`, the stored status is `active`, and `sub.Status` is not `active`, change nothing (Review Focus 2).
- Out-of-order events end in Dodo's state: `cancelled` then `active`, both re-fetching `active` → `paid`, `active`, `paid_until=2027-02-15`; `active` then `expired` with a past `paid_until` → `free`, `expired`.
- Provider down (`GET /subscriptions` 500 on both attempts): the handler returns the raw error (not `contract.Err`), so the response is 500 with `code == "internal_error"`, no `payment_events` row, user unchanged, no `plan_changed`; a later redelivery → 200 and applied.
- Deleted user (D16): an event for a removed user → 200, event recorded, no provider call, no `app.users` row recreated.
- Old subscription (Review Focus 2): stored `sub_B` `active`; a late `subscription.expired` for `sub_A` (fake returns `expired`) → 200, recorded, row unchanged.
- Two deliveries for one user at once (`wh_c1` `on_hold`, `wh_c2` `active`; the fake answers `on_hold` to the first `GET` and `active` after) are serialised by the row lock; the final status is `active` (Review Focus 3).
- Step 4 of the plan runs the webhook suite once with `-race -count=3` as a flake check; the gate itself is `-race -count=1`.
- Tests: `TestWebhookOutOfOrderEndsInDodoState`, `TestWebhookProviderDown500`, `TestWebhookDeletedUserIgnored`, `TestWebhookOldSubscriptionIgnored`, `TestWebhookConcurrentDeliveriesSerialised`.

## Gives

- Nothing other tickets use. It completes `applySubscription` (stale guard) and passes the C-02 payments gate.

## Uses

- `dodoWebhook`, `applySubscription`, the `DodoWebhook` handler field from L7-05a.
- `dodotest.NewServer`, `Fail`, `SetSubscription` from L7-02b; `dodotest.Sign`, `dodotest.Event` from L7-02a.
- `GetBillingUserForUpdate` (row lock) from L7-01; `testdb`, `Env.Owner` from A-05; `newRiverForTest` from L7-03.

## Out of scope

- The main webhook path and its tests: L7-05a.
- The daily sync that downgrades lapsed users: L7-07. The end-to-end lane check: L7-09.

## Done when

`cd server && go test ./pkg/payments/... -count=1 && go test ./internal/service/billing/ -run 'TestWebhook|TestIsolation' -race -count=1` → `ok` twice. This is the C-02 payments gate.

## Read first

- Lane overview: [docs/plans/lane-7-billing.md](../../plans/lane-7-billing.md) ("Global Constraints": provider errors on the webhook path; "Review Focus" 2 and 3)
- Plan: [plan.md](plan.md)
- docs/architecture.md: "Billing and quotas", "Account deletion"; decisions 11, 12.
- docs/plans/README.md: D16.
