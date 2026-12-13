-- +goose Up
create table app.collections (
  id text primary key,
  user_id uuid not null references app.users(id) on delete cascade,
  name text not null check (length(name) between 1 and 100),
  origin text not null default 'user' check (origin in ('user', 'auto', 'import')),
  public_slug text unique,
  published_at timestamptz,
  record_status text not null default 'active' check (record_status in ('active', 'archived')),
  created_at timestamptz not null default now(),
  metadata jsonb not null default '{}',
  unique (id, user_id)
);

-- Partial and case-insensitive: an archived folder's name can be reused, and two saves
-- creating one new folder at once upsert into a single row (on conflict on this target).
create unique index collections_active_name_key on app.collections (user_id, lower(name)) where record_status = 'active';

create table app.collection_items (
  collection_id text not null,
  item_id text not null,
  user_id uuid not null references app.users(id) on delete cascade,
  foreign key (collection_id, user_id) references app.collections(id, user_id) on delete cascade,
  foreign key (item_id, user_id) references app.items(id, user_id) on delete cascade,
  added_at timestamptz not null default now(),
  added_by text not null default 'user' check (added_by in ('user', 'auto', 'import')),
  record_status text not null default 'active' check (record_status in ('active', 'archived')),
  metadata jsonb not null default '{}',
  primary key (collection_id, item_id)
);
create index collection_items_item_idx on app.collection_items (item_id);

alter table app.collections enable row level security;
alter table app.collection_items enable row level security;
create policy collections_owner on app.collections for all
  using (user_id = (select app.current_user_id())) with check (user_id = (select app.current_user_id()));
create policy collection_items_owner on app.collection_items for all
  using (user_id = (select app.current_user_id())) with check (user_id = (select app.current_user_id()));

-- +goose Down
drop table if exists app.collection_items;
drop table if exists app.collections;
