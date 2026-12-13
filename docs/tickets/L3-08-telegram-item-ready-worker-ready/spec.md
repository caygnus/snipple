---
id: L3-08
title: "`telegram_item_ready` worker ('ready' reply with related saves)"
lane: lane-3-telegram-legacy
size_h: 2.0
waits_for: [L3-03a, L3-03b]
blocks: [L3-10]
features: [F01, F14]
---

# L3-08: `telegram_item_ready` worker ("ready" reply with related saves)

## Why

After a link is saved from Telegram, the user gets a second reply once processing ends: title, summary, tags and up to 3 related older saves. If processing failed or was blocked, the reply says so and what to do. This ticket builds the River worker that sends it.

## What it must do

- `Work` loads the item with `ItemForReply` inside `WithUser(args.UserID)`. No row (deleted, archived, or another user's item) → return nil and send nothing.
- It builds the text with `readyText` and calls `SendToUser`. Not sent (unlinked, bot off) → nil. A send error is returned so River retries; `MaxAttempts` 5 is already set (A-07).
- Every link in the text comes from DB rows, never from model text.
- `ready`: `<title or url>\n<summary>\n#tag1 #tag2`. Empty lines are dropped; spaces in tags become `_`.
- When `Related(ctx, uid, itemID, 3)` returns cards, add `"\n\nRelated:\n"` and `"n. <title or url>\n<url>"` lines. If `Related` errors, send without them and log `telegram_related_failed`.
- `Related` is called, and the `Related:` section added, only for `ready`. No other status shows related saves.
- `blocked`: the `ready` body without the `Related:` section when there is a title, else `<url>` alone, then `"\n\nCouldn't download the post itself, so it's searchable by its link and caption. Reply with a note to add context."`
- `failed` with `processed_at` NULL: `"Couldn't fetch <url>: <error, first 200 runes>. The post may be deleted, private or unsupported. The link is kept; reply with a note to add context."`
- `failed` after processing: `"Saved <url>, but could not read it: <error, first 200 runes>. To add context, reply with a note."`
- `over_quota`: `"Saved <url>, but you've used this month's processing allowance, so it isn't summarised yet. It will be when your allowance resets or you upgrade."`
- `needs_retry`: `"Saved <url>, but couldn't summarise it yet. It's searchable by its caption; send it again to retry."`
- `queued`, `fetching`, `processing`: no message, return nil.

## Gives

- `readyWorker` (`river.WorkerDefaults[jobs.TelegramItemReady]`), registered as an `app.WorkerReg` in group `"workers"`.
- `readyText(it dbgen.ItemForReplyRow, related []contract.ItemCard) string`.
- Query `ItemForReply :one`, returning plain Go types: `ItemForReplyRow{ID uuid.UUID; Url string; Title, Summary string; Tags []string; Status string; Error string; Processed bool}` (empty string for a NULL text column; `Processed` is `processed_at is not null`). Nothing else other tickets use.

## Uses

- `*Sender.SendToUser` from L3-03b; `telegramtest` from L3-03a.
- `jobs.TelegramItemReady`, `app.WorkerReg`, `ports.Searcher.Related` from A-07; `contract.ItemCard` from A-03. A-07's `FakeSearcher` has no `Related` results, so tests use a local `relatedStub`.
- Enqueuing this job: Lane 1 `pipeline` (final statuses) and Lane 2 `fetch_item` (`failed`, text-less `blocked`). Tests call `Work` directly.

## Out of scope

- Computing related items: Lane 1 (`Related`).
- The first "Saved:" reply: L3-05b.
- Enqueuing the job: Lanes 1 and 2.

## Done when

`cd server && go test ./internal/service/telegram/ -run 'Ready|Isolation|Archived' -count=1` passes.

## Read first

- Lane overview: [docs/plans/lane-3-telegram-legacy.md](../../plans/lane-3-telegram-legacy.md) ("Review Focus" item 3, markup in model output)
- Plan: [plan.md](plan.md)
- docs/architecture.md: "Worker (mode `worker`)", "Processing pipeline (`process_item`)" (step 7, related on read), "Telegram bot (inside the worker)".
- Decisions 13 (links from DB ids), 14 (related computed on read), 37 (soft delete).
