---
id: L3-05b
title: "Message handler: saves, notes, panic recovery"
lane: lane-3-telegram-legacy
size_h: 1.5
waits_for: [L3-04, L3-05a]
blocks: [L3-06, L3-07a]
features: [F01]
split_from: L3-05
---

# L3-05b: Message handler: saves, notes, panic recovery

## Why

This is the bot's main job: every link a linked user sends is saved, and plain text adds a note to their last save, as in the Python bot. This part adds those two paths to the handler, and makes sure one bad link or a crash never loses the rest.

## What it must do

- When the text has URLs: call `progress()` once, then handle each URL in order.
- A URL `reg.Parse` rejects: `"Can't save that link: <url>"`, and the saver is not called.
- Otherwise `saver.SaveURL` with `ports.SaveRequest{Post: sources.SavedPost{URL: u}, Source: "telegram"}`; every other `Post` field is empty.
- Replies: duplicate and not requeued → `"Already saved: <Title or url>"`; requeued → `"Trying again: <url>"`; new → `"Saved: <url>"`.
- A save error: `"Something went wrong saving <url>, try again"`, logged `telegram_save_failed` with `user_id` and the redacted error. The other links still save.
- Replies are joined with `"\n\n"`.
- Plain text goes on the user's newest active save from any source (`LastItem`). Archived items are never a target.
- No active save: `"No saves yet. Send me a link first."`
- A note is appended with a newline after any existing note, and the whole note is cut to 5000 characters (`left(…, 5000)`), the cap `updateItem` enforces (A-03). In the same transaction a `jobs.Reembed` job is inserted, because the note is part of the embedded text. Reply: `"Note added to: <title>"`.
- A note never lands on another user's item.
- A panic in steps 3-6 gives `"Something went wrong saving that, try again"`, but only to a linked chat; strangers still get `linkText`. Log `telegram_update_failed` and call `CaptureError` with `{"component": "telegram_handler"}`.
- The lane never inserts items itself.

## Gives

- Queries `LastItem :one` and `AppendNote :exec` in `internal/repository/postgres/telegram/dbgen` (`LastItem` is reused by L3-06).
- The link and note paths of `(*Handler) Handle`.

## Uses

- `Handler`, `Incoming`, `Handle`, `linkText` from L3-05a.
- `extractURLs` from L3-04.
- `*sources.Registry.Parse` (the registry comes from `builtin.Module()`; tests use `builtin.NewRegistry(sources.Config{})`) and `sources.SavedPost` from A-08.
- `ports.ItemSaver`, `portstest.FakeSaver{Calls []SaveCall; ErrFor map[string]error; PanicOn string}` (keys are `Post.URL`), `jobs.Reembed` from A-07 (Lane 1 implements `SaveURL` and the reembed worker).
- `recTracker` from L3-05a's `handler_test.go`.

## Out of scope

- Linking, strangers, groups, `/find`, help: L3-05a.
- `/remind`: L3-06.
- The "ready" reply after processing: L3-08.

## Done when

`cd server && go test ./internal/service/telegram/ -run 'Saves|Duplicate|Bad|Unsaveable|Note|Panic|Isolation|Archived' -count=1` passes.

## Read first

- Lane overview: [docs/plans/lane-3-telegram-legacy.md](../../plans/lane-3-telegram-legacy.md)
- Plan: [plan.md](plan.md)
- docs/architecture.md: "Telegram bot (inside the worker)", "Processing pipeline (`process_item`)" (step 5, note is embedded), "Platform-neutral data layer", "Logging".
- Decisions 34 (platforms are free-text slugs), 35 (`CaptureError`, no user content), 37 (soft delete: reads filter active).
