-- name: InsertReminder :one
insert into app.reminders (id, user_id, item_id, due_at) values (@id, app.current_user_id(), @item_id, @due_at)
returning id, item_id, due_at, sent_at;

-- name: InsertReminders :many
insert into app.reminders (id, user_id, item_id, due_at)
select r.id, app.current_user_id(), i.id, @due_at::timestamptz
from unnest(@reminder_ids::text[]) with ordinality as r(id, n)
join unnest(@item_ids::text[]) with ordinality as t(item_id, n) on t.n = r.n
join app.items i on i.id = t.item_id
where i.record_status = 'active'
returning id, item_id;

-- name: UpdateReminder :one
update app.reminders set
  sent_at = coalesce(sqlc.narg(sent_at), sent_at),
  record_status = coalesce(sqlc.narg(record_status), record_status)
where id = @id and record_status = 'active'
returning id, item_id, due_at, sent_at;

-- name: ClaimDevice :exec
select app.claim_device(@fcm_token::text);

-- name: ArchiveDevice :exec
update app.devices set record_status = 'archived' where fcm_token = @fcm_token and record_status = 'active';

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

-- name: MarkDigestOpened :one
with prev as (select e.id, e.opened_at from app.digest_events e where e.id = @id for update)
update app.digest_events d set opened_at = coalesce(prev.opened_at, now())
from prev where d.id = prev.id
returning (prev.opened_at is null)::bool as first_open, d.sent_at;

-- name: UsersDueForDigest :many
select app.users_due_for_digest(sqlc.arg(now)::timestamptz)::uuid as user_id;

-- name: InsertDigest :one
insert into app.digest_events (id, user_id, item_ids) values (@id, app.current_user_id(), @item_ids::text[])
returning id, sent_at, item_ids, channels;

-- name: AddDigestChannel :exec
update app.digest_events set channels = array_append(channels, @channel::text)
where id = @id and not (@channel::text = any(channels));

-- name: RemindersByIDs :many
-- reads-archived: the list already decided which rows to return
select id, item_id, due_at, sent_at from app.reminders where id = any(@ids::text[]);

-- name: DevicesByIDs :many
-- reads-archived: the list already decided which rows to return
select id, fcm_token from app.devices where id::text = any(@ids::text[]);

-- name: DigestsByIDs :many
select id, sent_at, item_ids, channels from app.digest_events where id = any(@ids::text[]);
