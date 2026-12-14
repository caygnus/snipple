-- name: InsertReminder :exec
insert into app.reminders (id, user_id, item_id, due_at) values (@id, app.current_user_id(), @item_id, @due_at);

-- name: ListReminders :many
select r.id, r.item_id, r.due_at, r.sent_at
from app.reminders r
join app.items i on i.id = r.item_id
where r.sent_at is null and r.record_status = 'active' and i.record_status = 'active'
order by r.due_at, r.id;

-- name: ArchiveReminder :execrows
update app.reminders set record_status = 'archived' where id = @id and record_status = 'active';

-- name: ClaimDevice :exec
select app.claim_device(@fcm_token::text);

-- name: ArchiveDevice :exec
update app.devices set record_status = 'archived' where fcm_token = @fcm_token and record_status = 'active';

-- name: GetUnsentReminder :one
select r.item_id, i.title, i.url
from app.reminders r
join app.items i on i.id = r.item_id and i.user_id = r.user_id
where r.id = @id and r.sent_at is null and r.record_status = 'active' and i.record_status = 'active';

-- name: MarkReminderSent :exec
update app.reminders set sent_at = now() where id = @id and sent_at is null;

-- name: ListActiveDevices :many
select id, fcm_token from app.devices where record_status = 'active' order by created_at, id;

-- name: ArchiveDeviceByID :exec
update app.devices set record_status = 'archived' where id = @id and record_status = 'active';

-- name: DigestCandidates :many
with recent as (
  select i.id, e.embedding from app.items i join app.item_embeddings e on e.item_id = i.id
  where i.record_status = 'active' and i.saved_at > sqlc.arg(now)::timestamptz - interval '14 days' order by i.saved_at desc limit 20),
shown as (select unnest(item_ids) as id from app.digest_events where sent_at > sqlc.arg(now)::timestamptz - interval '56 days')
select i.id, i.saved_at, (i.opened_at is not null)::bool as opened,
  coalesce((select max(1 - (e.embedding <=> r.embedding)) from recent r where r.id <> i.id), 0)::float8 as related
from app.items i left join app.item_embeddings e on e.item_id = i.id
where i.record_status = 'active' and i.processed_at is not null and i.saved_at <= sqlc.arg(now)::timestamptz - interval '7 days'
  and i.id not in (select id from shown)
order by i.id;

-- name: LatestDigest :one
select id, sent_at, item_ids from app.digest_events order by sent_at desc limit 1;

-- name: MarkDigestOpened :one
with prev as (select e.id, e.opened_at from app.digest_events e where e.id = @id for update)
update app.digest_events d set opened_at = coalesce(prev.opened_at, now())
from prev where d.id = prev.id
returning (prev.opened_at is null)::bool as first_open, d.sent_at;

-- name: UsersDueForDigest :many
select app.users_due_for_digest(sqlc.arg(now)::timestamptz)::uuid as user_id;

-- name: RecentDigest :one
select id, item_ids, channels from app.digest_events
where sent_at > sqlc.arg(now)::timestamptz - interval '6 days' order by sent_at desc limit 1;

-- name: InsertDigest :one
insert into app.digest_events (id, user_id, item_ids) values (@id, app.current_user_id(), @item_ids::text[])
returning id, item_ids, channels;

-- name: DigestItems :many
select id, title, url from app.items where id = any(@ids::text[]) and record_status = 'active';

-- name: AddDigestChannel :exec
update app.digest_events set channels = array_append(channels, @channel::text)
where id = @id and not (@channel::text = any(channels));
