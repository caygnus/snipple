---
id: L3-03b
title: "The `ports.TelegramSender` adapter"
lane: lane-3-telegram-legacy
size_h: 1.0
waits_for: [L3-01, L3-03a]
blocks: [L3-07a, L3-08]
features: [F01]
split_from: L3-03
---

# L3-03b: The `ports.TelegramSender` adapter

## Why

Other parts of the server send to a user, not to a chat id. This adapter looks up the user's linked chat, sends through the block, and unlinks a chat Telegram reports as gone. Lane 6 uses it for digests and reminders, and the bot uses it for replies.

## What it must do

- `SendToUser` reads the chat with `ChatForUser` (`pgtype.Int8`) inside `WithUser(userID)`.
- Bot off, or no linked chat → `(false, nil)` and nothing is sent.
- It sends `notifications.Recipient{Channel: "telegram", Address: <chat id>}` with `notifications.Message{Body: text}`.
- `delivered` → `(true, nil)`.
- `gone` → `ClearChat`, log `telegram_chat_cleared` with `user_id`, return `(false, nil)`.
- `failed` → `(false, err)`, so River retries. The chat stays linked.
- After a chat moves from user A to user B, `SendToUser(A)` sends nothing and `SendToUser(B)` sends.
- `SendToChat` sends to a chat id for poller replies. `gone` and `failed` both return an error. `TestSendToChatPostsToChatID` checks it against the `telegramtest` fake API.
- The block is stored behind a local `notifier` interface. `NewSender` calls an unexported `newSender` that takes the interface; tests call `newSender` with a fake.
- `internal/app/services.go` replaces Phase A's stub provide of `NewSender` with one that gives both `*Sender` and `ports.TelegramSender`. It does not add `tgnotify.Module()` (the A-07 mode list owns it) or `tgnotify.Config` (L3-03a provides it).

## Gives

- `NewSender(cfg *config.Configuration, pool *pgxpool.Pool, n *tgnotify.Sender, logger *zap.Logger) *Sender` (frozen name), and the unexported `newSender(cfg *config.Configuration, pool *pgxpool.Pool, n notifier, logger *zap.Logger) *Sender` it calls.
- `(*Sender) SendToUser(ctx, userID uuid.UUID, text string) (sent bool, err error)`, which implements `ports.TelegramSender`.
- `(*Sender) SendToChat(ctx, chatID int64, text string) error`.

## Uses

- `*tgnotify.Sender`, `tgnotify.New`, `tgnotify.Config` (and its provider in `internal/app/services.go`) and the `telegramtest` fake API from L3-03a; `tgnotify.Module()` from the A-07 mode list.
- `ChatForUser`, `ClearChat`, `RedeemLinkCode` (in the relink test) from L3-01.
- `ports.TelegramSender`, `notifications` types from A-07; `db.WithUser`, `testdb` from A-05; config from A-02.

## Out of scope

- The block itself and the fake Telegram API: L3-03a.
- Poller replies end to end: L3-07a. "Ready" replies: L3-08.
- Digests and reminders that call `SendToUser`: Lane 6 (they test with `portstest.FakeTelegram`).

## Done when

`cd server && go test ./internal/service/telegram/ -run 'SendToUser|SendToChat|Relink' -count=1 && go test ./cmd/snipple/ -run TestModesResolve` passes.

## Read first

- Lane overview: [docs/plans/lane-3-telegram-legacy.md](../../plans/lane-3-telegram-legacy.md) ("Review Focus" item 5, relinking)
- Plan: [plan.md](plan.md)
- docs/architecture.md: "Push notifications" (outcomes, and "Self-host": Telegram when `PUSH=off`), "Tenant isolation (applies to every component)", "Blocks and layers".
- Decisions 6 (RLS through `WithUser`), 33 (blocks and domain adapters).
