-- name: Ping :one
select 1;

-- name: InsertImport :one
insert into app.imports (id, user_id, platform, format, filename, upload_path)
values (@id, app.current_user_id(), @platform, @format, @filename, @upload_path)
returning id, platform, format, filename, status, error, created_at, finished_at;

-- name: CountActiveImports :one
select count(*)::int from app.imports
where user_id = app.current_user_id() and record_status = 'active' and status in ('uploaded', 'parsing', 'running');

-- name: ListImports :many
select id, platform, format, filename, status, error, created_at, finished_at
from app.imports
where user_id = app.current_user_id() and record_status = 'active' and (sqlc.narg('id')::text is null or id = sqlc.narg('id'))
order by created_at desc, id desc
limit 50;

-- name: ImportCounts :many
select import_id::text as import_id, count(*)::int as total,
  (count(*) filter (where processed_at is not null))::int as searchable,
  (count(*) filter (where processed_at is null and status in ('failed', 'blocked', 'needs_retry')))::int as failed
from app.items
where user_id = app.current_user_id() and record_status = 'active' and import_id = any(@ids::text[])
group by import_id;

-- name: LoadImportForWork :one
select platform, format, filename, upload_path, status
from app.imports
where id = @id and user_id = app.current_user_id() and record_status = 'active'
for update;

-- name: SetImportStatus :exec
update app.imports
set status = @status::text, error = sqlc.narg('error'), finished_at = case when @status::text = 'failed' then now() else finished_at end
where id = @id and user_id = app.current_user_id();

-- name: InsertImportItems :many
insert into app.items (
  id, user_id, import_id, url, canonical_url, platform, source, status,
  external_id, kind, subtype, title, caption, text_partial, source_summary, language, source_tags,
  author_name, author_handle, author_url, author_ext_id, author_avatar_url, community, site_name,
  published_at, edited_at, saved_at, sensitive, note, transcript,
  media_hints, caption_hints, relations, extra
)
select r.id, app.current_user_id(), @import_id::text, r.url, r.canonical_url, r.platform, 'import', 'queued',
  r.external_id, r.kind, r.subtype, r.title, r.caption, coalesce(r.text_partial, false), r.source_summary, r.language, coalesce(r.source_tags, '{}'),
  r.author_name, r.author_handle, r.author_url, r.author_ext_id, r.author_avatar_url, r.community, r.site_name,
  r.published_at, r.edited_at, coalesce(r.saved_at, now()), coalesce(r.sensitive, false), r.note, r.transcript,
  r.media_hints, r.caption_hints, r.relations, r.extra
from jsonb_to_recordset(@rows::jsonb) as r(id text, url text, canonical_url text, platform text, external_id text, kind text, subtype text, title text, caption text, text_partial boolean, source_summary text, language text, source_tags text[], author_name text, author_handle text, author_url text, author_ext_id text, author_avatar_url text, community text, site_name text, published_at timestamptz, edited_at timestamptz, saved_at timestamptz, sensitive boolean, note text, transcript text, media_hints jsonb, caption_hints jsonb, relations jsonb, extra jsonb)
on conflict (user_id, canonical_url) do update
  set record_status = 'active', updated_at = now()
  where items.record_status = 'archived'
returning id, canonical_url, (created_at <> updated_at)::boolean as restored;

-- name: InsertImportFolders :exec
insert into app.collections (id, user_id, name, origin)
select unnest(@ids::text[]), app.current_user_id(), unnest(@names::text[]), 'import'
on conflict (user_id, lower(name)) where record_status = 'active' do nothing;

-- name: ImportFolderIDs :many
select n.name::text as name, c.id
from unnest(@names::text[]) as n(name)
join app.collections c on lower(c.name) = lower(n.name)
where c.user_id = app.current_user_id() and c.record_status = 'active';

-- name: ActiveItemIDsByURL :many
select id, canonical_url
from app.items
where user_id = app.current_user_id() and canonical_url = any(@urls::text[]) and record_status = 'active';

-- name: LinkImportItems :exec
insert into app.collection_items (collection_id, item_id, user_id, added_by)
select unnest(@collection_ids::text[]), unnest(@item_ids::text[]), app.current_user_id(), 'import'
on conflict (collection_id, item_id) do nothing;

-- name: MarkImportRunning :exec
update app.imports set status = 'running', total = @total::int
where id = @id and user_id = app.current_user_id();

-- name: ClearImportUpload :exec
update app.imports set upload_path = null
where id = @id and user_id = app.current_user_id();

-- name: PausedFetchKeys :many
select platform from app.fetch_pacing where paused_until > now();
