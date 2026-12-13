-- name: Ping :one
select 1;

-- name: AskItems :many
select id, title, author_name, author_handle, platform, saved_at, summary, key_points, note, caption, transcript, ocr_text, page_text
from app.items
where id = any(@ids::text[]) and record_status = 'active';
