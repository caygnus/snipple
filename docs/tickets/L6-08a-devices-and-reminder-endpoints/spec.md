---
id: L6-08a
title: "Devices and reminder endpoints"
lane: lane-6-find-resurface
size_h: 1.25
waits_for: [L6-01, L1-01]
blocks: [L6-08b, L6-09a, L6-09c]
features: [F13]
split_from: L6-08
---

# L6-08a: Devices and reminder endpoints

## Why

People set a one-off reminder on a save ("show me this again in 3 days"), and the Android app registers its push token so reminders and digests can reach the phone. This ticket adds the reminder and device endpoints. Sending is L6-08b.

## What it must do

- `createReminder`: exactly one of `days` or `due_at`, else 422 `days_or_due_at`. `due_at` must satisfy `now < due_at ≤ now + 366 days`, else 422 `invalid_due_at`.
  - In one `WithUser` transaction: load the active item (404 if not visible or archived), insert the reminder, then `rc.InsertTx(… jobs.SendReminder{UserID, ReminderID} … ScheduledAt: due)`.
  - 201 Reminder; track `reminder_set {source: "app"}` with `an.Track`; log `reminder_created`.
- `listReminders`: unsent, active reminders on active items, `due_at asc`; each `item` card comes from Lane 1's `items.Cards` (L1-01).
- `deleteReminder`: archives; 0 rows → 404. `registerDevice`: `select app.claim_device($1)` inside `WithUser` → 204. `unregisterDevice`: archives the caller's row for that token → 204 either way.
- `internal/app/services.go` provides the handlers returned from `provideHandlers` (`internal/app/services.go`).
- Tests: the six in the plan, including `TestCreateReminderIsolation`.

## Gives

- `resurface.NewHandlers(pool *pgxpool.Pool, rc *river.Client[pgx.Tx], an *analytics.Client, logger *zap.Logger) api.Handlers` (sets `CreateReminder`, `ListReminders`, `DeleteReminder`, `RegisterDevice`, `UnregisterDevice`; L6-09c adds the digest two).
- `resurface/queries.sql`, `dbgen/` and `testapi_test.go` (`newTestAPI`, as in L6-02a), which L6-08b, L6-09a–c extend.

## Uses

- `app.claim_device` from L6-01.
- `items.Cards(ctx, tx, ids) ([]items.Card, error)` from L1-01 (keeps id order, drops archived or foreign ids).
- `jobs.SendReminder` and the insert-only River client (A-07); `contract` types (A-03); `*analytics.Client`, `analytics.Nop()` (A-02); `db.WithUser`, `testdb` (A-05).

## Out of scope

- The push helper and the reminder worker: L6-08b.
- `/remind <days>` in Telegram: L3-06 (it inserts the row and enqueues the same job).
- The weekly digest: L6-09a, L6-09b, L6-09c.
- Android token registration and channels: L4A-11. Reminder screens: L4A-10.

## Done when

`cd server && go test ./internal/service/resurface/ -run 'CreateReminder|RegisterDevice|ArchivedReminderNotListed|UnregisterDeviceArchives' -count=1` → `ok`.

## Read first

- Lane overview: [docs/plans/lane-6-find-resurface.md](../../plans/lane-6-find-resurface.md) ("Review Focus" 1)
- Plan: [plan.md](plan.md)
- [docs/architecture.md](../../architecture.md): "Resurfacing", "Push notifications", "Logging"; decisions 20, 35, 37.
- [docs/plans/phase-a-foundation.md](../../plans/phase-a-foundation.md): "A-07: Job kinds, ports, lane modules, HTTP and worker wiring".
