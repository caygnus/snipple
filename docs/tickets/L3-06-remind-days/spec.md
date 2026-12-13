---
id: L3-06
title: "`/remind <days>`"
lane: lane-3-telegram-legacy
size_h: 1.5
waits_for: [L3-05a, L3-05b]
blocks: [L3-10]
features: [F13]
---

# L3-06: `/remind <days>`

## Why

A user who just saved something can ask the bot to bring it back in a few days. This ticket adds the `/remind <days>` command: it schedules a reminder for the last save. Lane 6 does the sending.

## What it must do

- `arg` must be an integer from 1 to 365, the same range as `createReminder`. Otherwise reply `"Usage: /remind <days> (1-365)"` and write nothing.
- In one `WithUser` transaction:
  - `LastItem`. No active save → `"No saves yet. Send me a link first."`
  - `dueAt := h.now().Add(time.Duration(days) * 24 * time.Hour)`, computed once in Go.
  - `InsertReminder` for that item with that `dueAt`.
  - Insert `jobs.SendReminder{UserID: uid, ReminderID: id}` with `ScheduledAt: dueAt`, the same value, so `scheduled_at` equals `due_at`.
- An archived newest item is skipped; the reminder goes on the newest active item.
- After the commit, `Track(ctx, uid, "reminder_set", {"source": "telegram"})`, exactly once. A usage error tracks nothing.
- Reply `"I'll remind you about <title> on <Mon 2 Jan>."`. The date is in `users.timezone` (`time.LoadLocation`, UTC if loading fails).
- The clock comes from `h.now`, so tests can fix it. Example: Kolkata, clock `2026-12-13T20:00:00Z`, `/remind 1` → `"Tue 15 Dec"`.
- `app.reminders` rows get their id from Go: `types.GenerateUIDWithPrefix(types.PrefixReminder)`, with no database default (decision 55).

## Gives

- `(*Handler) remind(ctx, uid uuid.UUID, arg string) string`, called from `Handle` for `/remind`. It replaces L3-05a's stub in `handler.go`.
- Queries `InsertReminder :one` (returns `id, due_at`) and `UserTimezone :one`.
- A `send_reminder` River job per reminder, for Lane 6's worker.

## Uses

- `Handler` (its `now` and `tr` fields), `Handle`'s `/remind` route and the stub it replaces, the `tracker` interface and `recTracker` from L3-05a.
- `LastItem` from L3-05b.
- `jobs.SendReminder` from A-07; `app.reminders` and `users.timezone` from A-04; `analytics.Track` and the frozen `reminder_set {source}` event from A-02.

## Out of scope

- Sending the reminder (`send_reminder` worker): Lane 6.
- The app's reminder button and `createReminder`: Lane 6 and Lanes 4a/4b.
- Other commands and notes: L3-05a, L3-05b.

## Done when

`cd server && go test ./internal/service/telegram/ -run Remind -count=1` passes.

## Read first

- Lane overview: [docs/plans/lane-3-telegram-legacy.md](../../plans/lane-3-telegram-legacy.md)
- Plan: [plan.md](plan.md)
- docs/architecture.md: "Resurfacing", "Product analytics, errors and flags (PostHog)", "Worker (mode `worker`)".
- Decisions 32 (UUIDv7 ids; its id format is superseded by 55, which makes them ULIDs), 35 (`reminder_set` event), 37 (soft delete); planning decision D12 in docs/plans/README.md.
