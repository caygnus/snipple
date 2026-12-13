-- +goose Up
create table app.users (
  id uuid primary key references auth.users(id) on delete cascade,
  email text,
  timezone text not null default 'UTC',
  digest_enabled boolean not null default true,
  digest_dow smallint not null default 0 check (digest_dow between 0 and 6),
  digest_hour smallint not null default 9 check (digest_hour between 0 and 23),
  telegram_chat_id bigint unique,
  auto_file boolean not null default true,
  plan text not null default 'free' check (plan in ('free', 'paid')),
  dodo_customer_id text unique,
  dodo_subscription_id text unique,
  subscription_status text,
  plan_updated_at timestamptz,
  share_usage_data boolean not null default true,
  created_at timestamptz not null default now(),
  metadata jsonb not null default '{}'
);

alter table app.users enable row level security;
create policy users_self on app.users for all
  using (id = (select app.current_user_id()))
  with check (id = (select app.current_user_id()));

-- +goose Down
drop table if exists app.users;
