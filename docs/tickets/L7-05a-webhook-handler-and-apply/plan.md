# L7-05a: Webhook handler and `applySubscription` Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** the signed Dodo webhook: verify, dedupe, find the user, re-fetch the subscription and write the plan in one transaction.

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-7-billing.md](../../plans/lane-7-billing.md) ("Global Constraints" apply to this ticket).

---

### L7-05a: Webhook handler and `applySubscription`

Split from L7-05. Depends on: L7-01, L7-03 · Blocks: L7-05b, L7-07 · Parallel with: L7-04, L7-06 · Size: 1.75 h · Features: billing

**Files**
- Create: `server/internal/service/billing/webhook.go`, `server/internal/service/billing/apply.go`, `server/internal/service/billing/webhook_test.go`
- Modify: `server/internal/app/services.go` (`DodoWebhook` field in `newHandlers`)

**Interfaces**
- Consumes: `dto.DodoWebhookInput` (A-03: `WebhookID string` with tag `header:"webhook-id"`, `WebhookTimestamp string` with `header:"webhook-timestamp"`, `WebhookSignature string` with `header:"webhook-signature"`, `RawBody []byte`), `dto.DodoWebhookOutput`, `*river.Client[pgx.Tx]` (api mode, insert-only), `payments.Provider`.
- Produces:
  - `func (s *Service) dodoWebhook(rc *river.Client[pgx.Tx]) func(context.Context, *dto.DodoWebhookInput) (*dto.DodoWebhookOutput, error)`
  - `func (s *Service) applySubscription(ctx context.Context, tx pgx.Tx, rc *river.Client[pgx.Tx], userID uuid.UUID, u dbgen.GetBillingUserForUpdateRow, sub payments.Subscription) (planChange *[2]string, err error)`. It returns `{from, to}` when the plan changed, so the caller tracks `plan_changed` after the commit. L7-07 reuses it.

Algorithm (the order is the point; everything else follows from the tests):

```
off → ierr.New(ierr.CodeNotFound, "not found")
hdr := http.Header{webhook-id: in.WebhookID, webhook-timestamp: in.WebhookTimestamp, webhook-signature: in.WebhookSignature}
ev, err := s.pay.VerifyWebhook(in.RawBody, hdr)
    err != nil → ierr.New(ierr.CodeInvalidSignature, "invalid webhook signature")   // log billing_webhook_rejected
if PaymentEventSeen(ev.ID) → 200                                        // cheap replay exit, no provider call
subs := ev.SubscriptionIDs when ev.Kind != KindOther, else none
user := WithSystem(user_for_dodo_customer(ev.CustomerID)) ?? uuid.Parse(ev.Metadata["user_id"])
if len(subs)==0 || user unknown → WithSystem(InsertPaymentEvent) → 200   // warn billing_webhook_unknown_user when subs>0
WithUser(user, tx):
    if InsertPaymentEvent(ev.ID, ev.Type) == 0 → return nil             // raced replay
    u := GetBillingUserForUpdate (no row → return nil: account deleted)  // row lock serialises deliveries per user
    for each sub id: sub := pay.Subscription (ErrNotFound → log, skip; other error → return err)
                     change = applySubscription(tx, rc, user, u, sub)
any error → s.an.CaptureError(ctx, err, {webhook_id, event_type, op}) → return the raw error, not ierr.New,
            so A-03's 5xx handler answers 500 {code: "internal_error"} (rolled back, Dodo retries)
else → if change: track(user, "plan_changed", {from, to})   // after commit only
     → 200
```

