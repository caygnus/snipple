---
id: L3-02
title: "`createTelegramLinkCode` and `unlinkTelegram`"
lane: lane-3-telegram-legacy
size_h: 1.5
waits_for: [L3-01]
blocks: [L3-10]
features: []
---

# L3-02: `createTelegramLinkCode` and `unlinkTelegram`

## Why

A user links Telegram from Settings in the app: the app asks for a one-time code and opens a deep link to the bot. They can also unlink. This ticket builds those two API operations.

## What it must do

- `createTelegramLinkCode` returns 201 with `code`, `deep_link` and `expires_at`.
- The code is 8 characters from `ABCDEFGHIJKLMNOPQRSTUVWXYZ23456789`, each drawn with `crypto/rand.Int(rand.Reader, big.NewInt(34))`.
- `deep_link` is `"https://t.me/" + cfg.Telegram.BotUsername + "?start=" + code` (config key `telegram.bot_username`, env `SNIPPLE_TELEGRAM_BOT_USERNAME`).
- The code is valid for 15 minutes and is single use.
- A new code replaces the user's old one: in one `WithUser`, `DeleteMyLinkCodes` then `InsertLinkCode`.
- At most 3 attempts on a primary-key conflict (`23505`). The conflict aborts the transaction, so each attempt is a fresh `WithUser` with a new code. After the 3rd conflict it returns the error, which Huma answers as 500 `internal_error`.
- When `cfg.Telegram.BotUsername == ""` it returns `ierr.New(ierr.CodeTelegramDisabled, "Telegram is not set up on this server")`.
- `DELETE /v1/telegram/link` (`unlinkTelegram`) returns 204 and sets `telegram_chat_id` to NULL. A second call is still 204.
- A code created by user A always links A, never whoever calls next.
- Logs `telegram_link_code_created` and `telegram_unlinked`, each with `user_id` only. The code is never logged.

## Gives

- `newHandlers(cfg *config.Configuration, pool *pgxpool.Pool, logger *zap.Logger) api.Handlers`, setting only `CreateTelegramLinkCode` and `UnlinkTelegram`, returned from `provideHandlers` (`internal/app/services.go`).
- `newCode() (string, error)`.

## Uses

- `DeleteMyLinkCodes`, `InsertLinkCode`, `ClearChat` from L3-01 (and `RedeemLinkCode` in tests).
- `dto.CreateTelegramLinkCodeInput/Output`, `dto.UnlinkTelegramInput/Output`, `ierr.New` from A-03.
- `auth.UserID(ctx)` and `auth.WithUserID` from A-06; `db.WithUser` and `testdb` from A-05; config `telegram.*` from A-02.

## Out of scope

- Redeeming the code when the user sends `/start <code>` to the bot: L3-05a.
- The Settings screens with "Link Telegram" and "Unlink": Lanes 4a and 4b.
- `ServerConfig.telegram_bot_username` and `Me.telegram_linked`: Lane 1.

## Done when

`cd server && go test ./internal/service/telegram/ -run 'LinkCode|Unlink' -count=1` passes.

## Read first

- Lane overview: [docs/plans/lane-3-telegram-legacy.md](../../plans/lane-3-telegram-legacy.md)
- Plan: [plan.md](plan.md)
- docs/architecture.md: "Telegram bot (inside the worker)", "Tenant isolation (applies to every component)", "Logging".
- Decisions 18 (Huma, fx, zap), 30 (`{status, code, message, errors}` error bodies).
