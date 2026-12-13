---
id: L7-01
title: "Migration and SQL"
lane: lane-7-billing
size_h: 1.5
waits_for: [A-GATE]
blocks: [L7-03, L7-04, L7-05a, L7-06]
features: []
---

# L7-01: Migration and SQL

## Why

Billing needs a few columns, functions and queries before any handler can run. This ticket adds them in one additive migration (block 00700), so the webhook, the requeue worker and checkout all read and write the same, tested SQL.

## What it must do

- Add `app.users.paid_until timestamptz`: the end of the last period the provider reported as `active`.
- Add the partial index `items_over_quota_idx` on `app.items (user_id, id)` where `status = 'over_quota' and record_status = 'active'`.
- Add three SECURITY DEFINER functions, callable only by `app_rw` (revoked from `public`, `anon`, `authenticated`):
  - `app.user_for_dodo_customer(text)` finds the user for a Dodo customer id.
  - `app.users_with_live_over_quota()` lists users with active, non-import `over_quota` items (D14).
  - `app.users_due_billing_sync()` lists `paid` users whose `paid_until` is null or past.
- Write the sqlc queries in `server/internal/repository/postgres/billing/queries.sql` (replacing the `Ping` placeholder) and regenerate `dbgen`.
- Every query that reads or updates `app.items` filters `record_status = 'active'` (architecture decision 37).
- `OverQuotaBatch` pages by `id` (keyset) with `for update skip locked`, so one run sees each item once.
- Every query has its SQL in the plan, including `GetBillingUser` (the `GetBillingUserForUpdate` select without the lock), `SetCustomerIfNull` (returns the stored id), `PaymentEventSeen` (`bool`) and the three function wrappers.
- `UpdatePlan` stores an empty string as NULL (`nullif`), never `''`; `dodo_customer_id` is only filled when NULL (`coalesce`).
- Tests: `TestUserForDodoCustomer`, `TestUsersWithLiveOverQuota`, `TestUsersDueBillingSync`, `TestIsolationOverQuotaBatch`, `TestUpdatePlanEmptyIsNull`.

## Gives

- Column `app.users.paid_until`; index `items_over_quota_idx`.
- Functions `app.user_for_dodo_customer(text) returns uuid`, `app.users_with_live_over_quota() returns setof uuid`, `app.users_due_billing_sync() returns setof uuid`.
- sqlc queries (package `dbgen`): `GetBillingUserForUpdate :one`, `GetBillingUser :one`, `SetCustomerIfNull :one`, `InsertPaymentEvent :execrows`, `PaymentEventSeen :one`, `UpdatePlan :exec`, `OverQuotaBatch :many`, `RequeueItems :execrows`, `UserForDodoCustomer :one`, `UsersWithLiveOverQuota :many`, `UsersDueBillingSync :many`.

## Uses

- `app.users` billing columns, `app.payment_events`, `app.items` from A-04.
- `db.WithUser`, `db.WithSystem`, `testdb`, `Env.NewUser`, `Env.Owner` from A-05.
- The SECURITY DEFINER catalog test (`go test ./internal/db/ -run SecurityDefiner`) and the anon/authenticated lock check from A-09.

## Out of scope

- Go code that calls these queries: L7-04 (checkout), L7-05a (webhook), L7-06 (requeue), L7-07 (daily sync).
- The plan decision itself: L7-03.

## Done when

`cd server && go test ./internal/service/billing/ ./internal/db/ -run 'UserForDodo|UsersWith|UsersDue|IsolationOverQuota|UpdatePlanEmpty|SecurityDefiner' -count=1` → `ok` for both packages.

## Read first

- Lane overview: [docs/plans/lane-7-billing.md](../../plans/lane-7-billing.md)
- Plan: [plan.md](plan.md)
- docs/architecture.md: "Billing and quotas", "Data model (schema `app`)", "Tenant isolation (applies to every component)"; decisions 6, 30 (SECURITY DEFINER for cross-user work), 32 (UUIDv7; its id format is superseded by 55), 37 (soft delete).
- docs/plans/README.md: D14.
