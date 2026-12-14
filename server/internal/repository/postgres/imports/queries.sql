-- name: Ping :one
select 1;

-- name: InsertImport :exec
insert into app.imports (id, user_id, platform, format, filename, upload_path)
values (@id, app.current_user_id(), @platform, @format, @filename, @upload_path);

-- name: CountActiveImports :one
select count(*)::int from app.imports
where user_id = app.current_user_id() and record_status = 'active' and status in ('uploaded', 'parsing', 'running');

-- name: ListImports :many
select id, platform, format, filename, status, error, created_at, finished_at
from app.imports
where user_id = app.current_user_id() and record_status = 'active' and (sqlc.narg('id')::text is null or id = sqlc.narg('id'))
order by created_at desc, id desc
limit 50;

-- name: ImportCounts :many
select import_id::text as import_id, count(*)::int as total,
  (count(*) filter (where processed_at is not null))::int as searchable,
  (count(*) filter (where processed_at is null and status in ('failed', 'blocked', 'needs_retry')))::int as failed
from app.items
where user_id = app.current_user_id() and record_status = 'active' and import_id = any(@ids::text[])
group by import_id;
