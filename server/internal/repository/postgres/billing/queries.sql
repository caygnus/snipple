-- name: GetBillingUserForUpdate :one
select plan, dodo_customer_id, dodo_subscription_id, subscription_status, paid_until, email
from app.users where id = app.current_user_id() for update;

-- name: GetBillingUser :one
select plan, dodo_customer_id, dodo_subscription_id, subscription_status, paid_until, email
from app.users where id = app.current_user_id();

-- name: SetCustomerIfNull :one
update app.users set dodo_customer_id = coalesce(dodo_customer_id, sqlc.arg(customer_id)::text)
where id = app.current_user_id() returning dodo_customer_id;

-- name: InsertPaymentEvent :execrows
insert into app.payment_events (webhook_id, type) values (sqlc.arg(webhook_id), sqlc.arg(type))
on conflict (webhook_id) do nothing;

-- name: PaymentEventSeen :one
select exists(select 1 from app.payment_events where webhook_id = sqlc.arg(webhook_id)::text);

-- name: UpdatePlan :exec
update app.users set
  plan = sqlc.arg(plan),
  subscription_status = nullif(sqlc.arg(subscription_status)::text, ''),
  dodo_subscription_id = nullif(sqlc.arg(subscription_id)::text, ''),
  dodo_customer_id = coalesce(dodo_customer_id, nullif(sqlc.arg(customer_id)::text, '')),
  paid_until = sqlc.arg(paid_until),
  plan_updated_at = case when plan is distinct from sqlc.arg(plan) then now() else plan_updated_at end
where id = app.current_user_id();

-- name: OverQuotaBatch :many
select id from app.items
where status = 'over_quota' and record_status = 'active' and id > sqlc.arg(after_id)
  and (not sqlc.arg(live_only)::bool or source <> 'import')
order by id limit sqlc.arg(batch_limit)
for update skip locked;

-- name: RequeueItems :execrows
update app.items set status = 'queued', updated_at = now()
where id = any(sqlc.arg(ids)::text[]) and status = 'over_quota' and record_status = 'active';

-- name: UserForDodoCustomer :one
select u.id as user_id from (select 1) as one
left join app.users u on u.id = app.user_for_dodo_customer(sqlc.arg(customer_id)::text);

-- name: UsersWithLiveOverQuota :many
select app.users_with_live_over_quota()::uuid as user_id;

-- name: UsersDueBillingSync :many
select app.users_due_billing_sync()::uuid as user_id;
