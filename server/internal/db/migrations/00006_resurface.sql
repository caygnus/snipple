-- +goose Up
create table app.reminders (
  id text primary key,
  user_id uuid not null references app.users(id) on delete cascade,
  item_id text not null,
  foreign key (item_id, user_id) references app.items(id, user_id) on delete cascade,
  due_at timestamptz not null,
  sent_at timestamptz,
  record_status text not null default 'active' check (record_status in ('active', 'archived')),
  created_at timestamptz not null default now(),
  metadata jsonb not null default '{}'
);
create index reminders_due_idx on app.reminders (user_id, due_at) where sent_at is null and record_status = 'active';

create table app.digest_events (
  id text primary key,
  user_id uuid not null references app.users(id) on delete cascade,
  sent_at timestamptz not null default now(),
  opened_at timestamptz,
  item_ids text[] not null,
  channels text[] not null default '{}',
  metadata jsonb not null default '{}'
);
create index digest_events_sent_idx on app.digest_events (user_id, sent_at desc);

-- No prefix for devices in types/uid.go, so its id stays a uuid.
create table app.devices (
  id uuid primary key default app.uuid_v7(),
  user_id uuid not null references app.users(id) on delete cascade,
  fcm_token text not null unique,
  record_status text not null default 'active' check (record_status in ('active', 'archived')),
  created_at timestamptz not null default now(),
  last_seen_at timestamptz not null default now(),
  metadata jsonb not null default '{}'
);

alter table app.reminders enable row level security;
alter table app.digest_events enable row level security;
alter table app.devices enable row level security;
create policy reminders_owner on app.reminders for all
  using (user_id = (select app.current_user_id())) with check (user_id = (select app.current_user_id()));
create policy digest_events_owner on app.digest_events for all
  using (user_id = (select app.current_user_id())) with check (user_id = (select app.current_user_id()));
create policy devices_owner on app.devices for all
  using (user_id = (select app.current_user_id())) with check (user_id = (select app.current_user_id()));

-- +goose Down
drop table if exists app.devices;
drop table if exists app.digest_events;
drop table if exists app.reminders;
