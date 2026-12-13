---
id: L3-01
title: "SECURITY DEFINER functions for chat lookup and code redemption"
lane: lane-3-telegram-legacy
size_h: 1.5
waits_for: [A-GATE]
blocks: [L3-02, L3-03b, L3-05a]
features: [F01]
---

# L3-01: SECURITY DEFINER functions for chat lookup and code redemption

## Why

The bot must find which user a Telegram chat belongs to, and link a chat with a one-time code. Both cross users, so they run through two narrow SECURITY DEFINER functions instead of a privileged connection. This ticket adds them and the small queries the rest of the lane builds on.

## What it must do

- Migration `00300_telegram_functions.sql` creates `app.user_for_telegram_chat(bigint)` and `app.redeem_telegram_link_code(text, bigint)`, both `security definer` with `search_path = app, pg_temp`.
- Execute is revoked from `public`, `anon` and `authenticated`, and granted to `app_rw` only.
- Redeeming deletes expired codes first, then deletes the code (single use) and returns its user.
- Codes match case-insensitively: the code is compared with `upper(p_code)`.
- An expired, used or unknown code returns NULL.
- If the chat was linked to another user, that user's `telegram_chat_id` is set to NULL first (the column is unique), then the chat is set on the new user.
- An unknown chat returns NULL from `user_for_telegram_chat`.
- `ClearChat` run inside `WithUser(A)` cannot touch user B's row: B's `telegram_chat_id`, read through `Env.Owner`, is unchanged.
- A-09's `TestSecurityDefinerFunctionsLocked` covers both functions with no edits.

## Gives

Queries generated into `internal/repository/postgres/telegram/dbgen`. A-05's `sqlc.yaml` overrides only `uuid` and `vector`, so a nullable `bigint` comes out as `pgtype.Int8` and a `timestamptz` as `pgtype.Timestamptz`; sqlc wraps two or more parameters in a `<Name>Params` struct.
- `UserForChat(ctx, chatID int64) (uuid.NullUUID, error)`
- `RedeemLinkCode(ctx, arg RedeemLinkCodeParams{Code string; ChatID int64}) (uuid.NullUUID, error)`
- `ChatForUser(ctx, id uuid.UUID) (pgtype.Int8, error)` (`Valid == false` means no linked chat)
- `ClearChat(ctx, id uuid.UUID) error`
- `DeleteMyLinkCodes(ctx, userID uuid.UUID) error`
- `InsertLinkCode(ctx, arg InsertLinkCodeParams{Code string; UserID uuid.UUID; ExpiresAt pgtype.Timestamptz}) error`

## Uses

- `app.users.telegram_chat_id` and `app.telegram_link_codes`, the SECURITY DEFINER rule, and the `app_rw` role from A-04.
- `db.WithUser`, `db.WithSystem`, sqlc layout and `testdb` from A-05.
- `TestSecurityDefinerFunctionsLocked` from A-09.

## Out of scope

- Creating link codes and unlinking over the API: L3-02.
- Calling the functions from the bot (`/start <code>`, strangers): L3-05a.
- Sending to a linked chat and clearing it when Telegram says `gone`: L3-03b.

## Done when

`cd server && go test ./internal/service/telegram/ ./internal/db/ -run 'Redeem|UserFor|Isolation|SecurityDefiner' -count=1` passes.

## Read first

- Lane overview: [docs/plans/lane-3-telegram-legacy.md](../../plans/lane-3-telegram-legacy.md)
- Plan: [plan.md](plan.md)
- docs/architecture.md: "Tenant isolation (applies to every component)", "Telegram bot (inside the worker)", "Data model (schema `app`)".
- Decisions 5, 6 (schema `app`, RLS through `app_rw`), 30 (SECURITY DEFINER functions for cross-user work).
