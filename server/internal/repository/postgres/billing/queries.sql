-- name: GetBillingUserForUpdate :one
select plan, dodo_customer_id, dodo_subscription_id, subscription_status, paid_until, email
from app.users where id = app.current_user_id() for update;

-- name: GetBillingUser :one
select plan, dodo_customer_id, dodo_subscription_id, subscription_status, paid_until, email
from app.users where id = app.current_user_id();

-- name: UpdateBillingUser :one
update app.users set
  plan = coalesce(sqlc.narg(plan), plan),
  subscription_status = case when sqlc.narg(subscription_status)::text is null then subscription_status else nullif(sqlc.narg(subscription_status)::text, '') end,
  dodo_subscription_id = case when sqlc.narg(subscription_id)::text is null then dodo_subscription_id else nullif(sqlc.narg(subscription_id)::text, '') end,
  dodo_customer_id = coalesce(dodo_customer_id, nullif(sqlc.narg(customer_id)::text, '')),
  paid_until = coalesce(sqlc.narg(paid_until), paid_until),
  plan_updated_at = case when plan is distinct from coalesce(sqlc.narg(plan), plan) then now() else plan_updated_at end
where id = app.current_user_id()
returning plan, dodo_customer_id, dodo_subscription_id, subscription_status, paid_until, email;

-- name: InsertPaymentEvent :execrows
insert into app.payment_events (webhook_id, type) values (sqlc.arg(webhook_id), sqlc.arg(type))
on conflict (webhook_id) do nothing;

-- name: PaymentEventSeen :one
select exists(select 1 from app.payment_events where webhook_id = sqlc.arg(webhook_id)::text);

-- name: UserForDodoCustomer :one
select id::uuid as user_id from (select app.user_for_dodo_customer(sqlc.arg(customer_id)::text) as id) as found
where id is not null;

-- name: UsersWithLiveOverQuota :many
select app.users_with_live_over_quota()::uuid as user_id;

-- name: UsersDueBillingSync :many
select app.users_due_billing_sync()::uuid as user_id;
