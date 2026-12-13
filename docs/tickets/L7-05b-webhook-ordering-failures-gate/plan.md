# L7-05b: Webhook ordering, failures and deploy gate Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** the webhook stays right under reordering, provider failure, deleted users, old subscriptions and concurrent deliveries; the C-02 payments gate passes.

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-7-billing.md](../../plans/lane-7-billing.md) ("Global Constraints" apply to this ticket).

---

### L7-05b: Webhook ordering, failures and deploy gate

Split from L7-05. Depends on: L7-05a · Blocks: L7-09 · Parallel with: L7-04, L7-06, L7-07 · Size: 1.25 h · Features: billing

**Files**
- Modify: `server/internal/service/billing/apply.go` (stale-subscription guard), `server/internal/service/billing/webhook_test.go`; `server/internal/service/billing/webhook.go` only if a test below shows a gap (all from L7-05a)

**Interfaces**
- Consumes (L7-05a): `func (s *Service) dodoWebhook(rc *river.Client[pgx.Tx]) ...`, `func (s *Service) applySubscription(...)`, the `DodoWebhook` handler field. Produces nothing new.

Algorithm and `applySubscription` as in L7-05a; this part adds step 2 of `applySubscription`:

2. Stale-subscription guard: if `u.dodo_subscription_id` is set and differs from `sub.ID`, and `u.subscription_status == "active"`, and `sub.Status != active`, return nil.

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR) in `webhook_test.go`, set up as in L7-05a (`humatest` + `api.Register(api, newHandlers(s, newRiverForTest(t, env.Pool)))`, `POST /v1/payments/webhook`, `dodotest.Event` bodies, `dodotest.Sign`, the `dodotest` server). Names start with `TestWebhook` (the gate command).
  - `TestWebhookOutOfOrderEndsInDodoState`:
    1. Deliver `subscription.cancelled` (`wh_2`) first; the fake returns `active` with period end `2027-02-15`.
    2. Then deliver `subscription.active` (`wh_1`); the fake returns `active` again.
    3. Final row: `plan='paid'`, `subscription_status='active'`, `paid_until=2027-02-15`.
    4. Variant: `subscription.active`, then `subscription.expired` with the fake returning `expired` and stored `paid_until` in the past → `plan='free'`, `subscription_status='expired'`.
  - `TestWebhookProviderDown500`: `Fail("GET", "/subscriptions", 500, 2)` (both attempts of one provider call) → response 500, body `code == "internal_error"` (the handler returns the raw provider error, never `ierr.New`), no `payment_events` row, user unchanged, **no** `plan_changed` tracked; a redelivery after recovery → 200 and applied.
  - `TestWebhookDeletedUserIgnored` (D16):
    1. A user with `cus_D` and `sub_D`.
    2. Delete the auth user as owner; the cascade removes `app.users`.
    3. Deliver a signed `subscription.cancelled` for `cus_D` with `metadata.user_id` = the deleted id.
    4. Expect 200, a `payment_events` row, `GET` count 0, and no `app.users` row recreated.
  - `TestWebhookOldSubscriptionIgnored` (Review Focus 2):
    1. As owner, the user has `dodo_customer_id='cus_1'`, `dodo_subscription_id='sub_B'`, `subscription_status='active'`, `plan='paid'`, `paid_until=now()+20 days`.
    2. `SetSubscription("sub_A", payments.Subscription{ID: "sub_A", CustomerID: "cus_1", Status: payments.StatusExpired})`.
    3. Deliver a signed `subscription.expired` (`wh_old`) for `sub_A` and `cus_1`.
    4. Expect 200, a `payment_events` row for `wh_old`, the row unchanged (`plan='paid'`, `dodo_subscription_id='sub_B'`, `subscription_status='active'`, same `paid_until`), and no `plan_changed` tracked.
  - `TestWebhookConcurrentDeliveriesSerialised` (Review Focus 3):
    1. As owner, the user has `cus_1`, `sub_1`, `plan='paid'`, `subscription_status='active'`, `paid_until=now()+10 days` (so `on_hold` keeps `paid`).
    2. `SetSubscription("sub_1", {ID: "sub_1", CustomerID: "cus_1", Status: on_hold}, {ID: "sub_1", CustomerID: "cus_1", Status: active, PeriodEnd: 2027-02-15})`: the first `GET` returns `on_hold`, every later one `active`.
    3. Two goroutines deliver at once: `subscription.on_hold` (`wh_c1`) and `subscription.active` (`wh_c2`), both for `sub_1`; wait for both.
    4. Expect both 200, `GET` count 2, two `payment_events` rows, final `subscription_status='active'`, `plan='paid'`, `paid_until=2027-02-15`. The fetch happens after the row lock, so the second locker fetches `active` and commits last.
- [ ] Step 2: `cd server && go test ./internal/service/billing/ -run 'TestWebhook(OutOfOrderEndsInDodoState|ProviderDown500|DeletedUserIgnored|OldSubscriptionIgnored|ConcurrentDeliveriesSerialised)' -count=1` → FAIL (at least `TestWebhookOldSubscriptionIgnored` until the guard exists).
- [ ] Step 3: implement the stale-subscription guard in `apply.go`; fix `webhook.go` where a test shows a gap.
- [ ] Step 4: `cd server && go test ./internal/service/billing/ -run 'Webhook|IsolationWebhook' -count=1` → PASS; then, once, the same command with `-race -count=3` → PASS (a flake check for the concurrency test; the gate below stays `-count=1`, as C-02 runs it).

**Done when:** `cd server && go test ./pkg/payments/... -count=1 && go test ./internal/service/billing/ -run 'TestWebhook|TestIsolation' -race -count=1` → `ok` twice. This is the C-02 payments gate.
