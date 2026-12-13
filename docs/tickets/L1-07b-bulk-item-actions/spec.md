---
id: L1-07b
title: "Bulk item actions for Clean-up mode"
lane: lane-1-server-core
size_h: 1.0
waits_for: [L1-07a]
blocks: [L1-14]
features: [F10]
split_from: L1-07
---

# L1-07b: Bulk item actions for Clean-up mode

## Why

Clean-up mode lets people swipe through a backlog of old saves and archive, keep, remind or move each one, with undo. The Android screen (L4C-01) sends every action through one bulk endpoint, so this ticket gives it that endpoint.

## What it must do

- `bulkItems` (`POST /v1/items/bulk`) runs in one `WithUser` transaction.
- `item_ids`: 1 to 200; 201 ids → 422. Duplicate ids are acted on once and counted once.
- `archive` acts on the user's active items, `restore` on their archived ones; `remind` and `move` act only on active items (archived ids are skipped and not counted).
- `archive` / `restore` set `record_status` on the user's own ids. Other users' ids are ignored, and `done` counts only the user's own.
- `remind` inserts one reminder per item, due in `days` (1 to 365), with the same rules as `createReminder` (L6-08): in the same transaction, one `jobs.SendReminder{UserID, ReminderID}` per reminder with `ScheduledAt = due_at`, or the reminder is never sent.
- `move` inserts `collection_items` with `added_by = 'user'` into a folder the user owns; a folder that is not theirs → 404. An item already linked there (active or archived link) is set active and counted in `done`.
- Archived items disappear from `listItems`; restored items come back.
- Returns 200 `{done: int, reminder_ids: string[]}` (decision 51): `reminder_ids` lists the reminders `remind` created, in `item_ids` order, so Clean-up's undo can delete them through `deleteReminder`; `[]` (never null) for the other actions.

## Gives

- Handler `bulkItems` for the `POST /v1/items/bulk` operation (used by L4C-01's Clean-up screen).

## Uses

- `listItems`, the archive rules and the items handlers' `*river.Client[pgx.Tx]` from L1-07a / L1-05.
- `jobs.SendReminder` from A-07 (its worker is L6-08; inserting needs only the args type).
- The `bulkItems` operation and types from A-03, with `reminder_ids` in the response (decision 51); `reminders`, `collections` and `collection_items` tables from A-04.

## Out of scope

- The Clean-up screen and its undo (L4C-01).
- Reminder CRUD and sending reminders (Lane 6, L6-08).
- Folder CRUD (Lane 6, L6-02a).

## Done when

`cd server && go test ./internal/service/items/ -run Bulk -count=1` → `ok`.

## Read first

- Lane overview: [docs/plans/lane-1-server-core.md](../../plans/lane-1-server-core.md)
- Plan: [plan.md](plan.md)
- Architecture ([docs/architecture.md](../../architecture.md)): "Clean-up, folder outcomes, offline saves, \"original deleted\" (decision 48)", "Tenant isolation (applies to every component)", "Data model (schema `app`)"; decisions 37, 48, 51.
- Planning decisions ([docs/plans/README.md](../../plans/README.md)): D48.
