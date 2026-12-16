-- name: CardsByIDs :many
select id, url, platform, kind, author_name, author_handle, author_url, author_ext_id, author_avatar_url,
       saved_at, opened_at, title, summary, tags, thumbnail_url, sensitive, status, depth, note, source_gone_at
from app.items
where id = any(@ids::text[]) and record_status = 'active';

-- name: InsertItem :one
insert into app.items (
  id, user_id, url, canonical_url, platform, source, status,
  external_id, kind, subtype, title, caption, text_partial, source_summary, language, source_tags,
  author_name, author_handle, author_url, author_ext_id, author_avatar_url, community, site_name,
  published_at, edited_at, saved_at, sensitive, note, transcript, thumbnail_url,
  media_hints, caption_hints, relations, extra
)
select @id, @user_id, @url, @canonical_url, @platform, @source, 'queued',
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
where user_id = @user_id and canonical_url = @canonical_url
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
where i.id = @id and i.user_id = @user_id
returning i.id, i.url, i.platform, i.kind, i.author_name, i.author_handle, i.author_url, i.author_ext_id, i.author_avatar_url,
  i.saved_at, i.opened_at, i.title, i.summary, i.tags, i.thumbnail_url, i.sensitive, i.status, i.depth, i.note, i.source_gone_at;

-- name: OwnedFolderExists :one
select exists (select 1 from app.collections where id = @id and user_id = @user_id and record_status = 'active')::boolean;

-- name: InsertFolders :exec
insert into app.collections (id, user_id, name)
select unnest(@ids::text[]), @user_id, unnest(@names::text[])
on conflict (user_id, lower(name)) where record_status = 'active' do nothing;

-- name: FolderIDsByName :many
select id
from app.collections
where user_id = @user_id and record_status = 'active' and lower(name) in (select lower(n) from unnest(@names::text[]) as n);

-- name: LinkFolders :exec
insert into app.collection_items (collection_id, item_id, user_id)
select unnest(@folder_ids::text[]), @item_id, @user_id
on conflict (collection_id, item_id) do update set record_status = 'active';

-- name: ListItemIDs :many
select i.id, i.saved_at
from app.items i
where i.user_id = @user_id and i.record_status = 'active'
  and (cardinality(@platforms::text[]) = 0 or i.platform = any(@platforms::text[]))
  and (@author::text = '' or lower(i.author_name) = lower(@author::text) or lower(i.author_handle) = lower(ltrim(@author::text, '@')))
  and (@tag::text = '' or @tag::text = any(i.tags))
  and (@collection_id::text = '' or exists (
    select 1 from app.collection_items ci
    where ci.item_id = i.id and ci.collection_id = @collection_id::text and ci.record_status = 'active'))
  and (sqlc.narg(from_at)::timestamptz is null or i.saved_at >= sqlc.narg(from_at)::timestamptz)
  and (sqlc.narg(to_at)::timestamptz is null or i.saved_at < sqlc.narg(to_at)::timestamptz)
  and (cardinality(@statuses::text[]) = 0 or i.status = any(@statuses::text[]))
  and (sqlc.narg(opened)::boolean is null or (i.opened_at is not null) = sqlc.narg(opened)::boolean)
  and (sqlc.narg(cursor_saved_at)::timestamptz is null
    or (@oldest::boolean and (i.saved_at, i.id) > (sqlc.narg(cursor_saved_at)::timestamptz, @cursor_id::text))
    or (not @oldest::boolean and (i.saved_at, i.id) < (sqlc.narg(cursor_saved_at)::timestamptz, @cursor_id::text)))
order by
  case when @oldest::boolean then i.saved_at end asc, case when @oldest::boolean then i.id end asc,
  i.saved_at desc, i.id desc
limit @row_limit::int;

-- name: ItemDetail :one
select canonical_url, source, external_id, published_at, extra, summary_original, key_points, language,
       content_type, structured, caption, page_text, transcript, ocr_text, error, created_at, subtype,
       source_summary, source_tags, community, site_name, edited_at, text_partial, relations
from app.items
where id = @id and record_status = 'active';

-- name: ItemFolders :many
select c.id, c.name, c.origin
from app.collection_items ci
join app.collections c on c.id = ci.collection_id
where ci.item_id = @item_id and ci.record_status = 'active' and c.record_status = 'active'
order by lower(c.name);

-- name: UpdateNote :one
update app.items set note = @note, updated_at = now()
where id = @id and record_status = 'active'
returning id, url, platform, kind, author_name, author_handle, author_url, author_ext_id, author_avatar_url,
  saved_at, opened_at, title, summary, tags, thumbnail_url, sensitive, status, depth, note, source_gone_at;

-- name: HasEmbedding :one
select exists (select 1 from app.item_embeddings where item_id = @item_id)::boolean;

-- name: ArchiveItem :execrows
update app.items set record_status = 'archived', updated_at = now()
where id = @id and record_status = 'active';

-- name: OpenItem :one
update app.items set opened_at = coalesce(opened_at, now())
where id = @id and record_status = 'active'
returning id, url, platform, kind, author_name, author_handle, author_url, author_ext_id, author_avatar_url,
  saved_at, opened_at, title, summary, tags, thumbnail_url, sensitive, status, depth, note, source_gone_at;

-- name: LockDeepenTargets :many
select id, platform, depth, status
from app.items
where id = any(@ids::text[]) and user_id = @user_id and record_status = 'active'
order by id
for update;

-- name: MarkDeepenQueued :exec
update app.items set status = 'queued', error = null, updated_at = now()
where id = @id and record_status = 'active';

-- name: SetRecordStatus :execrows
update app.items set record_status = @to_status::text, updated_at = now()
where user_id = @user_id and id = any(@ids::text[]) and record_status = @from_status::text;

-- name: InsertReminders :many
insert into app.reminders (id, user_id, item_id, due_at)
select r.id, @user_id, i.id, @due_at::timestamptz
from unnest(@reminder_ids::text[]) with ordinality as r(id, n)
join unnest(@item_ids::text[]) with ordinality as t(item_id, n) on t.n = r.n
join app.items i on i.id = t.item_id and i.user_id = @user_id
where i.record_status = 'active'
returning id, item_id;

-- name: MoveToFolder :execrows
insert into app.collection_items (collection_id, item_id, user_id, added_by)
select @collection_id::text, i.id, i.user_id, 'user'
from app.items i
where i.user_id = @user_id and i.id = any(@ids::text[]) and i.record_status = 'active'
on conflict (collection_id, item_id) do update set record_status = 'active';
