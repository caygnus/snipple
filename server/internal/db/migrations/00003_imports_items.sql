-- +goose Up
create table app.imports (
  id text primary key,
  user_id uuid not null references app.users(id) on delete cascade,
  platform text not null,
  format text not null,
  filename text not null,
  upload_path text,
  status text not null default 'uploaded' check (status in ('uploaded', 'parsing', 'running', 'done', 'failed')),
  total int not null default 0,
  record_status text not null default 'active' check (record_status in ('active', 'archived')),
  error text,
  created_at timestamptz not null default now(),
  finished_at timestamptz,
  metadata jsonb not null default '{}',
  unique (id, user_id)
);

create table app.items (
  id text primary key,
  user_id uuid not null references app.users(id) on delete cascade,
  import_id text,
  foreign key (import_id, user_id) references app.imports(id, user_id) on delete set null (import_id),
  url text not null,
  canonical_url text not null,
  platform text not null check (platform ~ '^[a-z0-9][a-z0-9-]{0,39}$'),
  external_id text,
  source text not null check (source in ('app', 'extension', 'telegram', 'import')),
  author_name text,
  author_handle text,
  author_url text,
  author_ext_id text,
  author_avatar_url text,
  kind text,
  subtype text,
  community text,
  site_name text,
  source_summary text,
  source_tags text[] not null default '{}',
  sensitive boolean not null default false,
  text_partial boolean not null default false,
  caption_hints jsonb,
  relations jsonb,
  published_at timestamptz,
  edited_at timestamptz,
  saved_at timestamptz not null default now(),
  extra jsonb,
  media_hints jsonb,
  title text,
  summary text,
  summary_original text,
  key_points jsonb not null default '[]',
  tags text[] not null default '{}',
  language text,
  content_type text,
  structured jsonb,
  caption text,
  page_text text,
  transcript text,
  ocr_text text,
  note text,
  thumbnail_url text,
  audio_seconds int,
  depth text not null default 'text' check (depth in ('text', 'full')),
  status text not null default 'queued' check (status in ('queued', 'fetching', 'processing', 'ready', 'failed', 'needs_retry', 'over_quota', 'blocked')),
  error text,
  opened_at timestamptz,
  processed_at timestamptz,
  source_gone_at timestamptz,
  record_status text not null default 'active' check (record_status in ('active', 'archived')),
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  metadata jsonb not null default '{}',
  search_tsv tsvector generated always as (
    setweight(to_tsvector('simple', coalesce(title, '')), 'A') ||
    setweight(to_tsvector('simple', coalesce(summary, '') || ' ' || coalesce(summary_original, '') || ' ' || app.tags_text(tags) || ' ' || app.tags_text(source_tags) || ' ' || coalesce(author_name, '') || ' ' || coalesce(author_handle, '') || ' ' || coalesce(community, '') || ' ' || coalesce(site_name, '')), 'B') ||
    setweight(to_tsvector('simple', left(coalesce(source_summary, '') || ' ' || coalesce(caption, '') || ' ' || coalesce(note, '') || ' ' || coalesce(ocr_text, '') || ' ' || coalesce(transcript, '') || ' ' || coalesce(page_text, ''), 200000)), 'C')
  ) stored,
  unique (id, user_id),
  unique (user_id, canonical_url)
);

create index items_saved_idx on app.items (user_id, saved_at desc, id desc) where record_status = 'active';
create index items_status_idx on app.items (user_id, status) where record_status = 'active';
create index items_platform_idx on app.items (user_id, platform) where record_status = 'active';
create index items_search_idx on app.items using gin (search_tsv) where record_status = 'active';
create index items_import_idx on app.items (import_id) where import_id is not null;

create table app.item_embeddings (
  item_id text primary key,
  user_id uuid not null references app.users(id) on delete cascade,
  foreign key (item_id, user_id) references app.items(id, user_id) on delete cascade,
  model text not null,
  embedding extensions.vector(1024) not null,
  created_at timestamptz not null default now(),
  metadata jsonb not null default '{}'
);
create index item_embeddings_user_idx on app.item_embeddings (user_id);

alter table app.imports enable row level security;
alter table app.items enable row level security;
alter table app.item_embeddings enable row level security;
create policy imports_owner on app.imports for all
  using (user_id = (select app.current_user_id())) with check (user_id = (select app.current_user_id()));
create policy items_owner on app.items for all
  using (user_id = (select app.current_user_id())) with check (user_id = (select app.current_user_id()));
create policy item_embeddings_owner on app.item_embeddings for all
  using (user_id = (select app.current_user_id())) with check (user_id = (select app.current_user_id()));

-- +goose Down
drop table if exists app.item_embeddings;
drop table if exists app.items;
drop table if exists app.imports;
