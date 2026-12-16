-- name: InsertImport :one
insert into app.imports (id, user_id, platform, format, filename, upload_path)
values (@id, app.current_user_id(), @platform, @format, @filename, @upload_path)
returning id, platform, format, filename, status, error, created_at, finished_at;

-- name: ImportsByIDs :many
-- reads-archived: the list already decided which rows to return
select id, platform, format, filename, status, error, created_at, finished_at from app.imports where id = any(@ids::text[]);

-- name: ImportCounts :many
select import_id::text as import_id, count(*)::int as total,
  (count(*) filter (where processed_at is not null))::int as searchable,
  (count(*) filter (where processed_at is null and status in ('failed', 'blocked', 'needs_retry')))::int as failed
from app.items
where record_status = 'active' and import_id = any(@ids::text[])
group by import_id;

-- name: LoadImportForWork :one
select platform, format, filename, upload_path, status
from app.imports
where id = @id and record_status = 'active'
for update;

-- name: UpdateImport :one
update app.imports set
  status = coalesce(sqlc.narg(status), status),
  error = case when sqlc.narg(error)::text is null then error else nullif(sqlc.narg(error)::text, '') end,
  total = coalesce(sqlc.narg(total), total),
  upload_path = case when sqlc.narg(upload_path)::text is null then upload_path else nullif(sqlc.narg(upload_path)::text, '') end,
  finished_at = case when sqlc.narg(status)::text = 'failed' then now() else finished_at end
where id = @id and record_status = 'active'
returning id, platform, format, filename, status, error, created_at, finished_at;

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

-- name: LinkImportItems :exec
insert into app.collection_items (collection_id, item_id, user_id, added_by)
select c.id, i.id, app.current_user_id(), 'import'
from (select unnest(@folders::text[]) as folder, unnest(@urls::text[]) as url) l
join app.collections c on lower(c.name) = lower(l.folder) and c.record_status = 'active'
join app.items i on i.canonical_url = l.url and i.record_status = 'active'
on conflict (collection_id, item_id) do nothing;

-- name: PausedFetchKeys :many
select platform from app.fetch_pacing where paused_until > now();
