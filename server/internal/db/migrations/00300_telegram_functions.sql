-- +goose Up
-- +goose StatementBegin
create function app.user_for_telegram_chat(p_chat_id bigint) returns uuid
language sql stable security definer set search_path = app, pg_temp
as $$ select id from app.users where telegram_chat_id = p_chat_id $$;

create function app.redeem_telegram_link_code(p_code text, p_chat_id bigint) returns uuid
language plpgsql security definer set search_path = app, pg_temp
as $$
declare v_user uuid;
begin
  delete from app.telegram_link_codes where expires_at <= now();
  delete from app.telegram_link_codes where code = upper(p_code)
    returning user_id into v_user;
  if v_user is null then return null; end if;
  update app.users set telegram_chat_id = null
    where telegram_chat_id = p_chat_id and id <> v_user;
  update app.users set telegram_chat_id = p_chat_id where id = v_user;
  return v_user;
end $$;
-- +goose StatementEnd
revoke execute on function app.user_for_telegram_chat(bigint) from public, anon, authenticated;
revoke execute on function app.redeem_telegram_link_code(text, bigint) from public, anon, authenticated;
grant execute on function app.user_for_telegram_chat(bigint) to app_rw;
grant execute on function app.redeem_telegram_link_code(text, bigint) to app_rw;

-- +goose Down
drop function app.redeem_telegram_link_code(text, bigint);
drop function app.user_for_telegram_chat(bigint);
