# L3-01: SECURITY DEFINER functions for chat lookup and code redemption Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** SECURITY DEFINER functions for chat lookup and code redemption

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-3-telegram-legacy.md](../../plans/lane-3-telegram-legacy.md) ("Global Constraints" apply to this ticket).

---

### L3-01: SECURITY DEFINER functions for chat lookup and code redemption

Depends on: A-GATE · Blocks: L3-02, L3-03b, L3-05a · Parallel with: L3-04 · Size: 1.5 h · Features: linking, F01

**Files**
- Create `server/internal/db/migrations/00300_telegram_functions.sql`.
- Modify `server/internal/repository/postgres/telegram/queries.sql` (replace the `Ping` placeholder).
- Test `server/internal/service/telegram/sql_test.go`.

**Interfaces.** Produces these queries, generated into `internal/repository/postgres/telegram/dbgen`. A-05's `sqlc.yaml` overrides only `uuid` and `vector`, so a nullable `bigint` is `pgtype.Int8` and a `timestamptz` is `pgtype.Timestamptz`; two or more parameters come wrapped in a `<Name>Params` struct (sqlc's default). `sqlc.yaml` is not changed.
- `-- name: UserForChat :one` `select app.user_for_telegram_chat(@chat_id::bigint) as user_id;` → `UserForChat(ctx, chatID int64) (uuid.NullUUID, error)`.
- `-- name: RedeemLinkCode :one` `select app.redeem_telegram_link_code(@code::text, @chat_id::bigint) as user_id;` → `RedeemLinkCode(ctx, arg RedeemLinkCodeParams{Code string; ChatID int64}) (uuid.NullUUID, error)`.
- `-- name: ChatForUser :one` `select telegram_chat_id from app.users where id = @id;` → `ChatForUser(ctx, id uuid.UUID) (pgtype.Int8, error)`. `Valid == false` means no linked chat.
- `-- name: ClearChat :exec` `update app.users set telegram_chat_id = null where id = @id;` → `ClearChat(ctx, id uuid.UUID) error`.
- `-- name: DeleteMyLinkCodes :exec` `delete from app.telegram_link_codes where user_id = @user_id;` → `DeleteMyLinkCodes(ctx, userID uuid.UUID) error`.
- `-- name: InsertLinkCode :exec` `insert into app.telegram_link_codes (code, user_id, expires_at) values (@code, @user_id, @expires_at);` → `InsertLinkCode(ctx, arg InsertLinkCodeParams{Code string; UserID uuid.UUID; ExpiresAt pgtype.Timestamptz}) error`.

```sql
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
  delete from app.telegram_link_codes where expires_at <= now();          -- housekeeping
  delete from app.telegram_link_codes where code = upper(p_code)
    returning user_id into v_user;                                         -- single use
  if v_user is null then return null; end if;
  update app.users set telegram_chat_id = null
    where telegram_chat_id = p_chat_id and id <> v_user;                   -- chat moves (unique column)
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
```

- [ ] **Step 1: proposed tests** (written only when asked, each justified in the PR) (`testdb.New`, two users A and B; codes inserted through `WithUser`):
  - `TestRedeemLinksChat`: redeem A's live code with chat 777 → returns A; `UserForChat(777)` = A.
  - `TestRedeemSingleUse`: a second redeem of the same code → NULL.
  - `TestRedeemExpired`: a code with `expires_at = now() - 1s` → NULL.
  - `TestRedeemLowercase`: redeeming `"abcd2345"` finds code `ABCD2345`.
  - `TestRedeemMovesChat`: chat 777 linked to A, then B redeems with 777 → `UserForChat(777)` = B and A's `telegram_chat_id` is NULL.
  - `TestUserForUnknownChat` → NULL.
  - `TestIsolationClearChatOnlyMine`: B linked to chat 888; `ClearChat(B)` run inside `WithUser(A)` returns nil (`:exec` reports no row count), and B's `telegram_chat_id`, read afterwards through `Env.Owner`, is still 888.
- [ ] **Step 2:** `bun run db:reset && cd server && go test ./internal/service/telegram/ -run 'Redeem|UserFor|Isolation' -count=1` → FAIL.
- [ ] **Step 3:** Write the migration and the queries, then `bun run gen`.
- [ ] **Step 4:** PASS. Also run A-09's `TestSecurityDefinerFunctionsLocked`, which covers both new functions with no edits.

**Done when:** `cd server && go test ./internal/service/telegram/ ./internal/db/ -run 'Redeem|UserFor|Isolation|SecurityDefiner' -count=1` passes.
