# L7-08: `CancelSubscription` (account deletion) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** `CancelSubscription` (account deletion)

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-7-billing.md](../../plans/lane-7-billing.md) ("Global Constraints" apply to this ticket).

---

### L7-08: `CancelSubscription` (account deletion)

Depends on: L7-03 · Blocks: L7-09 · Parallel with: L7-04 … L7-07 · Size: 0.5 h · Features: billing

**Files**
- Modify: `server/internal/service/billing/account.go` (replace L7-03's stub `CancelSubscription`)
- Create: `server/internal/service/billing/account_test.go`

**Interfaces**
- Produces: `func (s *Service) CancelSubscription(ctx context.Context, userID uuid.UUID) error`, which satisfies `ports.BillingAccount`.

Behaviour (D16):
- Off → nil.
- Read `dodo_subscription_id` with L7-01's `GetBillingUser` (`WithUser`, no lock); none → nil.
- Call `pay.Subscription`:
  - status `cancelled`, `expired` or `failed`, or `CancelAtPeriodEnd` already true → nil;
  - `ErrNotFound` → nil, logged `billing_cancel_missing`;
  - otherwise `pay.CancelAtPeriodEnd(id)`: no refund, no further renewal.
- Other provider errors are returned; L7-10's `deleteMe` answers 502 `upstream_failed` (safe to retry).
- Local columns are not written: the user row is deleted right after.
- After deletion, Dodo still sends events for that customer (the period-end `subscription.cancelled`/`expired`, and possibly an `updated` for this change). `app.user_for_dodo_customer` returns NULL and `metadata.user_id` names no row, so the webhook records the event and answers 200 (L7-05b `TestWebhookDeletedUserIgnored`).

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR):
  - `TestCancelSubscriptionIdempotent`: the fake returns `active` with `cancel_at_next_billing_date:false`, then `active` with `true` → two calls both nil; `PATCH` count 1.
  - `TestCancelAlreadyCancelled`: the fake returns `cancelled` → nil, `PATCH` count 0.
  - `TestCancelNoSubscription`: nil, 0 provider calls.
  - `TestCancelBillingOff`: nil, 0 calls.
  - `TestCancelProviderDown`: `Fail("GET", "/subscriptions", 503, 2)` (both attempts of one call) → non-nil error, `PATCH` count 0.
  - `TestCancelSubscriptionGone`: `GET` 404 → nil.
- [ ] Step 2: `cd server && go test ./internal/service/billing/ -run Cancel -count=1` → FAIL.
- [ ] Step 3: implement.
- [ ] Step 4: run → PASS.

**Done when:** `cd server && go test ./internal/service/billing/ -run Cancel -count=1` → `ok`.
