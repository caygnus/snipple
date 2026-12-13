# L6-08a: Devices and reminder endpoints Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Devices and reminder endpoints

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-6-find-resurface.md](../../plans/lane-6-find-resurface.md) ("Global Constraints" apply to this ticket).

---

### L6-08a: Devices and reminder endpoints
Split from L6-08 (the push helper and reminder worker are L6-08b). Depends on: L6-01, L1-01 (`items.Cards`) · Blocks: L6-08b, L6-09a, L6-09c · Parallel with: L6-02a … L6-07 · Size: 1.25 h · Features: F13

**Files:** create `server/internal/api/v1/resurface/{handlers.go,handlers_test.go,testapi_test.go}`, `server/internal/repository/postgres/resurface/queries.sql`; modify `server/internal/app/services.go`; generate `server/internal/repository/postgres/resurface/dbgen/`.

**Interfaces:**
- `resurface.NewHandlers(pool *pgxpool.Pool, rc *river.Client[pgx.Tx], an *analytics.Client, logger *zap.Logger) api.Handlers` sets `CreateReminder`, `ListReminders`, `DeleteReminder`, `RegisterDevice` and `UnregisterDevice` (the digest operations come in L6-09c). `internal/app/services.go`: adding `NewHandlers` to `app.ServiceModule` and its handlers to `provideHandlers` (`internal/app/services.go`).
- `createReminder`:
  - Exactly one of `days` or `due_at` must be given, else 422 `days_or_due_at`.
  - `due = now + days×24h`, or `due_at`, which must satisfy `now < due_at ≤ now + 366 days`, else 422 `invalid_due_at`.
  - Inside one `WithUser` tx: load the active item (404 if not visible or archived, which covers Review Focus 1), insert the reminder, then `rc.InsertTx(ctx, tx, jobs.SendReminder{UserID, ReminderID}, &river.InsertOpts{ScheduledAt: due})`.
  - Returns 201 Reminder (its `item` from `items.Cards(ctx, tx, []string{itemID})[0]`). `an.Track(ctx, user, "reminder_set", map[string]any{"source": "app"})` (Lane 3 tracks `source: "telegram"` for `/remind`). Logs `reminder_created` with `reminder_id`, `item_id` and `days_ahead`.
- `listReminders`: query `ListReminders` (`select r.id, r.item_id, r.due_at, r.sent_at from app.reminders r join app.items i on i.id = r.item_id where r.sent_at is null and r.record_status = 'active' and i.record_status = 'active' order by r.due_at, r.id`), then `items.Cards(ctx, tx, itemIDs)` (L1-01) in the same tx; a reminder whose card is missing is dropped.
- `deleteReminder`: archives the active reminder; 0 rows → 404; logs `reminder_deleted`.
- `registerDevice`: `select app.claim_device($1)` inside `WithUser` → 204 (reactivates an archived token row).
- `unregisterDevice`: archives the caller's row with that `fcm_token` → 204 whether or not a row existed.
- `testapi_test.go`: `newTestAPI(t, h api.Handlers, userID uuid.UUID) humatest.TestAPI`, the same 10 lines as L6-02a's.

- [ ] **Step 1: proposed tests** (written only when asked, each justified in the PR) (`analytics.Nop()` except where a test says fake PostHog: `analytics.New` against a fake PostHog `httptest` server, as in L1-02's `TestQuotaRefusedTracked`):
  - `TestCreateReminderDays`: `{days: 3}` → 201 with `due_at ≈ now+72h` (±5 s) and `item.id` = the item. `rivertest.RequireInserted(ctx, t, riverpgxv5.New(pool), &jobs.SendReminder{}, &rivertest.RequireInsertedOpts{ScheduledAt: due})` passes. Fake PostHog got one `reminder_set` with props exactly `{source: "app"}`.
  - `TestCreateReminderValidation`: both fields → 422 `days_or_due_at`; neither → 422; `due_at` in the past → 422 `invalid_due_at`; `days: 0` → 422 (from the Huma tag).
  - `TestCreateReminderIsolation`: B's item id → 404 and no job inserted. Delete or list as A of B's reminder → 404 / not listed.
  - `TestRegisterDeviceMovesBetweenUsers`: A registers `tok`, then B registers `tok` → as owner, one row with `user_id = B`. A `unregisterDevice?fcm_token=tok` → 204 and B's row is still there.
  - `TestArchivedReminderNotListed`: a reminder archived by `deleteReminder`, and another whose item is archived → neither appears in `listReminders`; two active reminders list in `due_at` order with their cards. `createReminder` on an archived item → 404.
  - `TestUnregisterDeviceArchives`: `unregisterDevice` → the row is archived, not deleted (as owner). `registerDevice` with the same token → the same row is active again.
- [ ] **Step 2:** `cd server && go tool sqlc generate && go test ./internal/service/resurface/ -run 'CreateReminder|RegisterDevice|ArchivedReminderNotListed|UnregisterDeviceArchives' -count=1` → FAIL.
- [ ] **Step 3:** Implement. **Step 4:** Run again → PASS; `go test ./cmd/snipple -run TestModesResolve` → PASS.

**Done when:** `cd server && go test ./internal/service/resurface/ -run 'CreateReminder|RegisterDevice|ArchivedReminderNotListed|UnregisterDeviceArchives' -count=1` → `ok`.
