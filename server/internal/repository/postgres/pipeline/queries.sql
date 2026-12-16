-- name: LoadItems :many
select id, platform, source, status, depth, title, language, caption, source_summary, page_text, transcript,
       audio_seconds, understood_depth, saves_charged_at, audio_charged_at, author_name, author_handle, community,
       site_name, source_tags, note, summary, summary_original, tags, ocr_text
from app.items
where id = any(@ids::text[]) and record_status = 'active';

-- name: SaveTranscript :exec
update app.items set
  transcript = @transcript,
  language = coalesce(nullif(language, ''), nullif(@language::text, '')),
  audio_seconds = coalesce(audio_seconds, nullif(@audio_seconds::int, 0)),
  updated_at = now()
where id = @id;

-- name: SaveUnderstood :one
update app.items set
  title = coalesce(nullif(title, ''), nullif(@title::text, '')),
  summary = @summary,
  summary_original = @summary_original,
  key_points = @key_points::jsonb,
  tags = @tags::text[],
  language = coalesce(nullif(language, ''), nullif(@language::text, '')),
  content_type = @content_type,
  ocr_text = @ocr_text,
  structured = @structured::jsonb,
  understood_depth = @understood_depth,
  updated_at = now()
where id = @id
returning title, summary, summary_original, tags, ocr_text;

-- name: UpsertEmbedding :exec
insert into app.item_embeddings (item_id, user_id, model, embedding)
values (@item_id, app.current_user_id(), @model, @embedding)
on conflict (item_id) do update set model = excluded.model, embedding = excluded.embedding, created_at = now();

-- name: AutoFileEligible :one
-- reads-archived: an item the owner removed from a folder is never auto-filed again
select (u.auto_file and not exists (select 1 from app.collection_items ci where ci.item_id = @item_id::text))::boolean
from app.users u
where u.id = app.current_user_id();
