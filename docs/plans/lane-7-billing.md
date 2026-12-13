# Lane 7: Billing, Account and Export Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Hosted users can upgrade through Dodo Payments' hosted checkout and manage the plan in Dodo's customer portal. `users.plan` follows Dodo's real subscription state. Over-quota items are requeued: all of them on upgrade, live saves only at each month start (D14), text first (D15). Deleting the account sets the subscription to cancel at period end (D16).

**Scope after the rebalance (D45):** billing (L7-01…L7-09), plus three tickets moved from the two heaviest lanes because they need only Phase A: account (`getConfig`, `getMe`, `updateMe`, `deleteMe`, `assetlinks.json`; L7-10, was L1-11), export (L7-11, was L1-12) and the YouTube, TikTok and Reddit `MetadataSource` adapters (L7-12, was L2-09). Total ≈ 20.5 h.

**Architecture:** Two packages, following architecture "Blocks and layers" (decision 33).

`server/pkg/payments` is a generic block: a `Provider` interface (`CreateCustomer`, `Checkout`, `Portal`, `Subscription`, `CancelAtPeriodEnd`, `VerifyWebhook`), the Dodo implementation over `dodopayments-go`, a `dodotest` fake API, its own `fx.Module` and README. It has no Snipple imports.

`server/internal/service/billing` holds the domain rules:
- plan mapping and the `users` billing columns;
- the webhook transaction: it inserts the `webhook-id` into `app.payment_events`, locks the user row, re-fetches the subscription through `Provider`, writes the plan and enqueues `requeue_over_quota`, all in one transaction, so a crash or a provider error rolls everything back and Dodo retries;
- the requeue worker and the daily `monthly_quota_reset`;
- `ports.BillingAccount` and the three Huma handlers.

Cross-user lookups go only through three SECURITY DEFINER functions in block 00700.

**Tech Stack:** Go 1.27.1, `github.com/dodopayments/dodopayments-go` v1.129.0 (in `pkg/payments` only), Huma v2 (`humatest`), fx, pgx v5, sqlc, goose v3, River v0.51.2 (`rivertest`), zap, Phase A `internal/analytics` (PostHog), stdlib `crypto/hmac` (test signatures), `net/http/httptest` (fake Dodo API).

