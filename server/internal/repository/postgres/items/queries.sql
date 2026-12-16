-- name: CardsByIDs :many
-- reads-archived: the list already decided which rows to return
select id, url, platform, kind, author_name, author_handle, author_url, author_ext_id, author_avatar_url,
       saved_at, opened_at, title, summary, tags, thumbnail_url, sensitive, status, depth, note, source_gone_at
from app.items
where id = any(@ids::text[]);

-- name: InsertItem :one
insert into app.items (
  id, user_id, url, canonical_url, platform, source, status,
  external_id, kind, subtype, title, caption, text_partial, source_summary, language, source_tags,
  author_name, author_handle, author_url, author_ext_id, author_avatar_url, community, site_name,
  published_at, edited_at, saved_at, sensitive, note, transcript, thumbnail_url,
  media_hints, caption_hints, relations, extra
)
select @id, app.current_user_id(), @url, @canonical_url, @platform, @source, 'queued',
  c.external_id, c.kind, c.subtype, c.title, c.caption, coalesce(c.text_partial, false), c.source_summary, c.language, coalesce(c.source_tags, '{}'),
  c.author_name, c.author_handle, c.author_url, c.author_ext_id, c.author_avatar_url, c.community, c.site_name,
  c.published_at, c.edited_at, coalesce(c.saved_at, now()), coalesce(c.sensitive, false), c.note, c.transcript, c.thumbnail_url,
  c.media_hints, c.caption_hints, c.relations, c.extra
from jsonb_to_record(@columns::jsonb) as c(external_id text, kind text, subtype text, title text, caption text, text_partial boolean, source_summary text, language text, source_tags text[], author_name text, author_handle text, author_url text, author_ext_id text, author_avatar_url text, community text, site_name text, published_at timestamptz, edited_at timestamptz, saved_at timestamptz, sensitive boolean, note text, transcript text, thumbnail_url text, media_hints jsonb, caption_hints jsonb, relations jsonb, extra jsonb)
on conflict (user_id, canonical_url) do nothing
returning id, url, platform, kind, author_name, author_handle, author_url, author_ext_id, author_avatar_url,
  saved_at, opened_at, title, summary, tags, thumbnail_url, sensitive, status, depth, note, source_gone_at;

-- name: LockItemByCanonicalURL :one
-- reads-archived: saving an archived URL again reactivates the row
select id, status, record_status, title,
  (coalesce(caption, '') <> '' or coalesce(source_summary, '') <> '' or coalesce(transcript, '') <> '')::boolean as has_text
from app.items
where canonical_url = @canonical_url
for update;

-- name: FillItem :one
update app.items i set
  external_id = coalesce(nullif(i.external_id, ''), c.external_id),
  kind = coalesce(nullif(i.kind, ''), c.kind),
  subtype = coalesce(nullif(i.subtype, ''), c.subtype),
  title = coalesce(nullif(i.title, ''), c.title),
  text_partial = case when nullif(i.caption, '') is null and c.caption is not null then coalesce(c.text_partial, false) else i.text_partial end,
  caption = coalesce(nullif(i.caption, ''), c.caption),
  source_summary = coalesce(nullif(i.source_summary, ''), c.source_summary),
  language = coalesce(nullif(i.language, ''), c.language),
  source_tags = case when cardinality(i.source_tags) = 0 then coalesce(c.source_tags, '{}') else i.source_tags end,
  author_name = coalesce(nullif(i.author_name, ''), c.author_name),
  author_handle = coalesce(nullif(i.author_handle, ''), c.author_handle),
  author_url = coalesce(nullif(i.author_url, ''), c.author_url),
  author_ext_id = coalesce(nullif(i.author_ext_id, ''), c.author_ext_id),
  author_avatar_url = coalesce(nullif(i.author_avatar_url, ''), c.author_avatar_url),
  community = coalesce(nullif(i.community, ''), c.community),
  site_name = coalesce(nullif(i.site_name, ''), c.site_name),
  published_at = coalesce(i.published_at, c.published_at),
  edited_at = coalesce(i.edited_at, c.edited_at),
  sensitive = i.sensitive or coalesce(c.sensitive, false),
  note = case
    when nullif(c.note, '') is null or right(coalesce(i.note, ''), length(c.note)) = c.note then i.note
    when nullif(i.note, '') is null then c.note
    else i.note || E'\n' || c.note
  end,
  transcript = coalesce(nullif(i.transcript, ''), c.transcript),
  thumbnail_url = coalesce(nullif(i.thumbnail_url, ''), c.thumbnail_url),
  media_hints = coalesce(i.media_hints, c.media_hints),
  caption_hints = coalesce(i.caption_hints, c.caption_hints),
  relations = coalesce(i.relations, c.relations),
  extra = coalesce(i.extra, c.extra),
  record_status = case when @restore::boolean then 'active' else i.record_status end,
  status = case when @requeue::boolean then 'queued' else i.status end,
  error = case when @requeue::boolean then null else i.error end,
  updated_at = now()
