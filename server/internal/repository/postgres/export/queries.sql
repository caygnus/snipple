-- name: Ping :one
select 1;

-- name: ExportUser :one
select timezone, digest_enabled, digest_dow, digest_hour, plan
from app.users
where id = @id;

-- name: ExportItems :many
select id, url, canonical_url, platform, external_id, source, author_name, author_handle, author_url, author_ext_id,
       author_avatar_url, kind, subtype, community, site_name, source_summary, source_tags, sensitive, text_partial,
       relations, published_at, edited_at, saved_at, extra, title, summary, summary_original, key_points, tags,
       language, content_type, structured, caption, page_text, transcript, ocr_text, note, thumbnail_url, depth,
       status, error, opened_at, source_gone_at, created_at
from app.items
where user_id = @user_id and record_status = 'active'
  and (sqlc.narg(cursor_saved_at)::timestamptz is null
    or (saved_at, id) < (sqlc.narg(cursor_saved_at)::timestamptz, @cursor_id::text))
order by saved_at desc, id desc
limit @row_limit::int;

-- name: ExportItemFolders :many
select ci.item_id, c.id, c.name, c.origin
from app.collection_items ci
join app.collections c on c.id = ci.collection_id
where ci.item_id = any(@item_ids::text[]) and ci.user_id = @user_id
  and ci.record_status = 'active' and c.record_status = 'active'
order by ci.item_id, lower(c.name);

-- name: ExportCollections :many
select id, name, public_slug, created_at
from app.collections
where user_id = @user_id and record_status = 'active'
order by created_at, id;

-- name: ExportCollectionLinks :many
select ci.collection_id, ci.item_id
from app.collection_items ci
join app.collections c on c.id = ci.collection_id
join app.items i on i.id = ci.item_id
where ci.user_id = @user_id and ci.record_status = 'active' and c.record_status = 'active' and i.record_status = 'active'
order by ci.collection_id, ci.added_at, ci.item_id;

-- name: ExportReminders :many
select r.id, r.item_id, r.due_at, r.sent_at
from app.reminders r
join app.items i on i.id = r.item_id
where r.user_id = @user_id and r.record_status = 'active' and i.record_status = 'active'
order by r.due_at, r.id;
