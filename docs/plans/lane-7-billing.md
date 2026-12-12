# Lane 7: Billing, Account and Export Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Hosted users can upgrade through Dodo Payments' hosted checkout and manage the plan in Dodo's customer portal. `users.plan` follows Dodo's real subscription state. Over-quota items are requeued: all of them on upgrade, live saves only at each month start (D14), text first (D15). Deleting the account sets the subscription to cancel at period end (D16).

**Scope after the rebalance (D45):** billing (L7-01…L7-09), plus three tickets moved from the two heaviest lanes because they need only Phase A: account (`getConfig`, `getMe`, `updateMe`, `deleteMe`, `assetlinks.json`; L7-10, was L1-11), export (L7-11, was L1-12) and the YouTube, TikTok and Reddit `MetadataSource` adapters (L7-12, was L2-09). Total ≈ 19.25 h.

**Architecture:** Two packages, following architecture "Blocks and layers" (decision 33).

`server/pkg/payments` is a generic block: a `Provider` interface (`CreateCustomer`, `Checkout`, `Portal`, `Subscription`, `CancelAtPeriodEnd`, `VerifyWebhook`), the Dodo implementation over `dodopayments-go`, a `dodotest` fake API, its own `fx.Module` and README. It has no Snipple imports.

`server/internal/billing` holds the domain rules:
- plan mapping and the `users` billing columns;
- the webhook transaction: it inserts the `webhook-id` into `app.payment_events`, locks the user row, re-fetches the subscription through `Provider`, writes the plan and enqueues `requeue_over_quota`, all in one transaction, so a crash or a provider error rolls everything back and Dodo retries;
- the requeue worker and the daily `monthly_quota_reset`;
- `ports.BillingAccount` and the three Huma handlers.

Cross-user lookups go only through three SECURITY DEFINER functions in block 00700.

**Tech Stack:** Go 1.27.1, `github.com/dodopayments/dodopayments-go` v1.129.0 (in `pkg/payments` only), Huma v2 (`humatest`), fx, pgx v5, sqlc, goose v3, River v0.51.2 (`rivertest`), zap, Phase A `internal/analytics` (PostHog), stdlib `crypto/hmac` (test signatures), `net/http/httptest` (fake Dodo API).

