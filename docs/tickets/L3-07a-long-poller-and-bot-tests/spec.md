---
id: L3-07a
title: "Long-poller (`app.Background`) and end-to-end bot tests"
lane: lane-3-telegram-legacy
size_h: 2.0
waits_for: [L3-03a, L3-03b, L3-05a, L3-05b]
blocks: [L3-07b, L3-10]
features: [F01]
split_from: L3-07
---

# L3-07a: Long-poller (`app.Background`) and end-to-end bot tests

## Why

This is what turns the handler into a running bot: the worker long-polls Telegram, passes each message to the handler and sends the reply. It replaces the Python bot's loop, and its tests are the ported loop tests.

## What it must do

- The poller is an `app.Background` returned from `provideBackground`, so it runs only in worker mode (one replica).
- Empty token: log `telegram_bot_off`, return nil, make no requests.
- Otherwise build a receive-only bot with `WithSkipGetMe`, `WithDefaultHandler`, `WithErrorsHandler`, `WithAllowedUpdates{"message"}` and `WithNotAsyncHandlers`, so updates stay in order.
- Polling runs on its own context from `context.Background()`, not fx's start context. Log `telegram_poller_started`.
- `Stop` cancels polling at once, so an open long poll ends within 1 s, then waits for the loop or `ctx`.
- Updates without a message, sender or text are skipped.
- For a link, send `"Saving..."` first, then the reply. A failed progress note is logged as `telegram_send_failed` and the save goes on.
- An empty reply sends nothing. A failed send is logged with the redacted error.
- Group chats get nothing and save nothing. Strangers get only `linkText`, even when the saver panics.
- `onError` logs `telegram_poll_failed` at `error` with the token replaced by `<token>`, and sends the redacted error to `CaptureError` with `{"component": "telegram_poller"}` at most once a minute (by `p.now()`, against the time of the last capture).
- Retries on poll errors use the library's own backoff (100 ms doubling to 5 s); the bot recovers after errors.
- No log field contains message text, URLs or the token.
- `TestModesResolve` stays green.

## Gives

- `newPoller(cfg *config.Configuration, h *Handler, s *Sender, an *analytics.Client, logger *zap.Logger) app.Background`, and `newPollerWithURL(cfg *config.Configuration, h *Handler, s *Sender, an *analytics.Client, logger *zap.Logger, serverURL string) *poller` for tests.
- `poller` fields `tr tracker` and `now func() time.Time`, which tests overwrite.
- `onError`, which L3-07b extends for 409s.

## Uses

- `telegramtest` (fake API) from L3-03a; `*Sender.SendToChat` from L3-03b.
- `*Handler` (provided in `internal/app/services.go` by L3-05a), `Incoming`, `Handle`, `linkText`, the `tracker` interface and `recTracker` from L3-05a; the save path from L3-05b. `*Sender` is provided in `internal/app/services.go` by L3-03b.
- `messageText` from L3-04.
- `app.Background`, `app.WorkerModule` from A-07; `TestModesResolve` from A-07; `analytics.Client`, `CaptureError` and `analytics.Nop()` from A-02.
- `telegramtest.API.PollsCancelled()` from L3-03a.

## Out of scope

- Quiet backoff on `409 Conflict` during a deploy: L3-07b.
- The "ready" reply after processing: L3-08.

## Done when

`cd server && go test ./internal/service/telegram/ -run 'Loop|PollRecovers|Stop|ErrorsHandler|NoMessageText|BotOff' -count=1 && go test ./cmd/snipple/ -run TestModesResolve` passes.

## Read first

- Lane overview: [docs/plans/lane-3-telegram-legacy.md](../../plans/lane-3-telegram-legacy.md) ("Review Focus" items 1 and 4)
- Plan: [plan.md](plan.md)
- docs/architecture.md: "Worker (mode `worker`)", "Telegram bot (inside the worker)", "Logging", "Product analytics, errors and flags (PostHog)".
- Decisions 14 (bot inside the worker), 35 (PostHog errors, no user content).
