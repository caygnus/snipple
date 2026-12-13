-- name: CardsByIDs :many
select id, url, platform, kind, author_name, author_handle, author_url, author_ext_id, author_avatar_url,
       saved_at, opened_at, title, summary, tags, thumbnail_url, sensitive, status, depth, note, source_gone_at
from app.items
where id = any(@ids::text[]) and record_status = 'active';
