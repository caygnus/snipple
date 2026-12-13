---
id: L1-07a
title: "Item reads, note, delete, open, transcribe, deepen_item"
lane: lane-1-server-core
size_h: 2.0
waits_for: [L1-05]
blocks: [L1-07b, L1-08b, L1-14]
features: [F10, F14]
split_from: L1-07
---

# L1-07a: Item reads, note, delete, open, transcribe, deepen_item

## Why

People browse their saves, filter them, open one, edit its note and delete it. Opening an item saved as text only (most imports) is also what triggers the full audio and OCR pass, so it costs money only for what people actually look at.

## What it must do

- `listItems`: keyset on `(saved_at desc, id desc)`, or `(saved_at asc, id asc)` with `sort=oldest` (`sort` is `newest` by default); cursor = base64url of `<saved_at RFC3339Nano>|<id>`, malformed → 400 `bad_cursor`; `limit` default 30, max 100.
- `opened=false` returns only never-opened items (`opened_at is null`), `opened=true` only opened ones; absent → both. With `sort=oldest` this is Clean-up mode's queue (decision 51).
- `ItemCard.opened_at` comes from the column on every card (`items.Cards`): always present, `null` when never opened (A-03, decision 51).
- Filters: `platform[]`, `author` (name or `@handle`, case-insensitive), `collection_id` (active links), `tag`, `from`/`to` on `saved_at`, `status[]`. The same filter SQL is copied into search's `queries.sql`.
- `getItem` → `ItemDetail` with active `collections` (each with its folder's `origin`: `user`, `auto` or `import`, D46), `source_gone_at` (omitted when null, decision 48) and `related` (3 from `Searcher.Related`, `[]` when no embedding). Source fields map back from their columns; `source_tags` is `[]`, never null; `card`, `quote`, `in_reply_to` come from `relations`. `media_hints` and `caption_hints` are never returned.
- `updateItem` replaces the note; if the item has an embedding, insert `jobs.Reembed`.
- `deleteItem` archives (`record_status = 'archived'`) and deletes `items/<id>/` media; 0 rows → 404. 204 on success.
- Every query reads only active items; an archived item is 404 everywhere. Not found is 404 `not_found`.
- Deepenable = `depth = 'text'`, the platform adapter has media (unknown slug → no) and status is `ready`, `failed` or `needs_retry`.
- `openItem` sets `opened_at` on the first open only (`coalesce(opened_at, now())`; later opens keep the first time); if deepenable, inserts `DeepenItem` and returns `deepening = true`.
- `transcribeItems` queues `DeepenItem` for the user's deepenable ids: `queued` = inserted, `skipped` = the rest, other users' ids included (no existence leak).
- `deepen_item` worker: missing or archived item → `river.JobCancel`; no longer deepenable → nil; else one tx sets `queued`, `error = null` and inserts `FetchItem{Want:"media", Live:true}`.
- Another user's ids are 404 or skipped, and their rows stay unchanged.

## Gives

- `listItems` with `opened` and `sort` (decision 51), and `opened_at` on every `ItemCard` from `items.Cards`.
- Handlers `listItems`, `getItem`, `updateItem`, `deleteItem`, `openItem`, `transcribeItems`.
- The `deepen_item` worker (registered via `app.WorkerReg`) and `deepenable(it)`.

## Uses

- `items.Cards` from L1-01 (this ticket adds `opened_at` to its mapping); the items package and save path from L1-05.
- The `listItems` `opened` and `sort` query params and `ItemCard.opened_at?` in A-03's contract (decision 51).
- `ports.Searcher.Related` from L1-09 (`portstest.FakeSearcher` until then).
- `jobs.DeepenItem`, `jobs.Reembed`, `jobs.FetchItem`, `*media.Store` from A-07; `*sources.Registry` from A-08; contract types from A-03.

## Out of scope

- Bulk archive, restore, remind and move (L1-07b).
- The reembed worker (L1-13); fetching media for deepen (Lane 2).

## Done when

`cd server && go test ./internal/service/items/ -count=1` → `ok`.

## Read first

- Lane overview: [docs/plans/lane-1-server-core.md](../../plans/lane-1-server-core.md)
- Plan: [plan.md](plan.md)
- Architecture ([docs/architecture.md](../../architecture.md)): "API server (`server/`, mode `api`)", "Worker (mode `worker`)", "Import", "Search", "Data model (schema `app`)", "Tenant isolation (applies to every component)"; decisions 1, 14, 34, 37, 51.
- Planning decisions ([docs/plans/README.md](../../plans/README.md)): D30, D31.
