-- name: Ping :one
select 1;

-- name: EnsureFetchPacing :exec
insert into app.fetch_pacing (platform) values ($1) on conflict do nothing;

-- name: LockFetchPacing :one
select next_allowed_at, paused_until, backoff_seconds from app.fetch_pacing where platform = $1 for update;

-- name: SaveFetchPacing :exec
update app.fetch_pacing set next_allowed_at = $2, paused_until = $3, backoff_seconds = $4 where platform = $1;

-- name: PausedFetchKeys :many
select platform from app.fetch_pacing where paused_until > now();

-- name: LoadFetchItems :many
select id, url, canonical_url, platform, external_id, source, status, caption, page_text, transcript, caption_hints, (processed_at is not null)::boolean as processed
from app.items
where id = any(@ids::text[]) and user_id = @user_id and record_status = 'active';

-- name: StartFetchAttempt :one
update app.items set
  status = 'fetching',
  fetch_attempts = case when status = 'queued' then 1 else fetch_attempts + 1 end,
  updated_at = now()
where id = @id and user_id = @user_id and status in ('queued', 'fetching') and record_status = 'active'
returning fetch_attempts;

-- name: SaveFetched :exec
update app.items set
  page_text = coalesce(nullif(@page_text::text, ''), page_text),
  text_partial = text_partial or (@text_partial::boolean and nullif(@page_text::text, '') is not null),
  thumbnail_url = coalesce(nullif(thumbnail_url, ''), nullif(@thumbnail_url::text, '')),
  audio_seconds = coalesce(sqlc.narg(audio_seconds)::int, audio_seconds),
  transcript = coalesce(transcript, nullif(@transcript::text, '')),
  language = coalesce(nullif(language, ''), nullif(@language::text, '')),
  updated_at = now()
where id = @id and user_id = @user_id;

-- name: SetFetchOutcome :exec
update app.items set
  status = @status,
  error = nullif(@error::text, ''),
  source_gone_at = case when @gone::boolean then coalesce(source_gone_at, now()) else source_gone_at end,
  updated_at = now()
where id = @id and user_id = @user_id;

-- name: SetResolvedURL :exec
update app.items set canonical_url = @canonical_url, external_id = @external_id, updated_at = now()
where id = @id and user_id = @user_id;

-- name: LockItemByCanonical :one
-- reads-archived: a resolved short link may collide with an archived item
select id, record_status
from app.items
where user_id = @user_id and canonical_url = @canonical_url
for update;

-- name: MoveFolderLinks :exec
insert into app.collection_items (collection_id, item_id, user_id, added_at, added_by)
select ci.collection_id, @into_id, ci.user_id, ci.added_at, ci.added_by
from app.collection_items ci
where ci.item_id = @from_id and ci.user_id = @user_id and ci.record_status = 'active'
on conflict (collection_id, item_id) do nothing;

-- name: MoveNote :exec
update app.items i set note = a.note, updated_at = now()
from app.items a
where a.id = @from_id and a.user_id = @user_id and a.record_status = 'active' and i.id = @into_id and i.user_id = @user_id and nullif(i.note, '') is null;

-- name: ArchiveItem :exec
update app.items set record_status = 'archived', updated_at = now() where id = @id and user_id = @user_id;

-- name: RequeueFailedItem :one
update app.items set status = 'queued', error = null, fetch_attempts = 0, updated_at = now()
where id = @id and user_id = @user_id and record_status = 'active' and status in ('failed', 'needs_retry', 'blocked')
returning id;

-- name: RequeueFetchItems :exec
update app.items set status = 'queued', fetch_attempts = 0, updated_at = now()
where id = any(@ids::text[]) and user_id = @user_id and status = 'fetching' and record_status = 'active';
