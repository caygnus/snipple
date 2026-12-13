# L6-08b: Push helper and reminder worker Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Push helper and reminder worker

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-6-find-resurface.md](../../plans/lane-6-find-resurface.md) ("Global Constraints" apply to this ticket).

---

### L6-08b: Push helper and reminder worker
Split from L6-08 (the endpoints are L6-08a). Depends on: L6-08a, L6-07 · Blocks: L6-09b · Parallel with: L6-09a, L6-09c · Size: 1.5 h · Features: F13

**Files:** create `server/internal/service/resurface/{notifications.go,reminder_worker.go,reminder_test.go}`; modify `server/internal/repository/postgres/resurface/queries.sql`, `server/internal/app/services.go`; regenerate `dbgen/`.

**Interfaces:**
- `fcmConfig(cfg *config.Configuration) fcm.Config`: `ProjectID` = A-02's `push.firebase_project_id` and `ServiceAccountJSON` = `push.service_account_json` when `push.mode == "on"` and the JSON is non-empty; otherwise `fcm.Config{}` (so `fcm.New` returns `(nil, nil)`). A-02 requires the JSON only for the worker, so the api process with `PUSH=on` and no JSON still starts.
- `notifications.go`:
  - `type notifier struct{ push notifications.Sender; tg ports.TelegramSender; pool *pgxpool.Pool; an *analytics.Client; logger *zap.Logger }`; `newNotifier(push *fcm.Sender, tg ports.TelegramSender, pool *pgxpool.Pool, an *analytics.Client, logger *zap.Logger) *notifier`. `push` is set to a nil interface when `fcm.New` returned nil (push off). Assigning a nil `*fcm.Sender` directly would give a non-nil interface.
  - `(n *notifier) pushAll(ctx, userID uuid.UUID, m notifications.Message) (delivered int, err error)` lists the user's active devices inside `WithUser` and sends each `notifications.Recipient{Channel: "fcm", Address: token}` outside that transaction. `gone` archives the row by `id` in its own `WithUser` (log `device_gone` with `device_id`). A non-nil `err` means at least one device failed. A nil `push` returns `(0, nil)`.
  - `pushMessage(kind string, id string, title, body, link string) notifications.Message` builds Phase A's "Push payload": `ID = kind + ":" + id` (`reminder:<reminder_id>` or `digest:<digest_id>`, the deterministic format Phase A pins), `AndroidChannel` `reminders` or `digest`, `Data = {link, notification_id: ID, kind}`.
- `SendReminderWorker` (`river.WorkerDefaults[jobs.SendReminder]`, fields `n *notifier`, `pool`, `logger`):
  1. Load the reminder and item (`title`, `url`) inside `WithUser`, both `record_status = 'active'`. No row (deleted, archived, or its item archived), or `sent_at` already set → return nil (log `reminder_skipped`).
  2. Outside any transaction, call `pushAll` with `pushMessage("reminder", reminderID, "Reminder", title, "snipple://item/<item_id>")`, where `title` is the item title or `A saved post` when null.
  3. Call `tg.SendToUser(ctx, userID, "Reminder: " + title + "\n" + url)` with the same `title` fallback; `url` is `items.url`.
  4. If neither step errored: set `sent_at = now()` in its own `WithUser`.
  5. `an.Track(ctx, userID, "reminder_sent", map[string]any{"channel": "push"})` when `delivered > 0`, and with `"telegram"` when `sent == true`. Log `reminder_sent` with `push_delivered` and `telegram`.
  - A push or Telegram error returns the error so River retries. Phase A sets `MaxAttempts` to 5 for `send_reminder`. On the last attempt (`job.Attempt >= job.MaxAttempts`), log `reminder_send_failed` at error level, set `sent_at`, and return nil. Otherwise River would discard the job and the reminder would stay listed as unsent forever.
  - Push goes before Telegram because a repeated push collapses on the phone (`tag`) and a repeated Telegram message doesn't.
- `internal/app/services.go`: `fx.Provide(fcmConfig, newNotifier)`; `app.WorkerReg(func(w *river.Workers){ river.AddWorker(w, &SendReminderWorker{…}) })`.

- [ ] **Step 1: proposed tests** (written only when asked, each justified in the PR) in `reminder_test.go` (FCM `httptest` server with `fcm.New(fcm.Config{ProjectID: "p1", BaseURL: srv.URL, HTTPClient: srv.Client()})`; `portstest.FakeTelegram`; `analytics.Nop()` except where fake PostHog is named, as in L6-08a):
  - `TestFCMConfig` (table): `PUSH=off` → `ProjectID == ""`; `PUSH=on` with project `p1` and JSON `{…}` → `ProjectID == "p1"`; `PUSH=on` with empty JSON → `ProjectID == ""`.
  - `TestSendReminderDelivers` (`rivertest.NewWorker`): 2 devices, where the FCM server returns 200 for one and `UNREGISTERED` for the other → 1 active device row left (the other archived); FakeTelegram received `"Reminder: T-TITLE-1\nhttps://example.com/p/1"`; `sent_at` is set. An item with a null title → the push body is `A saved post` and Telegram gets `"Reminder: A saved post\n<url>"`.
  - `TestSendReminderNoopWhenSentOrDeleted`: `sent_at` already set → 0 FCM calls and 0 Telegram calls. A deleted reminder → the same, with nil error.
  - `TestSendReminderPushOff`: nil sender → Telegram only; `sent_at` set; fake PostHog got one `reminder_sent {channel: "telegram"}` and no `push` one.
  - `TestArchivedReminderNotSent`: a reminder archived by `deleteReminder`, and another whose item is archived → 0 FCM calls, 0 Telegram calls, nil error.
  - `TestArchivedDeviceNotPushed`: an archived device row → the next reminder makes 0 FCM calls; reactivated by `registerDevice` → pushed. A `gone` outcome archives the row (not deleted).
  - `TestSendReminderGivesUpAfter5`: FCM 503; call the worker directly: `(&SendReminderWorker{…}).Work(ctx, &river.Job[jobs.SendReminder]{JobRow: &rivertype.JobRow{Attempt: 5, MaxAttempts: 5}, Args: jobs.SendReminder{UserID: u, ReminderID: r}})` → nil error, `sent_at` set, and a zap observer entry `reminder_send_failed`. The same with `Attempt: 1` → non-nil error and `sent_at` still null.
- [ ] **Step 2:** FAIL. **Step 3:** Implement. **Step 4:** `cd server && go test ./internal/service/resurface/ -count=1` → PASS; `go test ./cmd/snipple -run TestModesResolve` → PASS.

**Done when:** `cd server && go test ./internal/service/resurface/ -run 'SendReminder|FCMConfig|ArchivedReminderNotSent|ArchivedDeviceNotPushed' -count=1` → `ok`.
