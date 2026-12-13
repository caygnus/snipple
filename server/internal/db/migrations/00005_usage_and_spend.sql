-- +goose Up
create table app.usage (
  user_id uuid not null references app.users(id) on delete cascade,
  month date not null,
  saves int not null default 0,
  audio_seconds int not null default 0,
  ai_tokens bigint not null default 0,
  asks int not null default 0,
  metadata jsonb not null default '{}',
  primary key (user_id, month)
);

create table app.usage_daily (
  user_id uuid not null references app.users(id) on delete cascade,
  day date not null,
  saves int not null default 0,
  audio_seconds int not null default 0,
  ai_tokens bigint not null default 0,
  asks int not null default 0,
  metadata jsonb not null default '{}',
  primary key (user_id, day)
);

-- Global: no user_id, no RLS. The default privileges also grant delete, so take it back.
create table app.ai_spend (
  day date primary key,
  usd_micros bigint not null default 0,
  metadata jsonb not null default '{}'
);
revoke delete on app.ai_spend from app_rw;

alter table app.usage enable row level security;
alter table app.usage_daily enable row level security;
create policy usage_owner on app.usage for all
  using (user_id = (select app.current_user_id())) with check (user_id = (select app.current_user_id()));
create policy usage_daily_owner on app.usage_daily for all
  using (user_id = (select app.current_user_id())) with check (user_id = (select app.current_user_id()));

-- +goose Down
drop table if exists app.ai_spend;
drop table if exists app.usage_daily;
drop table if exists app.usage;
