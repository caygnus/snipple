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
