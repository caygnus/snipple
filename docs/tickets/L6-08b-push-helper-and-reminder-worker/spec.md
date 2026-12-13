---
id: L6-08b
title: "Push helper and reminder worker"
lane: lane-6-find-resurface
size_h: 1.5
waits_for: [L6-08a, L6-07]
blocks: [L6-09b]
features: [F13]
split_from: L6-08
---

# L6-08b: Push helper and reminder worker

## Why

A reminder that falls due must reach the phone as a push and the user's Telegram, exactly once from the user's point of view. This ticket adds the shared push helper the digest reuses, the FCM wiring, and the worker that sends a reminder when it falls due.

## What it must do

- `fcmConfig(cfg)` gives `fcm.Config` with an empty `ProjectID` (push off) when `PUSH=off` or the service-account JSON is empty. A-02 requires the JSON only in worker mode, so the api process (which never pushes) starts with `PUSH=on` and no JSON.
- `pushAll` sends to each active device; `gone` archives that device row (`device_gone`); a nil sender (push off) returns `(0, nil)`.
- `pushMessage` builds Phase A's push payload: `ID = kind + ":" + id`, channel `reminders` or `digest`, `Data = {link, notification_id, kind}`.
- `SendReminderWorker`: skip (nil) when the reminder or item is gone or `sent_at` is set; push first, then Telegram `"Reminder: <title>\n<url>"` (title falls back to `A saved post`, as the push does), then set `sent_at`.
  - Track `reminder_sent {channel}` once for `push` when at least one device delivered, and once for `telegram` when `SendToUser` returned `sent = true`.
  - An error returns for River to retry. On the last attempt (5), log `reminder_send_failed`, set `sent_at`, return nil.
- `internal/app/services.go` provides `fcm.Config`, the notifier and the worker.
- Tests: the six in the plan, including `TestSendReminderNoopWhenSentOrDeleted`.

## Gives

- `fcmConfig(cfg *config.Configuration) fcm.Config`.
- `notifier` with `(n *notifier) pushAll(ctx, userID uuid.UUID, m notifications.Message) (delivered int, err error)`; `newNotifier(push *fcm.Sender, tg ports.TelegramSender, pool *pgxpool.Pool, an *analytics.Client, logger *zap.Logger) *notifier`.
- `pushMessage(kind string, id string, title, body, link string) notifications.Message`.
- `SendReminderWorker` and its give-up pattern, which L6-09b reuses.

## Uses

- `resurface` package, `queries.sql` and the reminder rows from L6-08a.
- `fcm.New`, `fcm.Module`, `*fcm.Sender` from L6-07.
- `ports.TelegramSender.SendToUser` (Lane 3, L3-03b; `portstest.FakeTelegram` until then).
- `jobs.SendReminder`, `app.WorkerReg`, `notifications` types (A-07); `*analytics.Client` (A-02); `push.*` config keys (A-02).

## Out of scope

- The reminder and device endpoints: L6-08a.
- The weekly digest: L6-09a, L6-09b, L6-09c.
- Real delivery on a phone: C-03.

## Done when

`cd server && go test ./internal/service/resurface/ -run 'SendReminder|FCMConfig|ArchivedReminderNotSent|ArchivedDeviceNotPushed' -count=1` → `ok`.

## Read first

- Lane overview: [docs/plans/lane-6-find-resurface.md](../../plans/lane-6-find-resurface.md) ("Review Focus" 5)
- Plan: [plan.md](plan.md)
- [docs/architecture.md](../../architecture.md): "Resurfacing", "Push notifications", "Worker (mode `worker`)", "Logging"; decisions 20, 35, 37.
- [docs/plans/phase-a-foundation.md](../../plans/phase-a-foundation.md): "Item lifecycle contract (Lanes 1, 2, 3, 6, 7 build against this)" (Push payload), "A-07: Job kinds, ports, lane modules, HTTP and worker wiring", "A-02" (`push.*` keys).
- Message copy: [docs/brand/voice.md](../../brand/voice.md).
