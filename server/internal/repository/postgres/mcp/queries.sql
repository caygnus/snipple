-- name: Ping :one
select 1;

-- name: GetSave :one
select id, url, platform, kind, author_name, author_handle, author_url, saved_at, title, summary, tags, note,
       key_points, structured, caption, source_summary, transcript, ocr_text, page_text
from app.items
where id = @id and user_id = @user_id and record_status = 'active';