from jsonb_to_record(@columns::jsonb) as c(external_id text, kind text, subtype text, title text, caption text, text_partial boolean, source_summary text, language text, source_tags text[], author_name text, author_handle text, author_url text, author_ext_id text, author_avatar_url text, community text, site_name text, published_at timestamptz, edited_at timestamptz, saved_at timestamptz, sensitive boolean, note text, transcript text, thumbnail_url text, media_hints jsonb, caption_hints jsonb, relations jsonb, extra jsonb)
where i.id = @id
returning i.id, i.url, i.platform, i.kind, i.author_name, i.author_handle, i.author_url, i.author_ext_id, i.author_avatar_url,
  i.saved_at, i.opened_at, i.title, i.summary, i.tags, i.thumbnail_url, i.sensitive, i.status, i.depth, i.note, i.source_gone_at;

-- name: ItemDetail :one
select canonical_url, source, external_id, published_at, extra, summary_original, key_points, language,
       content_type, structured, caption, page_text, transcript, ocr_text, error, created_at, subtype,
       source_summary, source_tags, community, site_name, edited_at, text_partial, relations, (processed_at is not null)::boolean as processed
from app.items
where id = @id and record_status = 'active';

-- name: ItemFolders :many
select c.id, c.name, c.origin
from app.collection_items ci
join app.collections c on c.id = ci.collection_id
where ci.item_id = @item_id and ci.record_status = 'active' and c.record_status = 'active'
order by lower(c.name);

-- name: HasEmbedding :one
select exists (select 1 from app.item_embeddings where item_id = @item_id)::boolean;

-- name: LockDeepenTargets :many
select id, platform, depth, status
from app.items
where id = any(@ids::text[]) and record_status = 'active'
order by id
for update;

-- name: UpdateItems :many
update app.items set
  record_status = coalesce(sqlc.narg(record_status), record_status),
  status = coalesce(sqlc.narg(status), status),
  error = case when sqlc.narg(error)::text is null then error else nullif(sqlc.narg(error)::text, '') end,
  depth = coalesce(sqlc.narg(depth), depth),
  note = case when sqlc.narg(note)::text is null then note else nullif(sqlc.narg(note)::text, '') end,
  canonical_url = coalesce(sqlc.narg(canonical_url), canonical_url),
  external_id = coalesce(sqlc.narg(external_id), external_id),
  opened_at = coalesce(opened_at, sqlc.narg(opened_at)),
  processed_at = coalesce(processed_at, sqlc.narg(processed_at)),
  source_gone_at = coalesce(source_gone_at, sqlc.narg(source_gone_at)),
  saves_charged_at = coalesce(saves_charged_at, sqlc.narg(saves_charged_at)),
  audio_charged_at = coalesce(audio_charged_at, sqlc.narg(audio_charged_at)),
  updated_at = now()
where id = any(@ids::text[]) and record_status = any(@record_statuses::text[])
  and (cardinality(@statuses::text[]) = 0 or status = any(@statuses::text[]))
returning id, url, platform, kind, author_name, author_handle, author_url, author_ext_id, author_avatar_url,
  saved_at, opened_at, title, summary, tags, thumbnail_url, sensitive, status, depth, note, source_gone_at;
