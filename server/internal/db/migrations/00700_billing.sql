-- +goose Up
alter table app.users add column paid_until timestamptz;
create index items_over_quota_idx on app.items (user_id, id) where status = 'over_quota' and record_status = 'active';

-- +goose StatementBegin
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
-- +goose StatementEnd

revoke execute on function app.user_for_dodo_customer(text), app.users_with_live_over_quota(),
  app.users_due_billing_sync() from public, anon, authenticated;
grant execute on function app.user_for_dodo_customer(text), app.users_with_live_over_quota(),
  app.users_due_billing_sync() to app_rw;

-- +goose Down
drop function app.users_due_billing_sync();
drop function app.users_with_live_over_quota();
drop function app.user_for_dodo_customer(text);
drop index app.items_over_quota_idx;
alter table app.users drop column paid_until;
