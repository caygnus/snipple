-- name: UserForChat :one
select app.user_for_telegram_chat(@chat_id::bigint) as user_id;

-- name: RedeemLinkCode :one
select app.redeem_telegram_link_code(@code::text, @chat_id::bigint) as user_id;

-- name: ChatForUser :one
select telegram_chat_id from app.users where id = app.current_user_id();

-- name: ClearChat :exec
update app.users set telegram_chat_id = null where id = app.current_user_id();

-- name: DeleteMyLinkCodes :exec
delete from app.telegram_link_codes where user_id = app.current_user_id();

-- name: InsertLinkCode :exec
insert into app.telegram_link_codes (code, user_id, expires_at) values (@code, app.current_user_id(), @expires_at);

-- name: ItemForReply :one
select id, url, coalesce(title, '')::text as title, coalesce(summary, '')::text as summary, tags, status,
       coalesce(error, '')::text as error, (processed_at is not null)::boolean as processed
from app.items
where id = @id and record_status = 'active';

-- name: LastItem :one
select id, coalesce(title, url)::text as title
from app.items
where record_status = 'active'
order by saved_at desc, id desc
limit 1;

-- name: UserTimezone :one
select timezone from app.users where id = app.current_user_id();

-- name: AppendNote :exec
update app.items
set note = left(case when coalesce(note, '') = '' then @note::text else note || E'\n' || @note::text end, 5000),
    updated_at = now()
where id = @id and record_status = 'active';
