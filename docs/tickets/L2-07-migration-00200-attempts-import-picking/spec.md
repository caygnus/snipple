---
id: L2-07
title: "Migration 00200: attempts, import picking, finishing"
lane: lane-2-fetcher-import
size_h: 0.75
waits_for: [A-GATE]
blocks: [L2-10, L2-12, L2-13a]
features: [F02]
---

# L2-07: Migration 00200: attempts, import picking, finishing

## Why

Imports bring in thousands of links from many users at once. The worker must pick them fairly across users, skip platforms that are paused, count fetch attempts exactly, and notice when an import is finished. This migration adds the columns, the shared pacing table and two database functions that do that safely across users.

## What it must do

- Migration `00200_lane2_imports.sql` is additive (goose Up and Down as in the plan).
- `app.items` gains `fetch_attempts smallint not null default 0` and `import_picked_at timestamptz`, plus the partial index `items_import_pending_idx` on active, unpicked import items.
- New table `app.fetch_pacing` (`platform` key, `next_allowed_at`, `paused_until`, `backoff_seconds`, `metadata jsonb not null default '{}'`), with no `user_id` and no RLS; `app_rw` gets select, insert, update.
- `app.next_import_items(per_user, max_total, include, exclude, with_caption)` (`SECURITY DEFINER`):
  - picks up to `per_user` queued, unpicked, active import items per user with a running import, newest first, round-robin across users, at most `max_total`, `for update skip locked`;
  - `include` null means any slug (so post-file slugs like `my-forum` are picked), and `include '{}'` picks nothing; `exclude` always applies, and a null `exclude` is read as `'{}'` (`coalesce`), so it excludes nothing. Go callers pass non-nil slices (`[]string{}`), because pgx sends a nil slice as SQL null;
  - `with_caption = false` sets picked items `fetching` with `fetch_attempts = 0`, and the budget counts items already `fetching` without a caption; `with_caption = true` leaves the status alone;
  - archived items are never picked or counted.
- `app.finish_imports()` (`SECURITY DEFINER`) marks a running import `done` when none of its active items is `queued`, `fetching` or `processing`, and returns `(import_id, user_id, platform, item_count, failed_count)`. `failed_count` uses L2-10's `failed` rule (unprocessed and `failed`/`blocked`/`needs_retry`), so a `blocked` item that got text processing counts as searchable, not failed, in both places. That is intended: it is searchable.
- Execute on both functions is revoked from `public`, `anon` and `authenticated` and granted to `app_rw`.
- A-09's isolation tests still pass.

## Gives

- Columns `items.fetch_attempts`, `items.import_picked_at`; table `app.fetch_pacing`.
- Functions `app.next_import_items(int,int,text[],text[],boolean)` and `app.finish_imports()`.

## Uses

- `items`, `imports`, `record_status` and the `app_rw` role from A-04; migration block 002xx from Phase A ("Migration-number blocks"); `testdb` and `db.WithSystem` from A-05.

## Out of scope

- Pacing logic over `app.fetch_pacing`: L2-12.
- Calling the functions from the import tick: L2-14.
- Incrementing `fetch_attempts` per fetch: L2-13a.

## Done when

`bun run db:reset && cd server && go test ./internal/service/imports/ -run 'NextImport|FinishImports|ArchivedItemsNotPicked|ImportFunctions'` → `ok` (on a fresh database).

## Read first

- Lane overview: [docs/plans/lane-2-fetcher-import.md](../../plans/lane-2-fetcher-import.md)
- Plan: [plan.md](plan.md)
- [docs/architecture.md](../../architecture.md): "Data model (schema `app`)", "Import", "Tenant isolation (applies to every component)"; decisions 1, 30, 37, 39 and 44.