`applySubscription`:
1. Customer guard: if `u.dodo_customer_id` is set and differs from `sub.CustomerID`, log error `billing_customer_mismatch`, call `CaptureError` with the same tags, and return nil.
2. (Stale-subscription guard: added in L7-05b.)
3. Compute `decide(...)`, then `UpdatePlan(plan, string(sub.Status), sub.ID, sub.CustomerID, paidUntil)`, with `paidUntil` as `pgtype.Timestamptz{Time: *p, Valid: p != nil}`.
4. If `u.plan != "paid"` and `plan == "paid"`, call `rc.InsertTx(ctx, tx, jobs.RequeueOverQuota{UserID: userID}, nil)`. Phase A's `InsertOpts` gives the queue and uniqueness among unfinished jobs.
5. When the plan changes, log `billing_plan_changed` with `user_id`, `from`, `to`, `subscription_status`, and return the change; `plan_changed` is tracked after the commit.

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR) in `webhook_test.go`. All go through `humatest` + `api.Register(api, newHandlers(s, newRiverForTest(t, env.Pool)))` with `POST /v1/payments/webhook`, `dodotest.Event` bodies (`dodotest.EventRaw` where noted), `dodotest.Sign`, and the `dodotest` server. Names start with `TestWebhook` (the gate command).
  - `TestWebhookBadSignature`: the header signed with another key → 400, body `code == "invalid_signature"`; `GET /subscriptions` count 0; no `payment_events` row.
  - `TestWebhookStaleTimestamp`: `ts = now-6m`, correctly signed → 400; `ts = now+6m` → 400; `ts = now-4m` → 200.
  - `TestWebhookReplayAppliedOnce`: the same `webhook-id` twice → both 200; `GET` count 1; one `payment_events` row; one `requeue_over_quota` job for the user.
  - `TestWebhookCheckoutActivePaidAndRequeue`: free user with `dodo_customer_id='cus_1'` and 2 `over_quota` items; `subscription.active` → `plan='paid'`, `plan_updated_at` not null, `dodo_subscription_id='sub_1'`, exactly 1 `requeue_over_quota` job with `UserID == user.ID`, and the `track` recorder holds exactly one `plan_changed` with props `{from: "free", to: "paid"}`. A second delivery, `subscription.renewed` with a new `webhook-id` `wh_2` and the same `sub_1`, adds no requeue job and no `plan_changed`.
  - `TestWebhookMetadataFallback`: the user has no `dodo_customer_id`; the event names `cus_9` (unknown to the database) and `metadata.user_id = user.ID`; `SetSubscription("sub_1", payments.Subscription{ID: "sub_1", CustomerID: "cus_9", Status: payments.StatusActive, PeriodEnd: next})` → `plan='paid'`, and `dodo_customer_id='cus_9'` (taken from the subscription).
  - `TestWebhookPaymentFailedRefetches`: `EventRaw("payment.failed", {subscription_ids: ["sub_1"], customer: {customer_id: "cus_1"}})` → `GET /subscriptions/sub_1` count 1; with `subscription_ids: []` (new `webhook-id`) → 200, recorded, `GET` count 0.
  - `TestWebhookUnknownTypeRecorded` (Review Focus 1): signed `EventRaw("brand.new", {customer: {customer_id: "cus_1"}})` → 200, a `payment_events` row with `type='brand.new'`, `GET` count 0.
  - `TestWebhookUnknownCustomer`: customer and metadata unknown → 200, recorded, user rows unchanged.
  - `TestWebhookBillingOff404`: off → 404, body `code == "not_found"`, for a correctly signed body (checkout's off code is `billing_disabled`; the webhook's is `not_found`).
  - `TestIsolationWebhookTouchesOnlyOwner`: A has `cus_A`, B has `cus_B`; an event for `cus_A` changes only A's row (B's `plan`, `plan_updated_at` unchanged).
- [ ] Step 2: `cd server && go test ./internal/service/billing/ -run 'TestWebhook(BadSignature|StaleTimestamp|ReplayAppliedOnce|CheckoutActivePaidAndRequeue|MetadataFallback|PaymentFailedRefetches|UnknownTypeRecorded|UnknownCustomer|BillingOff404)|TestIsolationWebhook' -count=1` → FAIL.
- [ ] Step 3: implement `webhook.go`, `apply.go` (steps 1 and 3-5 above), and the handler field.
- [ ] Step 4: run → PASS.

**Done when:** `cd server && go test ./internal/service/billing/ -run 'TestWebhook(BadSignature|StaleTimestamp|ReplayAppliedOnce|CheckoutActivePaidAndRequeue|MetadataFallback|PaymentFailedRefetches|UnknownTypeRecorded|UnknownCustomer|BillingOff404)|TestIsolationWebhook' -count=1` → `ok`.
