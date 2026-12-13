-- +goose Up
create table app.telegram_link_codes (
  code text primary key,
  user_id uuid not null references app.users(id) on delete cascade,
  expires_at timestamptz not null,
  created_at timestamptz not null default now(),
  metadata jsonb not null default '{}'
);

alter table app.telegram_link_codes enable row level security;
create policy telegram_link_codes_owner on app.telegram_link_codes for all
  using (user_id = (select app.current_user_id())) with check (user_id = (select app.current_user_id()));

-- +goose Down
drop table if exists app.telegram_link_codes;
