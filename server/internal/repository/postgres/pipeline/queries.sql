-- name: LoadItem :one
select id, user_id, platform, source, status, depth, title, language, caption, source_summary, page_text, transcript,
       audio_seconds, understood_depth, saves_charged_at, audio_charged_at, author_name, author_handle, community,
       site_name, source_tags, note, summary, summary_original, tags, ocr_text
from app.items
where id = @id and user_id = @user_id and record_status = 'active';

-- name: SetProcessing :exec
update app.items set status = 'processing', updated_at = now()
where id = @id and user_id = @user_id and status <> 'blocked';

-- name: RequeueProcessing :exec
update app.items set status = 'queued', updated_at = now()
where id = @id and user_id = @user_id and status = 'processing';

-- name: MarkSavesCharged :exec
update app.items set saves_charged_at = now() where id = @id and user_id = @user_id;

-- name: MarkAudioCharged :exec
update app.items set audio_charged_at = now() where id = @id and user_id = @user_id;

-- name: SaveTranscript :exec
update app.items set
  transcript = @transcript,
  language = coalesce(nullif(language, ''), nullif(@language::text, '')),
  audio_seconds = coalesce(audio_seconds, nullif(@audio_seconds::int, 0)),
  updated_at = now()
where id = @id and user_id = @user_id;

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
where id = @id and user_id = @user_id
returning title, summary, summary_original, tags, ocr_text;

-- name: UpsertEmbedding :exec
insert into app.item_embeddings (item_id, user_id, model, embedding)
values (@item_id, @user_id, @model, @embedding)
on conflict (item_id) do update set model = excluded.model, embedding = excluded.embedding, created_at = now();

-- name: FinaliseItem :exec
update app.items set
  status = @status,
  error = case when @status::text = 'blocked' then error else @error end,
  depth = @depth,
  processed_at = coalesce(processed_at, now()),
  updated_at = now()
where id = @id and user_id = @user_id;

-- name: ReembedItems :many
select id, title, summary, summary_original, tags, note, caption, ocr_text, transcript, page_text
from app.items
where user_id = @user_id
  and record_status = 'active'
  and id > @after_id
  and (cardinality(@ids::text[]) = 0 and understood_depth is not null or id = any(@ids::text[]))
order by id
limit @batch;
