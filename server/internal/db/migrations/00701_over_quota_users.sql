-- +goose Up
-- The monthly reset requeues every save that waits on a limit, imports included (decision 86).
-- +goose StatementBegin
create function app.users_over_quota() returns setof uuid
  language sql stable security definer set search_path = app, pg_temp
  as $$ select distinct user_id from app.items where status = 'over_quota' and record_status = 'active' $$;
-- +goose StatementEnd

revoke execute on function app.users_over_quota() from public, anon, authenticated;
grant execute on function app.users_over_quota() to app_rw;

-- +goose Down
drop function app.users_over_quota();
