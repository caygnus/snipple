-- +goose Up
-- Global: no RLS. The default privileges grant update and delete; only select and insert stay.
create table app.payment_events (
  webhook_id text primary key,
  type text not null,
  received_at timestamptz not null default now(),
  metadata jsonb not null default '{}'
);
revoke update, delete on app.payment_events from app_rw;

-- +goose Down
drop table if exists app.payment_events;
