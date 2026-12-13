# L3-06: `/remind <days>` Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** `/remind <days>`

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-3-telegram-legacy.md](../../plans/lane-3-telegram-legacy.md) ("Global Constraints" apply to this ticket).

---

### L3-06: `/remind <days>`

Depends on: L3-05a, L3-05b · Blocks: L3-10 · Parallel with: L3-07a, L3-07b, L3-08 · Size: 1.5 h · Features: F13

**Files**
- Create `server/internal/service/telegram/remind.go`, `server/internal/service/telegram/remind_test.go`.
- Modify `server/internal/service/telegram/handler.go` (delete L3-05a's stub `remind`; `Handle` already routes `/remind` to it).
- Modify `server/internal/repository/postgres/telegram/queries.sql`:
  - `-- name: InsertReminder :one` `insert into app.reminders (id, user_id, item_id, due_at) values (@id, app.current_user_id(), @item_id, @due_at) returning id, due_at;` → `InsertReminder(ctx, arg InsertReminderParams{ID string (from `types.GenerateUIDWithPrefix(types.PrefixReminder)`); ItemID string; DueAt pgtype.Timestamptz}) (InsertReminderRow, error)`.
  - `-- name: UserTimezone :one` `select timezone from app.users where id = app.current_user_id();` → `UserTimezone(ctx) (string, error)`.

**Interfaces:** `(*Handler) remind(ctx, uid uuid.UUID, arg string) string`, called from `Handle` for `/remind`.
- `arg` must parse as an integer from 1 to 365, the same range as `createReminder`. Otherwise reply `"Usage: /remind <days> (1-365)"`.
- In one `WithUser` transaction:
  - `LastItem`. None → `"No saves yet. Send me a link first."`
  - `dueAt := h.now().Add(time.Duration(days) * 24 * time.Hour)`, computed once in Go (never SQL `now()`), so the reminder row and the job share one value and tests can fix the clock.
  - `InsertReminder(ctx, InsertReminderParams{ItemID: last.ID, DueAt: pgtype.Timestamptz{Time: dueAt, Valid: true}})`.
  - `rc.InsertTx(ctx, tx, jobs.SendReminder{UserID: uid, ReminderID: row.ID}, &river.InsertOpts{ScheduledAt: dueAt})`.
- After the commit: `h.tr.Track(ctx, uid, "reminder_set", map[string]any{"source": "telegram"})`.
- Reply `"I'll remind you about <title> on <Mon 2 Jan>."`. The date is formatted in `users.timezone` (`time.LoadLocation`, UTC if loading fails). Lane 6 does the sending.

- [ ] **Step 1: proposed tests (written only when asked, each justified in the PR):**
  - `TestRemindCreatesReminderAndJob`: `/remind 3` → one `app.reminders` row for A's last item, with `due_at` within 2 s of now + 72 h. A `river.river_job` row exists with `kind = 'send_reminder'`; decoding its args into `jobs.SendReminder` gives that `ReminderID`; the job's `scheduled_at` and the reminder's `due_at`, both read back from the database, are `Equal` after `Truncate(time.Microsecond)` (Postgres keeps microseconds). The tracker recorded exactly one `reminder_set` with props `{source: telegram}`.
  - `TestArchivedNewestItemSkippedForRemind`: the newest item is archived → the reminder's `item_id` is the newest active item.
  - `TestRemindUsageTracksNothing`: a usage error → 0 `Track` calls.
  - `TestRemindUsage`: `/remind`, `/remind 0`, `/remind 366`, `/remind soon` → the usage text, and no rows.
  - `TestRemindNoSaves` → `"No saves yet. Send me a link first."`
  - `TestRemindDateInUserTimezone`: user timezone `Asia/Kolkata`, clock fixed at `2026-12-13T20:00:00Z`, `/remind 1` → the reply contains `"Tue 15 Dec"`. In Kolkata the due time is 01:30 on the 15th. The test sets `h.now = func() time.Time { return time.Date(2026, 12, 13, 20, 0, 0, 0, time.UTC) }`.
- [ ] **Step 2:** FAIL. **Step 3:** Implement. **Step 4:** PASS.

**Done when:** `cd server && go test ./internal/service/telegram/ -run Remind -count=1` passes.