**Spec:** `docs/architecture.md`: "Blocks and layers" (Payments row and rules), "Billing and quotas", "Account deletion", "Logging", "Product analytics, errors and flags (PostHog)", decisions 9, 11, 19, 33, 35 (PostHog replaces Sentry), 37 (soft delete). `docs/plans/phase-a-foundation.md`:
- "Block and package ownership" (`pkg/payments` and `internal/billing` are Lane 7's);
- A-02 (billing config keys, including `billing.upgrade_enabled`);
- A-03 (`createCheckoutSession`, `createPortalSession`, `dodoWebhook`);
- A-04 (`app.users` billing columns, `app.payment_events`, the SECURITY DEFINER rule, `app.uuid_v7()` defaults);
- A-07 (`jobs.MonthlyQuotaReset`, `jobs.RequeueOverQuota`, `jobs.ProcessItem`, `ports.BillingAccount`, fx groups, the `pkg/payments` skeleton);
- the item lifecycle (`over_quota → queued` is Lane 7's).

Also `docs/roadmap.md` Lane 7, and `docs/plans/phase-c-integrate-ship.md` C-02 (gate row), C-03 (path 4) and C-08 ("Dodo live").

## Global Constraints

- **Directories.** `server/pkg/payments/` (block) and `server/internal/billing/` (domain), plus `server/internal/db/migrations/007xx_*.sql`. Migration block 00700-00799.
- **Block rules (depguard).** `pkg/payments` imports only the stdlib, `dodopayments-go`, `go.uber.org/fx`, and its own `Config`. It never imports `internal/*`, Snipple types or another `pkg/*`. It knows nothing about users, plans or the schema. Its tests need no database.
- **`BILLING`** (`billing.mode`): `on` | `off`, default `off`. When `off`:
  - `createCheckoutSession` and `createPortalSession` return 404 `billing_disabled`;
  - `dodoWebhook` returns 404 `not_found`;
  - `CancelSubscription` returns nil;
  - the domain never calls the `Provider`.
- **`BILLING_UPGRADE_ENABLED`** (`billing.upgrade_enabled`, default `true`; D34). With `BILLING=on` and `false`, `createCheckoutSession` returns 409 `upgrade_unavailable` and creates no Dodo customer. The portal and the webhook still work.
- **Dodo client** (in `payments.NewDodo` only): `dodopayments.NewClient(option.WithBearerToken(cfg.APIKey), option.WithWebhookKey(cfg.WebhookKey), option.WithBaseURL(base), option.WithRequestTimeout(cfg.Timeout), option.WithMaxRetries(1))`.
  - `base` is `https://test.dodopayments.com/` for `test_mode`, `https://live.dodopayments.com/` for `live_mode`, or `cfg.BaseURL` when set (tests).
  - Always pass an explicit base URL. `NewClient` defaults to **live**, and also reads `DODO_PAYMENTS_BASE_URL` from the environment, which would beat a default-environment option (SDK `client.go`, `option/requestoption.go`).
  - `Timeout` defaults to 10 s.
- **Webhook route:** `POST /v1/payments/webhook`, no auth, `RawBody` ≤ 64 KB (contract `MaxBodyBytes`).
- **Webhook signature:** `Provider.VerifyWebhook` calls `client.Webhooks.Unwrap(raw, headers)`, which runs `standardwebhooks.Verify` from the standard-webhooks Go lib v1.4.2:
  - HMAC-SHA256 over `{webhook-id}.{webhook-timestamp}.{body}`;
  - key = the base64-decoded secret after `whsec_`;
  - header `v1,<base64>`, and a space-separated list is accepted;
  - timestamp tolerance `5 * time.Minute` in both directions.

  Any failure → `payments.ErrInvalidSignature` → 400 `invalid_signature`.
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
- **Ids** are UUIDv7 (D11): rows get them from the DB default `app.uuid_v7()`. Go code and tests that make an id use `uuid.NewV7()`, never `uuid.New()`. Test fixtures insert items without `id`.
- **Soft delete** (architecture decision 37): every query in `internal/billing/queries.sql` that reads or updates `app.items` filters `record_status = 'active'`, so an archived over-quota item is never requeued. This covers `OverQuotaBatch`, `RequeueItems`, `app.users_with_live_over_quota()` and the partial index. `app.users` and `app.payment_events` have no `record_status`. A-09's `TestQueriesFilterArchived` checks the rule; this lane's behavioural tests are named `TestArchived…`.
- **Analytics** (architecture decision 35, Phase A `internal/analytics`):
  - A plan change emits `plan_changed {from, to}` through `analytics.Track(ctx, userID, "plan_changed", map[string]any{"from": old, "to": new})`, only **after** the transaction commits, so a rolled-back delivery never emits.
  - Webhook failures call `analytics.CaptureError(ctx, err, tags)`. That covers provider/DB errors, `billing_customer_mismatch`, and subscription events for unknown users. Tags are `webhook_id`, `event_type` and `op`; never user content, emails or keys.
  - Errors from the River jobs reach PostHog through Phase A's job middleware.
- **Never logged:** API key, webhook key, signatures, customer email or name, checkout/portal URLs. Log `user_id`, `webhook_id`, `event_type`, `subscription_status` and plan transitions.

## Review Focus

1. **A validly signed event type the SDK's union doesn't know, or a body it can't parse.** `Unwrap` both verifies and unmarshals. A parse failure after a good signature must not become a 400 that Dodo retries until it disables the endpoint.
   - Block test `TestVerifyWebhookUnknownType` (L7-02): a signed `{"type":"subscription.brand_new_event",...}` → no error, `Kind == KindSubscription`.
   - Domain test `TestWebhookUnknownTypeRecorded` (L7-05): a signed `{"type":"brand.new",...}` → 200, row in `payment_events`, no provider call.
2. **An event for an old subscription after the user re-subscribed.** A late `subscription.expired` for subscription A must not downgrade a user whose stored subscription B is `active`. Test `TestWebhookOldSubscriptionIgnored` (L7-05).
3. **Two deliveries for one user at the same moment.** Without the row lock, the slower re-fetch can commit older state last. Test `TestWebhookConcurrentDeliveriesSerialised` (L7-05): the fake returns `on_hold` on the first `GET` and `active` on the second; two goroutines deliver; the final `subscription_status` is `active`.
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
| F15-adjacent: quota limits read `users.plan` written here (quota itself is Lane 1) | L7-05, L7-07 |

## What this lane needs from others

| Item | Phase A artifact / port / job | Implemented by | Used until then |
|---|---|---|---|
| Operations and `contract.Handlers` fields `CreateCheckoutSession`, `CreatePortalSession`, `DodoWebhook`; `contract.Err`; `UrlResponse` | A-03 | Phase A | — (frozen at A-GATE) |
| `app.users` columns `plan`, `dodo_customer_id`, `dodo_subscription_id`, `subscription_status`, `plan_updated_at`, `email`; `app.payment_events(webhook_id, type, received_at)` | A-04 | Phase A | — |
| `db.WithUser`, `db.WithSystem`, `testdb.New`, `Env.NewUser`, `Env.Owner` | A-05 | Phase A | — |
| `jobs.RequeueOverQuota` (unique `ByArgs` among unfinished states), `jobs.MonthlyQuotaReset`, `jobs.ProcessItem` (with `Live bool`) | A-07 | Phase A | — |
| `pkg/payments` skeleton (`module.go`, README) listed in api and worker modes | A-07 | Lane 7 fills it (L7-02) | — |
| `ports.BillingAccount` + `fx.Annotate(billing.NewAccount, fx.As(new(ports.BillingAccount)))` | A-07 | Lane 7 (L7-03, L7-08) | Lane 1 uses `portstest.FakeBilling` |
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
  G --> L02[L7-02 pkg/payments block]
  L02 --> L03[L7-03 domain Service + decide]
  L01 --> L04[L7-04 checkout + portal]
  L03 --> L04
  L01 --> L05[L7-05 webhook - deploy gate]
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
  L08 --> L10[L7-10 account]
  G --> L11[L7-11 export]
  G --> L12[L7-12 MetadataSources]
  L10 & L11 & L12 --> L09
```

| Track | Tickets in order |
|---|---|
| A (critical: gate tests) | L7-02 → L7-03 → L7-05 → L7-07 → L7-09 |
| B | L7-01 → L7-06 (after L7-03) → L7-04 → L7-08 → L7-10 |
| C (any gap, no dependencies) | L7-11, L7-12 |

L7-01 and L7-02 touch different packages and start together. L7-04 and L7-05 both add one field to `newHandlers` in `internal/billing/module.go`: a one-line merge.

---

### L7-01: Migration and SQL

Depends on: A-GATE · Blocks: L7-04, L7-05, L7-06 · Parallel with: L7-02, L7-03 · Size: 1.5 h · Features: billing

**Files**
- Create: `server/internal/db/migrations/00700_billing.sql`, `server/internal/billing/sql_test.go`
- Modify: `server/internal/billing/queries.sql` (replace the `Ping` placeholder), regenerated `server/internal/billing/dbgen/*`

**Interfaces**
- Produces:
  - column `app.users.paid_until timestamptz`: the end of the last period the provider reported as `active`. "Free at period end" needs it.
  - functions `app.user_for_dodo_customer(text) returns uuid`, `app.users_with_live_over_quota() returns setof uuid` (D14 restricts it to live saves) and `app.users_due_billing_sync() returns setof uuid`;
  - partial index `items_over_quota_idx`.
- sqlc queries (package `dbgen`): `GetBillingUserForUpdate :one`, `GetBillingUser :one`, `SetCustomerIfNull :one`, `InsertPaymentEvent :execrows`, `PaymentEventSeen :one`, `UpdatePlan :exec`, `OverQuotaBatch :many`, `RequeueItems :execrows`, `UserForDodoCustomer :one`, `UsersWithLiveOverQuota :many`, `UsersDueBillingSync :many`.

Exact migration (additive only, as phase-a requires):

```sql
-- +goose Up
alter table app.users add column paid_until timestamptz;
create index items_over_quota_idx on app.items (user_id, id) where status = 'over_quota' and record_status = 'active';

create function app.user_for_dodo_customer(p_customer_id text) returns uuid
  language sql stable security definer set search_path = app, pg_temp
  as $$ select id from app.users where dodo_customer_id = p_customer_id $$;

create function app.users_with_live_over_quota() returns setof uuid
  language sql stable security definer set search_path = app, pg_temp
  as $$ select distinct user_id from app.items
        where status = 'over_quota' and source <> 'import' and record_status = 'active' $$;

create function app.users_due_billing_sync() returns setof uuid
  language sql stable security definer set search_path = app, pg_temp
  as $$ select id from app.users where plan = 'paid' and (paid_until is null or paid_until < now()) $$;

revoke execute on function app.user_for_dodo_customer(text), app.users_with_live_over_quota(),
  app.users_due_billing_sync() from public, anon, authenticated;
grant execute on function app.user_for_dodo_customer(text), app.users_with_live_over_quota(),
  app.users_due_billing_sync() to app_rw;
-- +goose Down
drop function app.users_due_billing_sync(); drop function app.users_with_live_over_quota();
drop function app.user_for_dodo_customer(text); drop index app.items_over_quota_idx;
alter table app.users drop column paid_until;
```

The queries that are not obvious:
- `GetBillingUserForUpdate`: `select plan, dodo_customer_id, dodo_subscription_id, subscription_status, paid_until, email from app.users where id = app.current_user_id() for update`.
- `UpdatePlan`: `update app.users set plan = $1, subscription_status = $2, dodo_subscription_id = $3, dodo_customer_id = coalesce(dodo_customer_id, $4), paid_until = $5, plan_updated_at = case when plan is distinct from $1 then now() else plan_updated_at end where id = app.current_user_id()`.
- `OverQuotaBatch`: `select id from app.items where status = 'over_quota' and record_status = 'active' and id > $1 and (not $3::bool or source <> 'import') order by id limit $2 for update skip locked`, where `$3` is `live_only`. RLS scopes it to the user. Keyset on `id` means one run visits each item at most once (Review Focus 4).
- `RequeueItems`: `update app.items set status = 'queued', updated_at = now() where id = any($1) and status = 'over_quota' and record_status = 'active'`.
- `InsertPaymentEvent`: `insert into app.payment_events (webhook_id, type) values ($1, $2) on conflict (webhook_id) do nothing`.

- [ ] Step 1: failing tests in `sql_test.go`:
  - `TestUserForDodoCustomer`: set user A's `dodo_customer_id='cus_A'` as owner; `WithSystem` → `select app.user_for_dodo_customer('cus_A')` = A.ID, and `'cus_missing'` → NULL.
  - `TestUsersWithLiveOverQuota`: A has 2 `over_quota` app items, B has 1 `ready`, C has only `over_quota` import items, D has only an archived `over_quota` app item → the result contains A, and none of B, C or D.
  - `TestUsersDueBillingSync`: A `plan='paid', paid_until=now()-1h` is in the result; B `paid, now()+1h` and C `free, now()-1h` are not.
  - `TestIsolationOverQuotaBatch`: inside `WithUser(A)`, `OverQuotaBatch(uuid.Nil, 100, false)` returns only A's items while B also has `over_quota` items; with `live_only=true` it leaves out A's import items.

  The anon/authenticated lock is covered by A-09's catalog test.
- [ ] Step 2: `cd server && go test ./internal/billing/ -run 'UserForDodo|UsersWith|UsersDue|IsolationOverQuota' -count=1` → FAIL.
- [ ] Step 3: write the migration and `queries.sql`; `bun run db:reset && bun run gen`.
- [ ] Step 4: run again → PASS. `go test ./internal/db/ -run SecurityDefiner -count=1` → PASS.

**Done when:** `cd server && go test ./internal/billing/ ./internal/db/ -run 'UserForDodo|UsersWith|UsersDue|IsolationOverQuota|SecurityDefiner' -count=1` → `ok` for both packages.

---

### L7-02: `pkg/payments` block (interface, Dodo implementation, `dodotest`)

Depends on: A-GATE · Blocks: L7-03 · Parallel with: L7-01 · Size: 3 h · Features: billing

**Files**
- Create:
  - `server/pkg/payments/payments.go` (types, `Provider`, errors)
  - `server/pkg/payments/dodo.go` (`NewDodo`)
  - `server/pkg/payments/dodo_test.go`
  - `server/pkg/payments/dodotest/server.go` (fake Dodo API, `Sign`, event builder)
  - `server/pkg/payments/dodotest/testdata/events/*.json`
- Modify: `server/pkg/payments/module.go`, `server/pkg/payments/README.md` (Phase A skeletons)

**Interfaces** (Produces; nothing snipple-specific):

```go
package payments

type Config struct {
    APIKey, WebhookKey string
    Environment        string        // "test_mode" | "live_mode"
    BaseURL            string        // tests only; overrides Environment
    Timeout            time.Duration // 0 = 10s
}
type Status string // StatusActive "active", StatusOnHold "on_hold", StatusCancelled, StatusFailed,
                   // StatusExpired, StatusPending, StatusPaused, StatusPastDue (Dodo's strings in v1)
type Subscription struct {
    ID, CustomerID    string
    Status            Status
    PeriodEnd         time.Time // Dodo next_billing_date
    CancelAtPeriodEnd bool      // Dodo cancel_at_next_billing_date
    Metadata          map[string]string
}
type CheckoutRequest struct{ ProductID, CustomerID, ReturnURL string; Metadata map[string]string }
type EventKind string // KindSubscription "subscription" | KindPaymentFailed "payment_failed" | KindOther "other"
type Event struct {
    ID, Type        string // webhook-id header; provider's raw type, e.g. "subscription.active"
    Kind            EventKind
    SubscriptionIDs []string
    CustomerID      string
    Metadata        map[string]string
}
var ErrInvalidSignature = errors.New("payments: invalid webhook signature")
var ErrNotFound = errors.New("payments: not found")

type Provider interface {
    CreateCustomer(ctx context.Context, email, name string) (customerID string, err error)
    Checkout(ctx context.Context, r CheckoutRequest) (url string, err error)
    Portal(ctx context.Context, customerID, returnURL string) (url string, err error)
    Subscription(ctx context.Context, id string) (Subscription, error) // ErrNotFound on 404
    CancelAtPeriodEnd(ctx context.Context, subscriptionID string) error
    VerifyWebhook(body []byte, h http.Header) (Event, error) // ErrInvalidSignature on any verify failure
}
func NewDodo(cfg Config) (*Dodo, error) // error only for an unknown Environment
var Module = fx.Module("payments", fx.Provide(fx.Annotate(NewDodo, fx.As(new(Provider)))))
```

`CreateCustomer` is an addition to the architecture's four-method list. The domain must store the customer id **before** checkout: with two concurrent checkouts, the losing customer must never reach a checkout, or its webhooks would fail the customer guard in L7-05.

Dodo mapping in `dodo.go`:

| Method | SDK call | Mapping |
|---|---|---|
| `CreateCustomer` | `Customers.New({email, name})` | returns `customer_id` |
| `Checkout` | `CheckoutSessions.New` with `ProductCart [{product_id, quantity: 1}]`, `Customer: AttachExistingCustomerParam{CustomerID}` when non-empty, `Metadata`, `ReturnURL` | returns `checkout_url` |
| `Portal` | `Customers.CustomerPortal.New(ctx, customerID, {ReturnURL})` | returns `.Link` |
| `Subscription` | `Subscriptions.Get` | `next_billing_date` → `PeriodEnd`, `cancel_at_next_billing_date` → `CancelAtPeriodEnd`; `*dodopayments.Error` with `StatusCode == 404` → `ErrNotFound` |
| `CancelAtPeriodEnd` | `Subscriptions.Update(id, {CancelAtNextBillingDate: true, CancelReason: cancelled_by_customer})` | — |
| `VerifyWebhook` | `Webhooks.Unwrap(body, h)` | see below |

`VerifyWebhook` details:
- An `Unwrap` error is wrapped in `ErrInvalidSignature`.
- After verification, the body is decoded with `encoding/json` into a minimal struct, not the SDK union: `type`, `data.subscription_id`, `data.subscription_ids`, `data.customer.customer_id`, `data.metadata`.
- `Kind`: a `subscription.*` type → `KindSubscription` with `[data.subscription_id]`; `payment.failed` → `KindPaymentFailed` with `data.subscription_ids` (the SDK `Payment` has no `subscription_id`); anything else → `KindOther`.
- `ID` comes from the `webhook-id` header.
- Stainless unions don't fail on an unknown `type`, so `Unwrap` errors are verification errors; `TestVerifyWebhookUnknownType` pins this against v1.129.0. If an SDK bump breaks it, verify with `standardwebhooks.NewWebhook(key).Verify` (already the SDK's dependency) through the integration owner.

Events the domain acts on (names checked against the SDK v1.129.0 `WebhookEventType` constants in `webhookevent.go`; all eight in the architecture exist there):
- `subscription.active`, `subscription.renewed`, `subscription.updated`, `subscription.on_hold`, `subscription.cancelled`, `subscription.failed`, `subscription.expired`, `payment.failed`.
- Because every `subscription.*` event takes the same re-fetch path, `past_due`, `paused`, `unpaused` and `plan_changed` are covered too.

`dodotest`:
- `NewServer(t) *Server`, an `httptest.Server` with these routes:
  - `GET /subscriptions/{id}`: serves a per-id queue of states set by `SetSubscription(id string, states ...payments.Subscription)`;
  - `PATCH /subscriptions/{id}`, `POST /customers` (ids `cus_test_1`, `cus_test_2`, …), `POST /checkouts` (`https://test.checkout/s_1`), `POST /customers/{id}/customer-portal/session` (`https://test.portal/p_1`).
- Inspection and fault hooks: `Calls(method, pathPrefix) int`, `Bodies(method, pathPrefix) [][]byte`, `Fail(method, pathPrefix string, status int, times int)`.
- `const WebhookKey = "whsec_" + <base64 of 32 fixed bytes>`.
- `Sign(key, id string, ts time.Time, body []byte) http.Header`: stdlib `crypto/hmac` + `crypto/sha256`, independent of the SDK.
- `Event(typ, subscriptionID, customerID string, metadata map[string]string) []byte`: built from `testdata/events/<type>.json`.
- `dodotest` imports `payments` and the stdlib only.

Fixtures:
- If Phase A captured one Dodo test event per type (architecture: "a test event for each is sent in Phase A"), copy them.
- Otherwise use the Dodo test-mode dashboard: open the webhook endpoint → **Testing** → **Send example** for each of the eight types, with `dodo wh listen` forwarding to a local listener.
- Replace customer email and name with `test@example.com` / `Test`.

- [ ] Step 1: failing tests in `dodo_test.go`. None need a database.
  - `TestVerifyWebhookValid`: `dodotest.Sign` header on a `subscription.active` body → `Kind == KindSubscription`, `SubscriptionIDs == ["sub_1"]`, `CustomerID == "cus_1"`, `Metadata["user_id"] == "u1"`, `ID == "wh_1"`. This also proves `Sign` matches the SDK's scheme.
  - `TestVerifyWebhookBadSignature`: signed with another key → `errors.Is(err, ErrInvalidSignature)`.
  - `TestVerifyWebhookTimestampWindow`: `now-6m` and `now+6m` → `ErrInvalidSignature`; `now-4m` → ok.
  - `TestVerifyWebhookUnknownType` (Review Focus 1); also `{"type":"brand.new",...}` → `KindOther`, no error.
  - `TestVerifyWebhookPaymentFailed`: `subscription_ids:["sub_1","sub_2"]` → both, `KindPaymentFailed`.
  - `TestSubscriptionMapsFields`: status `on_hold`, `next_billing_date 2027-02-15T00:00:00Z`, `cancel_at_next_billing_date true` → mapped exactly.
  - `TestSubscriptionNotFound`: 404 → `ErrNotFound`.
  - `TestCreateCustomerAndCheckout`: the request bodies have `email`, then `product_cart[0].product_id == "pdt_test"`, `customer.customer_id == "cus_test_1"`, `metadata.user_id == "u1"`, `return_url`.
  - `TestCheckoutWithoutCustomer`: empty `CustomerID` → no `customer` key in the body.
  - `TestPortal`: URL `https://test.portal/p_1`, `return_url` sent.
  - `TestCancelAtPeriodEnd`: the PATCH body has `"cancel_at_next_billing_date":true` and no `"status"` key.
  - `TestNewDodoRejectsBadEnvironment`: `Environment: "prod"` → error.
  - `TestNewDodoIgnoresSDKEnv`: `t.Setenv("DODO_PAYMENTS_BASE_URL", "http://127.0.0.1:1")`, `BaseURL` = the fake → the call reaches the fake.
- [ ] Step 2: `cd server && go test ./pkg/payments/... -count=1` → FAIL.
- [ ] Step 3: implement `payments.go`, `dodo.go`, `dodotest`, `module.go`. Write the README with: what the block does, the `Provider` interface, `Config`, the Dodo notes above (explicit base URL, signature scheme, `CreateCustomer` before checkout), how to add another provider (implement `Provider`, reuse the `dodotest` test list as the conformance list), and testing with `dodotest`.
- [ ] Step 4: run → PASS; `golangci-lint run ./pkg/payments/...` → no depguard findings.

**Done when:** `cd server && go test ./pkg/payments/... -count=1 && golangci-lint run ./pkg/payments/...` → `ok` and no lint output.

---

### L7-03: Domain service and plan decision

Depends on: L7-02 · Blocks: L7-04, L7-05, L7-06, L7-08 · Parallel with: L7-01 · Size: 1 h · Features: billing

**Files**
- Create: `server/internal/billing/service.go`, `server/internal/billing/decide.go`, `server/internal/billing/decide_test.go`, `server/internal/billing/helpers_test.go`
- Modify: `server/internal/billing/module.go`

**Interfaces**
- Produces:
  - `type Service struct { pool *pgxpool.Pool; cfg *config.Configuration; pay payments.Provider; an *analytics.Client; log *zap.Logger; now func() time.Time; track func(ctx context.Context, userID uuid.UUID, event string, props map[string]any) }`. `track` defaults to `an.Track`; tests swap it for a recorder.
  - `type Params struct { fx.In; Cfg *config.Configuration; Pool *pgxpool.Pool; Pay payments.Provider; Analytics *analytics.Client; Logger *zap.Logger }`
  - `func NewAccount(p Params) *Service` keeps the frozen constructor name.
  - `func paymentsConfig(c *config.Configuration) payments.Config` maps `billing.dodo.api_key`, `webhook_key` and `environment`. Domain code owns the translation, so the block never sees Snipple config.
  - `module.go` provides `NewAccount`, `func(s *Service) ports.BillingAccount { return s }` and `paymentsConfig`.
  - `func decide(status payments.Status, periodEnd time.Time, storedPaidUntil *time.Time, now time.Time) (plan string, paidUntil *time.Time)`
  - Test helpers: `newServiceForTest(t, env *testdb.Env, srv *dodotest.Server, enabled bool) *Service` builds `payments.NewDodo(payments.Config{BaseURL: srv.URL, APIKey: "test", WebhookKey: dodotest.WebhookKey, Environment: "test_mode"})`, so domain tests run the real signature path. `jobsFor(t, pool, kind string, userID uuid.UUID) []*rivertype.JobRow` runs `select … from river.river_job where kind = $1 and args::text like '%' || $2 || '%'`. The local database is shared by every package's tests running in parallel, so `rivertest.RequireInserted`, which looks at every job of a kind, would see other packages' jobs. `rivertest.NewWorker` runs the workers.

Status mapping, after the re-fetch. Architecture "Billing and quotas" fixes it, and `paid_until` implements "at period end":

| `payments.Status` | `plan` | `paid_until` |
|---|---|---|
| `active` | `paid` | set to `PeriodEnd` |
| `on_hold` | `paid` while `now < paid_until`, else `free` | unchanged (never extended) |
| `cancelled`, `failed`, `expired` | as `on_hold` | unchanged |
| `pending`, `paused`, `past_due` (in the SDK enum; not in the architecture's list) | as `on_hold` | unchanged |

Only `active` ever extends `paid_until`, so a subscription that never paid stays free (Review Focus 5). The daily sync (L7-07) moves the user to free once `paid_until` passes.

- [ ] Step 1: failing tests in `decide_test.go`. `TestDecide` table with `now = 2027-01-15T00:00Z`, `next = 2027-02-15T00:00Z`, `past = 2027-01-10T00:00Z`:
  - `active`, stored nil → `paid`, `next`.
  - `on_hold`, stored `next` → `paid`, `next`.
  - `on_hold`, stored `past` → `free`, `past`.
  - `cancelled`, stored `next` → `paid`.
  - `expired`, stored `past` → `free`.
  - `pending`, stored nil → `free`, nil.
  - `failed`, stored nil → `free`, nil.
  - `active`, stored `next+30d` → `paid`, `next` (the provider wins).

  Also `TestPaymentsConfigFromConfig`: `DODO_PAYMENTS_ENVIRONMENT=live_mode` → `Environment == "live_mode"`, keys copied.
- [ ] Step 2: `cd server && go test ./internal/billing/ -run 'Decide|PaymentsConfig' -count=1` → FAIL.
- [ ] Step 3: implement.
- [ ] Step 4: run → PASS. `go test ./cmd/snipple -run TestModesResolve` → PASS.

**Done when:** `cd server && go test ./internal/billing/ -run 'Decide|PaymentsConfig' -count=1 && go test ./cmd/snipple -run TestModesResolve` → `ok` twice.

---

### L7-04: Checkout and portal

Depends on: L7-01, L7-03 · Blocks: L7-09 · Parallel with: L7-05, L7-06 · Size: 1.5 h · Features: billing

**Files**
- Create: `server/internal/billing/checkout.go`, `server/internal/billing/checkout_test.go`
- Modify: `server/internal/billing/module.go`. Add `newHandlers(s *Service, rc *river.Client[pgx.Tx]) contract.Handlers` into group `"handlers"`, setting `CreateCheckoutSession` and `CreatePortalSession`.

**Interfaces**
- Consumes: `auth.UserID(ctx)`, `contract.CreateCheckoutSessionInput/Output`, `contract.CreatePortalSessionInput/Output`, `contract.Err`, `payments.Provider`.
- Produces: `func (s *Service) createCheckoutSession(ctx context.Context, _ *contract.CreateCheckoutSessionInput) (*contract.CreateCheckoutSessionOutput, error)`, `func (s *Service) createPortalSession(ctx context.Context, _ *contract.CreatePortalSessionInput) (*contract.CreatePortalSessionOutput, error)`, `func (s *Service) ensureCustomer(ctx context.Context, userID uuid.UUID, u dbgen.GetBillingUserRow) (string, error)`.

Behaviour:
- **Checkout:**
  1. Off → 404 `billing_disabled`. `billing.upgrade_enabled == false` → 409 `upgrade_unavailable` (D34).
  2. `GetBillingUser` (`WithUser`).
  3. If `plan = 'paid'` and `subscription_status = 'active'`, return the **portal** URL instead. This avoids a second subscription without a contract change.
  4. `ensureCustomer`:
     - use the stored `dodo_customer_id`;
     - else, if `email` is set, call `pay.CreateCustomer(email, local part of email)` outside a transaction, then `SetCustomerIfNull`; if another request won the race, use the stored id (the orphan Dodo customer is harmless and never reaches a checkout);
     - else (no email) skip it: checkout collects the email, and the webhook links the customer through `metadata.user_id`.
  5. `pay.Checkout({ProductID: billing.dodo.product_id, CustomerID, ReturnURL, Metadata: {"user_id": <uuid>}})` → `{url}`.
- **Portal:** off → 404 `billing_disabled`; no `dodo_customer_id` → 409 `no_customer`; otherwise `pay.Portal(customerID, ReturnURL)` → `{url}`.
- **Provider error:** returned (500, generic body) and logged `billing_provider_failed` with `op`.

- [ ] Step 1: failing tests (`checkout_test.go`, `dodotest`, handler methods called with `auth.WithUserID`):
  - `TestCheckoutCreatesCustomerOnce`: two sequential calls → `POST /customers` count 1; `users.dodo_customer_id = "cus_test_1"`; both URLs `https://test.checkout/s_1`; the checkout body has `metadata.user_id == user.ID.String()`.
  - `TestCheckoutPaidUserGetsPortal`: user `plan='paid', subscription_status='active', dodo_customer_id='cus_X'` → the portal URL; `POST /checkouts` count 0.
  - `TestCheckoutUpgradeDisabled` (D34): `BILLING_UPGRADE_ENABLED=false` → 409 `upgrade_unavailable`; no request reaches the fake.
  - `TestPortalNoCustomer` → 409 `no_customer`.
  - `TestBillingOffEndpoints404`: `humatest` API with `contract.Register(api, newHandlers(s, nil))` and `BILLING=off` → `POST /v1/billing/checkout` and `POST /v1/billing/portal` → 404, body `code == "billing_disabled"`.
  - `TestIsolationCheckoutUsesOwnCustomer`: A has `cus_A`; B's checkout creates `cus_test_1` and never sends `cus_A`.
  - `TestCheckoutProviderDown`: `Fail("POST", "/customers", 503, 2)` → error; no customer id stored.
- [ ] Step 2: `cd server && go test ./internal/billing/ -run 'Checkout|Portal|BillingOffEndpoints' -count=1` → FAIL.
- [ ] Step 3: implement.
- [ ] Step 4: run → PASS.

**Done when:** `cd server && go test ./internal/billing/ -run 'Checkout|Portal|BillingOffEndpoints' -count=1` → `ok`.

---

### L7-05: Webhook (deploy gate)

Depends on: L7-01, L7-03 · Blocks: L7-07, L7-09, C-02 · Parallel with: L7-04, L7-06 · Size: 3 h · Features: billing

**Files**
- Create: `server/internal/billing/webhook.go`, `server/internal/billing/apply.go`, `server/internal/billing/webhook_test.go`
- Modify: `server/internal/billing/module.go` (`DodoWebhook` field in `newHandlers`)

**Interfaces**
- Consumes: `contract.DodoWebhookInput` (its three header fields and `RawBody`), `contract.DodoWebhookOutput`, `*river.Client[pgx.Tx]` (api mode, insert-only), `payments.Provider`.
- Produces:
  - `func (s *Service) dodoWebhook(rc *river.Client[pgx.Tx]) func(context.Context, *contract.DodoWebhookInput) (*contract.DodoWebhookOutput, error)`
  - `func (s *Service) applySubscription(ctx context.Context, tx pgx.Tx, rc *river.Client[pgx.Tx], userID uuid.UUID, u dbgen.GetBillingUserForUpdateRow, sub payments.Subscription) (planChange *[2]string, err error)`. It returns `{from, to}` when the plan changed, so the caller tracks `plan_changed` after the commit. L7-07 reuses it.

Algorithm (the order is the point; everything else follows from the tests):

```
off → 404
hdr := http.Header{webhook-id, webhook-timestamp, webhook-signature from input}
ev, err := s.pay.VerifyWebhook(raw, hdr); err != nil → 400 invalid_signature   // log billing_webhook_rejected
if PaymentEventSeen(ev.ID) → 200                                        // cheap replay exit, no provider call
subs := ev.SubscriptionIDs when ev.Kind != KindOther, else none
user := WithSystem(user_for_dodo_customer(ev.CustomerID)) ?? uuid.Parse(ev.Metadata["user_id"])
if len(subs)==0 || user unknown → WithSystem(InsertPaymentEvent) → 200   // warn billing_webhook_unknown_user when subs>0
WithUser(user, tx):
    if InsertPaymentEvent(ev.ID, ev.Type) == 0 → return nil             // raced replay
    u := GetBillingUserForUpdate (no row → return nil: account deleted)  // row lock serialises deliveries per user
    for each sub id: sub := pay.Subscription (ErrNotFound → log, skip; other error → return err)
                     change = applySubscription(tx, rc, user, u, sub)
any error → CaptureError(err, {webhook_id, event_type, op}) → 500 (rolled back, Dodo retries)
else → if change: track(user, "plan_changed", {from, to})   // after commit only
     → 200
```

`applySubscription`:
1. Customer guard: if `u.dodo_customer_id` is set and differs from `sub.CustomerID`, log error `billing_customer_mismatch`, call `CaptureError` with the same tags, and return nil.
2. Stale-subscription guard: if `u.dodo_subscription_id` is set and differs from `sub.ID`, and `u.subscription_status == "active"`, and `sub.Status != active`, return nil.
3. Compute `decide(...)`, then `UpdatePlan(plan, string(sub.Status), sub.ID, sub.CustomerID, paidUntil)`.
4. If `u.plan != "paid"` and `plan == "paid"`, call `rc.InsertTx(ctx, tx, jobs.RequeueOverQuota{UserID: userID}, nil)`. Phase A's `InsertOpts` gives the queue and uniqueness among unfinished jobs.
5. When the plan changes, log `billing_plan_changed` with `user_id`, `from`, `to`, `subscription_status`, and return the change; `plan_changed` is tracked after the commit.

- [ ] Step 1: failing tests in `webhook_test.go`. All go through `humatest` + `contract.Register` with `POST /v1/payments/webhook`, `dodotest.Event` bodies, `dodotest.Sign`, and the `dodotest` server. Names start with `TestWebhook` (the gate command).
  - `TestWebhookBadSignature`: the header signed with another key → 400 `invalid_signature`; `GET /subscriptions` count 0; no `payment_events` row.
  - `TestWebhookStaleTimestamp`: `ts = now-6m`, correctly signed → 400; `ts = now+6m` → 400; `ts = now-4m` → 200.
  - `TestWebhookReplayAppliedOnce`: the same `webhook-id` twice → both 200; `GET` count 1; one `payment_events` row; one `requeue_over_quota` job for the user.
  - `TestWebhookOutOfOrderEndsInDodoState`:
    1. Deliver `subscription.cancelled` (`wh_2`) first; the fake returns `active` with period end `2027-02-15`.
    2. Then deliver `subscription.active` (`wh_1`); the fake returns `active` again.
    3. Final row: `plan='paid'`, `subscription_status='active'`, `paid_until=2027-02-15`.
    4. Variant: `subscription.active`, then `subscription.expired` with the fake returning `expired` and stored `paid_until` in the past → `plan='free'`, `subscription_status='expired'`.
  - `TestWebhookCheckoutActivePaidAndRequeue`: free user with `dodo_customer_id='cus_1'` and 2 `over_quota` items; `subscription.active` → `plan='paid'`, `plan_updated_at` not null, `dodo_subscription_id='sub_1'`, exactly 1 `requeue_over_quota` job with `UserID == user.ID`, and the `track` recorder holds exactly one `plan_changed` with props `{from: "free", to: "paid"}`. A second `subscription.renewed` (new id) adds no requeue job and no `plan_changed`.
  - `TestWebhookMetadataFallback`: no `dodo_customer_id`; `metadata.user_id = user.ID` → paid, and `dodo_customer_id` set from the subscription.
  - `TestWebhookPaymentFailedRefetches`: `payment.failed` with `subscription_ids:["sub_1"]` → `GET /subscriptions/sub_1` count 1; with `[]` → 200, recorded, `GET` count 0.
  - `TestWebhookProviderDown500`: `Fail("GET", "/subscriptions", 500, 2)` → response 500, body `code == "internal_error"`, no `payment_events` row, user unchanged, **no** `plan_changed` tracked; a redelivery after recovery → 200 and applied.
  - `TestWebhookUnknownTypeRecorded` (Review Focus 1).
  - `TestWebhookUnknownCustomer`: customer and metadata unknown → 200, recorded, user rows unchanged.
  - `TestWebhookDeletedUserIgnored` (D16):
    1. A user with `cus_D` and `sub_D`.
    2. Delete the auth user as owner; the cascade removes `app.users`.
    3. Deliver a signed `subscription.cancelled` for `cus_D` with `metadata.user_id` = the deleted id.
    4. Expect 200, a `payment_events` row, `GET` count 0, and no `app.users` row recreated.
  - `TestWebhookOldSubscriptionIgnored` (Review Focus 2).
  - `TestWebhookConcurrentDeliveriesSerialised` (Review Focus 3).
  - `TestWebhookBillingOff404`: off → 404 for a correctly signed body.
  - `TestIsolationWebhookTouchesOnlyOwner`: A has `cus_A`, B has `cus_B`; an event for `cus_A` changes only A's row (B's `plan`, `plan_updated_at` unchanged).
- [ ] Step 2: `cd server && go test ./internal/billing/ -run 'Webhook|IsolationWebhook' -count=1` → FAIL.
- [ ] Step 3: implement `webhook.go`, `apply.go`, and the handler field.
- [ ] Step 4: run → PASS; then the same command with `-race -count=3` → PASS.

**Done when:** `cd server && go test ./pkg/payments/... -count=1 && go test ./internal/billing/ -run 'TestWebhook|TestIsolation' -race -count=1` → `ok` twice. This is the C-02 payments gate.

---

### L7-06: `requeue_over_quota` worker

Depends on: L7-01, L7-03 · Blocks: L7-07, L7-09 · Parallel with: L7-04, L7-05 · Size: 1.5 h · Features: billing

**Files**
- Create: `server/internal/billing/requeue.go`, `server/internal/billing/requeue_test.go`
- Modify: `server/internal/billing/module.go` (an `app.WorkerReg` adding the worker)

**Interfaces**
- Consumes: `jobs.RequeueOverQuota{UserID}`, `jobs.ProcessItem{UserID, ItemID, Depth, Live}`, `river.ClientFromContext[pgx.Tx](ctx)`. The worker takes the River client from the job context rather than by injection: `WorkerModule` builds the client from the `workers` group, so injecting it would make an fx cycle.
- Produces:
  - `func (s *Service) requeueUser(ctx context.Context, rc *river.Client[pgx.Tx], userID uuid.UUID, liveOnly bool) (int, error)`. L7-07 calls it with `liveOnly=true`.
  - `type requeueWorker struct { river.WorkerDefaults[jobs.RequeueOverQuota]; s *Service }`. Its `Work` calls `requeueUser(..., false)`: an upgrade requeues everything (D14).

`requeueUser` loop: start with `after := uuid.Nil`. Each batch is its own `WithUser` transaction:
1. `ids := OverQuotaBatch(after, 100, liveOnly)`.
2. `RequeueItems(ids)`.
3. `InsertManyTx` one `jobs.ProcessItem{UserID, ItemID, Depth: "text", Live: false}` per id (bulk, priority 3, through Phase A's `InsertOpts`).
4. Set `after = ids[len-1]`.
5. Stop when `len(ids) < 100`.

A crash resumes safely, because items already set to `queued` are skipped. Log `billing_requeued` with `user_id` and `count`. `Depth: "text"` follows D15: the pipeline deleted the item's media when it set `over_quota` (lifecycle contract), and opening the item deepens it.

- [ ] Step 1: failing tests:
  - `TestRequeueMovesAllInBatches`: 250 `over_quota` items + 3 `ready` → 250 `queued`, 3 `ready`, 250 `process_item` jobs with `Depth == "text"`, `Live == false`, queue `bulk`, priority 3.
  - `TestRequeueLiveOnly`: `requeueUser(..., true)` with 2 app items and 2 import items → 2 `queued`; both imports still `over_quota`.
  - `TestRequeueVisitsEachItemOnce` (Review Focus 4, using a hook `s.afterBatch func()` set only in tests).
  - `TestRequeueOnlyOwnItems`: B's `over_quota` item stays `over_quota`.
  - `TestArchivedOverQuotaNotRequeued`: A has 2 active and 1 archived (`record_status='archived'`) `over_quota` items. Both `requeueUser(..., false)` and the day-1 path leave the archived item `over_quota`, with no `process_item` job for it.
  - `TestRequeueNothingToDo`: no items → nil, 0 jobs.
- [ ] Step 2: `cd server && go test ./internal/billing/ -run 'Requeue|Archived' -count=1` → FAIL.
- [ ] Step 3: implement.
- [ ] Step 4: run → PASS.

**Done when:** `cd server && go test ./internal/billing/ -run 'Requeue|Archived' -count=1` → `ok`.

---

### L7-07: `monthly_quota_reset` and lapsed-plan sync

Depends on: L7-05, L7-06 · Blocks: L7-09 · Parallel with: L7-08 · Size: 1.5 h · Features: billing

**Files**
- Create: `server/internal/billing/periodic.go`, `server/internal/billing/periodic_test.go`
- Modify: `server/internal/billing/module.go`. Add `func periodicJobs() []*river.PeriodicJob` provided with `fx.Annotate(periodicJobs, fx.ResultTags("group:\"periodic,flatten\""))` (result tag `group:"periodic,flatten"`): a single `*river.PeriodicJob`, or the group without `flatten`, is silently ignored (Phase A pins this; `TestWorkerPeriodicKinds` checks it). Add the worker into `"workers"`.

**Interfaces**
- Produces:
  - `type dailyAt struct{ hour, minute int }` implementing `river.PeriodicSchedule`: `Next(t) time.Time` returns the next `hour:minute` UTC strictly after `t`.
  - `periodicJobs()` returns `[]*river.PeriodicJob{river.NewPeriodicJob(dailyAt{0, 5}, func() (river.JobArgs, *river.InsertOpts) { return jobs.MonthlyQuotaReset{}, nil }, &river.PeriodicJobOpts{RunOnStart: false})}`.
  - `type monthlyResetWorker struct{ river.WorkerDefaults[jobs.MonthlyQuotaReset]; s *Service }`.

`Work` does two things:
- **Lapse sync, every run, only when billing is on.** For each id from `app.users_due_billing_sync()`, in its own `WithUser` transaction:
  1. Run `GetBillingUserForUpdate`.
  2. If `dodo_subscription_id` is set, call `pay.Subscription`, then `applySubscription`. This also catches a missed `renewed` webhook.
  3. Otherwise, run `UpdatePlan` with `decide("", time.Time{}, paid_until, now)`.
  4. Track `plan_changed` after each user's commit when the plan changed. Log per-user errors as `billing_sync_failed`. The job returns `errors.Join` of them so River retries; every step is idempotent.
- **Day 1 requeue (UTC), live saves only (D14).** If `now.UTC().Day() == 1`, call `s.requeueUser(ctx, river.ClientFromContext[pgx.Tx](ctx), id, true)` for each id from `app.users_with_live_over_quota()`, joining per-user errors as above.
  - It does not enqueue `RequeueOverQuota`: that job means "everything", and its args carry no live-only flag.
  - Imports wait for an upgrade; they stay searchable from their text and deepen when opened.
  - It runs whether billing is on or off; with `BILLING=off` there are normally no `over_quota` items.
  - Usage needs no reset here: `app.usage` is keyed by month, so a new month starts at zero (Lane 1).

`// shortcut: if the worker is down for all of 00:05-23:59 UTC on day 1, that month's requeue is skipped until upgrade or next month; upgrade to "last requeue month" state if it ever happens.`

- [ ] Step 1: failing tests:
  - `TestDailyAtNext`: `2027-01-31T23:59Z` → `2027-02-01T00:05Z`; `2027-02-01T00:05Z` → `2027-02-02T00:05Z`.
  - `TestMonthlyResetDay1RequeuesLiveOnly`: `s.now = 2027-02-01T00:05Z`. A has 2 `over_quota` app items and 3 `over_quota` import items; B has none. After the run, A's 2 app items are `queued` with 2 `process_item` jobs, A's 3 imports are still `over_quota`, and no `requeue_over_quota` job exists for A or B.
  - `TestMonthlyResetOtherDayNoRequeue`: `2027-02-02` → 0 jobs.
  - `TestLapseSyncDowngrades`: A is `paid, cancelled, paid_until = now-1h`; the fake returns `cancelled` → `plan='free'`, and `plan_changed {from: "paid", to: "free"}` is tracked.
  - `TestLapseSyncKeepsRenewed`: B is `paid, active, paid_until = now-1h`; the fake returns `active` with period end `now+30d` → still `paid`, `paid_until` moved.
  - `TestLapseSyncBillingOffSkips`: off → no provider calls.
- [ ] Step 2: `cd server && go test ./internal/billing/ -run 'DailyAt|MonthlyReset|LapseSync' -count=1` → FAIL.
- [ ] Step 3: implement.
- [ ] Step 4: run → PASS. `go test ./cmd/snipple -run 'TestModesResolve|TestWorkerPeriodicKinds'` → PASS (`monthly_quota_reset` is among the registered periodic kinds).

**Done when:** both commands above → `ok`.

---

### L7-08: `CancelSubscription` (account deletion)

Depends on: L7-03 · Blocks: L7-09 · Parallel with: L7-04 … L7-07 · Size: 0.5 h · Features: billing

**Files**
- Create: `server/internal/billing/account.go`, `server/internal/billing/account_test.go`

**Interfaces**
- Produces: `func (s *Service) CancelSubscription(ctx context.Context, userID uuid.UUID) error`, which satisfies `ports.BillingAccount`.

Behaviour (D16):
- Off → nil.
- Read `dodo_subscription_id` (`WithUser`, no lock); none → nil.
- Call `pay.Subscription`:
  - status `cancelled`, `expired` or `failed`, or `CancelAtPeriodEnd` already true → nil;
  - `ErrNotFound` → nil, logged `billing_cancel_missing`;
  - otherwise `pay.CancelAtPeriodEnd(id)`: no refund, no further renewal.
- Other provider errors are returned; Lane 1 answers 502 "safe to retry".
- Local columns are not written: the user row is deleted right after.
- After deletion, Dodo still sends events for that customer (the period-end `subscription.cancelled`/`expired`, and possibly an `updated` for this change). `app.user_for_dodo_customer` returns NULL and `metadata.user_id` names no row, so the webhook records the event and answers 200 (L7-05 `TestWebhookDeletedUserIgnored`).

- [ ] Step 1: failing tests:
  - `TestCancelSubscriptionIdempotent`: the fake returns `active` with `cancel_at_next_billing_date:false`, then `active` with `true` → two calls both nil; `PATCH` count 1.
  - `TestCancelAlreadyCancelled`: the fake returns `cancelled` → nil, `PATCH` count 0.
  - `TestCancelNoSubscription`: nil, 0 provider calls.
  - `TestCancelBillingOff`: nil, 0 calls.
  - `TestCancelProviderDown`: `GET` 503 → non-nil error.
  - `TestCancelSubscriptionGone`: `GET` 404 → nil.
- [ ] Step 2: `cd server && go test ./internal/billing/ -run Cancel -count=1` → FAIL.
- [ ] Step 3: implement.
- [ ] Step 4: run → PASS.

**Done when:** `cd server && go test ./internal/billing/ -run Cancel -count=1` → `ok`.

---


### L7-10: Account (was L1-11) (getConfig, getMe, updateMe, deleteMe, assetlinks.json)

Depends on: A-GATE, L7-08 · Blocks: L7-09 · Parallel with: L7-11, L7-12 · Size: 1.75 h · Features: account deletion

**Files**
- Create: `server/internal/account/assetlinks.go`, `server/internal/account/config.go`, `server/internal/account/me.go`, `server/internal/account/delete.go`, `server/internal/account/account_test.go`, `server/internal/account/isolation_test.go`
- Modify: `server/internal/account/queries.sql`, `server/internal/account/module.go`

**Interfaces**
- Consumes: `cfg.PlanLimits(plan)` (Phase A, A-02; the same function Lane 1's `quota` uses), its own `GetMonthUsage` query on `app.usage`, the billing `Service` (`CancelSubscription`, L7-08, same lane), `*media.Store`, `cfg.Supabase`, `cfg.Telegram.BotUsername`, `cfg.Server.PublicURL`.
- `getConfig` (no auth): `{supabase_url, supabase_anon_key, web_app_url: cfg.WebAppURL(), billing_enabled: cfg.BillingEnabled(), upgrade_enabled: cfg.BillingEnabled() && cfg.Billing.UpgradeEnabled, push_enabled: cfg.PushEnabled(), telegram_bot_username (when `telegram.bot_username` is set; the api has no bot token in production), mcp_url: PUBLIC_URL + "/mcp", version: debug.ReadBuildInfo().Main.Version, posthog_key, posthog_host}` (the PostHog fields absent when `POSTHOG_KEY` is empty).
- Raw route `GET /.well-known/assetlinks.json` (D41), contributed to the `routes` group: empty `cfg.Android.CertSHA256` → 404; else 200 `application/json`, `Cache-Control: public, max-age=3600`, body `[{"relation":["delegate_permission/common.handle_all_urls"],"target":{"namespace":"android_app","package_name":cfg.Android.PackageName,"sha256_cert_fingerprints":[…split on ",", trimmed, uppercased]}}]`.
- `getMe`: users row (incl. `share_usage_data`) + current UTC month usage (zeros when no row) + `limits` from `cfg.PlanLimits(plan)` + `telegram_linked = telegram_chat_id is not null`.
- `updateMe`: partial (`timezone`, `digest`, `share_usage_data`); `timezone` must load with `time.LoadLocation` and not be `""` or `Local` (422 `bad_timezone`); `import _ "time/tzdata"` in `me.go` (the distroless image has no zoneinfo).
- `deleteMe` (`confirm == "DELETE"`, else 422):
  1. `WithUser`: list all the user's item ids and import ids, archived included (`-- reads-archived: account deletion removes media of every row`).
  2. `CancelSubscription(ctx, user)` (L7-08; D16: Dodo subscription cancels at period end, no refund); error → 502 `upstream_failed`.
  3. `DELETE {SUPABASE_URL}/auth/v1/admin/users/{id}` with headers `apikey: <SUPABASE_SECRET_KEY>` and `Authorization: Bearer <SUPABASE_SECRET_KEY>`, 10 s timeout; 200/204 or 404 (already gone: retry after a partial failure) → ok; else 502 `upstream_failed`. Rows cascade through `app.users → auth.users` and Supabase drops the user's sessions and OAuth grants. Then `auth.Forget(userID)` so this process's `EnsureUser` cache drops the user; later requests with the old token get 401 `account_deleted` (A-06).
  4. (Hard erase: archived rows go too, through the cascade.) `store.Delete("items/<id>/")` and `store.Delete("imports/<id>/")` for the listed ids (errors logged, not returned). 204. Log `account_deleted` with `user_id`, `items`.

- [ ] Step 1: failing tests:
  - `TestGetConfigNoAuth`: no token → 200, `web_app_url` equals `PUBLIC_URL` when `WEB_APP_URL` is empty, `billing_enabled = false`, `mcp_url` ends `/mcp`, no `telegram_bot_username` when `TELEGRAM_BOT_USERNAME` is empty and present when it is set (no bot token needed); no `posthog_key`/`posthog_host` keys when `POSTHOG_KEY` is empty, both present when set.
  - `TestAssetLinks`: `ANDROID_CERT_SHA256` empty → 404; `"aa:bb, CC:DD"` → 200, JSON parses, `package_name == "com.caygnus.snipple"`, fingerprints `["AA:BB","CC:DD"]`, no auth needed.
  - `TestGetMeUsage`: after inserting a `usage` row with `saves = 2` (owner pool) → `usage.saves = 2`; free plan limits `100/3600/30`; `BILLING=off` → all `-1`.
  - `TestUpdateMe`: `Asia/Kolkata` ok; `Mars/Base` → 422; `digest.day = 7` → 422 (Huma tag); partial update keeps other fields; `share_usage_data: false` round-trips through `getMe`.
  - `TestDeleteMeLocal` (local Supabase admin API): user with 2 items, media dirs, an embedding, usage → 204; `auth.users`, `app.users`, items, embeddings, usage gone (owner pool); dirs gone; the `dodotest` cancel endpoint called once; the old token on `GET /v1/me` → 401 `account_deleted`.
  - `TestDeleteMeBillingFails`: `dodotest` cancel returning 500 → 502, user and rows intact; second call after fixing → 204 (idempotent).
  - `TestDeleteMeAdminFails`: admin URL pointed at an `httptest` 500 → 502, rows intact; `httptest` 404 → 204.
  - `TestIsolationAccount`: A's `getMe` shows only A's usage; A's `deleteMe` leaves B's auth user, rows and media.
- [ ] Step 2: FAIL. Step 3: implement. Step 4: PASS.

**Folders (D46):** `getMe` returns `auto_file`; `updateMe` accepts it. Test: `auto_file: false` round-trips through `getMe`.

**Done when:** `cd server && go test ./internal/account/ -count=1` → `ok`.

Note: Lane 7 owns `server/internal/account/` from A-GATE (Phase A module table updated). The "jobs of an erased user cancel" test lives in Lane 1 (L1-08 `TestErasedUserJobsCancel`).

---

### L7-11: Export (was L1-12) (JSON and CSV)

Depends on: A-GATE · Blocks: L7-09 · Parallel with: L7-10, L7-12 · Size: 1 h · Features: F16

**Files**
- Create: `server/internal/export/export.go`, `server/internal/export/export_test.go`, `server/internal/export/isolation_test.go`
- Modify: `server/internal/export/queries.sql`, `server/internal/export/module.go`

**Interfaces**
- `huma.StreamResponse`; headers `Content-Type` (`application/json` / `text/csv; charset=utf-8`), `Content-Disposition: attachment; filename="snipple-export-<YYYY-MM-DD>.<json|csv>"`, `Cache-Control: no-store`.
- Exports only `record_status = 'active'` items, collections and collection links (reminders: active, of active items). Reads pages of 500 items by keyset, each page in its own `WithUser` tx (no long transaction); writes as it goes. A mid-stream error is logged `export_failed` and the stream stops (the client gets a truncated file; status already sent).
- JSON: `{"exported_at", "user": {timezone, digest, plan}, "items": [Item…], "collections": [{id, name, public_slug, created_at, item_ids}], "reminders": [{id, item_id, due_at, sent_at}]}` with `Item` as the contract schema (author object, `external_id`, `published_at`, `extra`, transcript, OCR, page text, note, structured included; embeddings excluded). Scope per D18.
- CSV (items only, header row): `id,url,canonical_url,platform,external_id,source,author_name,author_handle,author_url,saved_at,published_at,status,title,summary,summary_original,tags,note,caption,transcript,ocr_text,page_text,language,content_type,collections,extra` (tags and collection names joined with `; `; `extra` as compact JSON). Every cell starting with `=`, `+`, `-`, `@`, `\t` or `\r` gets a leading `'`.

- [ ] Step 1: failing tests: `TestExportJSONStreams` (1,200 items → valid JSON, 1,200 items, collections with `item_ids`, header `attachment`); `TestExportCSV` (`encoding/csv` re-read: header matches, a multi-line transcript round-trips, Devanagari intact, `extra` re-parses as the stored JSON); `TestCSVNeutralisesFormulas` (captions `=HYPERLINK("http://x")`, `+1`, `-2`, `@SUM(A1)`, `\tx` → each cell starts with `'`); `TestArchivedNotExported` (archived item, collection and link absent from JSON and CSV); `TestIsolationExport` (A's export contains none of B's ids or text in either format).
- [ ] Step 2: FAIL. Step 3: implement. Step 4: PASS.

**Done when:** `cd server && go test ./internal/export/ -count=1` → `ok`.

Note: Lane 7 owns `server/internal/export/` from A-GATE. It reads the Phase A schema with its own queries and maps rows to `contract.Item` itself, so it needs no Lane 1 code; the D43 columns are all in A-04.

---

### L7-12: Adapters' `MetadataSource` (was L2-09)
Depends on: A-GATE · Blocks: nothing in Lane 7 (Lane 2's L2-13 uses the A-08 interface with a fake until C-01) · Parallel with: L7-01…L7-11 · Size: 1.5 h · Features: F02

**Files** Create `server/pkg/sources/{youtube,tiktok,reddit}/{metadata.go,metadata_test.go}`.

**Interfaces** (A-08 `MetadataSource{ Lookup(ctx, hc *http.Client, posts []SavedPost) ([]SavedPost, error) }`):
- The result is the posts that were found, enriched, matched to the input by `URL`. A post missing from the result is gone or private.
- `sources.ErrNoMetadata` means "this source can't look up now; use the fetcher". Requested below as a core addition.
- **youtube:**
  - ≤50 posts per call. `GET https://www.googleapis.com/youtube/v3/videos?part=snippet&id=a,b,c&key=<key>`.
  - Fills `Title` from `snippet.title`, `Text` from `description`, `Author{ID: channelId, Name: channelTitle, URL: https://www.youtube.com/channel/<channelId>}`, `PublishedAt`, `Tags` from `snippet.tags`, `Language` from `defaultAudioLanguage`, else `defaultLanguage`, and `Kind` `video`.
  - With no API key → `ErrNoMetadata`. 403 `quotaExceeded` → `ErrNoMetadata`.
- **tiktok:** one `GET https://www.tiktok.com/oembed?url=<post url>` per post, 1 s apart inside `Lookup`. oEmbed's `title` is the caption, never a title: it fills `Text`, and its hashtags (without `#`) fill `Tags`. Also `Author{Name: author_name, URL: author_url, Handle: the @handle in author_url's path}`, `Kind` `video`, and `Media [{kind: video, url: <post url>, thumbnail_url}]` (the thumbnail is the video's cover, not an image post). TikTok's 2026 oEmbed docs no longer show `title`, `author_name` or `thumbnail_url` (research §2.3; live behaviour unverified), so a 200 without `title` → `ErrNoMetadata` and the fetcher takes over. A 4xx omits the post; 429 → error.
- **reddit:** `GET` the canonical URL on `www.reddit.com` plus `.json` (`/comments/<id>.json`, or `/comments/<id>/_/<cid>.json` for a comment; `ExternalID` is now the fullname `t3_<id>` or `t1_<cid>`, A-08, so it is never pasted into the path) with UA `snipple/1`, 1 s apart.
  - A post (`data[0]`, kind `t3`): `Title`, `Text` ← `selftext`, `Author{Handle: author, ID: author_fullname}`, `Community` ← `subreddit`, `PublishedAt` ← `created_utc`, `EditedAt` ← `edited` when it is a number, `Sensitive` ← `over_18`, `Kind` `post`. A link post (`!is_self` with `url_overridden_by_dest`) → `Card{url, title}`. `is_video` → `Media [{kind: video, url: post url, duration}]`. A gallery → image `Media` in `gallery_data.items` order (`media_metadata` is an unordered map), `url` = the unescaped `s.u`, `alt` = the item's `caption`. A crosspost → `Quote` from `crosspost_parent_list[0]` (`url` from its `permalink`, `title`, `text`, `author.handle`, `community`).
  - A comment (`t1_`, the first child of `data[1]`): `Kind` `comment`, `Text` ← `body`, `Author`, `PublishedAt`, `Community`, and `InReplyTo{url: the post's permalink, external_id: link_id, title, author.handle}` from `data[0]`.
  - 403 (anonymous `.json` is often refused, research §2.2) → `ErrNoMetadata`.
- **instagram:** no `MetadataSource`. The new-dialect export caption is already `SavedPost.Text`; old-dialect posts go through the fetcher. Tokenless Instagram oEmbed is not used: since 2025-11 it returns no caption, author or thumbnail.
- Base URLs are package variables (tests point them at `httptest`). Redirects to another host are refused.

- [ ] Step 1: Write failing tests (httptest):
  - `TestYouTubeLookup`: 3 posts and the API returns 2 → one request with `id=` all three, 2 enriched posts with `Author.ID`, `Tags` and `Language` (`defaultAudioLanguage` wins over `defaultLanguage`).
  - `TestYouTubeNoKey` → `ErrNoMetadata` with 0 requests.
  - `TestYouTubeQuota` (403 quotaExceeded) → `ErrNoMetadata`.
  - `TestTikTokOEmbed`: `Text` = the caption, `Title` empty, `Tags` from its hashtags, `Author.Handle` from `author_url`, `Media[0]` `{kind: video, thumbnail_url}`; a 404 post is omitted; a 200 in the 2026 doc shape (no `title`) → `ErrNoMetadata`.
  - `TestRedditLookup`: `t3_abc` requests `/comments/abc.json` → title, selftext, `Community "golang"`, `Author.ID "t2_x"`, `Sensitive`; `is_video` → a media hint; a link post → `Card`; a gallery whose `media_metadata` keys are in reverse order → media in `gallery_data` order; `t1_def` on post `abc` requests `/comments/abc/_/def.json` → `Kind "comment"`, `Text` = the body, `InReplyTo.Title` = the post title; 403 → `ErrNoMetadata`.
- [ ] Step 2: FAIL. **Step 3:** Implement. **Step 4:** PASS.

**Done when:** `cd server && go test ./pkg/sources/... -run 'Lookup|NoKey|Quota|OEmbed' -count=1` → `ok`.

Note: Lane 7 creates only `metadata.go` and `metadata_test.go` in `server/pkg/sources/{youtube,tiktok,reddit}/`; Lane 2 owns every other file in those adapter directories. `sources.ErrNoMetadata` is a Phase A core addition (A-08).

---

### L7-09: Lane done check

Depends on: L7-04, L7-05, L7-07, L7-08, L7-10, L7-11, L7-12 · Blocks: C-01 · Size: 1.5 h · Features: billing

Roadmap: "A free user hits the limit and items wait as `over_quota`; a Dodo test-mode upgrade lifts it; webhook signature, replay and reordering tests pass."

**Files**
- Create: `server/internal/billing/lane_done_test.go`

- [ ] Step 1: `TestLaneDoneOverQuotaUpgradeRequeues`, end to end inside the package:
  1. A free user: `testdb.NewUser`, with `dodo_customer_id` set through `createCheckoutSession` against `dodotest`.
  2. Insert 2 items with `status='over_quota'` and `caption` set, as owner. This stands in for Lane 1's pipeline until C-01.
  3. Deliver a signed `subscription.active` through `humatest` → 200; `plan='paid'`.
  4. Run the inserted `requeue_over_quota` job with `rivertest.NewWorker(t, driver, config, &requeueWorker{s})` → both items `queued`, 2 `process_item` jobs.
  5. Deliver `subscription.expired`, with the fake returning `expired` and `paid_until` already passed → `plan='free'`.
- [ ] Step 2: run the gate and both packages:
  `cd server && go test ./pkg/payments/... ./internal/billing/... ./internal/account/... ./internal/export/... -count=1 -race && go test ./pkg/sources/... -run 'Lookup|NoKey|Quota|OEmbed' -count=1 && go test ./internal/billing/ -run 'TestWebhook|TestIsolation' -count=1 && go test ./internal/db/ -run SecurityDefiner -count=1 && go test ./cmd/snipple -run TestModesResolve && golangci-lint run ./pkg/payments/... ./internal/billing/...`
- [ ] Step 3: manual smoke with a real Dodo test-mode account (Runbook part 1, steps 1-6, run locally).

**Done when:** the Step 2 command prints `ok` for every package with no lint output, and runbook steps 1-6 pass locally.

**Verified in C-01/Phase C instead:**
- Lane 1's real pipeline setting `over_quota` and processing the requeued `process_item` (C-03 path 4).
- `deleteMe` erasing a real user end to end with Lane 1's workers running (C-03 path 7).
- The web app billing screen (Lane 4b).
- The hosted webhook endpoint and keys (C-03, C-08).

---

## Runbook

### Part 1: Dodo test mode (local, and staging for C-03 path 4)

1. In the Dodo dashboard (Test Mode on), create product "Snipple Paid" as a monthly subscription and copy its id to `DODO_PRODUCT_ID`. Create an API key → `DODO_PAYMENTS_API_KEY`. Set `BILLING=on`, `BILLING_UPGRADE_ENABLED=true` and `DODO_PAYMENTS_ENVIRONMENT=test_mode`.
2. Webhook delivery:
   - **Local:** install Dodo's CLI; `dodo login` (choose Test Mode); `dodo wh listen` forwarding to `http://localhost:8080/v1/payments/webhook`. Put the secret it shows in `DODO_PAYMENTS_WEBHOOK_KEY`.
   - **Staging:** Developer → Webhooks → add the endpoint `https://<domain>/v1/payments/webhook`. Subscribe to the eight handled events plus `subscription.past_due`, `subscription.paused`, `subscription.unpaused` and `subscription.plan_changed`. Copy the signing secret into Infisical `staging`/`prod`.
   - `dodo wh trigger` sends **unsigned** mocks, so the endpoint answers 400 to them; that is expected. For signed samples, use the dashboard's **Testing → Send example**.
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

### Part 2: Go-live for C-08

1. Wait until Dodo approves the business (live mode enabled). Until then, hosted runs per D34 (`BILLING=on`, `BILLING_UPGRADE_ENABLED=false`).
2. With Live Mode on, create the same product (live ids differ) and a live API key.
3. Add the live webhook endpoint `https://<domain>/v1/payments/webhook` with the same event list as Part 1 step 2, and copy the live signing secret.
4. In Infisical `prod`, set `DODO_PAYMENTS_API_KEY`, `DODO_PAYMENTS_WEBHOOK_KEY`, `DODO_PRODUCT_ID` (live values), `DODO_PAYMENTS_ENVIRONMENT=live_mode` and `BILLING_UPGRADE_ENABLED=true`, with `BILLING=on`. Test keys never go in `prod` after this.
5. In the Dodo dashboard, set the customer portal's return URL and the business name and branding.
6. Redeploy (`infisical run --env=prod -- docker compose pull && up -d`).
7. The owner makes one real upgrade with a real card → `GET /v1/me` shows `paid`. Then refund it from the Dodo dashboard and cancel in the portal. Confirm the plan returns to free after `paid_until`, or at once if the cancel was immediate and you force the sync as in Part 1 step 6.
8. For the hour after go-live, watch PostHog error tracking and the logs for `billing_webhook_rejected`. A burst of them means a wrong webhook secret.

---

## Contract changes requested

None. `app.users.paid_until` and the three functions live in this lane's block (00700). Several decisions avoid a change:
- Checkout for an already-paid user returns the portal URL; no new 409.
- The day-1 live-only requeue runs inside `monthly_quota_reset` instead of adding a live-only flag to `RequeueOverQuota`.
- `pkg/payments` is Lane 7's block (Phase A "Block and package ownership"); its interface adds `CreateCustomer` to the architecture's list (reason in L7-02). Updating the Payments row in architecture "Blocks and layers" is a doc edit for the architecture owner, not a contract change.

## Decisions (README)

The user's answers to this plan's open questions, plus later decisions that affect it:

| # | Decision | Where |
|---|---|---|
| D14 | The monthly reset requeues live saves only (`source <> 'import'`); an upgrade requeues every over-quota item, imports included. | L7-01 `app.users_with_live_over_quota`, `OverQuotaBatch` `live_only`; L7-06 `requeueUser`; L7-07 day-1 path |
| D15 | Requeued items are processed text first (`process_item{Depth:"text", Live:false}`); the full transcript comes when the user opens the item (deepen). | L7-06 |
| D16 | Account deletion sets the Dodo subscription to cancel at period end (`cancel_at_next_billing_date = true`): no refund, no further renewal. `CancelSubscription` is idempotent. Later webhooks for the deleted user's customer are recorded and ignored. | L7-02 `CancelAtPeriodEnd`; L7-08; L7-05 `TestWebhookDeletedUserIgnored` |
| D34 | Until Dodo approves the account, hosted runs free-only: with `BILLING=on` and `BILLING_UPGRADE_ENABLED=false`, `createCheckoutSession` returns 409 `upgrade_unavailable` and creates no Dodo customer; the portal and the webhook still work. C-08 flips the flag to `true` when Dodo is live. | L7-04 `TestCheckoutUpgradeDisabled`; Runbook part 1 step 9, part 2 |
| Architecture 35 (PostHog replaces Sentry) | `plan_changed {from, to}` goes through `analytics.Track` after commit; webhook failures go through `analytics.CaptureError` (no user content). | L7-03 `track`; L7-05; L7-07; Runbook part 2 step 8 |
| Architecture 37 (soft delete) | Requeue and the monthly reset select only `record_status = 'active'` items; `payment_events` and `usage` have no `record_status`. | L7-01 queries and index; L7-06 `TestArchivedOverQuotaNotRequeued` |
| D35 (architecture decision 33) | Payments is a generic block `pkg/payments` (Dodo implementation, own `fx.Module`, README, `httptest` tests, no Snipple imports). The domain rules stay in `internal/billing`. | L7-02; L7-03 `paymentsConfig` |

No open questions remain for this lane.
