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

-- name: AutoFileEligible :one
-- reads-archived: an item the owner removed from a folder is never auto-filed again
select (u.auto_file and not exists (select 1 from app.collection_items ci where ci.item_id = @item_id::text))::boolean
from app.users u
where u.id = @user_id::uuid;

-- name: ActiveFolderNames :many
select name
from app.collections
where user_id = @user_id::uuid and record_status = 'active'
order by created_at desc, id desc
limit 200;

-- name: LinkAutoFolder :execrows
insert into app.collection_items (collection_id, item_id, user_id, added_by)
select c.id, @item_id::text, @user_id::uuid, 'auto'
from app.collections c
where c.user_id = @user_id::uuid and c.record_status = 'active' and lower(c.name) = lower(@name::text)
on conflict do nothing;

-- name: CountAutoFolders :one
select count(*)::int
from app.collections
where user_id = @user_id::uuid and origin = 'auto' and record_status = 'active';

-- name: InsertAutoFolder :exec
insert into app.collections (id, user_id, name, origin)
values (@id::text, @user_id::uuid, @name::text, 'auto')
on conflict (user_id, lower(name)) where record_status = 'active' do nothing;
