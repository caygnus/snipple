-- name: GetAccount :one
select id, email, timezone, digest_enabled, digest_dow, digest_hour,
       (telegram_chat_id is not null)::boolean as telegram_linked, share_usage_data, auto_file
from app.users
where id = @id;

-- name: UpdateSettings :one
update app.users set
  timezone = coalesce(sqlc.narg('timezone'), timezone),
  digest_enabled = coalesce(sqlc.narg('digest_enabled'), digest_enabled),
  digest_dow = coalesce(sqlc.narg('digest_dow'), digest_dow),
  digest_hour = coalesce(sqlc.narg('digest_hour'), digest_hour),
  share_usage_data = coalesce(sqlc.narg('share_usage_data'), share_usage_data),
  auto_file = coalesce(sqlc.narg('auto_file'), auto_file)
where id = @id
returning id, email, timezone, digest_enabled, digest_dow, digest_hour,
  (telegram_chat_id is not null)::boolean as telegram_linked, share_usage_data, auto_file;
