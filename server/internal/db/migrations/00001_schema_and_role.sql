-- +goose Up
create extension if not exists vector with schema extensions;
create schema if not exists app;
create schema if not exists river;

revoke all on schema app, river from public, anon, authenticated;

-- +goose StatementBegin
do $$
begin
  if not exists (select 1 from pg_roles where rolname = 'app_rw') then
    create role app_rw login nobypassrls nosuperuser nocreatedb nocreaterole noinherit;
  end if;
end $$;
-- +goose StatementEnd

grant usage on schema app, river, extensions to app_rw;
alter default privileges in schema app grant select, insert, update, delete on tables to app_rw;
alter default privileges in schema river grant all on tables to app_rw;
alter default privileges in schema river grant all on sequences to app_rw;

-- No missing_ok: outside WithUser this raises.
create function app.current_user_id() returns uuid language sql stable as $$
  select current_setting('app.user_id')::uuid
$$;

-- 48-bit Unix milliseconds then random bits, version 7. Only devices.id uses it.
create function app.uuid_v7() returns uuid language sql volatile as $$
  select encode(
    set_bit(
      set_bit(
        overlay(uuid_send(gen_random_uuid()) placing substring(int8send(floor(extract(epoch from clock_timestamp()) * 1000)::bigint) from 3) from 1 for 6),
        52, 1),
      53, 1),
    'hex')::uuid
$$;

-- array_to_string is not immutable, so a generated column cannot call it directly.
create function app.tags_text(text[]) returns text language sql immutable as $$
  select array_to_string($1, ' ')
$$;

-- +goose Down
drop function if exists app.tags_text(text[]);
drop function if exists app.uuid_v7();
drop function if exists app.current_user_id();