**Spec:** `docs/architecture.md`: "Blocks and layers" (Payments row and rules), "Billing and quotas", "Account deletion", "Logging", "Product analytics, errors and flags (PostHog)", decisions 9, 11, 19, 33, 35 (PostHog replaces Sentry), 37 (soft delete). `docs/plans/phase-a-foundation.md`:
- "Block and package ownership" (`pkg/payments` and `internal/service/billing` are Lane 7's);
- A-02 (billing config keys, including `billing.upgrade_enabled`);
- A-03 (`createCheckoutSession`, `createPortalSession`, `dodoWebhook`);
- A-04 (`app.users` billing columns, `app.payment_events`, the SECURITY DEFINER rule, prefixed `text` ids with no database default, decision 55);
- A-07 (`jobs.MonthlyQuotaReset`, `jobs.RequeueOverQuota`, `jobs.ProcessItem`, `ports.BillingAccount`, fx groups, the `pkg/payments` skeleton);
- the item lifecycle (`over_quota → queued` is Lane 7's).

Also `docs/roadmap.md` Lane 7, and `docs/plans/phase-c-integrate-ship.md` C-02 (gate row), C-03 (path 4) and C-08d ("Dodo live").

## Global Constraints

- **Directories.** `server/pkg/payments/` (block) and `server/internal/service/billing/` (domain), plus `server/internal/db/migrations/007xx_*.sql`. Migration block 00700-00799.
- **Block rules (depguard).** `pkg/payments` imports only the stdlib, `dodopayments-go`, the standard-webhooks Go lib (`github.com/standard-webhooks/standard-webhooks/libraries`, the SDK's own dependency), `go.uber.org/fx`, and its own `Config`. It never imports `internal/*`, Snipple types or another `pkg/*`. It knows nothing about users, plans or the schema. Its tests need no database.
- **`BILLING`** (`billing.mode`): `on` | `off`, default `off`. When `off`:
  - `createCheckoutSession` and `createPortalSession` return 404 `billing_disabled`;
  - `dodoWebhook` returns 404 `not_found`;
  - `CancelSubscription` returns nil;
  - the domain never calls the `Provider`.
- **`BILLING_UPGRADE_ENABLED`** (`billing.upgrade_enabled`, default `true`; D34). With `BILLING=on` and `false`, `createCheckoutSession` returns 409 `upgrade_unavailable` and creates no Dodo customer. The portal and the webhook still work.
- **Dodo client** (in `payments.NewDodo` only): `dodopayments.NewClient(option.WithBearerToken(cfg.APIKey), option.WithBaseURL(base), option.WithRequestTimeout(cfg.Timeout), option.WithMaxRetries(1))`.
  - `base` is `https://test.dodopayments.com/` for `test_mode`, `https://live.dodopayments.com/` for `live_mode`, or `cfg.BaseURL` when set (tests).
  - Always pass an explicit base URL. `NewClient` defaults to **live**, and also reads `DODO_PAYMENTS_BASE_URL` from the environment, which would beat a default-environment option (SDK `client.go`, `option/requestoption.go`).
  - `Timeout` defaults to 10 s.
- **Webhook route:** `POST /v1/payments/webhook`, no auth, `RawBody` ≤ 64 KB (contract `MaxBodyBytes`).
- **Webhook signature:** `Provider.VerifyWebhook` calls `standardwebhooks.NewWebhook(cfg.WebhookKey)` and `.Verify(raw, headers)` from the standard-webhooks Go lib v1.4.2 directly, not the SDK's `Webhooks.Unwrap` (which also unmarshals into the SDK union, so a parse failure would look like a bad signature):
  - HMAC-SHA256 over `{webhook-id}.{webhook-timestamp}.{body}`;
  - key = the base64-decoded secret after `whsec_`;
  - header `v1,<base64>`, and a space-separated list is accepted;
  - timestamp tolerance `5 * time.Minute` in both directions.

  Any verify failure → `payments.ErrInvalidSignature` → 400 `invalid_signature`. A body that fails to decode after a good signature → `KindOther`, no error → recorded, 200.
- **Webhook timing:** every delivery answers within Dodo's 30 s timeout. That allows one provider call per subscription, with a 10 s timeout and 1 retry.
- **Dedupe:** `webhook-id` is inserted into `app.payment_events` in the **same transaction** as the `app.users` write. A conflict means the event was already applied: answer 200 and skip.
- **Source of truth:** plan state comes only from `Provider.Subscription(id)`. From the event, the domain uses only `Event.{ID, Type, Kind, SubscriptionIDs, CustomerID, Metadata["user_id"]}`.
- **Checkout:** metadata key `user_id` (the Snipple user UUID). Checkout and portal `return_url`: `<WEB_APP_URL>/settings?billing=return` (Lane 4b's route).
- **Requeue:** 100 items per transaction. Requeued items get `jobs.ProcessItem{UserID, ItemID, Depth: "text", Live: false}`; with `Live=false`, Phase A's `InsertOpts` puts it on `bulk` at priority 3 (D15).
- **`monthly_quota_reset`:** periodic, daily at 00:05 UTC.
  - On UTC day 1 it requeues over-quota items with `source <> 'import'` only (D14). An upgrade requeues every over-quota item, imports included.
  - The lapsed-plan sync runs every day.
- **Account deletion:** `CancelSubscription` calls `Provider.CancelAtPeriodEnd`, which sets Dodo's `cancel_at_next_billing_date = true` (D16): no refund, no further renewal.
- **Provider errors on the webhook path:** a provider error other than `ErrNotFound` → 500 (generic body), the transaction rolls back, and Dodo retries (8 attempts over about 27 h).
- **Ids** are `<prefix>_<ulid>` strings (D11, decision 55): Go supplies them, with no database default. Go code and tests that make an id use `types.GenerateUIDWithPrefix(types.Prefix<Kind>)`, never `uuid.New*`. Test fixtures set item ids with `types.GenerateUIDWithPrefix(types.PrefixItem)`.
- **Soft delete** (architecture decision 37): every query in `internal/repository/postgres/billing/queries.sql` that reads or updates `app.items` filters `record_status = 'active'`, so an archived over-quota item is never requeued. This covers `OverQuotaBatch`, `RequeueItems`, `app.users_with_live_over_quota()` and the partial index. `app.users` and `app.payment_events` have no `record_status`. A-09's `TestQueriesFilterArchived` checks the rule; this lane's behavioural tests are named `TestArchived…`.
- **Analytics** (architecture decision 35, Phase A `internal/analytics`):
  - A plan change emits `plan_changed {from, to}` through the `*analytics.Client` method `Track(ctx, userID, "plan_changed", map[string]any{"from": old, "to": new})` (A-02), only **after** the transaction commits, so a rolled-back delivery never emits.
  - Webhook failures call the method `CaptureError(ctx, err, tags)` on the same client. That covers provider/DB errors, `billing_customer_mismatch`, and subscription events for unknown users. Tags are `webhook_id`, `event_type` and `op`; never user content, emails or keys.
  - Errors from the River jobs reach PostHog through Phase A's job middleware.
- **Never logged:** API key, webhook key, signatures, customer email or name, checkout/portal URLs. Log `user_id`, `webhook_id`, `event_type`, `subscription_status` and plan transitions.

## Review Focus

1. **A validly signed event type the SDK's union doesn't know, or a body it can't parse.** The SDK's `Unwrap` both verifies and unmarshals, so `VerifyWebhook` verifies with `standardwebhooks` directly and decodes a minimal struct itself. A parse failure after a good signature must not become a 400 that Dodo retries until it disables the endpoint.
   - Block test `TestVerifyWebhookUnknownType` (L7-02a): a signed `{"type":"subscription.brand_new_event",...}` → no error, `Kind == KindSubscription`.
   - Block test `TestVerifyWebhookBadPayload` (L7-02a): a signed `subscription.active` whose `data` is not an object → no error, `Kind == KindOther`.
   - Domain test `TestWebhookUnknownTypeRecorded` (L7-05a/b): a signed `{"type":"brand.new",...}` → 200, row in `payment_events`, no provider call.
2. **An event for an old subscription after the user re-subscribed.** A late `subscription.expired` for subscription A must not downgrade a user whose stored subscription B is `active`. Test `TestWebhookOldSubscriptionIgnored` (L7-05a/b).
3. **Two deliveries for one user at the same moment.** Without the row lock, the slower re-fetch can commit older state last. Test `TestWebhookConcurrentDeliveriesSerialised` (L7-05a/b): the fake returns `on_hold` on the first `GET` and `active` on the second; two goroutines deliver; the final `subscription_status` is `active`.
4. **Requeue ping-pong.** The pipeline can set a requeued item back to `over_quota` while the job is still looping. Test `TestRequeueVisitsEachItemOnce` (L7-06): between batches the test flips the first batch back to `over_quota`; the job ends, and each item has exactly one `process_item` job.
5. **A subscription that never got paid.** `pending`, or `failed` on the first payment, carries a future period end; it must stay free. Test `TestDecide` rows `pending`/`failed` with nil `paid_until` → `free` (L7-03).

## Feature coverage

Lane 7 owns no product feature F01-F17. It owns "billing", one of the README's "required to ship" rows.

| Feature id | Tickets |
|---|---|
| — (billing, required to ship) | L7-01 … L7-09 |
| Account deletion, getMe/updateMe, getConfig, assetlinks | L7-10 |
| F16 Export all your data | L7-11 |
| F02 (part): metadata lookups for YouTube, TikTok, Reddit | L7-12 |
| F15-adjacent: quota limits read `users.plan` written here (quota itself is Lane 1) | L7-05a/b, L7-07 |

## What this lane needs from others

| Item | Phase A artifact / port / job | Implemented by | Used until then |
|---|---|---|---|
| Operations and `api.Handlers` fields `CreateCheckoutSession`, `CreatePortalSession`, `DodoWebhook`; `ierr.New`; `UrlResponse` | A-03 | Phase A | — (frozen at A-GATE) |
| `app.users` columns `plan`, `dodo_customer_id`, `dodo_subscription_id`, `subscription_status`, `plan_updated_at`, `email`; `app.payment_events(webhook_id, type, received_at)` | A-04 | Phase A | — |
| `db.WithUser`, `db.WithSystem`, `testdb.New`, `Env.NewUser`, `Env.Owner` | A-05 | Phase A | — |
| `jobs.RequeueOverQuota` (unique `ByArgs` among unfinished states), `jobs.MonthlyQuotaReset`, `jobs.ProcessItem` (with `Live bool`) | A-07 | Phase A | — |
| `pkg/payments` skeleton (`internal/app/services.go`, README) listed in api and worker modes | A-07 | Lane 7 fills it (L7-02a/b) | — |
| `ports.BillingAccount` + `fx.Annotate(billing.NewAccount, fx.As(new(ports.BillingAccount)))` | A-07 | Lane 7: L7-03 replaces the binding with `func(s *Service) ports.BillingAccount { return s }` and a nil `CancelSubscription` stub; L7-08 makes it real | L7-10 and Lane 1 tests use `portstest.FakeBilling` |
| Insert-only `*river.Client[pgx.Tx]` in api mode; full client in worker mode; groups `handlers`, `workers`, `periodic` | A-07 | Phase A | — |
| `config.billing.*` incl. `upgrade_enabled`; `cfg.BillingEnabled()`, `cfg.WebAppURL()` | A-02 | Phase A | — |
| Items reach `over_quota` | Lane 1 pipeline (`Quota.Reserve` false) | Lane 1 | Tests insert items with `status='over_quota'` through `Env.Owner` |
| `users.plan` picks limits | Lane 1 `quota` | Lane 1 | Lane 7 tests assert `users.plan` only |
| `cfg.PlanLimits(plan)` shared with Lane 1's `quota` | A-02 | Phase A | — |
| `process_item` accepts `Depth:"text"` for a requeued item whose media is gone; the item deepens when opened (D15) | Lane 1 pipeline | Lane 1 | Not exercised; C-03 path 4 checks it |
| Billing screen calls `createCheckoutSession`/`createPortalSession` and shows "Paid plan coming soon" on 409 `upgrade_unavailable`; returns to `/settings?billing=return` | Lane 4b web app | Lane 4 | `curl` in L7-09 and the runbook |
| Dodo API | external | Dodo | `pkg/payments/dodotest` (an `httptest.Server`), injected through `payments.Config.BaseURL` |

## Ticket graph

```mermaid
graph LR
  G[A-GATE] --> L01[L7-01 migration + SQL]
  G --> L02[L7-02a/b pkg/payments block]
  L02 --> L03[L7-03 domain Service + decide + IsPaid]
  L01 --> L03
  L01 --> L04[L7-04 checkout + portal]
  L03 --> L04
  L01 --> L05[L7-05a/b webhook - deploy gate]
  L03 --> L05
  L01 --> L06[L7-06 requeue_over_quota]
  L03 --> L06
  L05 --> L07[L7-07 monthly_quota_reset + lapse sync]
  L06 --> L07
  L03 --> L08[L7-08 CancelSubscription]
  L04 --> L09[L7-09 lane done check]
  L05 --> L09
  L07 --> L09
  L08 --> L09
  G --> L10[L7-10 account]
  G --> L11[L7-11 export]
  G --> L12[L7-12 MetadataSources]
  L10 & L11 & L12 --> L09
```

| Track | Tickets in order |
|---|---|
| A (critical: gate tests) | L7-02a/b → L7-03 (after L7-01) → L7-05a/b → L7-07 → L7-09 |
| B | L7-01 → L7-06 (after L7-03) → L7-04 → L7-08 |
| C (any gap, no dependencies) | L7-10, L7-11, L7-12 |

L7-01 and L7-02a/b touch different packages and start together. L7-04 and L7-05a/b both add one field to `newHandlers` in `internal/app/services.go`: a one-line merge.

## Tickets

Each ticket is its own folder under [docs/tickets/](../tickets/README.md): `spec.md` (what and why) and `plan.md` (build steps and proposed tests). The front-matter in each `spec.md` is the source for sizes and dependencies; IDs in the graph above that end in a letter range (for example `L1-08a–c`) were split.

| Ticket | Title | Size | Waits for |
|---|---|---|---|
| [L7-01](../tickets/L7-01-migration-and-sql/spec.md) | Migration and SQL | 1.5 h | A-GATE |
| [L7-02a](../tickets/L7-02a-payments-types-webhook-verify/spec.md) | `pkg/payments` types and webhook verification | 1.5 h | A-GATE |
| [L7-02b](../tickets/L7-02b-payments-dodo-api-calls/spec.md) | `pkg/payments` Dodo API calls, fake server and module | 1.5 h | L7-02a |
| [L7-03](../tickets/L7-03-domain-service-and-plan-decision/spec.md) | Domain service and plan decision | 1.25 h | L7-01, L7-02a, L7-02b |
| [L7-04](../tickets/L7-04-checkout-and-portal/spec.md) | Checkout and portal | 1.5 h | L7-01, L7-03 |
| [L7-05a](../tickets/L7-05a-webhook-handler-and-apply/spec.md) | Webhook handler and `applySubscription` | 1.75 h | L7-01, L7-03 |
| [L7-05b](../tickets/L7-05b-webhook-ordering-failures-gate/spec.md) | Webhook ordering, failures and deploy gate | 1.25 h | L7-05a |
| [L7-06](../tickets/L7-06-requeue-over-quota-worker/spec.md) | `requeue_over_quota` worker | 1.5 h | L7-01, L7-03 |
| [L7-07](../tickets/L7-07-monthly-quota-reset-and-lapsed/spec.md) | `monthly_quota_reset` and lapsed-plan sync | 1.75 h | L7-05a, L7-06 |
| [L7-08](../tickets/L7-08-cancelsubscription-account-deletion/spec.md) | `CancelSubscription` (account deletion) | 0.5 h | L7-03 |
| [L7-09](../tickets/L7-09-lane-done-check/spec.md) | Lane done check | 1.5 h | L7-04, L7-05b, L7-06, L7-07, L7-08, L7-10, L7-11, L7-12 |
| [L7-10](../tickets/L7-10-account-was-l1-11-getconfig/spec.md) | Account (was L1-11) (getConfig, getMe, updateMe, deleteMe, assetlinks.json) | 2.0 h | A-GATE |
| [L7-11](../tickets/L7-11-export-was-l1-12-json/spec.md) | Export (was L1-12) (JSON and CSV) | 1.0 h | A-GATE |
| [L7-12](../tickets/L7-12-adapters-metadatasource-was-l2-09/spec.md) | Adapters' `MetadataSource` (was L2-09) | 2.0 h | A-GATE |

## Runbook

### Part 1: Dodo test mode (local, and staging for C-03 path 4)

1. In the Dodo dashboard (Test Mode on), create product "Snipple Paid" as a monthly subscription and copy its id to `DODO_PRODUCT_ID`. Create an API key → `DODO_PAYMENTS_API_KEY`. Set `BILLING=on`, `BILLING_UPGRADE_ENABLED=true` and `DODO_PAYMENTS_ENVIRONMENT=test_mode`.
2. Webhook delivery:
   - **Local:** install Dodo's CLI; `dodo login` (choose Test Mode); `dodo wh listen` forwarding to `http://localhost:8080/v1/payments/webhook`. Put the secret it shows in `DODO_PAYMENTS_WEBHOOK_KEY`.
   - **Staging:** Developer → Webhooks → add the endpoint `https://<domain>/v1/payments/webhook`. Subscribe to the eight handled events plus `subscription.past_due`, `subscription.paused`, `subscription.unpaused` and `subscription.plan_changed`. Copy the signing secret into Infisical `staging`/`prod`.
   - `dodo wh trigger` sends **unsigned** mocks, so the endpoint answers 400 to them; that is expected. For signed samples, use the dashboard's **Testing → Send example**; save one body per handled type to replace L7-02a's synthetic fixtures.
3. `curl -s -X POST -H "Authorization: Bearer $TOKEN" localhost:8080/v1/billing/portal` → 409 `no_customer`.
4. `curl -s -X POST -H "Authorization: Bearer $TOKEN" localhost:8080/v1/billing/checkout` → `{"url": "https://test.checkout.dodopayments.com/…"}`. Open it and pay with **4242 4242 4242 4242**, expiry 06/32, CVV 123. In India, use 4576 2389 1277 1450; UPI `success@upi` needs billing country IN and currency INR.
5. Within seconds, `GET /v1/me` shows `plan: "paid"`, and the worker log shows `billing_plan_changed` and `billing_requeued`.
6. `POST /v1/billing/portal` → open the link and cancel. Dodo does one of two things:
   - it sets `cancel_at_next_billing_date`: the status stays `active` and the plan stays `paid`;
   - it cancels now: the status becomes `cancelled`, the plan stays `paid` until `paid_until`, then the next 00:05 UTC sync makes it free.

   To see free at once in a test, cancel in the dashboard **and** set `paid_until = now() - interval '1 minute'` for that user as owner, then run the `monthly_quota_reset` job from the River dashboard.
7. Declines: **4000 0000 0000 0002** → the checkout fails and the plan stays free. Renewal failure: subscribe with **4000 0000 0000 0341** (expiry 12/34) → at renewal Dodo sends `on_hold`; the plan stays paid until `paid_until`, then free.
8. Replay: in the dashboard, open the delivered message → **Resend** → the log shows `billing_webhook_duplicate`, and nothing changes.
9. D34: set `BILLING_UPGRADE_ENABLED=false` → checkout returns 409 `upgrade_unavailable`, and `GET /v1/config` shows `upgrade_enabled: false`.

### Part 2: Go-live for C-08d

1. Wait until Dodo approves the business (live mode enabled). Until then, hosted runs per D34 (`BILLING=on`, `BILLING_UPGRADE_ENABLED=false`).
2. With Live Mode on, create the same product (live ids differ) and a live API key.
3. Add the live webhook endpoint `https://<domain>/v1/payments/webhook` with the same event list as Part 1 step 2, and copy the live signing secret.
4. In Infisical `prod`, set `DODO_PAYMENTS_API_KEY`, `DODO_PAYMENTS_WEBHOOK_KEY`, `DODO_PRODUCT_ID` (live values), `DODO_PAYMENTS_ENVIRONMENT=live_mode`, with `BILLING=on`. `BILLING_UPGRADE_ENABLED=true` (decision 52: flip the flag, then test). Test keys never go in `prod` after this.
5. In the Dodo dashboard, set the customer portal's return URL and the business name and branding.
6. Redeploy with Kamal (hosted, architecture decision 39): `kamal deploy`. `.kamal/secrets` reads Infisical `prod` at deploy time (A-10), so the new values reach the containers.
7. Right after the deploy, the owner makes one real upgrade with a real card (checkout needs the flag on) → `GET /v1/me` shows `paid`. Then refund it from the Dodo dashboard and cancel in the portal. Confirm the plan returns to free after `paid_until`, or at once if the cancel was immediate and you force the sync as in Part 1 step 6.
8. For the hour after go-live, watch PostHog error tracking and the logs for `billing_webhook_rejected`. A burst of them means a wrong webhook secret.
9. If step 7 or 8 fails, set `BILLING_UPGRADE_ENABLED=false` in Infisical `prod` and run `kamal deploy` again → `GET /v1/config` shows `upgrade_enabled: false`, and the app says "Paid plan coming soon" until it is fixed (C-08d).

---

## Contract changes requested

None. `app.users.paid_until` and the three functions live in this lane's block (00700). Several decisions avoid a change:
- Checkout for an already-paid user returns the portal URL; no new 409.
- The day-1 live-only requeue runs inside `monthly_quota_reset` instead of adding a live-only flag to `RequeueOverQuota`.
- `pkg/payments` is Lane 7's block (Phase A "Block and package ownership"); its six methods match the Payments row in architecture "Blocks and layers" (decision 41).

## Decisions (README)

The user's answers to this plan's open questions, plus later decisions that affect it:

| # | Decision | Where |
|---|---|---|
| D14 | The monthly reset requeues live saves only (`source <> 'import'`); an upgrade requeues every over-quota item, imports included. | L7-01 `app.users_with_live_over_quota`, `OverQuotaBatch` `live_only`; L7-06 `requeueUser`; L7-07 day-1 path |
| D15 | Requeued items are processed text first (`process_item{Depth:"text", Live:false}`); the full transcript comes when the user opens the item (deepen). | L7-06 |
| D16 | Account deletion sets the Dodo subscription to cancel at period end (`cancel_at_next_billing_date = true`): no refund, no further renewal. `CancelSubscription` is idempotent. Later webhooks for the deleted user's customer are recorded and ignored. | L7-02a/b `CancelAtPeriodEnd`; L7-08; L7-05a/b `TestWebhookDeletedUserIgnored` |
| D34 | Until Dodo approves the account, hosted runs free-only: with `BILLING=on` and `BILLING_UPGRADE_ENABLED=false`, `createCheckoutSession` returns 409 `upgrade_unavailable` and creates no Dodo customer; the portal and the webhook still work. C-08d flips the flag to `true` when Dodo is live. | L7-04 `TestCheckoutUpgradeDisabled`; Runbook part 1 step 9, part 2 step 9 |
| Architecture 35 (PostHog replaces Sentry) | `plan_changed {from, to}` goes through the `*analytics.Client` method `Track` after commit; webhook failures go through its `CaptureError` (no user content). | L7-03 `track`; L7-05a/b; L7-07; Runbook part 2 step 8 |
| Architecture 37 (soft delete) | Requeue and the monthly reset select only `record_status = 'active'` items; `payment_events` and `usage` have no `record_status`. | L7-01 queries and index; L7-06 `TestArchivedOverQuotaNotRequeued` |
| D35 (architecture decision 33) | Payments is a generic block `pkg/payments` (Dodo implementation, own `fx.Module`, README, `httptest` tests, no Snipple imports). The domain rules stay in `internal/service/billing`. | L7-02a/b; L7-03 `paymentsConfig` |

No open questions remain for this lane.
