-- +goose Up
-- +goose StatementBegin
create function app.users_due_for_digest(p_now timestamptz) returns setof uuid
  language sql stable security definer set search_path = app, pg_temp
  as $$
  select u.id
  from app.users u
  left join pg_catalog.pg_timezone_names tz on tz.name = u.timezone
  cross join lateral (select p_now at time zone coalesce(tz.name, 'UTC') as local) l
  where u.digest_enabled
    and extract(dow from l.local) = u.digest_dow
    and extract(hour from l.local) >= u.digest_hour
    and not exists (select 1 from app.digest_events d
                    where d.user_id = u.id and d.sent_at > p_now - interval '6 days')
    and exists (select 1 from app.items i
                where i.user_id = u.id and i.processed_at is not null
                  and i.record_status = 'active' offset 2)
$$;

create function app.claim_device(p_token text) returns void
  language sql volatile security definer set search_path = app, pg_temp
  as $$
  insert into app.devices (user_id, fcm_token) values (app.current_user_id(), p_token)
  on conflict (fcm_token) do update
    set user_id = excluded.user_id, record_status = 'active', last_seen_at = now()
$$;
-- +goose StatementEnd

revoke execute on function app.users_due_for_digest(timestamptz), app.claim_device(text)
  from public, anon, authenticated;
grant execute on function app.users_due_for_digest(timestamptz), app.claim_device(text) to app_rw;

-- +goose Down
drop function app.claim_device(text);
drop function app.users_due_for_digest(timestamptz);
