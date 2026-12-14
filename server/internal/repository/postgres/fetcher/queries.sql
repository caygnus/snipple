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
