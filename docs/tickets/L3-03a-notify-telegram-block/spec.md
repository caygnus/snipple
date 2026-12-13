---
id: L3-03a
title: "Block `pkg/notifications/telegram`"
lane: lane-3-telegram-legacy
size_h: 2.0
waits_for: [A-GATE]
blocks: [L3-03b, L3-07a, L3-08, L3-09]
features: [F01]
split_from: L3-03
---

# L3-03a: Block `pkg/notifications/telegram`

## Why

Every message the server sends on Telegram (bot replies, "ready" replies, digests, reminders, operator alerts) goes through one generic block. It knows nothing about Snipple, so it can be swapped or reused. This ticket builds that block and a fake Telegram API the rest of the lane tests against.

## What it must do

- `Send` implements `notifications.Sender` over the Bot API's `sendMessage`.
- The recipient channel must be `"telegram"` and the address an int64 chat id. Otherwise it returns `failed` with an error and sends nothing.
- With no token the sender is disabled: `Enabled() == false`, and `Send` returns `(failed, ErrDisabled)` without a call.
- The text is `Title + "\n\n" + Body` when a title is set, else `Body`.
- Text is cut to 4000 UTF-16 units (`MaxText`) without splitting a rune. Telegram's hard limit is 4096.
- Messages are plain text: `parse_mode` is never set. `*Buy* <b>now</b>` arrives byte for byte.
- Outcomes: success is `delivered`; a 403 (`bot.ErrorForbidden`) is `(gone, nil)`; anything else (429, 5xx, transport) is `(failed, err)`. A-07 defines `notifications.Outcome` as a string type with no named constants, so code writes the untyped strings `"delivered"`, `"gone"`, `"failed"`.
- Error text never contains the token; it is replaced by `<token>`.
- Start never needs the network (`bot.WithSkipGetMe()`).
- The block imports only the stdlib, `go-telegram/bot`, `fx` and `pkg/notifications` types. `golangci-lint` (`depguard`) reports nothing: A-01's rule treats `pkg/notifications/**` as one block (its plan names `pkg/notifications/fcm` → `pkg/notifications` as allowed), so no exception is needed.
- `Module` provides only the concrete `*telegram.Sender`, never `notifications.Sender`. It fills A-07's skeleton `internal/app/services.go`, which `cmd/snipple/modes.go` already lists in api and worker modes; no Lane 3 module adds `tgnotify.Module()` again.
- `internal/app/services.go` provides the block's `tgnotify.Config` from `cfg.Telegram.BotToken`, so `*tgnotify.Sender` resolves for every consumer (L3-03b, L3-09) and `TestModesResolve` stays green.
- A README covers what the block does, `Config`, outcomes and how to run its tests. Tests need no database.

## Gives

- `type Config struct{ Token, ServerURL string }`, `New(c Config) (*Sender, error)`, `(*Sender) Enabled() bool`, `(*Sender) Send(ctx, notifications.Recipient, notifications.Message) (notifications.Outcome, error)`, `ErrDisabled`.
- `CapText(s string) string`, `const MaxText = 4000`.
- `func Module() fx.Option { return fx.Module("notify-telegram", fx.Provide(New)) }`.
- `telegramtest.New(t testing.TB, token string) *API` with `QueueUpdates`, `FailNext`, `HoldPolls`, `PollsCancelled() int`, `Sent() []Sent`, `Calls`, `URL`.
- A `fx.Provide` of `tgnotify.Config` in `internal/app/services.go`.

## Uses

- `notifications.Sender`, `notifications.Recipient`, `notifications.Message`, `notifications.Outcome` from A-07 (`pkg/notifications`).
- The `depguard` rules in the lint config from A-01; `pkg/sources` (A-08) is the first block that passes them.

## Out of scope

- Mapping a user to their chat and clearing a `gone` chat (`ports.TelegramSender`): L3-03b.
- Receiving updates (the long-poller): L3-07a.
- The FCM block: Lane 6.

## Done when

`cd server && go test ./pkg/notifications/telegram/... -run 'Send|CapReply|Disabled|PollsCancelled' -count=1 && golangci-lint run ./pkg/notifications/... && go test ./cmd/snipple/ -run TestModesResolve` passes.

## Read first

- Lane overview: [docs/plans/lane-3-telegram-legacy.md](../../plans/lane-3-telegram-legacy.md)
- Plan: [plan.md](plan.md)
- docs/architecture.md: "Blocks and layers", "Push notifications" (outcomes `delivered`, `gone`, `failed`), "Logging".
- Decision 33 (generic blocks in `server/pkg/`, `depguard`).
