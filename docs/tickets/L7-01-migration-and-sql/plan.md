# L7-01: Migration and SQL Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Migration and SQL

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-7-billing.md](../../plans/lane-7-billing.md) ("Global Constraints" apply to this ticket).

---

### L7-01: Migration and SQL

Depends on: A-GATE · Blocks: L7-03, L7-04, L7-05a, L7-06 · Parallel with: L7-02a, L7-02b · Size: 1.5 h · Features: billing

**Files**
- Create: `server/internal/db/migrations/00700_billing.sql`, `server/internal/service/billing/sql_test.go`
- Modify: `server/internal/repository/postgres/billing/queries.sql` (replace the `Ping` placeholder), regenerated `server/internal/repository/postgres/billing/dbgen/*`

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

All eleven queries (nullable columns come back as `pgtype.Text` / `pgtype.Timestamptz`, `pgx/v5` as A-05's `sqlc.yaml` sets):
- `GetBillingUserForUpdate :one`: `select plan, dodo_customer_id, dodo_subscription_id, subscription_status, paid_until, email from app.users where id = app.current_user_id() for update`.
- `GetBillingUser :one`: the same select without `for update`.
- `SetCustomerIfNull :one`: `update app.users set dodo_customer_id = coalesce(dodo_customer_id, $1::text) where id = app.current_user_id() returning dodo_customer_id`. It returns the stored id, which is the other request's when that one won the race.
- `PaymentEventSeen :one`: `select exists(select 1 from app.payment_events where webhook_id = $1::text)` → `bool`.
- `UpdatePlan :exec`: `update app.users set plan = $1, subscription_status = nullif($2::text, ''), dodo_subscription_id = nullif($3::text, ''), dodo_customer_id = coalesce(dodo_customer_id, nullif($4::text, '')), paid_until = $5, plan_updated_at = case when plan is distinct from $1 then now() else plan_updated_at end where id = app.current_user_id()`. Callers pass Go strings; `''` is stored as NULL, never as `''` (`dodo_subscription_id` and `dodo_customer_id` are `unique`, so two `''` would collide). `$5` is `pgtype.Timestamptz` (`Valid: false` for "no date").
- `UserForDodoCustomer :one`: `select app.user_for_dodo_customer($1::text) as user_id` → `uuid.NullUUID` (not `Valid` when no user has that customer id).
- `UsersWithLiveOverQuota :many`: `select app.users_with_live_over_quota()::uuid as user_id` → `[]uuid.UUID`.
- `UsersDueBillingSync :many`: `select app.users_due_billing_sync()::uuid as user_id` → `[]uuid.UUID`.
- `OverQuotaBatch`: `select id from app.items where status = 'over_quota' and record_status = 'active' and id > $1 and (not $3::bool or source <> 'import') order by id limit $2 for update skip locked`, where `$3` is `live_only`. RLS scopes it to the user. Keyset on `id` means one run visits each item at most once (Review Focus 4).
- `RequeueItems`: `update app.items set status = 'queued', updated_at = now() where id = any($1) and status = 'over_quota' and record_status = 'active'`.
- `InsertPaymentEvent`: `insert into app.payment_events (webhook_id, type) values ($1, $2) on conflict (webhook_id) do nothing`.

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR) in `sql_test.go`:
  - `TestUserForDodoCustomer`: set user A's `dodo_customer_id='cus_A'` as owner; `WithSystem` → `select app.user_for_dodo_customer('cus_A')` = A.ID, and `'cus_missing'` → NULL.
  - `TestUsersWithLiveOverQuota`: A has 2 `over_quota` app items, B has 1 `ready`, C has only `over_quota` import items, D has only an archived `over_quota` app item → the result contains A, and none of B, C or D.
  - `TestUsersDueBillingSync`: A `plan='paid', paid_until=now()-1h` is in the result; B `paid, now()+1h` and C `free, now()-1h` are not.
  - `TestIsolationOverQuotaBatch`: inside `WithUser(A)`, `OverQuotaBatch("", 100, false)` returns only A's items while B also has `over_quota` items; with `live_only=true` it leaves out A's import items.
  - `TestUpdatePlanEmptyIsNull`: inside `WithUser(A)` and then `WithUser(B)`, `UpdatePlan("free", "", "", "", pgtype.Timestamptz{})` → no error for either (no unique clash), and the owner pool reads `subscription_status`, `dodo_subscription_id`, `dodo_customer_id` and `paid_until` as NULL for both.

  The anon/authenticated lock is covered by A-09's catalog test.
- [ ] Step 2: `cd server && go test ./internal/service/billing/ -run 'UserForDodo|UsersWith|UsersDue|IsolationOverQuota|UpdatePlanEmpty' -count=1` → FAIL.
- [ ] Step 3: write the migration and `queries.sql`; `bun run db:reset && bun run gen`.
- [ ] Step 4: run again → PASS. `go test ./internal/db/ -run SecurityDefiner -count=1` → PASS.

**Done when:** `cd server && go test ./internal/service/billing/ ./internal/db/ -run 'UserForDodo|UsersWith|UsersDue|IsolationOverQuota|UpdatePlanEmpty|SecurityDefiner' -count=1` → `ok` for both packages.
