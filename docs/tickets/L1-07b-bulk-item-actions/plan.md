# L1-07b: Bulk item actions for Clean-up mode Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Bulk item actions for Clean-up mode

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-1-server-core.md](../../plans/lane-1-server-core.md) ("Global Constraints" apply to this ticket).

---

### L1-07b: Bulk item actions for Clean-up mode

Split from L1-07 (part 2 of 2). Depends on: L1-07a · Blocks: L1-14 · Size: 1 h · Features: F10 (Clean-up mode, D48)

**Files**
- Modify: `server/internal/api/v1/items/handlers.go`, `server/internal/repository/postgres/items/queries.sql`, `server/internal/service/items/read_test.go` (bulk tests; the file comes from L1-07a)

**Interfaces**
- Consumes: the `bulkItems` operation and its types from the Phase A contract (A-03); `listItems` from L1-07a (used by the tests); `jobs.SendReminder` from A-07; the items handlers' `rc *river.Client[pgx.Tx]` (L1-05).

**Bulk actions for Clean-up mode (D48, architecture decision 48):** `bulkItems` in one `WithUser` transaction. `ids` = `item_ids` deduplicated, first occurrence kept (Go, before any query).
- `archive`: `update app.items set record_status = 'archived', updated_at = now() where id = any(@ids) and record_status = 'active'`; `done` = rows affected. `restore`: the same from `'archived'` to `'active'`. Other users' ids match no row under RLS, so `done` counts only the user's own.
- `remind`: `due = now + days×24h`; `insert into app.reminders (id, user_id, item_id, due_at) select r.id, app.current_user_id(), i.id, @due from unnest(@reminder_ids::text[], @item_ids::text[]) as r(id, item_id) join app.items i on i.id = r.item_id where i.record_status = 'active' returning id, item_id` (Go makes one `types.GenerateUIDWithPrefix(types.PrefixReminder)` id per item first); Go orders the rows by each `item_id`'s position in `ids` (insert order is not guaranteed) to build `reminder_ids`; then `h.rc.InsertManyTx(ctx, tx, params)` with one `river.InsertManyParams{Args: jobs.SendReminder{UserID, ReminderID}, InsertOpts: &river.InsertOpts{ScheduledAt: due}}` per reminder (L6-08's `createReminder` rule); `done = len(reminder_ids)`.
- `move`: `collection_id` must be an active folder of the user (`select 1 from app.collections where id = @collection_id and record_status = 'active'`, none → 404 `collection_not_found`); `insert into app.collection_items (collection_id, item_id, user_id, added_by) select @collection_id, i.id, i.user_id, 'user' from app.items i where i.id = any(@ids) and i.record_status = 'active' on conflict (collection_id, item_id) do update set record_status = 'active'`; `done` = rows affected (an existing link, active or archived, counts).
- Response 200 `{done, reminder_ids}` (decision 51); `reminder_ids` is `[]`, never null, for `archive`, `restore` and `move`.

Tests: `TestBulkArchiveRestore` (archive 3 → hidden from `listItems`; restore → back), `TestBulkIgnoresOthers` (B's id in the list → `done` excludes it, B's row untouched), `TestBulkMove` (2 active items + 1 archived item into A's folder → `done = 2`, two active links with `added_by = 'user'`; an item whose link to that folder is archived → link active again, counted; B's folder → 404), `TestBulkRemind` (archived item → skipped, `done` excludes it), `TestBulkRemindReturnsIds` (`remind`, `days: 7`, `item_ids = [a3, a1, a2, a1, b1]` (A's 3 items, a duplicate, B's 1) → `done = 3`, `reminder_ids` has 3 ids whose `app.reminders.item_id` are `[a3, a1, a2]` in that order, each of user A with `due_at` within 1 min of now + 7 days; `rivertest.RequireManyInsertedTx` finds 3 `jobs.SendReminder` jobs, one per reminder id, each with `ScheduledAt` equal to its `due_at`; an `archive` call → `reminder_ids` is `[]` in the JSON), `TestBulkLimit` (201 ids → 422).

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR) above. Step 2: `go test ./internal/service/items/ -run Bulk` → FAIL. Step 3: implement. Step 4: PASS.

**Done when:** `cd server && go test ./internal/service/items/ -run Bulk -count=1` → `ok`.
