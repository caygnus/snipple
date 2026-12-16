-- name: LockFetchPacing :one
insert into app.fetch_pacing as p (platform) values (@platform)
on conflict (platform) do update set platform = p.platform
returning next_allowed_at, paused_until, backoff_seconds;

-- name: SaveFetchPacing :exec
update app.fetch_pacing set next_allowed_at = $2, paused_until = $3, backoff_seconds = $4 where platform = $1;

-- name: LoadFetchItems :many
select id, url, canonical_url, platform, external_id, source, status, caption, page_text, transcript, caption_hints, (processed_at is not null)::boolean as processed
from app.items
where id = any(@ids::text[]) and record_status = 'active';

-- name: StartFetchAttempts :many
update app.items set
  status = 'fetching',
  fetch_attempts = case when status = 'queued' then 1 else fetch_attempts + 1 end,
  updated_at = now()
where id = any(@ids::text[]) and status in ('queued', 'fetching') and record_status = 'active'
returning id, fetch_attempts;

-- name: SaveFetched :exec
update app.items set
  page_text = coalesce(nullif(@page_text::text, ''), page_text),
  text_partial = text_partial or (@text_partial::boolean and nullif(@page_text::text, '') is not null),
  thumbnail_url = coalesce(nullif(thumbnail_url, ''), nullif(@thumbnail_url::text, '')),
  audio_seconds = coalesce(sqlc.narg(audio_seconds)::int, audio_seconds),
  transcript = coalesce(transcript, nullif(@transcript::text, '')),
  language = coalesce(nullif(language, ''), nullif(@language::text, '')),
  updated_at = now()
where id = @id;

-- name: SetFetchOutcome :exec
update app.items set
  status = @status,
  error = nullif(@error::text, ''),
  source_gone_at = case when @gone::boolean then coalesce(source_gone_at, now()) else source_gone_at end,
  updated_at = now()
where id = @id;

-- name: SetResolvedURL :exec
update app.items set canonical_url = @canonical_url, external_id = @external_id, updated_at = now()
where id = @id;

-- name: MoveFolderLinks :exec
insert into app.collection_items (collection_id, item_id, user_id, added_at, added_by)
select ci.collection_id, @into_id, ci.user_id, ci.added_at, ci.added_by
from app.collection_items ci
where ci.item_id = @from_id and ci.record_status = 'active'
on conflict (collection_id, item_id) do nothing;

-- name: MoveNote :exec
update app.items i set note = a.note, updated_at = now()
from app.items a
where a.id = @from_id and a.record_status = 'active' and i.id = @into_id and nullif(i.note, '') is null;

-- name: RequeueItems :execrows
update app.items set status = 'queued', error = null, fetch_attempts = 0, updated_at = now()
where id = any(@ids::text[]) and status = any(@statuses::text[]) and record_status = 'active';
